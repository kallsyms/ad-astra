package bap

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Read the independently exported manifest rows, rather than borrowing the
// registration table's expected hashes, levels or descriptor category.
func TestBlightedChaliceRegisteredAliasesMatchInstalledManifest(t *testing.T) {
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
	parseHash := func(value string) uint32 {
		t.Helper()
		hash, err := strconv.ParseUint(value, 16, 32)
		if err != nil {
			t.Fatal(err)
		}
		return uint32(hash)
	}
	credit, ok := investment.StrikeQuestCreditByName("chalice.complete")
	if !ok {
		t.Fatal("At the Gates completion policy is missing")
	}
	verified := 0
	for _, row := range fixture.Rows {
		if row.Node != 87 && row.Node != 327 && row.Node != 335 && row.Node != 336 {
			continue
		}
		verified++
		t.Run(fmt.Sprint(row.Node), func(t *testing.T) {
			selection := DirectorSelection{ActivityHash: parseHash(row.Hash), ActivityType: parseHash(row.Category)}
			installed := installedStrikeActivities[row.Node]
			if installed.Selection != selection || installed.Scenario != parseHash(row.Scenario) {
				t.Fatal("installed alias disagrees with independent package/manifest identity")
			}
			definition, registered := activityDefinitions[selection]
			if !registered || definition.Kind != "blighted-chalice" || definition.Catalog != "blighted-chalice" ||
				definition.Mission == nil || definition.Mission.Definition == nil || !definition.StoryProtocol || !definition.Completes {
				t.Fatal("installed Chalice alias has no registered mission")
			}
			if definition.Global.ActivityIndex != row.Node || definition.Global.ActivityIdentifier != row.Identifier ||
				definition.EntryUnknown48 != parseHash(row.Entry) || definition.MissionLevel != row.Level {
				t.Fatal("registered admission lost the exact manifest descriptor or level")
			}
			if definition.Destination != "moon" || definition.WorldCatalog != "moon_world" ||
				definition.Global.InitialInsertion != 112 || definition.Global.InitialSpawnHash != 0xa842d7ab {
				t.Fatal("registered Chalice alias lost its authored initial scene")
			}
			if got, want := strikeMatchmakingAllowed(selection), row.Node != 87; got != want {
				t.Fatalf("installed Chalice alias matchmaking=%v, want%v", got, want)
			}
			if definition.Checkpoints == nil || definition.Checkpoints.Roster != checkpointAdmittedRoster {
				t.Fatal("Chalice checkpoint recovery lost its admitted membership guard")
			}
			if !credit.AllowsActivity(definition.Kind, selection.ActivityHash) {
				t.Fatal("registered alias is missing the installed At the Gates completion binding")
			}
			capabilities := 0
			for _, command := range definition.Mission.Definition().Commands {
				for _, name := range command.Names {
					if command.Type == "strike.quest.credit" && name == "chalice.complete" {
						capabilities++
					}
				}
			}
			if capabilities != 1 {
				t.Fatal("registered mission must publish exactly one At the Gates credit capability")
			}
			kind, heroic := investment.HeroicStrikeActivity(selection.ActivityHash)
			if heroic != (row.Node == 327) || heroic && kind != "blighted-chalice" {
				t.Fatal("weekly Heroic reward policy borrowed another Chalice alias")
			}
		})
	}
	if verified != 4 {
		t.Fatalf("fixture contains %d Chalice aliases, want all four installed entries", verified)
	}
}
