package bap

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestCrotasFixedBossHasOneAllocationOwner(t *testing.T) {
	t.Parallel()
	assertShieldResponse := func(actor ActorSensorState, enabled bool) {
		t.Helper()
		// Independent authored interface8108e51c: temper_shield_stun admits
		// graph96, whose states418/419 respond to zero/recovered shield.
		if actor.Commands == nil || len(actor.Commands.Entries) != 1 || actor.Commands.Entries[0] == nil {
			t.Fatal("boss allocation omitted its native shield-response input")
		}
		if actor.Commands.Entries[0].Key != (ActorToggleCommand{NameHash: 0x1702f77d, Enabled: enabled}) {
			t.Fatal("boss allocation and shield-response lifetime disagree")
		}
	}
	commands, ok := crotasEndFinalePopulation("finale-spawn-9")
	if !ok {
		t.Fatal("missing boss activation")
	}
	actors := 0
	for _, command := range commands {
		key, err := command.sensorKey("crotas-end")
		if err != nil {
			t.Fatal(err)
		}
		switch state := command.State.(type) {
		case SquadSensorState:
			if key != (StorySensorKey{crotasEndFinaleRegistry, 1, 9}) || state.DesiredMemberCounts == nil ||
				len(*state.DesiredMemberCounts) != 1 || (*state.DesiredMemberCounts)[0] != 0 {
				t.Fatal("fixed actor also requested a dynamic boss", command)
			}
		case ActorSensorState:
			if key != crotasEndCrotaActor || !state.Enabled || !command.Restart {
				t.Fatal("wrong fixed actor allocation", command)
			}
			assertShieldResponse(state, true)
			actors++
		}
	}
	if actors != 1 {
		t.Fatal("boss did not have exactly one fixed owner")
	}
	for _, name := range []string{"finale-prepare", "finale-clear"} {
		a := &activityInstance{sockets: [4]*Session{{selectedCore: &selectedAccountCore{}}}}
		commands, _, err := a.crotasEndFinaleCommands(name)
		if err != nil {
			t.Fatal(err)
		}
		retired := false
		for _, command := range commands {
			key, err := command.sensorKey("crotas-end")
			if err != nil {
				t.Fatal(err)
			}
			if key == crotasEndCrotaActor {
				actor := command.State.(ActorSensorState)
				retired = !actor.Enabled
				assertShieldResponse(actor, false)
			}
		}
		if !retired {
			t.Fatalf("%s retained boss allocation demand", name)
		}
	}
}

func TestCrotasFixedBossKillAdmission(t *testing.T) {
	t.Parallel()
	// This is the ordinary native terminal report after a real relic hit.
	// The trial preconditioned body vitality to 1%; it did not inject a kill.
	frame := loadFixtureBAPFrameForTest(t, "captures/rpcs3/analysis/20261007-crota-review/crota-terminal-kill-feedback.jsonl", MsgSelectedAccountReq, 2698)
	request, err := ParseSelectedAccountRequest(frame.Payload)
	if err != nil {
		t.Fatal(err)
	}
	incident, err := DecodeStoryIncident(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	const characterKey uint64 = 0x2000000011f35ec8
	for _, test := range []struct {
		name     string
		modify   func(*Session, *game.Instance)
		accepted bool
	}{
		{name: "admitted_kill", accepted: true},
		{name: "foreign_reporter", modify: func(s *Session, _ *game.Instance) { s.selectedCore.Join.Identity.CharacterKey++ }},
		{name: "disabled_actor", modify: func(s *Session, _ *game.Instance) { s.selectedCore.MissionAuthority = nil }},
		{name: "uninitialized_scene", modify: func(s *Session, _ *game.Instance) { s.selectedCore.ClientSceneInitialized = false }},
		{name: "other_bubble", modify: func(s *Session, _ *game.Instance) { s.towerBubble.current.Index = 0 }},
		{name: "interrupted", modify: func(_ *Session, g *game.Instance) {
			if err := g.Dispatch(t.Context(), game.Event{ID: "wipe", Type: "fixture.interrupt"}); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			definition := game.CrotasEndDefinition(false)
			definition.Source = `(function(ctx) { ` + definition.Source + `(ctx);
                ctx.on("fixture", function() {
                    ctx.state.phase = "finale"; ctx.state.scene = "finale"; ctx.state.sceneEpoch = 7;
                    ctx.state.interrupted = false; ctx.state.observationEpoch = 0;
                    ctx.state.crota = {stage: "combat", revision: 0, squads: {}};
                });
                ctx.on("fixture.interrupt", function() { ctx.state.interrupted = true; });
            })`
			g, err := game.OpenDefinition(t.Context(), t.Name(), "owner", definition, nil)
			if err != nil {
				t.Fatal(err)
			}
			if err := g.Dispatch(t.Context(), game.Event{ID: "fixture", Type: "fixture"}); err != nil {
				t.Fatal(err)
			}
			s := &Session{restorationSocket: 1, selectedCore: &selectedAccountCore{
				Role: SelectedAccountPrimaryStream, ClientSceneInitialized: true,
				Join:             SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{CharacterKey: characterKey}},
				MissionAuthority: map[StorySensorKey]missionSensorState{crotasEndCrotaActor: ActorSensorState{Enabled: true}},
			}}
			s.towerBubble.current = &bubbleReference{Index: 32}
			a := &activityInstance{kind: "crotas-end", game: g, sockets: [4]*Session{s}}
			if test.modify != nil {
				test.modify(s, g)
			}
			for range 2 {
				// This isolated instance has no transport; committed commands
				// remain in its outbox even when their delivery returns an error.
				handled, _ := a.crotasEndBossCombat(t.Context(), s, incident)
				if !handled {
					t.Fatal("native Crota death was not recognized")
				}
			}
			completed := g.Snapshot().State["phase"] == "mission_complete"
			if completed != test.accepted {
				t.Fatalf("completed=%v, want %v", completed, test.accepted)
			}
			awards := 0
			for _, command := range g.Snapshot().Pending {
				if command.Type == "objective.complete" && command.Objective == "finale" {
					awards++
				}
			}
			if (test.accepted && awards != 1) || (!test.accepted && awards != 0) {
				t.Fatal("kill replay changed reward count", awards)
			}
		})
	}
}

func TestCrotasActorVitalityPreservesSparseFields(t *testing.T) {
	t.Parallel()
	demand := ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(3))}
	record := StorySenseRecord{Sensor: crotasEndCrotaActor, Sequence: 2, NativeFields: map[int]uint64{8: 2, 10: 0}}
	data, ok := actorVitalityData(record, demand)
	if !ok || data["bodyVitality"] != uint64(2) || data["authorityGeneration"] != uint32(3) {
		t.Fatal("lost native vitality", data)
	}
	if _, present := data["generation"]; present {
		t.Fatal("invented omitted generation")
	}
	if _, present := data["shieldVitality"]; present {
		t.Fatal("invented omitted shield state")
	}
	demand.Enabled = false
	if _, ok := actorVitalityData(record, demand); ok {
		t.Fatal("disabled actor accepted vitality")
	}
}
