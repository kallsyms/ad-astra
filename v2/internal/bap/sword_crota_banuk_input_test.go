package bap

import (
	"context"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Rebase only the two victim identity words of an independently captured
// ordinary owned lethal layout. This is a source-identity fixture, not a claim
// that the captured Crota packet came from a normal175 Banuk encounter.
func swordCrotaBanukTerminalRequest(t *testing.T) SelectedAccountRequest {
	t.Helper()
	frame := loadFixtureBAPFrameForTest(t, "captures/rpcs3/analysis/20261007-crota-review/crota-terminal-kill-feedback.jsonl", MsgSelectedAccountReq, 2698)
	request, err := ParseSelectedAccountRequest(frame.Payload)
	if err != nil {
		t.Fatal(err)
	}
	request.Body = append([]byte(nil), request.Body...)
	for _, word := range [][2]uint32{{0x91f04fce, swordCrotaBanuk}, {0x5cfe4c22, 0xea0076e8}} {
		matches, offset := 0, 0
		for bit := 0; bit+32 <= len(request.Body)*8; bit++ {
			if readMSBUintBits(request.Body, bit, 32) == uint64(word[0]) {
				matches++
				offset = bit
			}
		}
		if matches != 1 {
			t.Fatal("fixture identity does not have one canonical occurrence", matches)
		}
		writeMSBUintBits(request.Body, offset, 32, uint64(word[1]))
	}
	incident, err := DecodeStoryIncident(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	report, err := DecodeCombatIncident(incident)
	kind, _, _ := classifyMissionCombat(incident)
	if err != nil || kind != "kill" || report.Context.Header.Subject.Key != 0x2000000011f35ec8 ||
		report.Victim.Identity.CombatantNameHash == nil || *report.Victim.Identity.CombatantNameHash != swordCrotaBanuk ||
		report.Victim.Unknown10 == nil || *report.Victim.Unknown10 != 0xea0076e8 {
		t.Fatal("canonical rebased named terminal failed", err, kind)
	}
	return request
}

func swordCrotaBanukQuotaRequest(consumed []int32, generation uint32) SelectedAccountRequest {
	var w SchemaBitWriter
	w.WriteUint(0, 10)
	w.WriteBit(true)
	w.WriteUint(uint64(swordCrotaHenge), 32)
	w.WriteUint(2, 7)
	w.WriteUint(53+32768, 16)
	w.WriteBit(true)
	for field := 0; field < 6; field++ {
		w.WriteBit(field == 0)
		if field == 0 {
			w.WriteUint(uint64(generation), 31)
		}
	}
	w.WriteUint(0, 2)
	w.WriteUint(0, 3)
	w.WriteBit(false)
	w.WriteBit(false)
	w.WriteBit(true)
	w.WriteUint(uint64(len(consumed)), 4)
	for _, count := range consumed {
		w.WriteUint(uint64(uint32(count)^0x80000000), 32)
	}
	w.WriteBit(false)
	w.WriteUint(1, 32)
	w.WriteBit(false)
	return SelectedAccountRequest{Kind: SAKind06, Body: w.Bytes()}
}

func TestSwordCrotaBanukRealInputPairsOwnedTerminalWithSourceWorldCategory(t *testing.T) {
	t.Parallel()
	for _, trial := range []struct {
		name          string
		terminalFirst bool
		consumed      []int32
		mutate        func(*activityInstance, *Session, *Session)
		want          bool
	}{
		{name: "terminal_first", terminalFirst: true, consumed: []int32{0, 1}, want: true},
		{name: "quota_first", consumed: []int32{0, 1}, want: true},
		{name: "acolytes_only", terminalFirst: true, consumed: []int32{2, 0}},
		{name: "foreign_world", consumed: []int32{0, 1}, mutate: func(_ *activityInstance, _, w *Session) { w.selectedCore.Catalog = "venus_world" }},
		{name: "wrong_current", consumed: []int32{0, 1}, mutate: func(_ *activityInstance, _, w *Session) { w.restorationWire().current.Index = 8 }},
		{name: "new_authority", terminalFirst: true, consumed: []int32{0, 1}, mutate: func(_ *activityInstance, _, w *Session) {
			key := StorySensorKey{swordCrotaHenge, 1, 53}
			state := w.selectedCore.MissionAuthority[key].(SquadSensorState)
			state.Generation = resourcePointer(uint32(2))
			w.selectedCore.MissionAuthority[key] = state
		}},
	} {
		t.Run(trial.name, func(t *testing.T) {
			definition := swordCrotaDefinition()
			run, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", game.SwordCrotaDefinition(), nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, event := range []game.Event{{ID: "created", Type: "activity.created"}, {ID: "ready", Type: "activity.ready"}, {ID: "scene", Type: "strike.scene.ready", Data: map[string]any{"id": "hellmouth", "epoch": 0, "observationEpoch": 0}}} {
				if err := run.Dispatch(t.Context(), event); err != nil {
					t.Fatal(err)
				}
			}
			if err := run.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
				t.Fatal(err)
			}
			// Constructor/current-publication/readiness are explicit fixture
			// context. C03 ordering is covered by the ordinary startup test;
			// the following complete bodies enter the production Input path.
			join := SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{CharacterKey: 0x2000000011f35ec8}}
			primary := &Session{selectedCoreOwned: true, restorationSocket: 1, resourceJoinGeneration: 1, selectedCore: &selectedAccountCore{
				Catalog: definition.Catalog, Selection: swordCrotaSelection, Definition: definition.Global, Join: join,
				Role: SelectedAccountPrimaryStream, Published: true, ClientSceneInitialized: true, Story: &storyMissionState{Started: true},
			}}
			player := initialPlayerSensorState(join.Identity.CharacterKey)
			player.Core = PlayerCore{ContentOrdinal: 2, Unknown08: true, Unknown09: true}
			playerKey := primary.selectedCore.primaryPlayerSensorKey()
			primary.selectedCore.Senses = map[StorySensorKey]StorySenseRecord{playerKey: {Sensor: playerKey, Sequence: 1, PlayerState: &player}}
			world := &Session{selectedCoreOwned: true, restorationSocket: 2, resourceJoinGeneration: 1, selectedCore: &selectedAccountCore{
				Catalog: "moon_world", Selection: swordCrotaSelection, Definition: definition.Global, Join: join,
				Role: SelectedAccountCurrentWorldStream, Published: true, ClientSceneInitialized: true,
			}}
			commands, err := swordCrotaBanukCommands(false)
			if err != nil {
				t.Fatal(err)
			}
			key := StorySensorKey{swordCrotaHenge, 1, 53}
			demand := commands[0].State.(SquadSensorState)
			demand.Generation = resourcePointer(uint32(1))
			world.selectedCore.MissionAuthority = map[StorySensorKey]missionSensorState{key: demand}
			activity := &activityInstance{selection: swordCrotaSelection, game: run, sockets: [4]*Session{primary, world}, policy: &activityDefinition{Adapter: &activityAdapter{Project: func(context.Context, *activityInstance, game.Command, map[string]any) error { return nil }}}}
			primary.activity, world.activity = activity, activity
			primary.restorationWire().current = &bubbleReference{Ordinal: 16, Index: 16, Hash: EmptyDefinitionHash}
			world.restorationWire().current = &bubbleReference{Ordinal: 16, Index: 16, Hash: EmptyDefinitionHash}
			world.restorationWire().active = true
			scenes, err := swordCrotaSpec().resolve()
			if err != nil {
				t.Fatal(err)
			}
			terminal := swordCrotaBanukTerminalRequest(t)
			if trial.terminalFirst {
				if err := activity.authoredStrikeInput(t.Context(), world, terminal, scenes); err != nil {
					t.Fatal(err)
				}
			}
			if trial.mutate != nil {
				trial.mutate(activity, primary, world)
			}
			quota := swordCrotaBanukQuotaRequest(trial.consumed, 1)
			decoded, err := DecodeStorySense(quota.Body)
			if err != nil || len(decoded.Records) != 1 {
				t.Fatal("complete category fixture", err)
			}
			commitSquadSenseForGenerationTest(world.selectedCore, decoded.Records...)
			if err := activity.authoredStrikeInput(t.Context(), world, quota, scenes); err != nil {
				t.Fatal(err)
			}
			if run.Snapshot().State["banukDefeated"] == true && trial.terminalFirst == false {
				t.Fatal("quota alone admitted Banuk death")
			}
			if !trial.terminalFirst {
				if err := activity.authoredStrikeInput(t.Context(), world, terminal, scenes); err != nil {
					t.Fatal(err)
				}
			}
			if (run.Snapshot().State["banukDefeated"] == true) != trial.want {
				t.Fatal("named terminal/current category result differs", run.Snapshot().State)
			}
		})
	}
}
