package bap

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// The fixture is independently exported from the installed package and public
// manifest. Test the live registration table rather than a local factory map.
func TestFallenSaberRegisteredAliasesMatchInstalledManifest(t *testing.T) {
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
	sleeperCredit, ok := investment.StrikeQuestCreditByName("saber.sleeper")
	if !ok {
		t.Fatal("Sleeper objective policy is missing")
	}
	verified := map[int16]bool{}
	for _, row := range fixture.Rows {
		switch row.Node {
		case 72, 280, 285, 286, 287, 319:
		default:
			continue
		}
		if verified[row.Node] {
			t.Fatalf("fixture repeats SABER node %d", row.Node)
		}
		verified[row.Node] = true
		t.Run(fmt.Sprint(row.Node), func(t *testing.T) {
			selection := DirectorSelection{ActivityHash: parseHash(row.Hash), ActivityType: parseHash(row.Category)}
			installed := installedStrikeActivities[row.Node]
			if installed.Selection != selection || installed.Scenario != parseHash(row.Scenario) {
				t.Fatal("installed alias disagrees with independent package/manifest identity")
			}
			definition, registered := activityDefinitions[selection]
			if !registered || definition.Kind != "fallen-saber" || definition.Catalog != "fallen-saber" ||
				definition.Adapter == nil || definition.Adapter.Definition == nil || !definition.StoryProtocol || !definition.Completes {
				t.Fatal("installed SABER alias has no registered mission")
			}
			if definition.Global.ActivityIndex != row.Node || definition.Global.ActivityIdentifier != row.Identifier ||
				definition.EntryUnknown48 != parseHash(row.Entry) || definition.MissionLevel != row.Level {
				t.Fatal("registered admission lost the exact manifest descriptor or level")
			}
			if definition.Destination != "cosmodrome" || definition.WorldCatalog != "patrol_world" ||
				definition.Global.InitialInsertion != 88 || definition.Global.InitialSpawnHash != EmptyDefinitionHash {
				t.Fatal("registered SABER alias lost its initial scene")
			}
			if got, want := strikeMatchmakingAllowed(selection), row.Node != 72; got != want {
				t.Fatalf("SABER matchmaking=%v, want %v", got, want)
			}
			if definition.Checkpoints == nil || definition.Checkpoints.Roster != checkpointAdmittedRoster {
				t.Fatal("SABER checkpoint recovery lost its admitted membership guard")
			}
			heroicKind, heroic := investment.HeroicStrikeActivity(selection.ActivityHash)
			if heroic != (row.Node == 319) || heroic && heroicKind != "fallen-saber" {
				t.Fatal("weekly Heroic policy borrowed another SABER alias")
			}
			nightfallKind, nightfall := investment.NightfallStrikeActivity(selection.ActivityHash)
			if nightfall != (row.Node == 72) || nightfall && nightfallKind != "fallen-saber" {
				t.Fatal("weekly Nightfall policy borrowed another SABER alias")
			}
			if sleeperCredit.AllowsActivity(definition.Kind, selection.ActivityHash) != (row.Node == 286) {
				t.Fatal("Sleeper objective policy borrowed another SABER alias")
			}
			sleeperCapability := false
			for _, command := range definition.Adapter.Definition().Commands {
				if command.Type != "strike.quest.credit" {
					continue
				}
				for _, name := range command.Names {
					if name == "saber.sleeper" {
						sleeperCapability = true
					}
				}
			}
			if sleeperCapability != (row.Node == 286) {
				t.Fatal("registered mission uses the wrong Sleeper quest factory")
			}
			session := &Session{id: fmt.Sprintf("registered-saber-%d", row.Node)}
			if err := session.selectMissionInstance(t.Context(), true, 1, selection); err != nil {
				t.Fatal(err)
			}
			instance := session.missionInstance()
			completion, ok := instance.completionPolicy()
			if !ok || completion.activity != uint16(row.Node) || completion.statusValue != uint32(row.Level) ||
				instance.game.Snapshot().ActivityHash != selection.ActivityHash {
				t.Fatal("registered launch lost its exact completion identity")
			}
		})
	}
	if len(verified) != 6 {
		t.Fatalf("fixture contains %d SABER aliases, want all six installed entries", len(verified))
	}
}
