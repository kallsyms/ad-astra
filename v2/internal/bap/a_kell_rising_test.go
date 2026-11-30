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
)

func aKellRisingRegisterForTest(t *testing.T) {
	t.Helper()
	prior, existed := activityDefinitions[aKellRisingSelection]
	activityDefinitions[aKellRisingSelection] = aKellRisingDefinition()
	t.Cleanup(func() {
		if existed {
			activityDefinitions[aKellRisingSelection] = prior
		} else {
			delete(activityDefinitions, aKellRisingSelection)
		}
	})
}

func TestAKellRisingExactIdentityPhaseAndFixedSourcePairs(t *testing.T) {
	raw, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261013-a-kell-rising-source/source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var source worldsGraveSourceContract
	if err := json.Unmarshal(raw, &source); err != nil {
		t.Fatal(err)
	}
	d := aKellRisingDefinition()
	if d.Global.ActivityIndex != 211 || d.Global.ActivityIdentifier != "mission_pursuit" ||
		aKellRisingSelection.ActivityHash != 0xaec1f80e || d.MissionLevel != 16 ||
		d.Global.PrimaryChecksum != 0x894f8cef || d.Global.WorldChecksum != 0xe24950ec ||
		!d.Completes || len(d.RewardItems) != 0 || d.Global.InitialInsertion != 8 || len(source.Phases) != 5 {
		t.Fatal("ordinary installed identity or supported mission scope changed")
	}
	for i, phase := range source.Phases {
		if phase.Index != i || fmt.Sprintf("%08x", aKellRisingLifetime(int32(i)).PhaseHash) != phase.Hash {
			t.Fatal("phase differs from raw8080073f order", i)
		}
	}
	scenes, err := aKellRisingSpec().resolve()
	if err != nil || len(scenes) != 27 {
		t.Fatal("declared scene resolution", len(scenes), err)
	}
	for _, row := range []struct {
		index     int32
		id        string
		member    uint32
		combatant uint32
	}{{8, "walker", 0x500bb361, 0xd7b4adea}, {48, "skolas", 0xa52b984e, 0x48aaa134}, {184, "skolas", 0xa52b984e, 0x48aaa134}} {
		found := false
		for _, binding := range scenes[row.index].bindings {
			if binding.ID == row.id {
				found = binding.MemberNameHash == row.member && binding.CombatantHash == row.combatant
			}
		}
		if !found {
			t.Fatal("fixed pair differs from authored F2 and three-tier initializer", row.id)
		}
	}
	if source.word(t, "80fe6d8b", 2660+0x34) != 0xa52b984e ||
		source.word(t, "80fe6d8b", 2660+0x44) != aKellRisingDock ||
		source.word(t, "80fe6d8b", 2660+0x48) != 0x0100000a {
		t.Fatal("Skolas fixed binding changed its actor/member/squad source")
	}
}

func TestAKellRisingAllRawRostersAndLoadedAlternativesEqual(t *testing.T) {
	blob, err := os.ReadFile("testdata/a-kell-rising-source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Scenes     []packageSceneDefinition `json:"full_scene_rosters"`
		Candidates []missionCandidateScene  `json:"full_candidates"`
		CatalogSHA string                   `json:"sensor_catalog_sha256"`
		MembersSHA string                   `json:"candidates_sha256"`
	}
	if err := json.Unmarshal(blob, &fixture); err != nil || len(fixture.Scenes) != 27 || len(fixture.Candidates) != 27 {
		t.Fatal("missing complete27-scene source fixture", err)
	}
	for name, want := range map[string]string{"content/a-kell-rising_sensor_catalog.json": fixture.CatalogSHA,
		"content/a-kell-rising_mission_candidates.json": fixture.MembersSHA} {
		blob, err := readDiskContentJSON(name)
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(blob)) != want {
			t.Fatal("serving source file changed", name, err)
		}
	}
	for _, expected := range fixture.Scenes {
		scene, err := destinationPackageScene("a-kell-rising", expected.MapBubble*8)
		if err != nil || scene.StateHash != expected.StateHash || scene.StateIndex != expected.StateIndex ||
			scene.EntryTag != expected.EntryTag || !reflect.DeepEqual(scene.Public, expected.Public) || !reflect.DeepEqual(scene.Sensors, expected.Sensors) {
			t.Fatal("raw full roster differs from loaded scene", expected.MapBubble, err)
		}
	}
	for _, expected := range fixture.Candidates {
		scene, err := destinationPackageScene("a-kell-rising", expected.MapBubble*8)
		if err != nil {
			t.Fatal(err)
		}
		for _, squad := range expected.Squads {
			var registry uint32
			if _, err := fmt.Sscanf(squad.Key, "%x", &registry); err != nil {
				t.Fatal(err)
			}
			loaded, err := missionSquadMembers("a-kell-rising", scene, registry, squad.Name)
			if err != nil || !reflect.DeepEqual(loaded, squad.Members) {
				t.Fatal("loaded full categories/three-tier alternatives differ", squad.Name, err)
			}
		}
	}
}

func TestAKellRisingAllActualConstructorsUseOwnMapBeforeAdmission(t *testing.T) {
	aKellRisingRegisterForTest(t)
	d := aKellRisingDefinition()
	scenes, err := aKellRisingSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	for index := range scenes {
		t.Run(fmt.Sprint(index), func(t *testing.T) {
			scene, err := destinationPackageScene(d.Catalog, index)
			if err != nil {
				t.Fatal(err)
			}
			core := &selectedAccountCore{Catalog: d.Catalog, Selection: aKellRisingSelection, Definition: d.Global, Role: SelectedAccountPrimaryStream}
			if err := d.Adapter.InitializeScene(core, scene); err != nil {
				t.Fatal(err)
			}
			body, err := core.destinationSensorSnapshot(index, true)
			if err != nil {
				t.Fatal(err)
			}
			stream, err := parseSensorInitializationRecords(body)
			if err != nil {
				t.Fatal(err)
			}
			count := 0
			for _, record := range stream.Records {
				if record.Key != (StorySensorKey{storyCommonRegistry, 16, 3}) {
					continue
				}
				count++
				life, err := readActivityLifetimeRecord(record.initialSensorRecord)
				if err != nil || life.MapBubble != scene.MapBubble || life.Phase != ActivityLifetimeInitial {
					t.Fatal("constructor published another map or advanced readiness", life, err)
				}
			}
			if count != 1 {
				t.Fatal("missing or duplicate Initial lifetime", count)
			}
			for _, sensor := range scene.Sensors {
				key, err := sensor.sensorKey()
				if err != nil {
					t.Fatal(err)
				}
				if core.MissionAuthority[key] != nil && !core.ownsSensorResource(sensor) {
					t.Fatal("constructor acquired foreign service authority", key)
				}
				if actor, ok := core.MissionAuthority[key].(ActorSensorState); ok && actor.Enabled {
					t.Fatal("constructor enabled fixed actor before actual admission", key)
				}
			}
		})
	}
}

func aKellRisingPrimary(t *testing.T) (*activityInstance, *Session, SelectedAccountRequest) {
	t.Helper()
	aKellRisingRegisterForTest(t)
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(aKellRisingSelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, aKellRisingSelection); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	primary, join := admitTriggerReporter(t, main, "kell-primary", 211)
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	return activity, primary, join
}

func TestAKellRisingOrdinaryC03ReadyOnlyThenStarted(t *testing.T) {
	activity, primary, join := aKellRisingPrimary(t)
	runTriggerAdmissionRequest(t, primary, movieCurrentRequest(join, 8, aKellRisingInitialSpawn))
	core := primary.selectedCore
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 1, 1, true, false))
	if core.Story.Started || activity.game.Snapshot().State["phase"] != "loading" ||
		core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState).Phase != ActivityLifetimeReady {
		t.Fatal("ordinary Ready-only bypassed Started")
	}
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 1, 2, true, true))
	if !core.Story.Started || activity.game.Snapshot().State["scene"] != "coves" ||
		activity.game.Snapshot().State["phase"] != "reach-walker" {
		t.Fatal("actual Started did not admit Ashen Coves")
	}
}

func TestAKellRisingPublishedInsertionUsesNamedPrimarySource(t *testing.T) {
	blob, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261013-a-kell-rising-route-source/connection-and-primary-spawns.json")
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("%x", sha256.Sum256(blob)) != "defb8d34dc9d60f9a1c67f0a447ffffe216e6b5acec410b21d507b01b22815d1" {
		t.Fatal("independent primary spawn fixture changed")
	}
	var fixture struct {
		Maps []struct {
			Current int32  `json:"current"`
			Primary string `json:"primary"`
			Spawn   string `json:"spawn"`
			Rows    []struct {
				Offset int    `json:"offset"`
				Raw    string `json:"raw48_hex"`
			} `json:"rows"`
		} `json:"maps"`
	}
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	var sourceGroup uint32
	for _, scene := range fixture.Maps {
		if scene.Current != 8 {
			continue
		}
		if scene.Primary != "8100423b" || scene.Spawn != "810044a0" {
			t.Fatal("source point is not in the admitted Ashen Coves primary chain")
		}
		for _, row := range scene.Rows {
			if row.Offset == 176 {
				raw, err := hex.DecodeString(row.Raw)
				if err != nil || len(raw) != 48 {
					t.Fatal("missing complete independent authored row", err)
				}
				sourceGroup = binary.BigEndian.Uint32(raw[32:36])
			}
		}
	}
	if sourceGroup != 0x7d89a6cd {
		t.Fatal("named insertion was not grounded in the complete raw player row")
	}
	_, primary, _ := aKellRisingPrimary(t)
	body, err := primary.selectedCore.Globals.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	published, err := ParseGlobalActivityState(body)
	if err != nil || !primary.selectedCore.Published || published.ReferenceIndex != 8 ||
		published.ReferenceHash != sourceGroup || published.ResourceChecksum != 0x894f8cef ||
		aKellRisingDefinition().Adapter.Startup.Playable.Hash != sourceGroup {
		t.Fatal("ordinary authenticated publication did not retain the source-named insertion", published, err)
	}
}

func TestAKellRisingAllCohortsApplyExactCategoryWidths(t *testing.T) {
	aKellRisingRegisterForTest(t)
	d := aKellRisingDefinition()
	for _, encounter := range aKellRisingEncounters {
		t.Run(encounter.ID, func(t *testing.T) {
			cleared := map[string]any{}
			for _, group := range encounter.Groups {
				cleared[group.Name] = true
			}
			for _, retire := range []bool{false, true} {
				snapshot := map[string]any{}
				if retire {
					snapshot["clearedGroups"] = cleared
				}
				commands, err := aKellRisingCohort(encounter.ID, snapshot)
				if err != nil || len(commands) != len(encounter.Groups) {
					t.Fatal("cohort declaration did not resolve", err)
				}
				scene, err := destinationPackageScene(d.Catalog, encounter.MapBubble*8)
				if err != nil {
					t.Fatal(err)
				}
				core := &selectedAccountCore{Catalog: d.Catalog, Selection: aKellRisingSelection, Definition: d.Global, Role: SelectedAccountPrimaryStream}
				if err := d.Adapter.InitializeScene(core, scene); err != nil {
					t.Fatal(err)
				}
				for i, command := range commands {
					members, err := missionSquadMembers(d.Catalog, scene, command.Registry, command.Name)
					state := command.State.(SquadSensorState)
					if err != nil || state.DesiredMemberCounts == nil || len(*state.DesiredMemberCounts) != len(members) {
						t.Fatal("cohort lost a declared category", command.Name, err)
					}
					want := encounter.Groups[i].Counts
					if retire {
						want = make([]int16, len(members))
					}
					if !reflect.DeepEqual(want, *state.DesiredMemberCounts) {
						t.Fatal("live/retired quota changed", command.Name)
					}
					key, err := command.sensorKey(d.Catalog)
					if err != nil {
						t.Fatal(err)
					}
					if _, _, err := core.applyMissionSensorCommand(key, state, command.Restart, 1); err != nil {
						t.Fatal("real quota application refused", command.Name, err)
					}
				}
				body, err := core.destinationSensorSnapshot(encounter.MapBubble*8, true)
				if err != nil {
					t.Fatal("whole population publication refused", err)
				}
				if _, err := parseSensorInitializationRecords(body); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

func TestAKellRisingEscapeWholeWriteRetryPreservesCommittedAuthority(t *testing.T) {
	aKellRisingRegisterForTest(t)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	d := aKellRisingDefinition()
	scene, err := destinationPackageScene(d.Catalog, 48)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: d.Catalog, Selection: aKellRisingSelection, Definition: d.Global, Role: SelectedAccountPrimaryStream}
	if err := d.Adapter.InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	connection := &storyPartialWriteConn{fail: true}
	activity := &activityInstance{kind: d.Kind}
	session := &Session{selectedCore: core, selectedCoreOwned: true, activity: activity, restorationSocket: 1,
		outbound: make(chan outboundBatch, 1), conn: connection, cryptoReady: true,
		crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	activity.sockets[0] = session
	commands, err := aKellRisingEscape(aKellRisingDock, map[string]any{"sceneEpoch": float64(2)})
	if err != nil {
		t.Fatal(err)
	}
	key := StorySensorKey{aKellRisingDock, 40, 31}
	before := core.MissionAuthority[key]
	done := make(chan error, 1)
	go func() { done <- activity.projectStoryCommands(ctx, "native-damage-escape", commands) }()
	failed := nextStoryBatch(t, ctx, session)
	plan := activity.storyPending["native-damage-escape"]
	receipt := failed.messages[0].missionPublication
	if plan == nil || receipt == nil || receipt.written.Load() || !reflect.DeepEqual(before, plan.owners[1].baseline[key]) {
		t.Fatal("staged escape lost its prior published baseline")
	}
	if err := finishStoryBatch(session, failed); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("whole-write control did not fail", err)
	}
	if err := <-done; !errors.Is(err, io.ErrClosedPipe) || activity.storyApplied["native-damage-escape"] ||
		receipt.written.Load() || !reflect.DeepEqual(before, plan.owners[1].baseline[key]) {
		t.Fatal("failed escape publication acknowledged delivery", err)
	}
	// Reserved intent stays frozen for retry; a reservation is distinct from
	// its unwritten publication receipt and the saved prior baseline.
	retained := core.MissionAuthority[key]
	connection.fail = false
	go func() { done <- activity.projectStoryCommands(ctx, "native-damage-escape", commands) }()
	retry := nextStoryBatch(t, ctx, session)
	if len(failed.messages) != len(retry.messages) {
		t.Fatal("retry changed frozen message count")
	}
	for i, message := range failed.messages {
		if !bytes.Equal(message.payload, retry.messages[i].payload) || message.context != retry.messages[i].context {
			t.Fatal("retry changed frozen native authority", i)
		}
	}
	if err := finishStoryBatch(session, retry); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil || !receipt.written.Load() || !activity.storyApplied["native-damage-escape"] ||
		activity.storyPending["native-damage-escape"] != nil || !reflect.DeepEqual(retained, core.MissionAuthority[key]) {
		t.Fatal("successful escape retry lost its receipt or reapplied intent", err)
	}
	performance := core.MissionAuthority[key].(PerformanceSensorState)
	if performance.Command.Task != 0xd5b8056c || performance.Command.State != 0x9a5f60c9 || performance.Command.Generation != 2 {
		t.Fatal("committed escape differs from selected typed performance", performance)
	}
	if err := activity.projectStoryCommands(ctx, "native-damage-escape", commands); err != nil || len(session.outbound) != 0 {
		t.Fatal("acknowledged escape resent", err)
	}
}

func TestAKellRisingEarnedDoorStaysInItsDeclaredScene(t *testing.T) {
	for _, scene := range []string{"coves", "den", "route-3", "dock"} {
		if got := aKellRisingEarnedDoor(map[string]any{"scene": scene}); len(got) != 0 {
			t.Fatal("cold or unearned projection opened a door", scene)
		}
		got := aKellRisingEarnedDoor(map[string]any{"scene": scene, "deckCleared": true})
		if scene != "dock" {
			if len(got) != 0 {
				t.Fatal("earned motion crossed the declared source scene", scene)
			}
			continue
		}
		if len(got) != 1 || got[0].Registry != aKellRisingMission || got[0].Family != 4 ||
			got[0].Name != "phase_dock_main.fallen_door_object" ||
			!reflect.DeepEqual(got[0].DeviceTargets, []DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: 1}}) {
			t.Fatal("earned projection changed Basic laserweb objects or the typed door", got)
		}
	}
}
