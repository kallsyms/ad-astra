package investment

import (
	"encoding/json"
	"os"
	"testing"
)

func TestMainStoryCreditsMatchIndependentExistingQuestObjectives(t *testing.T) {
	for _, test := range []struct {
		Name, Activity, Fixture string
		Hash                    uint32
		Kind                    uint16
		Selector                int
	}{
		{"scourge-of-winter.complete", "scourge-of-winter", "20261011-scourge-winter-quest-declarations/binding.json", 0xcaa57e4f, 39114, 895},
		{"sword-crota.complete", "sword-crota", "20261011-sword-crota-quest-declarations/binding.json", 0xdd37b121, 39081, 859},
		{"the-dreadnaught.complete", "the-dreadnaught", "20261011-dreadnaught-quest-initializer-declarations/quest-binding.json", 0xbe2a2b4d, 38916, 672},
		{"worlds-grave.complete", "worlds-grave", "20261010-story-rollout-inventory/worlds-grave-quest-binding.json", 0xdd37b126, 39107, 886},
		{"dark-beyond.complete", "dark-beyond", "20261010-story-rollout-inventory/dark-beyond-quest-binding.json", 0xdd37b124, 39105, 884},
		{"coming-war.complete", "coming-war", "20261010-coming-war-source/quest-binding.json", 0x8c78c021, 38913, 669},
		{"cayde-stash.complete", "cayde-stash", "20261010-story-rollout-inventory/caydes-stash-quest-binding.json", 0xf3a68342, 38915, 671},
		{"a-strangers-call.complete", "a-strangers-call", "20261010-story-rollout-inventory/a-strangers-call-quest-binding.json", 0xcaa57e48, 39132, 913},
	} {
		t.Run(test.Activity, func(t *testing.T) {
			blob, err := os.ReadFile("../../../captures/ps3/analysis/" + test.Fixture)
			if err != nil {
				t.Fatal(err)
			}
			var fixture struct {
				Quest struct {
					Kind       uint16 `json:"raw_kind"`
					Public     uint32 `json:"public_hash"`
					Objectives []struct {
						Hash     uint32
						Target   int32
						Selector int
					}
				} `json:"quest_step"`
			}
			if err := json.Unmarshal(blob, &fixture); err != nil {
				t.Fatal(err)
			}
			credit, ok := StrikeQuestCreditByName(test.Name)
			quest, defined := QuestByRawKind(test.Kind)
			if !ok || !defined || fixture.Quest.Kind != test.Kind || quest.RawKind != fixture.Quest.Kind || quest.PublicHash != fixture.Quest.Public ||
				len(fixture.Quest.Objectives) != 1 || len(quest.Objectives) != 1 || len(credit.Objectives) != 1 || !credit.RequiresCompletion {
				t.Fatal("completion credit lost installed quest fence", credit, quest)
			}
			objective := fixture.Quest.Objectives[0]
			if credit.RawKind != test.Kind || credit.Objectives[0] != objective.Hash || quest.Objectives[0].Hash != objective.Hash || quest.Objectives[0].Target != objective.Target || objective.Target != 1 || objective.Selector != test.Selector {
				t.Fatal("completion objective disagrees with independent binding")
			}
			if len(credit.ActivityHashes) != 1 || !credit.AllowsActivity(test.Activity, test.Hash) || credit.AllowsActivity(test.Activity, 0) || credit.AllowsActivity("foreign", test.Hash) {
				t.Fatal("credit admitted foreign activity or difficulty")
			}
		})
	}
}
