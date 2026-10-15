package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestUnlockQuestSetupUsesIndependentNativeObjectiveFixture(t *testing.T) {
	raw, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261008-strike-inventory/director-quest-unlocks.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Entries []struct {
			RawKind uint16 `json:"raw_kind"`
			Hash    string `json:"objective_public_hash"`
			Target  int32  `json:"target"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	plainPolicies := 0
	for _, policy := range startingStates {
		if policy.Questline == nil && policy.PublicHash == 0 {
			plainPolicies++
		}
	}
	if len(fixture.Entries) != plainPolicies {
		t.Fatal("native unlock set differs")
	}
	for _, entry := range fixture.Entries {
		hash, err := strconv.ParseUint(entry.Hash, 16, 32)
		if err != nil || startingStates[entry.RawKind].Objective != uint32(hash) || entry.Target != 1 {
			t.Fatalf("native unlock mismatch: %+v", entry)
		}
		store, err := db.Open(t.Context(), filepath.Join(t.TempDir(), "setup.sqlite"), "tower-solo-gold")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { store.Close() })
		account, character, err := store.SelectedAccount(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		originalItems, err := store.ItemsForCharacter(t.Context(), character.ID)
		if err != nil {
			t.Fatal(err)
		}
		originalProfile := character.ProgressionJSON
		receipt, err := prepareQuest(t.Context(), store, account.ID, character.ID, entry.RawKind)
		if err != nil || !receipt.ItemGranted || !receipt.ProgressMade || receipt.Questline != nil {
			t.Fatalf("setup: %+v %v", receipt, err)
		}
		unchanged, err := store.Character(t.Context(), character.ID)
		if err != nil || unchanged.ProgressionJSON != originalProfile {
			t.Fatal("plain objective setup changed character progression", err)
		}
		states, err := store.ListQuestProgress(t.Context(), character.ID)
		if err != nil || len(states) != 1 || states[0].Values != [8]int32{} || states[0].ObjectivesComplete {
			t.Fatalf("incomplete state: %+v %v", states, err)
		}
		for _, item := range originalItems {
			preserved, err := store.ItemByRuntimeKey(t.Context(), item.RuntimeKeyHex)
			if err != nil || !reflect.DeepEqual(preserved, item) {
				t.Fatalf("existing item changed: %s %v", item.RuntimeKeyHex, err)
			}
		}
		again, err := prepareQuest(t.Context(), store, account.ID, character.ID, entry.RawKind)
		if err != nil || again.ItemGranted || again.ProgressMade || again.RuntimeKey != receipt.RuntimeKey {
			t.Fatalf("idempotent setup: %+v %v", again, err)
		}
		for _, negative := range []struct {
			account string
			kind    uint16
		}{{"foreign-account", entry.RawKind}, {account.ID, 39032}} {
			if _, err := prepareQuest(t.Context(), store, negative.account, character.ID, negative.kind); err == nil {
				t.Fatalf("accepted unsupported setup: %+v", negative)
			}
		}
		if _, _, err := store.ApplyQuestProgress(t.Context(), db.QuestProgressMutation{
			CharacterID: character.ID, RuntimeKeyHex: receipt.RuntimeKey, EventID: "independent-earned-objective", Mode: "set",
			Objectives: []db.QuestObjectiveChange{{Hash: uint32(hash), Value: 1}},
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := prepareQuest(t.Context(), store, account.ID, character.ID, entry.RawKind); err == nil {
			t.Fatal("setup reset already-earned progress")
		}
	}
}

func TestStoryQuestSetupUsesIndependentInstalledBindings(t *testing.T) {
	for _, path := range []string{
		"../../../testdata/research/ps3/analysis/20261012-eye-gate-lord-quest-declarations/binding.json",
		"../../../testdata/research/ps3/analysis/20261012-enemy-my-enemy-quest-declarations/binding.json",
		"../../../testdata/research/ps3/analysis/20261013-promethean-code-quest-declarations/binding.json",
		"../../../testdata/research/ps3/analysis/20261013-last-rites-quest-declarations/binding.json",
		"../../../testdata/research/ps3/analysis/20261013-regicide270-quest-declarations/binding.json",
		"../../../testdata/research/ps3/analysis/20261013-a-kell-rising-quest-declarations/binding.json",
		"../../../testdata/research/ps3/analysis/20261013-silent-fang-quest-declarations/central-test-binding.json",
		"../../../testdata/research/ps3/analysis/20261013-ruling-house-quest-declarations/binding.json",
		"../../../testdata/research/ps3/analysis/20261013-queens-ransom-quest-declarations/central-test-binding.json",
		"../../../testdata/research/ps3/analysis/20261013-wolves-gambit220-quest-declarations/binding.json",
		"../../../testdata/research/ps3/analysis/20261013-black-garden-quest-declarations/binding.json",
		"../../../testdata/research/ps3/analysis/20261013-lost-light-quest-declarations/binding.json",
		"../../../testdata/research/ps3/analysis/20261012-chamber-night-quest-declarations/binding.json",
		"../../../testdata/research/ps3/analysis/20261011-sword-crota-quest-declarations/binding.json",
		"../../../testdata/research/ps3/analysis/20261011-dreadnaught-quest-initializer-declarations/quest-binding.json",
		"../../../testdata/research/ps3/analysis/20261010-coming-war-source/quest-binding.json",
		"../../../testdata/research/ps3/analysis/20261010-story-rollout-inventory/caydes-stash-quest-binding.json",
		"../../../testdata/research/ps3/analysis/20261010-story-rollout-inventory/dark-beyond-quest-binding.json",
		"../../../testdata/research/ps3/analysis/20261010-story-rollout-inventory/worlds-grave-quest-binding.json",
	} {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var fixture struct {
			Step struct {
				Kind       uint16 `json:"raw_kind"`
				PublicHash uint32 `json:"public_hash"`
				Objectives []struct {
					Hash   uint32 `json:"hash"`
					Target int32  `json:"target"`
				} `json:"objectives"`
			} `json:"quest_step"`
		}
		if err := json.Unmarshal(raw, &fixture); err != nil {
			t.Fatal(err)
		}
		step := fixture.Step
		policy, supported := startingStates[step.Kind]
		if !supported || len(step.Objectives) != 1 || step.Objectives[0].Target != 1 ||
			policy.Objective != step.Objectives[0].Hash || policy.PublicHash != step.PublicHash || policy.Questline != nil {
			t.Fatal("story setup differs from independently retained item/objective binding")
		}
		for _, existing := range []bool{false, true} {
			t.Run(strconv.Itoa(int(step.Kind))+"/existing="+strconv.FormatBool(existing), func(t *testing.T) {
				store, err := db.Open(t.Context(), filepath.Join(t.TempDir(), "setup.sqlite"), "tower-solo-gold")
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { store.Close() })
				account, character, err := store.SelectedAccount(t.Context())
				if err != nil {
					t.Fatal(err)
				}
				itemDefinition, ok := investment.APIItemByRawKind(step.Kind)
				if !ok || itemDefinition.Hash != step.PublicHash {
					t.Fatal("story fixture does not match the item catalog")
				}
				grant := db.GrantItemInput{
					OwnerAccountID: account.ID, CharacterID: character.ID, PublicHash: int64(step.PublicHash),
					RawBAPKind: int(step.Kind), Name: itemDefinition.Name, Bucket: "quest", Container: "inventory", StackCount: 1,
				}
				if existing {
					if _, err := store.GrantItem(t.Context(), grant); err != nil {
						t.Fatal(err)
					}
				}
				originalItems, err := store.ItemsForCharacter(t.Context(), character.ID)
				if err != nil {
					t.Fatal(err)
				}
				receipt, err := prepareQuest(t.Context(), store, account.ID, character.ID, step.Kind)
				if err != nil || receipt.ItemGranted == existing || !receipt.ProgressMade || receipt.Questline != nil {
					t.Fatalf("setup: %+v %v", receipt, err)
				}
				states, err := store.ListQuestProgress(t.Context(), character.ID)
				if err != nil || len(states) != 1 || states[0].Values != [8]int32{} || states[0].ObjectivesComplete {
					t.Fatalf("setup supplied earned progress: %+v %v", states, err)
				}
				unchanged, err := store.Character(t.Context(), character.ID)
				if err != nil || unchanged.ProgressionJSON != character.ProgressionJSON {
					t.Fatal("story setup changed character progression", err)
				}
				for _, item := range originalItems {
					preserved, err := store.ItemByRuntimeKey(t.Context(), item.RuntimeKeyHex)
					if err != nil || !reflect.DeepEqual(preserved, item) {
						t.Fatal("story setup changed an existing item", err)
					}
				}
				again, err := prepareQuest(t.Context(), store, account.ID, character.ID, step.Kind)
				if err != nil || again.ItemGranted || again.ProgressMade || again.RuntimeKey != receipt.RuntimeKey {
					t.Fatal("story setup was not idempotent", err)
				}
				if _, err := prepareQuest(t.Context(), store, "foreign-account", character.ID, step.Kind); err == nil {
					t.Fatal("story setup accepted a foreign owner")
				}
				if existing {
					// Two still-incomplete owned items must fail before any state reset.
					if _, err := store.GrantItem(t.Context(), grant); err != nil {
						t.Fatal(err)
					}
					if _, err := prepareQuest(t.Context(), store, account.ID, character.ID, step.Kind); err == nil {
						t.Fatal("story setup accepted ambiguous owned items")
					}
				} else {
					if _, _, err := store.ApplyQuestProgress(t.Context(), db.QuestProgressMutation{
						CharacterID: character.ID, RuntimeKeyHex: receipt.RuntimeKey, EventID: "independent-earned-story-objective", Mode: "set",
						Objectives: []db.QuestObjectiveChange{{Hash: step.Objectives[0].Hash, Value: 1}},
					}); err != nil {
						t.Fatal(err)
					}
					if _, err := prepareQuest(t.Context(), store, account.ID, character.ID, step.Kind); err == nil {
						t.Fatal("story setup reset an earned objective")
					}
				}
			})
		}
	}
}
