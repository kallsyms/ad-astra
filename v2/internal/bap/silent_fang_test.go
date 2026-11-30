package bap

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"testing"
	"time"
)

type silentFangSourceFixture struct {
	worldsGraveSourceContract
	Scenes     []packageSceneDefinition `json:"full_scene_rosters"`
	Candidates []missionCandidateScene  `json:"full_candidates"`
	CatalogSHA string                   `json:"sensor_catalog_sha256"`
	MembersSHA string                   `json:"candidates_sha256"`
	AI         []struct {
		Key      string
		Index    int
		Policies struct {
			Rows []struct{ Row, Selector int } `json:"policies"`
		} `json:"policies"`
	} `json:"ai_policies"`
}

func silentFangSource(t *testing.T) silentFangSourceFixture {
	t.Helper()
	file, err := os.Open("testdata/the-silent-fang-source-contract.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	var source silentFangSourceFixture
	if err := json.NewDecoder(reader).Decode(&source); err != nil {
		t.Fatal(err)
	}
	return source
}

func silentFangRegisterForTest(t *testing.T) {
	t.Helper()
	previous, existed := activityDefinitions[silentFangSelection]
	activityDefinitions[silentFangSelection] = silentFangDefinition()
	t.Cleanup(func() {
		if existed {
			activityDefinitions[silentFangSelection] = previous
		} else {
			delete(activityDefinitions, silentFangSelection)
		}
	})
}

func TestSilentFangIdentityPhaseAndFullSourceCoverage(t *testing.T) {
	source := silentFangSource(t)
	d := silentFangDefinition()
	if d.Kind != "the-silent-fang" || d.Global.ActivityIndex != 217 || silentFangSelection.ActivityHash != 0x22915411 ||
		d.Global.ActivityIdentifier != "quest_infidel" || d.MissionLevel != 18 || d.Destination != "cosmodrome" ||
		d.Global.PrimaryChecksum != 0x7e013513 || d.Global.WorldChecksum != 0xe354f1ea ||
		!d.Completes || !d.PrimaryHostsPrivateAreas || !d.PrimaryHostsPrivateGlobals || len(d.RewardItems) != 0 ||
		d.Global.InitialInsertion != 96 || d.Global.InitialSpawnHash != 0x10ff7418 || len(source.Phases) != 4 {
		t.Fatal("normal217 identity or reconstructed startup changed")
	}
	for i, phase := range source.Phases {
		if phase.Index != i || fmt.Sprintf("%08x", silentFangLifetime(int32(i)).PhaseHash) != phase.Hash ||
			source.word(t, "80cb80cf", 2144+i*8) != silentFangPhases[i] {
			t.Fatal("phase does not match exact own raw8080073f order", i)
		}
	}
	for path, expected := range map[string]string{"content/the-silent-fang_sensor_catalog.json": source.CatalogSHA,
		"content/the-silent-fang_mission_candidates.json": source.MembersSHA} {
		body, err := readDiskContentJSON(path)
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(body)) != expected {
			t.Fatal("source content changed", path, err)
		}
	}
	if len(source.Scenes) != 22 || len(source.Candidates) != 2 {
		t.Fatal("incomplete authored scene/member fixture")
	}
	for _, candidate := range source.Candidates {
		scene, err := destinationPackageScene(d.Catalog, candidate.MapBubble*8)
		if err != nil {
			t.Fatal(err)
		}
		for _, squad := range candidate.Squads {
			var registry uint32
			if _, err := fmt.Sscanf(squad.Key, "%x", &registry); err != nil {
				t.Fatal(err)
			}
			members, err := missionSquadMembers(d.Catalog, scene, registry, squad.Name)
			if err != nil || !reflect.DeepEqual(members, squad.Members) {
				t.Fatal("source alternatives were truncated", squad.Name, err)
			}
		}
	}
}

func TestSilentFangRequiredRawSceneRosters(t *testing.T) {
	source := silentFangSource(t)
	d := silentFangDefinition()
	for _, expected := range source.Scenes {
		actual, err := destinationPackageScene(d.Catalog, expected.MapBubble*8)
		if err != nil || actual.StateHash != expected.StateHash || actual.EntryTag != expected.EntryTag ||
			actual.StateIndex != expected.StateIndex || !reflect.DeepEqual(actual.Public, expected.Public) ||
			!reflect.DeepEqual(actual.Sensors, expected.Sensors) {
			t.Fatal("required raw scene registration lost", expected.MapBubble, err)
		}
	}
}

func TestSilentFangAllActualColdConstructorsStayOnDeclaredMap(t *testing.T) {
	silentFangRegisterForTest(t)
	d := silentFangDefinition()
	scenes, err := silentFangSpec().resolve()
	if err != nil || len(scenes) != 22 {
		t.Fatal("complete own scene resolution", len(scenes), err)
	}
	for index := range scenes {
		t.Run(fmt.Sprint(index), func(t *testing.T) {
			scene, err := destinationPackageScene(d.Catalog, index)
			if err != nil {
				t.Fatal(err)
			}
			core := &selectedAccountCore{Catalog: d.Catalog, Selection: silentFangSelection,
				Definition: d.Global, Role: SelectedAccountPrimaryStream}
			if err := d.Adapter.InitializeScene(core, scene); err != nil {
				t.Fatal(err)
			}
			body, err := core.destinationSensorSnapshot(index, true)
			if err != nil {
				t.Fatal(err)
			}
			records, err := parseSensorInitializationRecords(body)
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, record := range records.Records {
				if record.Key != (StorySensorKey{storyCommonRegistry, 16, 3}) {
					continue
				}
				found = true
				life, err := readActivityLifetimeRecord(record.initialSensorRecord)
				if err != nil || life.MapBubble != scene.MapBubble || life.Phase != ActivityLifetimeInitial ||
					life.SpawnOverrideSlice != -1 {
					t.Fatal("cold constructor published another scene/readiness/checkpoint", life, err)
				}
			}
			if !found {
				t.Fatal("cold lifetime authority absent")
			}
		})
	}
}

// Current96/Ordinal96 is constructed from the source slice and the established
// world tuple convention. Player content ordinal12 is a separate field. No
// original217 native Current or readiness capture is claimed by this fixture.
func silentFangCurrentRequest(join SelectedAccountRequest) SelectedAccountRequest {
	var writer SchemaBitWriter
	writer.WriteBit(true)
	writeWorldDelta(&writer, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{
		Ordinal: 96, Index: 96, Hash: silentFangInitialSpawn, Kind: 1, Mode: 0,
	}}})
	return NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, writer.Bytes(), 0)
}

func TestSilentFangOrdinaryOuterAdmissionWaitsForStarted(t *testing.T) {
	silentFangRegisterForTest(t)
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(silentFangSelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, silentFangSelection); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	primary, join := admitTriggerReporter(t, main, "fang-primary", 217)
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	runTriggerAdmissionRequest(t, primary, silentFangCurrentRequest(join))
	core := primary.selectedCore
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 12, 1, true, false))
	current := primary.towerBubble.current
	if current == nil || current.Index != 96 || current.Ordinal != 96 || core.Story.Started ||
		activity.game.Snapshot().State["phase"] != "loading" ||
		core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState).Phase != ActivityLifetimeReady {
		t.Fatal("actual outer handler confused world ordinal with F12 or bypassed Started")
	}
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 12, 2, true, true))
	if !core.Story.Started || activity.game.Snapshot().State["scene"] != "divide" ||
		activity.game.Snapshot().State["phase"] != "reach-breach" {
		t.Fatal("ordinary Started did not admit own reconstructed Divide")
	}
}

func TestSilentFangPopulationUsesSourceCategoriesAndPolicyPairs(t *testing.T) {
	source := silentFangSource(t)
	for _, encounter := range silentFangEncounters {
		scene, err := destinationPackageScene("the-silent-fang", encounter.MapBubble*8)
		if err != nil {
			t.Fatal(err)
		}
		objective, err := scene.sensorNamed(fmt.Sprintf("%08x", encounter.Registry), encounter.Objective, 3)
		if err != nil {
			t.Fatal(err)
		}
		for _, group := range encounter.Groups {
			members, err := missionSquadMembers("the-silent-fang", scene, encounter.Registry, group.Name)
			if err != nil || len(members) != len(group.Counts) {
				t.Fatal("quota width differs from raw categories", group.Name, err)
			}
			found := false
			for _, ai := range source.AI {
				if ai.Key != fmt.Sprintf("%08x", encounter.Registry) || ai.Index != objective.Index {
					continue
				}
				for _, row := range ai.Policies.Rows {
					if row.Row == int(group.Attachment) && row.Selector == int(group.Selector) {
						found = true
					}
				}
			}
			if !found {
				t.Fatal("AI selector/attachment pair is not in own source", group.Name)
			}
			if group.Name == "enc_fa_drop_b._squad[3]" || group.Name == "enc_fa_drop_b._squad[4]" || group.Name == "sq_skiffs" {
				t.Fatal("non-AI props or transport acquired required kill credit")
			}
		}
		commands, err := silentFangPopulation(encounter.ID, map[string]any{})
		if err != nil || len(commands) != len(encounter.Groups) {
			t.Fatal("normal finite population projection", encounter.ID, err)
		}
		core := &selectedAccountCore{Catalog: "the-silent-fang", Selection: silentFangSelection,
			Definition: silentFangDefinition().Global, Role: SelectedAccountPrimaryStream}
		if err := silentFangDefinition().Adapter.InitializeScene(core, scene); err != nil {
			t.Fatal(err)
		}
		for _, command := range commands {
			key, err := command.sensorKey("the-silent-fang")
			if err != nil {
				t.Fatal(err)
			}
			if _, _, err := core.applyMissionSensorCommand(key, command.State, command.Restart, 1); err != nil {
				t.Fatal(err)
			}
		}
		body, err := core.destinationSensorSnapshot(encounter.MapBubble*8, true)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := parseSensorInitializationRecords(body); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSilentFangHighwayCheckpointProjectionHasSceneAndProgressFences(t *testing.T) {
	for _, scene := range []string{"divide", "breach", "route-2", "highway"} {
		for _, earned := range []bool{false, true} {
			commands, err := silentFangObjectiveCommands("final-wave", map[string]any{"scene": scene, "highwayReached": earned})
			if err != nil {
				t.Fatal(err)
			}
			life := commands[0].State.(ActivityLifetimeState)
			if scene == "highway" && earned {
				if life.SpawnOverrideSlice != 112 || life.SpawnGroupName != silentFangHighwaySpawn {
					t.Fatal("earned checkpoint lost its source spawn", life)
				}
			} else if life.SpawnOverrideSlice != -1 {
				t.Fatal("Vault-style cross-scene override regression", scene, earned, life)
			}
		}
	}
}

func TestSilentFangWholeWriteFailureRetainsFrozenPopulationRetry(t *testing.T) {
	silentFangRegisterForTest(t)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	d := silentFangDefinition()
	scene, err := destinationPackageScene(d.Catalog, 112)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: d.Catalog, Selection: silentFangSelection, Definition: d.Global, Role: SelectedAccountPrimaryStream}
	if err := d.Adapter.InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	connection := &storyPartialWriteConn{fail: true}
	activity := &activityInstance{kind: d.Kind}
	session := &Session{selectedCore: core, selectedCoreOwned: true, activity: activity, restorationSocket: 1,
		outbound: make(chan outboundBatch, 1), conn: connection, cryptoReady: true,
		crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	activity.sockets[0] = session
	commands, err := silentFangPopulation("wave-1", map[string]any{})
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- activity.projectStoryCommands(ctx, "fang-wave", commands) }()
	failed := nextStoryBatch(t, ctx, session)
	receipt := failed.messages[0].missionPublication
	if receipt == nil || receipt.written.Load() {
		t.Fatal("reserved quota was treated as written")
	}
	if err := finishStoryBatch(session, failed); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := <-done; !errors.Is(err, io.ErrClosedPipe) || activity.storyApplied["fang-wave"] || receipt.written.Load() {
		t.Fatal("failed write committed", err)
	}
	connection.fail = false
	go func() { done <- activity.projectStoryCommands(ctx, "fang-wave", commands) }()
	retry := nextStoryBatch(t, ctx, session)
	if len(retry.messages) != len(failed.messages) {
		t.Fatal("retry changed whole-write shape")
	}
	for i := range retry.messages {
		if retry.messages[i].context != failed.messages[i].context || !bytes.Equal(retry.messages[i].payload, failed.messages[i].payload) {
			t.Fatal("retry regenerated population authority", i)
		}
	}
	if err := finishStoryBatch(session, retry); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil || !receipt.written.Load() || !activity.storyApplied["fang-wave"] {
		t.Fatal("successful retry did not commit", err)
	}
	if err := activity.projectStoryCommands(ctx, "fang-wave", commands); err != nil || len(session.outbound) != 0 {
		t.Fatal("committed effect resent", err)
	}
}
