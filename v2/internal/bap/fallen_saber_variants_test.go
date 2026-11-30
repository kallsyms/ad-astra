package bap

import (
	"encoding/json"
	"fmt"
	"strconv"
	"testing"
	"time"
)

func TestFallenSaberSameScenarioFactoriesRetainInstalledIdentity(t *testing.T) {
	// Exact installed identities and independently corroborated manifest levels
	// are recorded in activity-matrix.json. Quest286 has separate Sleeper credit
	// requirements and remains outside these same-scenario aliases.
	for _, trial := range []struct {
		node  int16
		level uint8
	}{{72, 42}, {280, 36}, {285, 36}, {287, 40}, {319, 41}} {
		t.Run(fmt.Sprint(trial.node), func(t *testing.T) {
			installed := installedStrikeActivities[trial.node]
			definitions := map[DirectorSelection]activityDefinition{}
			if err := registerInstalledStrike(definitions, trial.node, fallenSaberDefinitionFor(trial.node, trial.level)); err != nil {
				t.Fatal(err)
			}
			definition := definitions[installed.Selection]
			previous, existed := activityDefinitions[installed.Selection]
			activityDefinitions[installed.Selection] = definition
			t.Cleanup(func() {
				if existed {
					activityDefinitions[installed.Selection] = previous
				} else {
					delete(activityDefinitions, installed.Selection)
				}
			})
			session := &Session{id: "saber-variant"}
			if err := session.selectMissionInstance(t.Context(), true, 1, installed.Selection); err != nil {
				t.Fatal(err)
			}
			instance := session.missionInstance()
			completion, ok := instance.completionPolicy()
			if !ok || completion.activity != uint16(trial.node) || completion.statusValue != uint32(trial.level) ||
				instance.game.Snapshot().ActivityHash != installed.Selection.ActivityHash {
				t.Fatal("variant lost its installed launch or completion identity")
			}
			for _, checkpoint := range []string{"warsat", "bunker", "arena"} {
				core := &selectedAccountCore{Catalog: definition.Catalog, Selection: installed.Selection,
					Role: SelectedAccountPrimaryStream, Definition: definition.Global}
				if err := definition.Checkpoints.Reset(core, checkpoint); err != nil {
					t.Fatalf("%s reset: %v", checkpoint, err)
				}
				if core.Selection != installed.Selection || core.Definition.ActivityIndex != trial.node {
					t.Fatalf("%s reset changed launch identity", checkpoint)
				}
				if _, err := definition.Checkpoints.Generate(checkpoint); err != nil {
					t.Fatalf("%s generation: %v", checkpoint, err)
				}
			}
		})
	}
}

func TestFallenSaberSleeperFactoryRetainsQuestSelection(t *testing.T) {
	definition := fallenSaberSleeperQuestDefinition()
	installed := installedStrikeActivities[286]
	if definition.MissionLevel != 42 {
		t.Fatal("Sleeper strike lost its installed level")
	}
	definitions := map[DirectorSelection]activityDefinition{}
	if err := registerInstalledStrike(definitions, 286, definition); err != nil {
		t.Fatal(err)
	}
	definition = definitions[installed.Selection]
	for _, checkpoint := range []string{"warsat", "bunker", "arena"} {
		core := &selectedAccountCore{Catalog: definition.Catalog, Selection: installed.Selection,
			Role: SelectedAccountPrimaryStream, Definition: definition.Global}
		if err := definition.Checkpoints.Reset(core, checkpoint); err != nil {
			t.Fatal(err)
		}
		if core.Selection != installed.Selection || core.Definition.ActivityIndex != 286 {
			t.Fatalf("%s checkpoint lost the Sleeper activity identity", checkpoint)
		}
		if _, err := definition.Checkpoints.Generate(checkpoint); err != nil {
			t.Fatal(err)
		}
	}
}

func TestEarthStrikeGlobalsMatchAuthoredChecksums(t *testing.T) {
	for _, trial := range []struct {
		catalog    string
		definition activityDefinition
	}{{"will-of-crota", willOfCrotaDefinition()}, {"fallen-saber", fallenSaberDefinition()}} {
		t.Run(trial.catalog, func(t *testing.T) {
			blob, err := readEmbeddedContentJSON(sensorCatalogFiles, "content/"+trial.catalog+"_sensor_catalog.json.gz")
			if err != nil {
				t.Fatal(err)
			}
			var catalog struct {
				Provenance struct {
					Primary string `json:"primary_checksum"`
					World   string `json:"world_checksum"`
				} `json:"provenance"`
			}
			if err := json.Unmarshal(blob, &catalog); err != nil {
				t.Fatal(err)
			}
			for _, stream := range []struct {
				role     SelectedAccountStreamRole
				checksum string
			}{{SelectedAccountPrimaryStream, catalog.Provenance.Primary},
				{SelectedAccountCurrentWorldStream, catalog.Provenance.World}} {
				expected, err := strconv.ParseUint(stream.checksum, 16, 32)
				if err != nil {
					t.Fatal(err)
				}
				state, err := trial.definition.Global.State(ActivityGlobalInputs{
					Role: stream.role, InstanceTime: time.Unix(1, 0),
				})
				if err != nil {
					t.Fatal(err)
				}
				if state.ResourceChecksum != uint32(expected) {
					t.Errorf("role %d checksum %08x differs from authored %08x", stream.role, state.ResourceChecksum, expected)
				}
			}
		})
	}
}
