package bap

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestEarthMoonRestrictionBoundariesHaveActualRecovery(t *testing.T) {
	t.Parallel()
	// These rows are the guide/hardware entry and off intervals, independently
	// listed here rather than discovered from the policy under test. The
	// cinematic and early Wakening recovery rows deliberately remain off.
	for _, test := range []struct {
		kind, scene string
		index       int32
		on, off     []string
	}{
		{"restoration", "dock13", 104, []string{"find_warp_drive", "dock_combat", "archon_combat"}, []string{"access_cosmodrome_network", "archon_cleared"}},
		{"dark-within", "lunar", 64, []string{"reach_skywatch", "deploy_ghost", "enter_hive", "combat"}, []string{"hive_cleared"}},
		{"warmind", "terrestrial", 72, []string{"infiltrate_skywatch", "defend_wave_1", "defend_wave_2", "defend_wave_3"}, []string{"scan_amplifiers", "destroy_array"}},
		{"last-array", "array", 72, []string{"station", "terminal", "defense"}, []string{"recover_ghosts", "finish"}},
		{"dark-beyond", "temple", 24, []string{"temple-hive", "temple-court", "collect-ghost"}, []string{"find-guardian", "guardian-cinematic"}},
		{"worlds-grave", "circle", 40, []string{"kranox", "reach-grave"}, []string{"reach-wisdom"}},
		{"worlds-grave", "grave", 88, []string{"console", "defend"}, []string{"mission_complete"}},
		{"sword-crota", "gatehouse", 96, []string{"clear-gatehouse", "claim-sword", "practice", "princes"}, []string{"banuk", "mission_complete"}},
		{"chamber-night", "temple", 24, []string{"reach-grave"}, []string{"approach-gate", "gate-cinematic"}},
		{"chamber-night", "grave", 88, []string{"find-ritual", "kill-witches", "destroy-hive", "investigate-shard"}, []string{"mission_complete"}},
		{"shrine-oryx", "wisdom", 104, []string{"find-shrine"}, []string{"assassinate-baron"}},
		{"shrine-oryx", "shrine", 72, []string{"find-shrine", "take-out-hive", "weaken-shrine", "kill-sardok", "destroy-shrine"}, []string{"mission_complete"}},
		{"fist-of-crota", "grotto", 120, []string{"approach", "boss"}, []string{"boss_defeated"}},
		{"siege-warmind", "vault", 136, []string{"hall", "control", "console", "intro", "wave-1", "wave-2", "wave-3", "boss"}, []string{"exit"}},
		{"the-wakening", "chamber", 80, []string{"twist", "cave", "hall", "ogre", "wakers", "soul"}, []string{"mission_complete"}},
	} {
		t.Run(test.kind+"/"+test.scene, func(t *testing.T) {
			definition, ok := activityDefinitionByKind(test.kind)
			if !ok || definition.RespawnRestriction == nil || definition.Checkpoints == nil {
				t.Fatal("activity lacks managed restriction or actual reconstruction")
			}
			policy := definition.RespawnRestriction
			if index, restricted := policy.Evaluate(missionRespawnRestrictionContext{State: nil, SceneIndex: -1}); index != -1 || restricted {
				t.Fatal("cold state enabled restriction")
			}
			for _, phase := range test.on {
				state := map[string]any{"scene": test.scene, "phase": phase}
				if index, restricted := policy.Evaluate(missionRespawnRestrictionContext{State: state, SceneIndex: test.index}); index != test.index || !restricted {
					t.Fatal("qualified boundary did not select its own map", phase, index, restricted)
				}
				if _, restricted := policy.Evaluate(missionRespawnRestrictionContext{State: state, SceneIndex: -1}); restricted {
					t.Fatal("unknown local Current borrowed the shared scene restriction")
				}
				state["scene"] = "foreign-peer-scene"
				if index, restricted := policy.Evaluate(missionRespawnRestrictionContext{State: state, SceneIndex: test.index}); index != test.index || !restricted {
					t.Fatal("peer scene revoked this participant's earned restriction")
				}
				state["scene"] = test.scene
				if _, err := checkpointDefinitionFor(definition, test.scene, phase); err != nil {
					t.Fatal("restricted phase has no complete reconstruction", phase, err)
				}
				for key, value := range map[string]any{"phase": "loading", "completed": true} {
					prior := state[key]
					state[key] = value
					if _, restricted := policy.Evaluate(missionRespawnRestrictionContext{State: state, SceneIndex: test.index}); restricted {
						t.Fatal("foreign, cold or completed state retained restriction", key)
					}
					state[key] = prior
				}
			}
			for _, phase := range test.off {
				if _, restricted := policy.Evaluate(missionRespawnRestrictionContext{State: map[string]any{"scene": test.scene, "phase": phase}, SceneIndex: test.index}); restricted {
					t.Fatal("restriction leaked into the documented off interval", phase)
				}
			}
			checkpoint := definition.Checkpoints.Scenes[test.scene]
			body, err := definition.Checkpoints.Generate(test.scene)
			if err != nil {
				t.Fatal("actual checkpoint packet builder", err)
			}
			control, err := checkpointDefinitionFor(definition, test.scene, test.on[0])
			if err != nil {
				t.Fatal(err)
			}
			for _, resume := range []bool{false, true} {
				wire, err := control.lifecycle(body, resume)
				if err != nil {
					t.Fatal("actual cold/resume lifecycle", err)
				}
				records, err := readInitialSensorRecords(wire)
				if err != nil || len(records) < 2 || !resume && len(records) == 2 {
					t.Fatal("empty checkpoint constructor", err)
				}
				life, err := readActivityLifetimeRecord(records[StorySensorKey{control.Admission.Registry, 16, control.Admission.Lifetime}])
				if err != nil || life.MapBubble != test.index>>3 || life.PhaseIndex != checkpoint.Scene.EntryPhaseIndex {
					t.Fatal("recovery selected another map or phase", life, err)
				}
				wipe, err := readHardWipeRecord(records[control.Wipe])
				if err != nil || wipe.RespawnRestricted {
					t.Fatal("reset constructor retained respawn restriction", wipe, err)
				}
			}
			source, err := destinationPackageScene(definition.Catalog, test.index)
			if err != nil {
				t.Fatal(err)
			}
			cold := &selectedAccountCore{Catalog: definition.Catalog, Role: SelectedAccountPrimaryStream,
				Story: &storyMissionState{Kind: test.kind, Started: true}}
			reset := &selectedAccountCore{Catalog: definition.Catalog, Role: SelectedAccountPrimaryStream,
				Story: &storyMissionState{Kind: test.kind, Started: true}}
			for selection, registered := range activityDefinitions {
				if registered.Kind == test.kind && registered.Catalog == definition.Catalog {
					cold.Selection, reset.Selection = selection, selection
					cold.Definition, reset.Definition = registered.Global, registered.Global
					break
				}
			}
			for _, core := range []*selectedAccountCore{cold, reset} {
				if err := core.initializeStoryScene(source); err != nil {
					t.Fatal("actual activity cold InitializeScene", err)
				}
			}
			reset.Senses = map[StorySensorKey]StorySenseRecord{}
			for key, state := range reset.MissionAuthority {
				reset.Senses[key] = StorySenseRecord{Sensor: key, Sequence: 99}
				switch state.(type) {
				case ActorSensorState:
					reset.MissionAuthority[key] = ActorSensorState{Enabled: false, Generation: resourcePointer(uint32(9))}
				case SquadSensorState:
					reset.MissionAuthority[key] = SquadSensorState{Generation: resourcePointer(uint32(9)), DesiredMemberCounts: &[]int16{0}}
				}
			}
			if err := definition.Checkpoints.Reset(reset, test.scene); err != nil {
				t.Fatal("actual activity checkpoint Reset", err)
			}
			for key, want := range cold.MissionAuthority {
				if !reflect.DeepEqual(reset.MissionAuthority[key], want) {
					t.Fatal("reset retained dead authority or changed cold enemy/door demand", key)
				}
				if _, stale := reset.Senses[key]; stale && key != reset.scoreboardSensorKey() {
					t.Fatal("reset retained an old attempt's observation", key)
				}
			}
		})
	}
}

func TestGuardianTutorialAndWakeningEarlyRecoveryStayUnrestricted(t *testing.T) {
	t.Parallel()
	guardian, ok := activityDefinitionByKind("guardian-intro")
	if !ok || guardian.RespawnRestriction == nil || guardian.Checkpoints != nil {
		t.Fatal("tutorial policy must explicitly preserve ordinary respawn")
	}
	for _, phase := range []string{"loading", "dark-corridor", "combat", "postgame"} {
		if _, restricted := guardian.RespawnRestriction.Evaluate(missionRespawnRestrictionContext{State: map[string]any{"scene": "breach", "phase": phase}, SceneIndex: 0}); restricted {
			t.Fatal("lighting or tutorial combat became a Darkness Zone", phase)
		}
	}
	wakening := theWakeningDefinition()
	for scene, encounter := range wakening.Checkpoints.Scenes {
		if scene == "chamber" {
			continue
		}
		for _, phase := range encounter.Phases {
			if _, restricted := wakening.RespawnRestriction.Evaluate(restrictionSceneFixture(t, wakening, map[string]any{"scene": scene, "phase": phase})); restricted {
				t.Fatal("earlier recovery registration became restriction", scene, phase)
			}
		}
	}
}

func TestLegacyEarthResetUsesOriginalColdConstructorsAndDiscardsAttemptEvidence(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		kind, scene, effect string
		selection           DirectorSelection
		index               int32
	}{
		{"restoration", "dock13", "restoration_checkpoint_entry", restorationActivity, 104},
		{"dark-within", "lunar", "dark_checkpoint_entry", darkWithinActivity, 64},
		{"warmind", "terrestrial", "warmind_checkpoint_entry", warmindActivity, 72},
	} {
		t.Run(test.kind, func(t *testing.T) {
			definition := activityDefinitions[test.selection]
			source, err := destinationPackageScene(test.kind, test.index)
			if err != nil {
				t.Fatal(err)
			}
			makeCore := func() *selectedAccountCore {
				return &selectedAccountCore{Catalog: test.kind, Selection: test.selection, Role: SelectedAccountPrimaryStream,
					Story: &storyMissionState{Kind: test.kind, Started: true}}
			}
			cold, reset := makeCore(), makeCore()
			if err := cold.initializeStoryScene(source); err != nil {
				t.Fatal("real legacy cold InitializeScene", err)
			}
			if err := reset.initializeStoryScene(source); err != nil {
				t.Fatal(err)
			}
			// A failed attempt has removed/consumed authority and cached senses.
			// The same-world scoreboard and unrelated public scene must survive.
			public := StorySensorKey{0xfedcba98, 29, 7}
			reset.MissionAuthority[public] = TriggerInitialState{Enabled: true}
			reset.Senses = map[StorySensorKey]StorySenseRecord{}
			for key := range reset.MissionAuthority {
				if key == public {
					continue
				}
				reset.Senses[key] = StorySenseRecord{Sensor: key, Sequence: 100, NativeFields: map[int]uint64{0: 7}}
				if key.Variant == 1 {
					reset.MissionAuthority[key] = SquadSensorState{Generation: resourcePointer(uint32(7)), DesiredMemberCounts: &[]int16{0}}
				}
			}
			if err := definition.Checkpoints.Reset(reset, test.scene); err != nil {
				t.Fatal("actual legacy Reset", err)
			}
			for key, want := range cold.MissionAuthority {
				if !reflect.DeepEqual(reset.MissionAuthority[key], want) {
					t.Fatal("reset did not reconstruct original enemy/door/trigger authority", key, reset.MissionAuthority[key], want)
				}
				if _, stale := reset.Senses[key]; stale {
					t.Fatal("pre-reset native sequence survived reconstruction", key)
				}
			}
			if !reflect.DeepEqual(reset.MissionAuthority[public], TriggerInitialState{Enabled: true}) {
				t.Fatal("private retry discarded public progression")
			}
			commands, err := storyEffectCommands("encounter.activate/" + test.effect)
			if err != nil || len(commands) == 0 {
				t.Fatal("retry has no actual entry effects", err)
			}
			for _, command := range commands {
				if command.Role != 1 {
					t.Fatal("private retry projected another service's completed public scan", command)
				}
			}
			missionPolicyRecords(t, reset, commands)
			life, ok := reset.MissionAuthority[reset.lifetimeSensorKey()].(ActivityLifetimeState)
			if !ok || life.Phase != ActivityLifetimePlaying || life.MapBubble != test.index>>3 {
				t.Fatal("entry effect cannot rearm its actual current map", life)
			}
			if test.kind == "restoration" {
				bindings, err := restorationBindings()
				if err != nil {
					t.Fatal(err)
				}
				for _, name := range []string{"archon_4", "archon_6", "archon_8"} {
					state := reset.MissionAuthority[bindings[name]].(SquadSensorState)
					if state.Generation != nil || state.DesiredMemberCounts != nil || state.SpawnSeed != nil {
						t.Fatal("reset invented an initial native generation/demand", name, state)
					}
				}
			}
		})
	}
}

func TestRestorationTrueWipeStartsNewSupportObservationScope(t *testing.T) {
	t.Parallel()
	activity, session, bindings := restorationArchonAdapterTrialAtInitialWave(t, false)
	serial := 0
	send := func(kind string, data map[string]any) {
		t.Helper()
		serial++
		if err := activity.game.Dispatch(t.Context(), game.Event{ID: fmt.Sprintf("checkpoint/%d", serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	send("activity.created", nil)
	if err := activity.game.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if err := activity.reconcileLegacyEarthCheckpoint(t.Context(), session); err != nil {
		t.Fatal(err)
	}
	before := activity.game.Snapshot().State
	oldScope := legacyEarthEventScope(before)
	send("combat.report", map[string]any{"kind": "death", "solo": false, "teamWipe": true, "checkpointWipe": true})
	if activity.game.Snapshot().State["interrupted"] != true {
		t.Fatal("qualified full-party wipe did not hold legacy progression")
	}
	policy := activityDefinitions[restorationActivity].Checkpoints
	if err := policy.Reset(session.selectedCore, "dock13"); err != nil {
		t.Fatal(err)
	}
	send("strike.checkpoint.retry", map[string]any{"scene": "dock13", "epoch": before["sceneEpoch"].(float64) + 1})
	state := activity.game.Snapshot().State
	if state["phase"] != "dock_combat" || len(state["groups"].(map[string]any)) != 0 || state["archonSupports"] != nil ||
		legacyEarthEventScope(state) == oldScope || state["crashSiteInteracted"] != true {
		t.Fatal("wipe retained failed support facts or lost prior scans", state)
	}
	for _, name := range []string{"archon_4", "archon_6", "archon_8"} {
		demand := session.selectedCore.MissionAuthority[bindings[name]].(SquadSensorState)
		if demand.Generation != nil {
			t.Fatal("retry introduced a synthetic initial generation", name)
		}
	}
	// The original initial-constructor path still needs fresh active->clear.
	// Cleanup2 alone, including an old attempt's epoch, cannot advance Dock.
	for _, name := range []string{"dock_5", "dock_6", "archon_4", "archon_6", "archon_8"} {
		send("encounter.state", map[string]any{"group": name, "state": 2, "sequence": 2, "initialConstructor": true})
	}
	if activity.game.Snapshot().State["phase"] != "dock_combat" {
		t.Fatal("pre-reset cleanup cleared the fresh Dock entry")
	}
	for _, name := range []string{"dock_5", "dock_6"} {
		send("encounter.state", map[string]any{"group": name, "state": 4, "sequence": 3})
		send("encounter.state", map[string]any{"group": name, "state": 2, "sequence": 4})
	}
	if activity.game.Snapshot().State["phase"] != "archon_combat" {
		t.Fatal("fresh Dock witnesses could not restart the required Archon encounter")
	}
	for _, effect := range []string{"restoration_archon", "restoration_archon_wave"} {
		commands, err := storyEffectCommands("encounter.activate/" + effect)
		if err != nil {
			t.Fatal(err)
		}
		missionPolicyRecords(t, session.selectedCore, commands)
	}
	ready := startupPlayerSensorRequest(t, SelectedAccountRequest{}, session.selectedCore.primaryPlayerSensorKey(), 13, 1, true, true)
	player, err := DecodeStorySense(ready.Body)
	if err != nil {
		t.Fatal(err)
	}
	session.selectedCore.Senses[session.selectedCore.primaryPlayerSensorKey()] = player.Records[0]
	// Replay the complete independently retained initial C06 span, including
	// actual3664/3682 records whose generation field is omitted. This tests the
	// reset constructor, not a conveniently injected generation0 fixture.
	path, err := resolveRepoRelativePath(restorationFixtureSource)
	if err != nil {
		t.Fatal(err)
	}
	source, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer source.Close()
	scanner := bufio.NewScanner(source)
	scanner.Buffer(make([]byte, 4096), 4<<20)
	connection := -1
	initial := map[string]int{}
	for scanner.Scan() {
		frame, err := parseFixtureFrame(scanner.Bytes())
		if err != nil {
			t.Fatal(err)
		}
		if frame.Kind == "bap_connection" {
			connection++
			continue
		}
		frameConnection := connection
		if frame.HasConnIndex {
			frameConnection = frame.ConnIndex
		}
		if frameConnection != 2 || frame.ID != 8 || frame.FrameOrder < 3664 || frame.FrameOrder > 4391 {
			continue
		}
		request, err := ParseSelectedAccountRequest(frame.Payload)
		if err != nil || request.Kind != SAKind06 {
			continue
		}
		update, err := DecodeStorySense(request.Body)
		if err != nil {
			t.Fatal(err)
		}
		for _, event := range restorationDispatchArchon(t, activity, session, bindings, update) {
			if event.Data["initialConstructor"] == true {
				initial[event.Data["group"].(string)]++
				if _, invented := event.Data["generation"]; invented {
					t.Fatal("reset invented received generation from constructor classification")
				}
			}
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	groups := activity.game.Snapshot().State["groups"].(map[string]any)
	for _, name := range []string{"archon_4", "archon_6", "archon_8"} {
		if initial[name] == 0 || groups[name].(map[string]any)["cleared"] != true {
			t.Fatal("actual reset initial omitted-generation sequence could not clear support", name, groups[name])
		}
	}
	reinforcements, err := restorationArchonReinforcements()
	if err != nil {
		t.Fatal(err)
	}
	missionPolicyRecords(t, session.selectedCore, reinforcements)
	for _, name := range []string{"archon_4", "archon_6", "archon_8"} {
		key := bindings[name]
		update := StorySenseUpdate{Records: []StorySenseRecord{{Sensor: key, Sequence: 1, NativeFields: map[int]uint64{7: 4}}}}
		if events := restorationDispatchArchon(t, activity, session, bindings, update); len(events) != 0 {
			t.Fatal("post-Restart sparse report borrowed initial-constructor permission", name, events)
		}
	}
}

func TestLegacyPrivateGhostRequiresFreshCommittedHardwareAfterReset(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		kind, scene, endpoint, entryEffect string
		selection                          DirectorSelection
		index                              int32
		key                                StorySensorKey
		first, last                        int
	}{
		{"dark-within", "lunar", "", "dark_checkpoint_entry", darkWithinActivity, 64, StorySensorKey{0x41d61614, 4, 46}, 46200, 46450},
		{"warmind", "terrestrial", "skywatch_terminal", "warmind_checkpoint_entry", warmindActivity, 72, StorySensorKey{0x85639451, 4, 47}, 59100, 59400},
	} {
		t.Run(test.kind, func(t *testing.T) {
			frame := loadFixtureBAPFrameMatchingForTest(t, restorationFixtureSource, func(frame fixtureFrameRow) bool {
				if frame.ID != int(MsgSelectedAccountReq) || frame.FrameOrder < test.first || frame.FrameOrder > test.last {
					return false
				}
				request, err := ParseSelectedAccountRequest(frame.Payload)
				if err != nil || request.Kind != SAKind06 {
					return false
				}
				update, err := DecodeStorySense(request.Body)
				if err != nil {
					return false
				}
				for _, record := range update.Records {
					if record.Sensor == test.key && record.State == 1 && record.Enabled && len(record.Values) == 2 && record.Values[0].Bool {
						return true
					}
				}
				return false
			}, "missing actual private Ghost C06 for %s", test.kind)
			captured, err := ParseSelectedAccountRequest(frame.Payload)
			if err != nil {
				t.Fatal(err)
			}
			// Only the transport envelope is rebound. Every native F4 field,
			// generation, sequence and accompanying record remains captured.
			request := NewSelectedAccountRequest([8]byte{}, SAKind06, captured.Body, 0)
			definition := activityDefinitions[test.selection]
			gameDefinition, ok := definition.gameDefinition()
			if !ok {
				t.Fatal("missing real mission script")
			}
			run, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", gameDefinition, nil)
			if err != nil {
				t.Fatal(err)
			}
			serial := 0
			send := func(kind string, data map[string]any) {
				t.Helper()
				serial++
				if err := run.Dispatch(t.Context(), game.Event{ID: fmt.Sprintf("setup/%d", serial), Type: kind, Data: data}); err != nil {
					t.Fatal(err)
				}
			}
			send("activity.created", nil)
			send("activity.ready", nil)
			interact := func(endpoint string) {
				for _, data := range []map[string]any{{"sensor": endpoint}, {"incident": 2934}, {"incident": 2805}} {
					send("interaction.evidence", data)
				}
			}
			if test.kind == "dark-within" {
				send("sensor.signal", map[string]any{"sensor": "ff4a0c1a:29:13"})
			} else {
				interact("sparrow_link")
				send("sensor.signal", map[string]any{"sensor": "shore_arrival"})
				interact("amplifier_ship")
				interact("amplifier_coast")
			}
			send("strike.scene.ready", map[string]any{"id": test.scene, "epoch": 0, "observationEpoch": 0})
			source, err := destinationPackageScene(test.kind, test.index)
			if err != nil {
				t.Fatal(err)
			}
			core := &selectedAccountCore{Catalog: test.kind, Selection: test.selection, Definition: definition.Global,
				Role: SelectedAccountPrimaryStream, Published: true, ClientSceneInitialized: true,
				Story: &storyMissionState{Kind: test.kind, Started: true}}
			if err := core.initializeStoryScene(source); err != nil {
				t.Fatal(err)
			}
			if _, err := core.buildDestinationSensorSnapshot(test.index, true, true); err != nil {
				t.Fatal(err)
			}
			session := &Session{id: t.Name(), selectedCore: core, selectedCoreOwned: true, restorationSocket: 1}
			session.restorationWire().current = &bubbleReference{Index: test.index, Ordinal: test.index >> 3}
			session.restorationWire().active = true
			// Test the production input and core admission here. Native control
			// delivery is independently exercised by the common wire tests.
			adapter := *definition.Adapter
			adapter.Project = func(context.Context, *activityInstance, game.Command, map[string]any) error { return nil }
			definition.Adapter, definition.RespawnRestriction = &adapter, nil
			activity := &activityInstance{kind: test.kind, game: run, policy: &definition, sockets: [4]*Session{session}}
			session.activity = activity
			if _, err := session.destinationCoreSensorFeedback(request); err != nil {
				t.Fatal("actual pre-reset captured whole-packet commit", frame.FrameOrder, err)
			}
			if len(core.freshObjectSenses) == 0 {
				t.Fatal("captured packet had no fresh F4 proof")
			}
			send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
			if err := definition.Checkpoints.Reset(core, test.scene); err != nil {
				t.Fatal(err)
			}
			send("strike.checkpoint.retry", map[string]any{"scene": test.scene, "epoch": 2})
			commands, err := storyEffectCommands("encounter.activate/" + test.entryEffect)
			if err != nil {
				t.Fatal(err)
			}
			missionPolicyRecords(t, core, commands)
			ready := startupPlayerSensorRequest(t, SelectedAccountRequest{}, core.primaryPlayerSensorKey(), test.index>>3, 1, true, true)
			if _, err := session.destinationCoreSensorFeedback(ready); err != nil {
				t.Fatal("actual fresh post-reset player admission", err)
			}
			send("interaction.evidence", map[string]any{"incident": 2934})
			send("interaction.evidence", map[string]any{"incident": 2805})
			if err := run.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
				t.Fatal(err)
			}
			// Production handleGeneratedStory holds the activity event lock
			// through input/drain. Keep that same ownership here, including
			// deadline cleanup, so a timer cannot race the direct fixture calls.
			activity.mu.Lock()
			defer func() {
				activity.cancelMissionDeadline()
				activity.mu.Unlock()
			}()
			input := func() {
				t.Helper()
				var err error
				if test.kind == "dark-within" {
					err = activity.darkWithinObjectiveInput(t.Context(), session, request)
				} else {
					err = activity.warmindObjectiveInput(t.Context(), session, request)
				}
				if err != nil {
					t.Fatal(err)
				}
			}
			before := run.Snapshot().State["phase"]
			input() // Uncommitted pre-reset packet cannot become fresh evidence.
			if run.Snapshot().State["phase"] != before {
				t.Fatal("stale raw F4 borrowed a fresh Ghost evidence set")
			}
			if _, err := session.destinationCoreSensorFeedback(request); err != nil {
				t.Fatal("actual fresh captured F4 whole-packet commit", err)
			}
			input()
			want := "enter_hive"
			if test.kind == "warmind" {
				want = "defend_wave_1"
			}
			if run.Snapshot().State["phase"] != want {
				t.Fatal("fresh original enabled F4 could not advance after reset", frame.FrameOrder, run.Snapshot().State)
			}
		})
	}
}
