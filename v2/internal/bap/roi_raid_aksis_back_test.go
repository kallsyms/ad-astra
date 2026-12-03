package bap

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func roiRaidAksisBackFixture(t *testing.T, publishTeleport bool) (*activityInstance, []*Session, func(string, map[string]any)) {
	t.Helper()
	members, sessions := roiRaidAksisEmpowermentFixture(t)
	host := members[0]
	for _, session := range sessions {
		session.conn.(*storyPartialWriteConn).fail = false
		session.selectedCore.MissionAuthority[StorySensorKey{roiRaidAksisRegistry, 2, 93}] =
			ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(1))}
	}
	if err := host.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	sequence := 100
	send := func(kind string, data map[string]any) {
		t.Helper()
		sequence++
		data = maps.Clone(data)
		data["epoch"], data["source"], data["generation"] = 1, "fixture/"+kind, 1
		data["sequence"], data["atUnixMilli"] = sequence, time.Now().UnixMilli()
		if err := host.game.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(sequence), Type: "roi." + kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	// Prior combat, actual charge ownership/impacts and the positive bound boss
	// are explicit trusted fixtures. This test owns the encoded back endpoint,
	// actual party boost publication, native gate delivery and ensuing stun.
	send("actor.spawned", map[string]any{"actor": "3b251237:2:93", "actorGeneration": 1, "kind": "aksis"})
	cannonPlayer := fmt.Sprintf("%016x", sessions[0].selectedCore.Join.Identity.CharacterKey)
	chargePlayer := fmt.Sprintf("%016x", sessions[1].selectedCore.Join.Identity.CharacterKey)
	for lane := range 3 {
		captain, servitor := fmt.Sprintf("fixture/captain/%d", lane), fmt.Sprintf("fixture/servitor/%d", lane)
		cannon, charge := fmt.Sprintf("fixture/cannon/%d", lane), fmt.Sprintf("fixture/charge/%d", lane)
		send("actor.spawned", map[string]any{"actor": captain, "actorGeneration": 1, "kind": "cannon-captain", "element": "arc"})
		send("actor.terminal", map[string]any{"actor": captain, "actorGeneration": 1, "nativeTerminal": true})
		send("pickup.created", map[string]any{"actor": captain, "actorGeneration": 1,
			"pickup": cannon, "pickupGeneration": 1, "kind": "cannon", "element": "arc"})
		send("pickup.taken", map[string]any{"player": cannonPlayer, "playerLife": 1, "pickup": cannon, "pickupGeneration": 1})
		send("actor.spawned", map[string]any{"actor": servitor, "actorGeneration": 1, "kind": "servitor", "element": "arc"})
		send("actor.terminal", map[string]any{"actor": servitor, "actorGeneration": 1, "nativeTerminal": true,
			"player": cannonPlayer, "playerLife": 1, "pickup": cannon, "pickupGeneration": 1,
			"weaponPickup": cannon, "weaponElement": "arc"})
		send("pickup.released", map[string]any{"player": cannonPlayer, "playerLife": 1, "pickup": cannon, "pickupGeneration": 1})
		send("pickup.created", map[string]any{"actor": servitor, "actorGeneration": 1,
			"pickup": charge, "pickupGeneration": 1, "kind": "charge"})
		send("pickup.taken", map[string]any{"player": chargePlayer, "playerLife": 1, "pickup": charge, "pickupGeneration": 1})
		send("charge.impact", map[string]any{"actor": "3b251237:2:93", "actorGeneration": 1,
			"player": chargePlayer, "playerLife": 1, "pickup": charge, "pickupGeneration": 1, "nativeImpact": true})
	}
	// The three preceding releases belong to the explicitly trusted carry
	// fixture, whose native release producer is outside this endpoint's scope.
	if err := host.game.Drain(t.Context(), func(command game.Command) error {
		if command.Type != "encounter.activate" || command.Objective != "raid-native-release" {
			return fmt.Errorf("unexpected prior-mechanic fixture command: %s/%s", command.Type, command.Objective)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	send("aksis.teleport", map[string]any{"position": 2, "deadline": time.Now().Add(time.Minute).UnixMilli()})
	if publishTeleport {
		if err := host.drain(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	if host.game.Snapshot().State["aksis"].(map[string]any)["stage"] != "teleport" {
		t.Fatal("trusted prerequisite fixture did not reach the back-use window")
	}
	return host, sessions, send
}

func roiRaidAksisBackRequest(t *testing.T, session *Session, native uint16, character uint64, serial uint32) SelectedAccountRequest {
	t.Helper()
	w := SchemaBitWriter{}
	for _, field := range []struct {
		value uint64
		bits  int
	}{
		{uint64(serial), 32}, {2, 3}, {character, 64},
		{character, 64}, {3, 6}, {0, 64}, {0, 64}, {0, 1}, {1, 3}, {1, 2},
	} {
		w.WriteUint(field.value, field.bits)
	}
	body, err := (StoryIncident{Events: []uint16{native}, Payload: w.Bytes()}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	canonical, err := fromOrbisIncident.translate(body)
	if err != nil {
		t.Fatal(err)
	}
	return NewSelectedAccountRequest(session.serviceToken, SAIncident, canonical, 0)
}

func TestROIRaidAksisNativeBackUseNeedsCurrentEmpoweredLifeAndPublishedGate(t *testing.T) {
	for _, trial := range []struct {
		name   string
		mutate func(*activityInstance, []*Session)
		player int
		native uint16
		allow  bool
	}{
		{name: "actual-player-event", native: ROIRaidNativeAksisBackUsed, allow: true},
		{name: "non-player-companion", native: 2290},
		{name: "not-empowered", native: ROIRaidNativeAksisBackUsed, player: 3},
		{name: "dead-current-life", native: ROIRaidNativeAksisBackUsed, mutate: func(_ *activityInstance, sessions []*Session) {
			sessions[0].activity.checkpointLife.dead = true
		}},
		{name: "replacement-boss", native: ROIRaidNativeAksisBackUsed, mutate: func(_ *activityInstance, sessions []*Session) {
			sessions[0].selectedCore.MissionAuthority[StorySensorKey{roiRaidAksisRegistry, 2, 93}] =
				ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(2))}
		}},
		{name: "retired-boss-without-terminal-credit", native: ROIRaidNativeAksisBackUsed, mutate: func(activity *activityInstance, _ []*Session) {
			if err := activity.game.Dispatch(t.Context(), game.Event{ID: "retired-native-boss", Type: "roi.actor.vitality", Data: map[string]any{
				"epoch": 1, "source": "fixture/native-boss-retired", "generation": 1, "sequence": 999,
				"atUnixMilli": time.Now().UnixMilli(), "actor": "3b251237:2:93", "actorGeneration": 1,
				"bodyCode": 0, "shieldCode": 0, "retired": true,
			}}); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "withdrawn-back-holder", native: ROIRaidNativeAksisBackUsed, mutate: func(_ *activityInstance, sessions []*Session) {
			sessions[0].selectedCore.MissionAuthority[StorySensorKey{roiRaidAksisRegistry, 24, 101}] =
				HolderSensorState{Filter: nullSensorReference()}
		}},
		{name: "foreign-back-target", native: ROIRaidNativeAksisBackUsed, mutate: func(_ *activityInstance, sessions []*Session) {
			sessions[0].selectedCore.MissionAuthority[StorySensorKey{roiRaidAksisRegistry, 33, 151}] =
				ObjectFilterState{Predicates: []ObjectFilterPredicate{PlayerFilterPredicate{}}}
		}},
		{name: "unwritten-boost-player", native: ROIRaidNativeAksisBackUsed, mutate: func(_ *activityInstance, sessions []*Session) {
			delete(sessions[0].selectedCore.MissionAuthority, sessions[0].selectedCore.primaryPlayerSensorKey())
		}},
	} {
		t.Run(trial.name, func(t *testing.T) {
			activity, sessions, _ := roiRaidAksisBackFixture(t, true)
			if trial.mutate != nil {
				trial.mutate(activity, sessions)
			}
			character := sessions[trial.player].selectedCore.Join.Identity.CharacterKey
			request := roiRaidAksisBackRequest(t, sessions[0], trial.native, character, 71)
			roiRaidDispatchInput(t, activity, sessions[0], request)
			aksis := activity.game.Snapshot().State["aksis"].(map[string]any)
			if stunned := aksis["stun"] == float64(1); stunned != trial.allow {
				t.Fatalf("native stun=%v, want %v; stage=%v", stunned, trial.allow, aksis["stage"])
			}
		})
	}
}

func TestROIRaidAksisNativeBackUseCannotPrecedeWholeTeleportWriteOrReplayNextStun(t *testing.T) {
	activity, sessions, send := roiRaidAksisBackFixture(t, false)
	// Player1 remains genuinely selected in revisions1 and2. The duplicate
	// must be rejected by its stable receipt, not by the roster reshuffle.
	character := sessions[1].selectedCore.Join.Identity.CharacterKey
	request := roiRaidAksisBackRequest(t, sessions[0], ROIRaidNativeAksisBackUsed, character, 71)
	incident, err := DecodeStoryIncident(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	connection := sessions[0].conn.(*storyPartialWriteConn)
	connection.fail = true
	if err := activity.drain(t.Context()); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("missing actual failed teleport publication", err)
	}
	if err := activity.roiRaidAksisBackInput(t.Context(), sessions[0], incident, activity.game.Snapshot().State); err != nil {
		t.Fatal(err)
	}
	if activity.game.Snapshot().State["aksis"].(map[string]any)["stun"] != float64(0) {
		t.Fatal("unwritten teleport authorized a back use")
	}
	connection.fail = false
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	roiRaidDispatchInput(t, activity, sessions[0], request)
	aksis := activity.game.Snapshot().State["aksis"].(map[string]any)
	if aksis["stun"] != float64(1) || aksis["stage"] != "damage" {
		t.Fatal("whole teleport write did not admit the genuine player event")
	}
	send("aksis.teleport", map[string]any{"position": 3, "deadline": time.Now().Add(time.Minute).UnixMilli()})
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	roiRaidDispatchInput(t, activity, sessions[0], request)
	aksis = activity.game.Snapshot().State["aksis"].(map[string]any)
	if aksis["stun"] != float64(1) || aksis["stage"] != "teleport" {
		t.Fatal("replayed native serial authorized the next stun")
	}
	request = roiRaidAksisBackRequest(t, sessions[0], ROIRaidNativeAksisBackUsed, character, 72)
	roiRaidDispatchInput(t, activity, sessions[0], request)
	if activity.game.Snapshot().State["aksis"].(map[string]any)["stun"] != float64(2) {
		t.Fatal("new genuine serial did not authorize the next independently armed stun")
	}
}
