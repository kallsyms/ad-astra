package bap

import (
	"fmt"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestCrotasReconnectAcceptsFreshObservationsWithoutResettingProgress(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	main := newPeerPublicationSession(t, NewRegistry(), nil, "raid-observers")
	_, _ = main.resourceActivity.selectActivity(crotasEndActivity)
	g, err := game.OpenDefinition(ctx, "raid-observers", "owner", game.CrotasEndDefinition(false), main.server.Store)
	if err != nil {
		t.Fatal(err)
	}
	a := &activityInstance{kind: "crotas-end", id: "raid-observers", game: g}
	main.activity = a
	previous, request := admitGeneratedMissionForTest(t, main, "old-observer", crotasEndActivity)
	if err := previous.attachGeneratedMission(a.kind); err != nil {
		t.Fatal(err)
	}
	send := func(id, kind string, data map[string]any) {
		t.Helper()
		if err := g.Dispatch(ctx, game.Event{ID: id, Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	start := time.Now().UnixMilli() - 200000
	for _, kind := range []string{"activity.created", "activity.ready", "raid.entrance.activated", "raid.entrance.descended", "raid.abyss.entered"} {
		send(kind, kind, nil)
	}
	send("exit-plate", "raid.abyss.plate", map[string]any{"atUnixMilli": start})
	for stage := range 7 {
		send(fmt.Sprint("defense/", stage), "raid.abyss.elapsed", map[string]any{
			"epoch": 2, "stage": stage, "atUnixMilli": start + 140000 + int64(stage)*3000,
		})
	}
	send("exit", "raid.abyss.exited", nil)
	start += 170000
	plate := func(sequence int, occupied bool, at int64) {
		send(a.crotasEndObservationID(fmt.Sprintf("bridge/plate/near/%d", sequence)), "raid.bridge.plate",
			map[string]any{"epoch": 3, "side": "near", "sequence": sequence, "occupied": occupied, "atUnixMilli": at})
	}
	squad := func(name string, sequence, consumed, count int) {
		send(a.crotasEndObservationID(fmt.Sprintf("bridge/%s/%d", name, sequence)), "raid.bridge."+name,
			map[string]any{"epoch": 3, "sequence": sequence, "generation": 1, "authorityGeneration": 1, "quota": []int{1}, "consumedByTemplate": []int{consumed}, "referenceMatchedMemberCount": count})
	}
	plate(1, true, start)
	plate(9, true, start+5000)
	squad("swordbearer", 1, 0, 1)
	squad("swordbearer", 56, 1, 0)
	squad("gatekeeper", 1, 0, 1)
	squad("gatekeeper", 19, 0, 1)
	// Publications before the disconnect have already reached the old manager.
	if err := g.Drain(ctx, func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	previous.closed.Store(true)
	replacement := &Session{id: "new-observer", role: "activity", server: main.server,
		authenticatedAccountID: main.authenticatedAccountID}
	main.server.Registry.register(replacement)
	if err := replacement.observeResourceJoin(ctx, request.Marshal()); err != nil {
		t.Fatal(err)
	}
	if _, err := replacement.admitSelectedAccountCore(ctx, request, crotasEndActivity); err != nil {
		t.Fatal(err)
	}
	bridge := func() map[string]any { return g.Snapshot().State["lensBridge"].(map[string]any) }
	if g.Snapshot().State["sceneEpoch"] != float64(3) || g.Snapshot().State["observationEpoch"] != float64(1) ||
		bridge()["segments"] != float64(1) || bridge()["swordbearerDefeated"] != true || bridge()["deadline"] == nil {
		t.Fatal("replacement lost progress or retained a stale occupancy deadline", g.Snapshot().State)
	}
	a.scheduleCrotasEndDeadline(ctx)
	if a.missionTimer != nil {
		t.Fatal("bridge publication armed before replacement scene initialization")
	}
	// Empty monitors may remain silent. The baseline must still retract the
	// bridge without another player crossing either plate.
	send("unoccupied-retraction", "raid.bridge.elapsed", map[string]any{
		"epoch": 3, "revision": bridge()["revision"], "atUnixMilli": time.Now().UnixMilli() + 10000,
	})
	if bridge()["segments"] != float64(0) || bridge()["deadline"] != bridge()["swordbearerDeadline"] {
		t.Fatal("silent empty monitors left an unheld bridge suspended")
	}
	// Repeated admission must not invalidate reports already accepted on this transport.
	if _, err := replacement.admitSelectedAccountCore(ctx, request, crotasEndActivity); err != nil {
		t.Fatal(err)
	}
	if g.Snapshot().State["observationEpoch"] != float64(1) {
		t.Fatal("duplicate join restarted the observer twice")
	}
	// The replacement must acknowledge the current authority generation.
	send(a.crotasEndObservationID("bridge/gatekeeper/1"), "raid.bridge.gatekeeper",
		map[string]any{"epoch": 3, "sequence": 1, "generation": 0, "authorityGeneration": 1,
			"quota": []int{1}, "consumedByTemplate": []int{1}})
	if bridge()["gatekeeperDefeated"] == true {
		t.Fatal("new manager accepted exhausted quota from a stale generation")
	}
	plate(1, false, time.Now().UnixMilli()+11000)
	if bridge()["direction"] != float64(-1) || bridge()["plates"].(map[string]any)["near"].(map[string]any)["occupied"] != false {
		t.Fatal("fresh release collided with the retired sequence1 receipt")
	}
	squad("gatekeeper", 2, 0, 1)
	squad("gatekeeper", 3, 1, 0)
	if bridge()["gatekeeperDefeated"] != true {
		t.Fatal("new manager's actual defeat was rejected by an old sequence watermark")
	}
	before := g.Snapshot().Revision
	if err := a.crotasEndInput(ctx, previous, SelectedAccountRequest{Kind: SAClientAuthoritativeDataUpdate}); err != nil || g.Snapshot().Revision != before {
		t.Fatal("retired observer changed the encounter", err)
	}
}
