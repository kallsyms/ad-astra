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

type rulingHouseSourceFixture struct {
	worldsGraveSourceContract
	Scenes     []packageSceneDefinition `json:"full_scene_rosters"`
	Candidates []missionCandidateScene  `json:"full_candidates"`
	CatalogSHA string                   `json:"sensor_catalog_sha256"`
	MembersSHA string                   `json:"candidates_sha256"`
	AI         []struct {
		Key, Name string
		Index     int
		Policies  []struct{ Row, Selector int }
	} `json:"ai_policies"`
}

func rulingHouseSource(t *testing.T) rulingHouseSourceFixture {
	t.Helper()
	f, err := os.Open("testdata/ruling-house-source-contract.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	var result rulingHouseSourceFixture
	if err := json.NewDecoder(r).Decode(&result); err != nil {
		t.Fatal(err)
	}
	return result
}

func rulingHouseRegisterForTest(t *testing.T) {
	t.Helper()
	prior, existed := activityDefinitions[rulingHouseSelection]
	activityDefinitions[rulingHouseSelection] = rulingHouseDefinition()
	t.Cleanup(func() {
		if existed {
			activityDefinitions[rulingHouseSelection] = prior
		} else {
			delete(activityDefinitions, rulingHouseSelection)
		}
	})
}

func TestRulingHouseExactInstalledIdentityArraysAndPhaseOrder(t *testing.T) {
	source := rulingHouseSource(t)
	d := rulingHouseDefinition()
	if d.Kind != "ruling-house" || d.Global.ActivityIndex != 213 || d.Global.ActivityIdentifier != "mission_pact" ||
		rulingHouseSelection.ActivityHash != 0xa64dc3f8 || d.MissionLevel != 20 || d.Global.PrimaryChecksum != 0xf4217952 ||
		d.Global.WorldChecksum != 0xe354f1ea || d.Global.InitialInsertion != 120 || d.Global.InitialSpawnHash != EmptyDefinitionHash ||
		!d.Completes || len(d.RewardItems) != 0 || d.Adapter.Startup.CinematicName != "" || len(source.Phases) != 5 {
		t.Fatal("installed identity/reconstructed startup changed")
	}
	for i, p := range source.Phases {
		if p.Index != i || p.Hash != fmt.Sprintf("%08x", rulingHouseLifetime(int32(i)).PhaseHash) || source.word(t, "80cb808d", 2144+i*8) != rulingHousePhases[i] {
			t.Fatal("literal phase order differs", i)
		}
	}
	for offset, want := range map[int]uint32{40: 0x808007ee, 44: 0x66a8938f, 48: 0x04030403, 52: 0x04040300, 64: 0x808007ee, 68: 0xf00beea0, 72: 0x01010101, 76: 0x01010100} {
		if source.word(t, "80a585c5", offset) != want {
			t.Fatal("source mock objective arrays changed", offset)
		}
	}
	if !reflect.DeepEqual(d.Global.InitialVariables, missionObjectiveVariables()) {
		t.Fatal("source arrays omitted")
	}
	if source.word(t, "80a5f241", 76292) != 0xa0891c14 || source.word(t, "80a5f241", 76300) != 0x80a62fbb ||
		source.word(t, "80a5f249", 22112) != 0x45e875a0 {
		t.Fatal("quest/activity/history identity domains conflated")
	}
}

func TestRulingHouseAllRawSceneRostersAndCandidatesRetained(t *testing.T) {
	source := rulingHouseSource(t)
	if len(source.Scenes) != 22 || len(source.Candidates) != 3 {
		t.Fatal("source fixture lost declared scenes/member scopes")
	}
	for file, want := range map[string]string{"content/ruling-house_sensor_catalog.json": source.CatalogSHA, "content/ruling-house_mission_candidates.json": source.MembersSHA} {
		b, err := readDiskContentJSON(file)
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != want {
			t.Fatal("source derivative changed", file, err)
		}
	}
	for _, want := range source.Scenes {
		got, err := destinationPackageScene("ruling-house", want.MapBubble*8)
		if err != nil || got.StateHash != want.StateHash || got.StateIndex != want.StateIndex || got.EntryTag != want.EntryTag || !reflect.DeepEqual(got.Public, want.Public) || !reflect.DeepEqual(got.Sensors, want.Sensors) {
			t.Fatal("full raw roster truncated", want.MapBubble, err)
		}
	}
	for _, scene := range source.Candidates {
		actual, err := destinationPackageScene("ruling-house", scene.MapBubble*8)
		if err != nil {
			t.Fatal(err)
		}
		for _, squad := range scene.Squads {
			var key uint32
			if _, err := fmt.Sscanf(squad.Key, "%x", &key); err != nil {
				t.Fatal(err)
			}
			members, err := missionSquadMembers("ruling-house", actual, key, squad.Name)
			if err != nil || !reflect.DeepEqual(members, squad.Members) {
				t.Fatal("source alternatives collapsed into quantities", squad.Name, err)
			}
		}
	}
}

func TestRulingHouseEveryActualColdConstructorPublishesOwnMap(t *testing.T) {
	rulingHouseRegisterForTest(t)
	d := rulingHouseDefinition()
	scenes, err := rulingHouseSpec().resolve()
	if err != nil || len(scenes) != 22 {
		t.Fatal("all declared scenes failed resolution", err)
	}
	for index := range scenes {
		t.Run(fmt.Sprint(index), func(t *testing.T) {
			scene, err := destinationPackageScene(d.Catalog, index)
			if err != nil {
				t.Fatal(err)
			}
			core := &selectedAccountCore{Catalog: d.Catalog, Selection: rulingHouseSelection, Definition: d.Global, Role: SelectedAccountPrimaryStream}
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
				if err != nil || life.MapBubble != scene.MapBubble || life.Phase != ActivityLifetimeInitial || life.SpawnOverrideSlice != -1 {
					t.Fatal("cold wholeS05/F16 changed map/readiness", life, err)
				}
			}
			if count != 1 {
				t.Fatal("cold lifetime missing or duplicated")
			}
			for _, state := range core.MissionAuthority {
				if squad, ok := state.(SquadSensorState); ok && squad.DesiredMemberCounts != nil {
					for _, n := range *squad.DesiredMemberCounts {
						if n > 0 {
							t.Fatal("cold constructor populated before Started")
						}
					}
				}
			}
		})
	}
}

func TestRulingHousePopulationsHaveLiteralCategoryWidthsAndExistingPairs(t *testing.T) {
	source := rulingHouseSource(t)
	for _, encounter := range rulingHouseEncounters {
		t.Run(encounter.ID, func(t *testing.T) {
			scene, err := destinationPackageScene("ruling-house", encounter.MapBubble*8)
			if err != nil {
				t.Fatal(err)
			}
			objective, err := scene.sensorNamed(fmt.Sprintf("%08x", encounter.Registry), encounter.Objective, 3)
			if err != nil {
				t.Fatal(err)
			}
			for _, group := range encounter.Groups {
				members, err := missionSquadMembers("ruling-house", scene, encounter.Registry, group.Name)
				if err != nil || len(members) != len(group.Counts) {
					t.Fatal("count width disagrees with raw categories", group.Name, err)
				}
				found := false
				for _, ai := range source.AI {
					if ai.Key != fmt.Sprintf("%08x", encounter.Registry) || ai.Index != objective.Index {
						continue
					}
					for _, pair := range ai.Policies {
						if pair.Row == int(group.Attachment) && pair.Selector == int(group.Selector) {
							found = true
						}
					}
				}
				if !found {
					t.Fatal("selected pair is absent from authored policy array", group.Name)
				}
			}
			name := map[int32]string{4: "kings-watch", 15: "grottos", 19: "refinery"}[encounter.MapBubble]
			commands, err := rulingHousePopulation(encounter.ID, map[string]any{"scene": name})
			if err != nil || len(commands) != len(encounter.Groups) {
				t.Fatal("finite population failed", err)
			}
			core := &selectedAccountCore{Catalog: "ruling-house", Selection: rulingHouseSelection, Definition: rulingHouseDefinition().Global, Role: SelectedAccountPrimaryStream}
			if err := rulingHouseDefinition().Adapter.InitializeScene(core, scene); err != nil {
				t.Fatal(err)
			}
			for _, c := range commands {
				key, err := c.sensorKey("ruling-house")
				if err != nil {
					t.Fatal(err)
				}
				if _, _, err := core.applyMissionSensorCommand(key, c.State, c.Restart, 1); err != nil {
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
		})
	}
}

func TestRulingHouseLocalTriggersAndFuturePopulationStaySceneScoped(t *testing.T) {
	for _, name := range []string{"", "foreign", "route-15", "route-4suffix", "refinery", "rocketyard", "route-0"} {
		if _, err := rulingHousePopulation("servitor-a", map[string]any{"scene": name}); err == nil {
			t.Fatal("foreign/absent scene acquired Grottos quota", name)
		}
	}
	for _, entry := range []struct {
		name   string
		family int
		index  int
	}{{"grottos", 29, 40}, {"kings-watch", 29, 47}} {
		commands := rulingHouseTriggers(map[string]any{"scene": entry.name}, true, true)
		found := false
		for _, command := range commands {
			key, err := command.sensorKey("ruling-house")
			if err != nil {
				t.Fatal(err)
			}
			if key.Key == rulingHouseMission && key.Index == entry.index && key.Variant == entry.family {
				found = true
			}
		}
		if !found {
			t.Fatal("missing original mission trigger", entry.name)
		}
	}
	for _, command := range rulingHouseTriggers(map[string]any{"scene": "refinery"}, true, true) {
		if command.Registry != rulingHouseRefinery {
			t.Fatal("Refinery projected a foreign mission trigger")
		}
	}
	commands, err := rulingHousePopulation("servitor-a", map[string]any{"scene": "grottos", "servitorACleared": true})
	if err != nil {
		t.Fatal(err)
	}
	if counts := *commands[0].State.(SquadSensorState).DesiredMemberCounts; len(counts) != 1 || counts[0] != 0 {
		t.Fatal("earned alias recreated Servitor", counts)
	}
}

func TestRulingHouseFailedWholeWriteRetainsExactPopulationRetry(t *testing.T) {
	rulingHouseRegisterForTest(t)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	d := rulingHouseDefinition()
	scene, err := destinationPackageScene(d.Catalog, 32)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: d.Catalog, Selection: rulingHouseSelection, Definition: d.Global, Role: SelectedAccountPrimaryStream}
	if err := d.Adapter.InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	connection := &storyPartialWriteConn{fail: true}
	activity := &activityInstance{kind: d.Kind}
	session := &Session{selectedCore: core, selectedCoreOwned: true, activity: activity, restorationSocket: 1, outbound: make(chan outboundBatch, 1), conn: connection, cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	activity.sockets[0] = session
	commands, err := rulingHousePopulation("barons", map[string]any{"scene": "kings-watch"})
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- activity.projectStoryCommands(ctx, "barons", commands) }()
	failed := nextStoryBatch(t, ctx, session)
	receipt := failed.messages[0].missionPublication
	if receipt == nil || receipt.written.Load() {
		t.Fatal("reserved demand became published")
	}
	if err := finishStoryBatch(session, failed); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := <-done; !errors.Is(err, io.ErrClosedPipe) || activity.storyApplied["barons"] {
		t.Fatal("partial write committed", err)
	}
	connection.fail = false
	go func() { done <- activity.projectStoryCommands(ctx, "barons", commands) }()
	retry := nextStoryBatch(t, ctx, session)
	if len(retry.messages) != len(failed.messages) {
		t.Fatal("retry changed packet count")
	}
	for i := range retry.messages {
		if retry.messages[i].context != failed.messages[i].context || !bytes.Equal(retry.messages[i].payload, failed.messages[i].payload) {
			t.Fatal("retry changed bytes/context", i)
		}
	}
	if err := finishStoryBatch(session, retry); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil || !receipt.written.Load() || !activity.storyApplied["barons"] {
		t.Fatal("whole retry did not commit", err)
	}
	if err := activity.projectStoryCommands(ctx, "barons", commands); err != nil || len(session.outbound) != 0 {
		t.Fatal("committed population duplicated", err)
	}
}
