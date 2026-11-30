package bap

import (
	"encoding/json"

	"os"

	"strconv"
	"testing"
)

func TestDreadPatrolSelectionRetainsInstalledQuestCategory(t *testing.T) {
	t.Parallel()
	blob, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261010-story-rollout-inventory/inventory.json")
	if err != nil {
		t.Fatal(err)
	}
	var inventory struct {
		Rows []struct {
			Node       int    `json:"node_index"`
			Hash       string `json:"activity_hash"`
			Type       string `json:"activity_type_hash"`
			Identifier string `json:"authored_identifier"`
		}
	}
	if err := json.Unmarshal(blob, &inventory); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, row := range inventory.Rows {
		if row.Node != 234 {
			continue
		}
		found = true
		hash, _ := strconv.ParseUint(row.Hash, 16, 32)
		category, _ := strconv.ParseUint(row.Type, 16, 32)
		definition := dreadPatrolDefinition()
		if dreadPatrolSelection != (DirectorSelection{ActivityHash: uint32(hash), ActivityType: uint32(category)}) ||
			definition.Global.ActivityIndex != 234 || definition.Global.ActivityIdentifier != row.Identifier ||
			!definition.Completes || definition.Adapter == nil || !definition.StoryProtocol {
			t.Fatal("normal installed quest activity registration")
		}
		registered, ok := activityDefinitions[dreadPatrolSelection]
		if !ok || registered.Kind != "dread-patrol" {
			t.Fatal("ordinary selection is not registered")
		}
		global, err := activityGlobalDefinition(dreadPatrolSelection)
		if err != nil || !global.HasGameplayStatistics || !global.GameplayClockInitiallyPaused {
			t.Fatal("Quest category lost the authored gameplay startup clock boundary", err)
		}
		if _, ok := activityCompletionPolicy(dreadPatrolSelection, registered); !ok {
			t.Fatal("ordinary activity completion has no installed history binding")
		}
	}
	if !found {
		t.Fatal("missing installed activity234")
	}
}
