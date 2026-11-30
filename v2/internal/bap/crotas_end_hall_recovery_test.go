package bap

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Start with an earned Bridge and an interrupted Hall. The fixture introduces
// only starting state; all retry and contact handling uses the production script.
func interruptedCrotasHall(t *testing.T) *game.Instance {
	t.Helper()
	definition := game.CrotasEndDefinition(false)
	definition.Source = `(function(ctx) {
        ` + definition.Source + `(ctx);
        ctx.on("fixture.hall", function() {
            ctx.state.phase = "hall";
            ctx.state.scene = "hall";
            ctx.state.sceneEpoch = 4;
            ctx.state.observationEpoch = 0;
            ctx.state.interrupted = true;
            ctx.state.checkpointRequired = false;
            ctx.state.lensBridge = {completed:true, segments:7, progressMillis:28000};
            ctx.state.hall = {started:false, shriekers:[{},{}], chestSaved:false};
        });
    })`
	g, err := game.OpenDefinition(t.Context(), t.Name(), "owner", definition, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := g.Dispatch(t.Context(), game.Event{ID: "fixture", Type: "fixture.hall"}); err != nil {
		t.Fatal(err)
	}
	return g
}

func TestCrotasHallRetryRestoresEarnedPassageAfterSceneReset(t *testing.T) {
	t.Parallel()
	g := interruptedCrotasHall(t)
	core := &selectedAccountCore{Catalog: "crotas-end", Role: SelectedAccountPrimaryStream,
		Story: &storyMissionState{Kind: "crotas-end"}}
	if err := core.resetCrotasEndScene("hall"); err != nil {
		t.Fatal(err)
	}
	s := &Session{selectedCore: core}
	a := &activityInstance{kind: "crotas-end", game: g}
	a.sockets[0] = s
	if err := g.Dispatch(t.Context(), game.Event{ID: "retry", Type: "raid.checkpoint.retry",
		Data: map[string]any{"scene": "hall", "epoch": 5}}); err != nil {
		t.Fatal(err)
	}
	// Apply the generated device commands to the actual reset authority. The
	// earned script counter remains seven, but native objects start closed.
	for _, command := range g.Snapshot().Pending {
		if command.Type != "encounter.activate" {
			continue
		}
		var commands []storySensorCommand
		var err error
		if device, ok := crotasEndHallDevices[command.Objective]; ok {
			commands, err = a.raidDevice(device)
		} else {
			commands, _, err = a.crotasEndBridgeDevice(command.Objective)
		}
		if err != nil {
			t.Fatal(err)
		}
		prepared := core.prepareMissionCommands()
		for _, update := range commands {
			key, err := update.sensorKey("crotas-end")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := prepared.apply(key, update.State, update.Restart, 1); err != nil {
				t.Fatal(err)
			}
		}
		prepared.commit(core)
	}
	// Independently extracted native bindings: bridge pieces66..72 and the
	// global exit controller26 must remain traversable after a Hall wipe.
	passage := []StorySensorKey{{0xf8b8a075, 4, 26}}
	for index := 66; index <= 72; index++ {
		passage = append(passage, StorySensorKey{0x94b164df, 4, index})
	}
	for _, key := range passage {
		state, ok := core.MissionAuthority[key].(ObjectInitialState)
		open := false
		for _, argument := range state.Arguments {
			open = open || argument.Fields != nil && argument.Fields.Channel2Target == 1 && argument.Fields.Channel2Revision > 0
		}
		if !ok || !state.Enabled || !open {
			t.Errorf("Hall retry left earned passage %v closed: %+v", key, state)
		}
	}
	// Retry must also restore the two Shrieker gates. Unlike the earned
	// passage above, these devices select a collision-bearing vis/position_on
	// state above 0.45 (device810b107d and collision810b0869).
	for index := range 2 {
		key := StorySensorKey{crotasEndHallRegistry, 4, index}
		state, ok := core.MissionAuthority[key].(ObjectInitialState)
		blocked := false
		for _, argument := range state.Arguments {
			blocked = blocked || argument.Fields != nil && argument.Fields.Channel2Target > 0.45 && argument.Fields.Channel2Revision > 0
		}
		if !ok || !state.Enabled || !blocked {
			t.Errorf("Hall retry left Shrieker gate %v traversable: %+v", key, state)
		}
	}
	if g.Snapshot().State["phase"] != "hall" || g.Snapshot().State["interrupted"] != false {
		t.Fatal("retry did not resume the Hall encounter")
	}
}

func TestCrotasHallRejectedContactDoesNotConsumeLaterIncident(t *testing.T) {
	t.Parallel()
	g := interruptedCrotasHall(t)
	const character = uint64(1234)
	key := StorySensorKey{crotasEndHallRegistry, 29, 28}
	core := &selectedAccountCore{Role: SelectedAccountPrimaryStream,
		Join:             SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{CharacterKey: character}},
		MissionAuthority: map[StorySensorKey]missionSensorState{key: TriggerInitialState{Enabled: true}},
	}
	s := &Session{selectedCore: core, selectedCoreOwned: true, restorationSocket: 1}
	s.towerBubble.current = &bubbleReference{Index: 32}
	a := &activityInstance{kind: "crotas-end", game: g}
	a.sockets[0] = s
	contact := func(serial uint32) {
		t.Helper()
		var w SchemaBitWriter
		header := SensorIncidentHeader{Serial: serial, Subject: IncidentSubject{Kind: 1, Key: character}}
		if err := header.write(&w); err != nil {
			t.Fatal(err)
		}
		if err := (SensorIncidentPlayer{CharacterKey: character}).write(&w); err != nil {
			t.Fatal(err)
		}
		if err := (SensorReference{crotasEndHallRegistry, 29, 28}).write(&w); err != nil {
			t.Fatal(err)
		}
		w.WriteUint(0, 32)
		body, err := (StoryIncident{Events: []uint16{2665}, Payload: w.Bytes()}).Marshal()
		if err != nil {
			t.Fatal(err)
		}
		// No writer is attached. Accepted effects stay in the durable outbox.
		_ = a.crotasEndInput(t.Context(), s, SelectedAccountRequest{Kind: SAIncident, Body: body})
	}
	started := func() bool { return g.Snapshot().State["hall"].(map[string]any)["started"] == true }
	contact(10)
	if started() {
		t.Fatal("interrupted contact started the Hall")
	}
	if err := g.Dispatch(t.Context(), game.Event{ID: "respawn", Type: "player.respawned",
		Data: map[string]any{"scene": "hall", "epoch": 4}}); err != nil {
		t.Fatal(err)
	}
	contact(10)
	if started() {
		t.Fatal("retransmitting the rejected incident turned it into a new contact")
	}
	contact(11)
	if !started() {
		t.Fatal("the rejected contact consumed a subsequent native incident")
	}
	count := func() int {
		result := 0
		for _, command := range g.Snapshot().Pending {
			if command.Type == "encounter.activate" && command.Objective == "hall-opening" {
				result++
			}
		}
		return result
	}
	for _, serial := range []uint32{11, 12} {
		contact(serial)
		if count() != 1 {
			t.Fatalf("incident%d repeated the accepted Hall opening", serial)
		}
	}
}
