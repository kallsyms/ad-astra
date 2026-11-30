package bap

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func gateLordFixture(t *testing.T) archiveSourceFixture {
	t.Helper()
	blob, err := os.ReadFile("testdata/eye-of-a-gate-lord-source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture archiveSourceFixture
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	return fixture
}

func TestEyeGateLordScanTokenPreservesPlayerAndFrozenRetry(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	key := StorySensorKey{storyCommonRegistry, 12, 5}
	live := initialPlayerSensorState(0x2000000011f35ec8)
	live.LevelMetric = 40
	live.Core = PlayerCore{ContentOrdinal: 4, DefinitionHash: 0xaabbccdd, Unknown08: true, Unknown09: true}
	live.Adjustments = []PlayerAdjustment{{Unknown00: 3, Unknown04: 4}}
	live.ObjectTokens = []uint32{0xdeadbeef}
	core := &selectedAccountCore{Catalog: "eye-of-a-gate-lord", Role: SelectedAccountPrimaryStream,
		PlayerCharacterKey: live.CharacterKey, Story: &storyMissionState{Kind: "eye-of-a-gate-lord"},
		Senses: map[StorySensorKey]StorySenseRecord{key: {Sensor: key, Sequence: 77, PlayerState: &live}}}
	connection := &storyPartialWriteConn{fail: true}
	activity := &activityInstance{kind: "eye-of-a-gate-lord"}
	session := &Session{selectedCore: core, selectedCoreOwned: true, activity: activity, restorationSocket: 1,
		outbound: make(chan outboundBatch, 1), conn: connection, cryptoReady: true,
		crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	activity.sockets[0] = session
	commands, err := gateLordObjectiveCommands("scan-node", map[string]any{
		"scene": "citadel", "clearedGroups": map[string]any{"conflux-guards": true},
	})
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- activity.projectStoryCommands(ctx, "earned-conflux-scan", commands) }()
	failed := nextStoryBatch(t, ctx, session)
	if err := finishStoryBatch(session, failed); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("whole-write control did not fail", err)
	}
	if err := <-done; !errors.Is(err, io.ErrClosedPipe) || activity.storyApplied["earned-conflux-scan"] {
		t.Fatal("failed scan publication acknowledged the gate", err)
	}
	connection.fail = false
	go func() { done <- activity.projectStoryCommands(ctx, "earned-conflux-scan", commands) }()
	retry := nextStoryBatch(t, ctx, session)
	if len(retry.messages) != len(failed.messages) {
		t.Fatal("retry changed frozen message count")
	}
	for index, message := range failed.messages {
		if !bytes.Equal(message.payload, retry.messages[index].payload) || message.context != retry.messages[index].context {
			t.Fatal("retry changed frozen authority bytes", index)
		}
	}
	if err := finishStoryBatch(session, retry); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	current := core.MissionAuthority[key].(missionPlayerState).PlayerSensorState
	if current.CharacterKey != live.CharacterKey || current.Core != live.Core || current.LevelMetric != live.LevelMetric ||
		!reflect.DeepEqual(current.Adjustments, live.Adjustments) || core.Senses[key].Sequence != 77 ||
		!reflect.DeepEqual(*core.Senses[key].PlayerState, live) || !reflect.DeepEqual(current.ObjectTokens, []uint32{gateLordScanToken}) {
		t.Fatal("scan token replaced native identity, readiness or player observation")
	}
	if err := activity.projectStoryCommands(ctx, "earned-conflux-scan", commands); err != nil || len(session.outbound) != 0 {
		t.Fatal("acknowledged scan resent its authority", err)
	}
}

func gateLordScanIncidentRequest(t *testing.T, session *Session, target, serial uint32) SelectedAccountRequest {
	t.Helper()
	character := session.selectedCore.Join.Identity.CharacterKey
	var payload SchemaBitWriter
	if err := (SensorIncidentHeader{Serial: serial, Subject: IncidentSubject{Kind: 1, Key: character}}).write(&payload); err != nil {
		t.Fatal(err)
	}
	if err := (SensorIncidentPlayer{CharacterKey: character}).write(&payload); err != nil {
		t.Fatal(err)
	}
	payload.WriteUint(uint64(target), 32)
	for range 4 { // finite XYZ and the retained trailing u32
		payload.WriteUint(0, 32)
	}
	body, err := (StoryIncident{Events: []uint16{2805}, Payload: payload.Bytes()}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	incident, err := DecodeStoryIncident(body)
	if err != nil {
		t.Fatal(err)
	}
	interaction, err := DecodeInteractionIncident(incident)
	if err != nil || !interaction.ownedBy(character) || interaction.Target != target || interaction.Header.Serial != serial {
		t.Fatal("encoded interaction did not retain the owned native schema", err)
	}
	return NewSelectedAccountRequest(session.serviceToken, SAIncident, body, 0)
}

func TestEyeGateLordPublicScanBindsThroughNormalAdmission(t *testing.T) {
	gateLordTestDefinition(t)
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(eyeGateLordSelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, eyeGateLordSelection); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	t.Cleanup(activity.cancelMissionDeadline)
	primary, join := admitTriggerReporter(t, main, "gate-lord-primary", 190)
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	runTriggerAdmissionRequest(t, primary, movieCurrentRequest(join, 24, 0x2ea8fb98))
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, primary.selectedCore.primaryPlayerSensorKey(), 3, 1, true, false))
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, primary.selectedCore.primaryPlayerSensorKey(), 3, 2, true, true))
	world, worldJoin := admitTriggerReporter(t, main, "gate-lord-citadel-world", 191)
	runTriggerAdmissionRequest(t, world, NewSelectedAccountRequest(world.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	runTriggerAdmissionRequest(t, world, movieCurrentRequest(worldJoin, 32, EmptyDefinitionHash))
	runTriggerAdmissionRequest(t, primary, movieCurrentRequest(join, 32, EmptyDefinitionHash))
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, primary.selectedCore.primaryPlayerSensorKey(), 4, 3, true, false))
	if activity.game.Snapshot().State["scene"] == "citadel" {
		t.Fatal("public Current and Ready-only admitted the mission scene")
	}
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, primary.selectedCore.primaryPlayerSensorKey(), 4, 4, true, true))
	if world.activity != activity || world.restorationSocket != 2 || activity.sockets[1] != world ||
		world.selectedCore.Catalog != "venus_world" || world.selectedCore.Role != SelectedAccountCurrentWorldStream {
		t.Fatal("normal public C03/Current did not acquire the exact reporter socket")
	}
	state := activity.game.Snapshot().State
	if state["scene"] != "citadel" || state["phase"] != "clear-conflux" {
		t.Fatal("normal public scene admission did not arm the conflux guard", state)
	}
	// This quota is a policy fixture. The scan's transport ownership, token,
	// encoded C12 and normal admission are exercised through production handlers.
	if err := activity.game.Dispatch(t.Context(), game.Event{ID: "trusted-conflux-quota", Type: "strike.squad", Data: map[string]any{
		"name": "conflux-guards", "scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
		"sequence": 1, "generation": 1, "authorityGeneration": 1, "quota": []int{1, 2}, "consumedByTemplate": []int{1, 2},
	}}); err != nil {
		t.Fatal(err)
	}
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	objectKey := StorySensorKey{gateLordCitadel, 4, 41}
	if _, exists := primary.selectedCore.MissionAuthority[objectKey]; exists {
		t.Fatal("primary acquired public object authority")
	}
	object, ok := world.selectedCore.MissionAuthority[objectKey].(ObjectInitialState)
	if !ok || !object.Enabled || object.Generation <= 0 ||
		!reflect.DeepEqual(primary.selectedCore.MissionAuthority[primary.selectedCore.primaryPlayerSensorKey()].(missionPlayerState).ObjectTokens, []uint32{gateLordScanToken}) {
		t.Fatal("earned scan did not publish public object and exact primary token")
	}
	runTriggerAdmissionRequest(t, primary, gateLordScanIncidentRequest(t, primary, gateLordScanToken, 1))
	runTriggerAdmissionRequest(t, world, gateLordScanIncidentRequest(t, world, gateLordScanToken+1, 2))
	if activity.game.Snapshot().State["scanned"] == true {
		t.Fatal("wrong source transport or target admitted the scan")
	}
	runTriggerAdmissionRequest(t, world, gateLordScanIncidentRequest(t, world, gateLordScanToken, 3))
	if activity.game.Snapshot().State["scanned"] != true {
		scenes, err := eyeGateLordSpec().resolve()
		if err != nil {
			t.Fatal(err)
		}
		_, _, admitted := activity.authoredStrikeWorldObservationScene(world, scenes)
		wire := world.restorationWire()
		state := activity.game.Snapshot().State
		t.Fatalf("correct encoded public scan did not reach mission policy: scene=%v phase=%v primaryAdmitted=%v worldInitialized=%v pending=%v handoff=%v purge=%v current=%v",
			state["scene"], state["phase"], admitted, world.selectedCore.ClientSceneInitialized, wire.pendingScene != nil, wire.handoff, wire.purgeReceived, wire.current.Index)
	}
	if tokens := primary.selectedCore.MissionAuthority[primary.selectedCore.primaryPlayerSensorKey()].(missionPlayerState).ObjectTokens; len(tokens) != 0 {
		t.Fatal("earned scan left a stale player token", tokens)
	}
}

func gateLordTestDefinition(t *testing.T) activityDefinition {
	t.Helper()
	definition := eyeGateLordDefinition()
	old, present := activityDefinitions[eyeGateLordSelection]
	activityDefinitions[eyeGateLordSelection] = definition
	t.Cleanup(func() {
		if present {
			activityDefinitions[eyeGateLordSelection] = old
		} else {
			delete(activityDefinitions, eyeGateLordSelection)
		}
	})
	return definition
}

func TestEyeGateLordInstalledMetadataAndActualColdConstructors(t *testing.T) {
	fixture := gateLordFixture(t)
	definition := gateLordTestDefinition(t)
	if definition.Kind != "eye-of-a-gate-lord" || !definition.Completes || !definition.StoryProtocol || definition.MissionLevel != 12 ||
		definition.Global.ActivityIndex != 190 || definition.Global.ActivityIdentifier != "act_venus_m07_northern_tides" ||
		definition.Global.PrimaryChecksum != fixture.word(t, "80fe009c", 8) || definition.Global.WorldChecksum != fixture.word(t, "80fe009c", 12) {
		t.Fatal("ordinary190 differs from installed scenario")
	}
	for _, source := range fixture.RuntimeContent {
		blob, err := readDiskContentJSON(source.Path)
		if err != nil {
			t.Fatal(err)
		}
		hash := sha256.Sum256(blob)
		if hex.EncodeToString(hash[:]) != source.SHA256 {
			t.Fatal("runtime content differs from source freeze", source.Path)
		}
	}
	for _, phase := range fixture.Phases {
		if gateLordLifetime(int32(phase.Index)).PhaseHash != fixture.word(t, "80fe009c", phase.Offset) {
			t.Fatal("phase differs from authored array", phase.Index)
		}
	}
	core := &selectedAccountCore{Catalog: definition.Catalog, Selection: eyeGateLordSelection, Definition: definition.Global, Role: SelectedAccountPrimaryStream}
	startup, err := newConfiguredDestinationStartup(core, *definition.Adapter.Startup)
	if err != nil || startup == nil || startup.Complete || startup.CinematicKey != nil || startup.Playable.Index != 24 || startup.Playable.Hash != 0x2ea8fb98 || startup.Lifetime.Phase != ActivityLifetimeInitial {
		t.Fatal("startup invented readiness or foreign insertion", startup, err)
	}
	for _, current := range []int32{24, 72, 32, 224, 168, 104} {
		scene, err := destinationPackageScene(definition.Catalog, current)
		if err != nil {
			t.Fatal(err)
		}
		core := &selectedAccountCore{Catalog: definition.Catalog, Selection: eyeGateLordSelection, Definition: definition.Global, Role: SelectedAccountPrimaryStream}
		if err := definition.Adapter.InitializeScene(core, scene); err != nil {
			t.Fatal("normal constructor failed", current, err)
		}
		for key, state := range core.MissionAuthority {
			if actor, ok := state.(ActorSensorState); ok && actor.Enabled {
				t.Fatal("cold constructor enabled unearned actor", key)
			}
		}
	}
}

func TestEyeGateLordSourceRoutingAndFixedZeroDemand(t *testing.T) {
	gateLordTestDefinition(t)
	fixture := gateLordFixture(t)
	scenes, err := eyeGateLordSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	if len(scenes[168].actorCohorts) != 1 || len(scenes[168].actorCohorts[0].Actors) != 6 {
		t.Fatal("six indistinguishable gate tuples lost finite cohort admission")
	}
	for _, actor := range gateLordActors {
		commands, err := gateLordFixedCommands(actor, map[string]any{}, false)
		if err != nil {
			t.Fatal(actor.ID, err)
		}
		state := commands[0].State.(SquadSensorState)
		if state.DesiredMemberCounts == nil || !reflect.DeepEqual(*state.DesiredMemberCounts, []int16{0}) {
			t.Fatal("fixed actor requested dynamic duplicate", actor.ID)
		}
		if actor.ID == "zydron" && *state.AIObjective != (SensorReference{gateLordMission, 3, 16}) {
			t.Fatal("boss-pillar cross-registry source join was lost")
		}
		scene := scenes[actor.Map*8]
		matched := false
		for _, binding := range scene.bindings {
			if binding.ID != actor.ID {
				continue
			}
			matched = binding.MemberNameHash == actor.Member && binding.CombatantHash == actor.Combatant && binding.RequireDeathWitness
		}
		if !matched {
			t.Fatal("fixed member/report identity lost", actor.ID)
		}
	}
	if fixture.word(t, "80ffb3f1", 4) != 0x3dd6a2d6 {
		t.Fatal("gate no-initializer base combatant changed")
	}
	for id, cohort := range gateLordCohorts {
		commands, err := gateLordCohortCommands(id, nil, false)
		if err != nil || len(commands) != len(cohort.Groups) {
			t.Fatal("declared source cohort refused", id, err)
		}
	}
}

func TestEyeGateLordScanUsesPrimaryTokensAndPublicObjectFilter(t *testing.T) {
	fixture := gateLordFixture(t)
	if fixture.word(t, "80ff4577", 872) != gateLordScanToken || fixture.word(t, "80fec3db", 380) != gateLordScanToken {
		t.Fatal("public object token differs from mission alias")
	}
	spec, err := eyeGateLordSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	binding := spec[32].bindings[StorySensorKey{gateLordCitadel, 4, 41}]
	if binding.sourceRole() != 2 || binding.Catalog != "venus_world" || binding.InteractionToken != gateLordScanToken {
		t.Fatal("scan conflated primary token authority and public object")
	}
	for _, state := range []map[string]any{
		{"scene": "headlands"}, {"scene": "citadel"},
		{"scene": "citadel", "scanned": true, "clearedGroups": map[string]any{"conflux-guards": true}},
		{"scene": "steps", "clearedGroups": map[string]any{"conflux-guards": true}},
	} {
		if len(*gateLordPlayerTokens(state).PlayerTokens) != 0 {
			t.Fatal("unearned/travel/completed phase retained scan token", state)
		}
	}
	state := map[string]any{"scene": "citadel", "clearedGroups": map[string]any{"conflux-guards": true}}
	command := gateLordPlayerTokens(state)
	if command.Role != 1 || command.Registry != storyCommonRegistry || command.Family != 12 || !reflect.DeepEqual(*command.PlayerTokens, []uint32{gateLordScanToken}) {
		t.Fatal("current owned player did not receive exact scan token")
	}
	commands := gateLordScanCommands(true)
	if commands[0].Role != 2 || commands[0].Family != 33 || commands[1].Role != 2 || commands[1].Family != 4 {
		t.Fatal("public filter/object role changed")
	}
}

func TestEyeGateLordPillarMonitorKeepsExactAuthoredVolume(t *testing.T) {
	blob, err := os.ReadFile("testdata/eye-of-a-gate-lord-source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	// Decode the snake-case source reference explicitly.
	var source struct {
		Bindings []struct {
			Name, Key      string
			Variant, Index int
			Source         string `json:"source_resource"`
		} `json:"source_bindings"`
	}
	if err := json.Unmarshal(blob, &source); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, binding := range source.Bindings {
		if binding.Name == "phase_northern_tides_boss.pf_boss_pillar.pm_volume" {
			found = binding.Key == "d6817c89" && binding.Variant == 28 && binding.Index == 23 && binding.Source == "d6817c89:58:33"
		}
	}
	if !found {
		t.Fatal("pillar monitor lost source-exact occupancy region")
	}
	commands, err := gateLordPopulation("summon", map[string]any{"scene": "steps", "campusCleared": true, "topReached": true})
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range commands {
		if actor, ok := command.State.(ActorSensorState); ok && actor.Enabled {
			t.Fatal("occupancy wait enabled Zydron before native match")
		}
	}
}

func TestEyeGateLordDynamicRoutingMatchesRawAIAndCategories(t *testing.T) {
	fixture := gateLordFixture(t)
	blob, err := os.ReadFile("testdata/eye-of-a-gate-lord-source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Policies []struct {
			Config, Name string
			AI           struct {
				Rows []struct{ Row, Selector, Offset int } `json:"policies"`
			} `json:"ai"`
		} `json:"ai_policies"`
	}
	if err := json.Unmarshal(blob, &source); err != nil {
		t.Fatal(err)
	}
	for _, cohort := range gateLordCohorts {
		for _, group := range cohort.Groups {
			found := false
			for _, policy := range source.Policies {
				if policy.Name != cohort.Objective {
					continue
				}
				for _, row := range policy.AI.Rows {
					if int32(row.Row) == group.Attachment {
						found = int32(fixture.word(t, policy.Config, row.Offset+12)) == group.Selector
					}
				}
			}
			if !found {
				t.Fatal("dynamic selector/attachment differs from installed AI row", group)
			}
			found = false
			for _, squad := range fixture.Squads {
				if squad.Name == group.Name && archiveHex(t, squad.Key) == cohort.Registry {
					found = len(group.Counts) == len(squad.SourceMembers)
					for _, member := range squad.SourceMembers {
						if fixture.word(t, squad.Definition, member.Offset) != archiveHex(t, member.NameHash) {
							t.Fatal("dynamic category differs from installed member", group.Name)
						}
					}
				}
			}
			if !found {
				t.Fatal("dynamic demand lost an installed category", group.Name)
			}
		}
	}
}

func TestEyeGateLordCheckpointSpawnUsesCurrentResidentDefault(t *testing.T) {
	gateLordTestDefinition(t)
	blob, err := os.ReadFile("testdata/eye-of-a-gate-lord-source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Spawns []struct {
			Current        int32
			Primary, Table string
			Spawn, Group   string
			RowOffset      int    `json:"row_offset"`
			RawRow         string `json:"raw_row_hex"`
			Sources        []struct {
				Tag, SHA256 string
				RawHex      string `json:"raw_hex"`
			}
		} `json:"checkpoint_spawns"`
	}
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Spawns) != 2 {
		t.Fatal("checkpoint source coverage changed")
	}
	for _, spawn := range fixture.Spawns {
		raw := map[string][]byte{}
		for _, source := range spawn.Sources {
			data, err := hex.DecodeString(source.RawHex)
			if err != nil {
				t.Fatal(err)
			}
			hash := sha256.Sum256(data)
			if hex.EncodeToString(hash[:]) != source.SHA256 {
				t.Fatal("checkpoint source bytes changed")
			}
			raw[source.Tag] = data
		}
		row, err := hex.DecodeString(spawn.RawRow)
		table, points := raw[spawn.Table], raw[spawn.Spawn]
		if err != nil || len(row) != 48 || spawn.RowOffset < 0 || spawn.RowOffset+48 > len(points) || len(table) != 176 ||
			!bytes.Equal(row, points[spawn.RowOffset:spawn.RowOffset+48]) || binary.BigEndian.Uint32(row[32:36]) != gateLordCheckpointSpawn ||
			binary.BigEndian.Uint32(table[32:36]) != 0x80aad893 || binary.BigEndian.Uint32(table[160:164]) != 0x808003de ||
			binary.BigEndian.Uint32(table[168:172]) != 0 || binary.BigEndian.Uint32(table[172:176]) != archiveHex(t, spawn.Spawn) {
			t.Fatal("checkpoint group lost typed component0/identity-player source join", spawn.Current)
		}
		name, phase := "campus", "clear-campus"
		if spawn.Current == 104 {
			name, phase = "steps", "ascend-steps"
		} else if spawn.Current != 168 {
			t.Fatal("checkpoint introduced a foreign resident scene")
		}
		definition := eyeGateLordDefinition()
		checkpoint, err := checkpointDefinitionFor(definition, name, phase)
		if err != nil {
			t.Fatal(err)
		}
		body, err := definition.Checkpoints.Generate(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, resume := range []bool{false, true} {
			wire, err := checkpoint.lifecycle(body, resume)
			if err != nil {
				t.Fatal(err)
			}
			records, err := readInitialSensorRecords(wire)
			if err != nil {
				t.Fatal(err)
			}
			life, err := readActivityLifetimeRecord(records[StorySensorKey{checkpoint.Admission.Registry, 16, checkpoint.Admission.Lifetime}])
			if err != nil || life.SpawnOverrideSlice != spawn.Current || life.SpawnGroupName != gateLordCheckpointSpawn {
				t.Fatal("cold/retry checkpoint fell back to the original Headlands insertion", life, err)
			}
		}
	}
	for _, tc := range []struct {
		scene, phase, objective string
		scanned, campusCleared  bool
		want                    int32
	}{
		{"campus", "clear-campus", "find-steps", true, false, 168},
		{"steps", "ascend-steps", "ascend-steps", true, true, 104},
		{"steps", "summon", "summon", true, true, 104},
		{"steps", "kill-gate-lord", "kill-gate-lord", true, true, 104},
		{"campus", "find-steps", "find-steps", false, false, -1},
		{"headlands", "reach-node", "scan-node", false, false, -1},
		{"waking-ruins", "find-steps", "find-steps", true, false, -1},
		{"steps", "find-steps", "ascend-steps", true, false, -1},
	} {
		t.Run(fmt.Sprintf("%s/%s", tc.scene, tc.phase), func(t *testing.T) {
			commands, err := gateLordObjectiveCommands(tc.objective, map[string]any{"scene": tc.scene, "phase": tc.phase,
				"scanned": tc.scanned, "campusCleared": tc.campusCleared})
			if err != nil {
				t.Fatal(err)
			}
			life := commands[0].State.(ActivityLifetimeState)
			if life.SpawnOverrideSlice != tc.want || tc.want >= 0 && life.SpawnGroupName != gateLordCheckpointSpawn {
				t.Fatal("serving lifetime lost current earned phase spawn fences", life)
			}
		})
	}
}
