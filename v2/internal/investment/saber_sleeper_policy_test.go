package investment

import (
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

func TestSleeperCreditMatchesIndependentDirectorObjectiveJoin(t *testing.T) {
	blob, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261008-strike-inventory/saber-sleeper-quest-binding.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		DirectorGroup struct {
			Group struct {
				Activities []struct {
					Node int `json:"node_index"`
				} `json:"activities"`
				States []struct {
					Expression []struct {
						RuntimeFlag int `json:"runtime_flag"`
						Objectives  []struct {
							Index int    `json:"definition_index"`
							Hash  string `json:"public_hash"`
						} `json:"incomplete_objectives"`
					} `json:"expression"`
				} `json:"states"`
			} `json:"group"`
		} `json:"director_group"`
		PackageRows []struct {
			RawKind    uint16 `json:"raw_kind"`
			Objectives []struct {
				Index int    `json:"index"`
				Hash  uint32 `json:"hash"`
			} `json:"objectives"`
		} `json:"package_rows"`
	}
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	group := fixture.DirectorGroup.Group
	if len(group.Activities) != 1 || group.Activities[0].Node != 286 {
		t.Fatal("fixture does not independently bind the quest Director node")
	}
	definitionIndex, objectiveHash, joins := -1, uint32(0), 0
	for _, state := range group.States {
		for _, expression := range state.Expression {
			if expression.RuntimeFlag != 0x0e14 {
				continue
			}
			if len(expression.Objectives) != 1 {
				t.Fatal("quest-specific Director flag is not a unique objective join")
			}
			objective := expression.Objectives[0]
			hash, err := strconv.ParseUint(objective.Hash, 16, 32)
			if err != nil {
				t.Fatal(err)
			}
			definitionIndex, objectiveHash = objective.Index, uint32(hash)
			joins++
		}
	}
	if joins != 1 {
		t.Fatal("fixture lost its quest-specific Director predicate")
	}
	var rawKind uint16
	for _, row := range fixture.PackageRows {
		for _, objective := range row.Objectives {
			if objective.Index == definitionIndex && objective.Hash == objectiveHash {
				if rawKind != 0 {
					t.Fatal("objective maps to more than one item step")
				}
				rawKind = row.RawKind
			}
		}
	}
	credit, ok := StrikeQuestCreditByName("saber.sleeper")
	if !ok || rawKind == 0 || credit.RawKind != rawKind || len(credit.Objectives) != 1 ||
		credit.Objectives[0] != objectiveHash || !credit.RequiresCompletion {
		t.Fatalf("policy disagrees with independent package join: %+v, kind=%d objective=%d", credit, rawKind, objectiveHash)
	}
	if !credit.AllowsActivity("fallen-saber", 0x31a01db8) ||
		credit.AllowsActivity("fallen-saber", 0x020bca3c) ||
		credit.AllowsActivity("will-of-crota", 0x31a01db8) {
		t.Fatal("Sleeper policy does not require the exact quest activity")
	}
}
