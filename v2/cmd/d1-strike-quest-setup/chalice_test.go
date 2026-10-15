package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestChaliceStartingStateMatchesIndependentInstalledBinding(t *testing.T) {
	raw, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261009-chalice-director-binding/binding.json")
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "e16c1da4ddd151722af6368cfb86426387bdaa934e1253c064af484035cc2800" {
		t.Fatal("independent installed binding changed")
	}
	var fixture struct {
		Questline struct {
			Steps []struct {
				Order      int32  `json:"order"`
				RawKind    uint16 `json:"raw_kind"`
				PublicHash string `json:"public_hash"`
			} `json:"steps"`
			Source struct {
				Slot int `json:"source_slot"`
			} `json:"native_value_source"`
		} `json:"questline"`
		Step struct {
			RawKind   uint16 `json:"raw_kind"`
			Objective string `json:"objective_public_hash"`
			Target    int32  `json:"target"`
		} `json:"blighted_chalice_step"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	policy, ok := startingStates[fixture.Step.RawKind]
	objective, err := strconv.ParseUint(fixture.Step.Objective, 16, 32)
	if !ok || err != nil || policy.Objective != uint32(objective) || fixture.Step.Target != 1 ||
		policy.Questline == nil || policy.Questline.NativeValueSlot != fixture.Questline.Source.Slot {
		t.Fatal("starting state differs from independent objective/scalar binding")
	}
	found := false
	for _, step := range fixture.Questline.Steps {
		if step.RawKind != fixture.Step.RawKind {
			continue
		}
		hash, err := strconv.ParseUint(step.PublicHash, 16, 32)
		if err != nil || uint32(hash) != policy.PublicHash || step.Order != policy.Questline.Stage {
			t.Fatal("starting state differs from the installed ordered step")
		}
		found = true
	}
	if !found {
		t.Fatal("installed questline has no Chalice step")
	}
}

func TestChaliceStartingStatePreservesProfileAndIsIdempotent(t *testing.T) {
	store, account, character := newChaliceSetupStore(t)
	before, err := store.Character(t.Context(), character)
	if err != nil {
		t.Fatal(err)
	}
	items, err := store.ItemsForCharacter(t.Context(), character)
	if err != nil {
		t.Fatal(err)
	}
	receipt, err := prepareQuest(t.Context(), store, account, character, 39320)
	if err != nil || !receipt.ItemGranted || !receipt.ProgressMade || receipt.Questline == nil ||
		!receipt.Questline.Changed || receipt.Questline.Before != 0 || receipt.Questline.After != 400 {
		t.Fatalf("starting setup: %+v %v", receipt, err)
	}
	after, err := store.Character(t.Context(), character)
	if err != nil {
		t.Fatal(err)
	}
	beforeValues, err := investment.CharacterNativeValues(before.ProgressionJSON)
	if err != nil {
		t.Fatal(err)
	}
	afterValues, err := investment.CharacterNativeValues(after.ProgressionJSON)
	if err != nil {
		t.Fatal(err)
	}
	for index, value := range beforeValues {
		want := value
		if index == 119 {
			want = 400
		}
		if afterValues[index] != want {
			t.Fatalf("native slot%d changed to%d, want%d", index, afterValues[index], want)
		}
	}
	var beforeProfile, afterProfile map[string]json.RawMessage
	if err := json.Unmarshal([]byte(before.ProgressionJSON), &beforeProfile); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(after.ProgressionJSON), &afterProfile); err != nil {
		t.Fatal(err)
	}
	delete(beforeProfile, investment.NativeValuesProgressionKey)
	delete(afterProfile, investment.NativeValuesProgressionKey)
	if !reflect.DeepEqual(beforeProfile, afterProfile) {
		t.Fatal("setup changed unrelated profile/history/unlock flags")
	}
	for _, item := range items {
		preserved, err := store.ItemByRuntimeKey(t.Context(), item.RuntimeKeyHex)
		if err != nil || !reflect.DeepEqual(preserved, item) {
			t.Fatalf("existing item changed: %s %v", item.RuntimeKeyHex, err)
		}
	}
	states, err := store.ListQuestProgress(t.Context(), character)
	if err != nil || len(states) != 1 || states[0].Definition.RawKind != 39320 ||
		states[0].Values != [8]int32{} || states[0].ObjectivesComplete {
		t.Fatalf("objective not incomplete: %+v %v", states, err)
	}
	again, err := prepareQuest(t.Context(), store, account, character, 39320)
	if err != nil || again.ItemGranted || again.ProgressMade || again.Questline == nil ||
		again.Questline.Changed || again.RuntimeKey != receipt.RuntimeKey {
		t.Fatalf("repeat setup changed state: %+v %v", again, err)
	}
	repeated, err := store.Character(t.Context(), character)
	if err != nil || !reflect.DeepEqual(repeated, after) {
		t.Fatal("repeat setup wrote character state", err)
	}
}

func TestChaliceStartingStateRefusesUntrustedOrEarnedStateBeforeWrites(t *testing.T) {
	for _, name := range []string{"foreign-owner", "missing-native-baseline", "earlier-stage", "later-stage", "earned-objective"} {
		t.Run(name, func(t *testing.T) {
			store, account, character := newChaliceSetupStore(t)
			if name == "foreign-owner" {
				account = "foreign-account"
			} else if name == "missing-native-baseline" {
				if _, err := store.UpdateCharacterProgression(t.Context(), character, map[string]any{investment.NativeValuesProgressionKey: nil}); err != nil {
					t.Fatal(err)
				}
			} else if name == "earlier-stage" || name == "later-stage" {
				owner, err := store.Character(t.Context(), character)
				if err != nil {
					t.Fatal(err)
				}
				values, err := investment.CharacterNativeValues(owner.ProgressionJSON)
				if err != nil {
					t.Fatal(err)
				}
				values[119] = 100
				if name == "later-stage" {
					values[119] = 500
				}
				if _, err := store.UpdateCharacterProgression(t.Context(), character, map[string]any{investment.NativeValuesProgressionKey: values}); err != nil {
					t.Fatal(err)
				}
			} else {
				receipt, err := prepareQuest(t.Context(), store, account, character, 39320)
				if err != nil {
					t.Fatal(err)
				}
				if _, _, err := store.ApplyQuestProgress(t.Context(), db.QuestProgressMutation{CharacterID: character,
					RuntimeKeyHex: receipt.RuntimeKey, EventID: "independent-earned-objective", Mode: "set",
					Objectives: []db.QuestObjectiveChange{{Hash: 0xb3d4c628, Value: 1}}}); err != nil {
					t.Fatal(err)
				}
			}
			before, err := store.Character(t.Context(), character)
			if err != nil {
				t.Fatal(err)
			}
			items, err := store.ItemsForCharacter(t.Context(), character)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := prepareQuest(t.Context(), store, account, character, 39320); err == nil {
				t.Fatal("accepted conflicting starting state")
			}
			after, err := store.Character(t.Context(), character)
			if err != nil || !reflect.DeepEqual(before, after) {
				t.Fatal("refusal changed character", err)
			}
			afterItems, err := store.ItemsForCharacter(t.Context(), character)
			if err != nil || !reflect.DeepEqual(items, afterItems) {
				t.Fatal("refusal changed inventory", err)
			}
		})
	}
}

func newChaliceSetupStore(t *testing.T) (*db.Store, string, string) {
	t.Helper()
	store, err := db.Open(t.Context(), filepath.Join(t.TempDir(), "setup.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	account, character, err := store.SelectedAccount(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return store, account.ID, character.ID
}
