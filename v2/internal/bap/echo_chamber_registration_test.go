package bap

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestEchoChamberRegisteredAliasesMatchInstalledManifest(t *testing.T) {
	data, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261008-strike-inventory/activity-matrix.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Rows []struct {
			Node       int16  `json:"node_index"`
			Hash       string `json:"activity_hash"`
			Category   string `json:"activity_type_hash"`
			Identifier string `json:"authored_identifier"`
			Scenario   string `json:"scenario_tag"`
			Level      uint8  `json:"manifest_level"`
			Entry      string `json:"descriptor_category_hash"`
		} `json:"rows"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	data, err = readEmbeddedContentJSON(sensorCatalogFiles, "content/echo-chamber_sensor_catalog.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	var catalog struct {
		Provenance struct {
			Primary string `json:"primary_checksum"`
			World   string `json:"world_checksum"`
		} `json:"provenance"`
	}
	if err := json.Unmarshal(data, &catalog); err != nil {
		t.Fatal(err)
	}
	parseHash := func(value string) uint32 {
		t.Helper()
		hash, err := strconv.ParseUint(value, 16, 32)
		if err != nil {
			t.Fatal(err)
		}
		return uint32(hash)
	}
	verified := map[int16]bool{}
	for _, row := range fixture.Rows {
		switch row.Node {
		case 89, 283, 294, 322:
		default:
			continue
		}
		if verified[row.Node] {
			t.Fatalf("fixture repeats Echo node %d", row.Node)
		}
		verified[row.Node] = true
		t.Run(fmt.Sprint(row.Node), func(t *testing.T) {
			selection := DirectorSelection{ActivityHash: parseHash(row.Hash), ActivityType: parseHash(row.Category)}
			installed := installedStrikeActivities[row.Node]
			if installed.Selection != selection || installed.Scenario != parseHash(row.Scenario) {
				t.Fatal("installed alias disagrees with independent package/manifest identity")
			}
			definition, registered := activityDefinitions[selection]
			if !registered || definition.Kind != "echo-chamber" || definition.Catalog != "echo-chamber" ||
				definition.Adapter == nil || definition.Adapter.Definition == nil || !definition.StoryProtocol || !definition.Completes {
				t.Fatal("installed Echo alias has no registered mission")
			}
			if definition.Global.ActivityIndex != row.Node || definition.Global.ActivityIdentifier != row.Identifier ||
				definition.EntryUnknown48 != parseHash(row.Entry) || definition.MissionLevel != row.Level {
				t.Fatal("registered admission lost the exact manifest descriptor or level")
			}
			if definition.Destination != "venus" || definition.WorldCatalog != "venus_world" ||
				definition.Global.InitialInsertion != 224 || definition.Global.InitialSpawnHash != EmptyDefinitionHash {
				t.Fatal("registered Echo alias lost its initial scene")
			}
			if got, want := strikeMatchmakingAllowed(selection), row.Node != 89; got != want {
				t.Fatalf("Echo matchmaking=%v, want %v", got, want)
			}
			if definition.Checkpoints == nil || definition.Checkpoints.Roster != checkpointAdmittedRoster {
				t.Fatal("Echo checkpoint recovery lost its admitted membership guard")
			}
			for _, stream := range []struct {
				role     SelectedAccountStreamRole
				checksum string
			}{{SelectedAccountPrimaryStream, catalog.Provenance.Primary},
				{SelectedAccountCurrentWorldStream, catalog.Provenance.World}} {
				state, err := definition.Global.State(ActivityGlobalInputs{Role: stream.role, InstanceTime: time.Unix(1, 0)})
				if err != nil {
					t.Fatal(err)
				}
				if state.ResourceChecksum != parseHash(stream.checksum) {
					t.Fatalf("role %d checksum differs from independent package export", stream.role)
				}
			}
			heroicKind, heroic := investment.HeroicStrikeActivity(selection.ActivityHash)
			if heroic != (row.Node == 322) || heroic && heroicKind != "echo-chamber" {
				t.Fatal("weekly Heroic policy borrowed another Echo alias")
			}
			nightfallKind, nightfall := investment.NightfallStrikeActivity(selection.ActivityHash)
			if nightfall != (row.Node == 89) || nightfall && nightfallKind != "echo-chamber" {
				t.Fatal("weekly Nightfall policy borrowed another Echo alias")
			}
			session := &Session{id: fmt.Sprintf("registered-echo-%d", row.Node)}
			if err := session.selectMissionInstance(t.Context(), true, 1, selection); err != nil {
				t.Fatal(err)
			}
			instance := session.missionInstance()
			completion, ok := instance.completionPolicy()
			if !ok || completion.activity != uint16(row.Node) || completion.statusValue != uint32(row.Level) ||
				instance.game.Snapshot().ActivityHash != selection.ActivityHash {
				t.Fatal("registered launch lost its exact completion identity")
			}
			for _, checkpoint := range []string{"campus", "steps", "tracker"} {
				core := &selectedAccountCore{Catalog: definition.Catalog, Selection: selection,
					Role: SelectedAccountPrimaryStream, Definition: definition.Global}
				if err := definition.Checkpoints.Reset(core, checkpoint); err != nil {
					t.Fatalf("%s reset: %v", checkpoint, err)
				}
				if core.Selection != selection || core.Definition.ActivityIndex != row.Node {
					t.Fatalf("%s reset changed launch identity", checkpoint)
				}
				if _, err := definition.Checkpoints.Generate(checkpoint); err != nil {
					t.Fatalf("%s generation: %v", checkpoint, err)
				}
			}
		})
	}
	if len(verified) != 4 {
		t.Fatalf("fixture contains %d Echo aliases, want all four installed entries", len(verified))
	}
}
