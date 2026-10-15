package investment

import (
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

func TestChaliceCreditMatchesIndependentInstalledObjectiveAndAliases(t *testing.T) {
	blob, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261009-chalice-quest-credit/binding.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Installed struct {
			Step struct {
				Kind      uint16 `json:"raw_kind"`
				Objective string `json:"objective_public_hash"`
				Target    int32  `json:"target"`
			} `json:"step"`
			Aliases []struct {
				Hash string `json:"activity_hash"`
			} `json:"aliases"`
		} `json:"installed_package"`
		Manifest struct {
			Item struct {
				Objectives []uint32 `json:"objective_hashes"`
				Complete   bool     `json:"needs_full_completion"`
			} `json:"item"`
			Objective struct {
				Hash   uint32 `json:"hash"`
				Target int32  `json:"target"`
			} `json:"objective"`
		} `json:"official_manifest"`
	}
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	step := fixture.Installed.Step
	hash, err := strconv.ParseUint(step.Objective, 16, 32)
	if err != nil {
		t.Fatal(err)
	}
	credit, ok := StrikeQuestCreditByName("chalice.complete")
	quest, defined := QuestByRawKind(step.Kind)
	if !ok || !defined || credit.RawKind != step.Kind || !credit.RequiresCompletion ||
		len(credit.Objectives) != 1 || credit.Objectives[0] != uint32(hash) ||
		len(quest.Objectives) != 1 || quest.Objectives[0].Hash != uint32(hash) || quest.Objectives[0].Target != step.Target {
		t.Fatal("credit or quest catalog disagrees with the installed objective", credit, quest)
	}
	if !fixture.Manifest.Item.Complete || len(fixture.Manifest.Item.Objectives) != 1 ||
		fixture.Manifest.Item.Objectives[0] != uint32(hash) || fixture.Manifest.Objective.Hash != uint32(hash) ||
		fixture.Manifest.Objective.Target != step.Target {
		t.Fatal("official public objective disagrees with installed item")
	}
	seen := map[uint32]bool{}
	for _, alias := range fixture.Installed.Aliases {
		value, err := strconv.ParseUint(alias.Hash, 16, 32)
		if err != nil {
			t.Fatal(err)
		}
		hash := uint32(value)
		if seen[hash] || !credit.AllowsActivity("blighted-chalice", hash) || credit.AllowsActivity("summoning-pits", hash) {
			t.Fatal("alias borrowed a different activity or was not uniquely bound", alias)
		}
		seen[hash] = true
	}
	if len(seen) != 4 || len(credit.ActivityHashes) != len(seen) || credit.AllowsActivity("blighted-chalice", 0) {
		t.Fatal("credit must cover only the four installed Chalice aliases")
	}
}
