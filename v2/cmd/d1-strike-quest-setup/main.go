// d1-strike-quest-setup prepares incomplete quest starting steps on an
// offline disposable database copy. It never completes objectives or awards.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"slices"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
	"github.com/kallsyms/ad-astra/v2/internal/persistence"
)

type questlineStartingState struct {
	NativeValueSlot int
	Stage           int32
}

type questStartingState struct {
	Objective  uint32
	PublicHash uint32
	Questline  *questlineStartingState
}

// The first three owned incomplete-objective producers are retained in
// 20261008-strike-inventory/director-quest-unlocks.json. Chalice's separate
// ordered step400/scalar0469/source119 is retained in
// 20261009-chalice-director-binding/binding.json. Its explicit starting scalar
// is test preconditioning, not a recovered retail quest transaction.
var startingStates = map[uint16]questStartingState{
	38919: {Objective: 0xfebd5a76, PublicHash: 0x6c577b49}, // Enemy of My Enemy campaign step; selector675, not same-name38938.
	38921: {Objective: 0x22fcffea, PublicHash: 0x84691dda}, // Ordinary Lost to Light; selector677, active zero test setup only.
	38924: {Objective: 0x1ca5829e, PublicHash: 0xbf113647}, // Normal Promethean Code; selector680, not heroic38952.
	38926: {Objective: 0x6e615b38, PublicHash: 0x3b110443}, // Normal Regicide; selector682, offline active zero test setup only.
	38925: {Objective: 0x5fb0e26a, PublicHash: 0x1ffa34cf}, // Normal Last Rites; selector681.
	38916: {Objective: 0x7e966fb8, PublicHash: 0xa19e91c9}, // The Dreadnaught; exact installed binding, no NPC-chain advance.
	// Installed story bindings are retained in 20261010-coming-war-source/
	// quest-binding.json and 20261010-story-rollout-inventory/
	// dark-beyond-quest-binding.json. Setup grants no completion or unlock flag.
	38913: {Objective: 0xcbe20716, PublicHash: 0x78110d8d}, // The Coming War.
	38915: {Objective: 0xfeaf6922, PublicHash: 0xa0596c1e}, // Cayde's Stash; exact installed binding, no NPC-chain advance.
	39060: {Objective: 0x511bba1c},                         // Shield Brothers, runtime flag 0e0c.
	39066: {Objective: 0xc78202db},                         // The Sunless Cell, runtime flag 0e0f.
	39069: {Objective: 0xc1527dc3},                         // Fallen S.A.B.E.R., runtime flag 0e13.
	39081: {Objective: 0xfd1c4d4a, PublicHash: 0x934b568b}, // Sword of Crota; Dark Below prerequisite, selector859.
	39105: {Objective: 0x50e4eb9f, PublicHash: 0x986ee4a3}, // The Dark Beyond.
	39107: {Objective: 0x8cf3e12f, PublicHash: 0x986ee4a1}, // The World's Grave; owned incomplete step only.
	39109: {Objective: 0x35d1494f, PublicHash: 0x986ee4a7}, // Chamber of Night; exact installed step, selector888.
	39116: {Objective: 0x7fd4a542, PublicHash: 0x204db602}, // A Kell Rising; selector897, offline active zero test setup only.
	39121: {Objective: 0x8d5d6b84, PublicHash: 0x2ba25ac5}, // The Silent Fang; selector902, offline active zero test setup only.
	39123: {Objective: 0x9ca3888a, PublicHash: 0xa0891c14}, // The Ruling House; selector904, offline active zero test setup only.
	39126: {Objective: 0x89bee132, PublicHash: 0xca2bd000}, // Wolves' Gambit; selector907, offline active zero test setup only.
	39128: {Objective: 0x02a6f154, PublicHash: 0xfc66feb3}, // Queen's Ransom; selector909, offline active zero test setup only.
	39136: {Objective: 0x83af85ac, PublicHash: 0x077b61ac}, // Eye of a Gate Lord; exact installed step, selector917.
	39142: {Objective: 0xf9ba1f1c, PublicHash: 0x46a22710}, // The Black Garden; selector923, offline active zero test setup only.
	39320: {Objective: 0xb3d4c628, PublicHash: 0xa3a15a5d,
		Questline: &questlineStartingState{NativeValueSlot: 119, Stage: 400}},
}

type questlineSetupReceipt struct {
	NativeValueSlot int   `json:"native_value_slot"`
	Before          int32 `json:"before"`
	After           int32 `json:"after"`
	Changed         bool  `json:"changed"`
}

type setupReceipt struct {
	RawKind      uint16                 `json:"raw_kind"`
	Objective    uint32                 `json:"objective_hash"`
	RuntimeKey   string                 `json:"runtime_key_hex"`
	ItemGranted  bool                   `json:"item_granted"`
	ProgressMade bool                   `json:"initial_state_created"`
	Questline    *questlineSetupReceipt `json:"authored_questline_starting_state,omitempty"`
}

func main() {
	path := flag.String("db", "", "existing offline disposable database; preserve a backup first")
	account := flag.String("account", "", "exact owned account ID")
	character := flag.String("character", "", "exact owned character ID")
	kind := flag.Uint("kind", 0, "incomplete starting quest: 38913, 38915, 38916, 38919, 38921, 38924, 38925, 38926, 39060, 39066, 39069, 39081, 39105, 39107, 39109, 39116, 39121, 39123, 39126, 39128, 39136, 39142 or 39320")
	flag.Parse()
	if *path == "" || *account == "" || *character == "" || *kind > 65535 {
		fmt.Fprintln(os.Stderr, "-db, -account, -character and a supported -kind are required; stop database writers first")
		os.Exit(2)
	}
	if err := persistence.ExistingSource(*path); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	ctx := context.Background()
	store, err := db.Open(ctx, *path, "none")
	if err == nil {
		defer store.Close()
		var receipt setupReceipt
		receipt, err = prepareQuest(ctx, store, *account, *character, uint16(*kind))
		if err == nil {
			err = json.NewEncoder(os.Stdout).Encode(receipt)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func prepareQuest(ctx context.Context, store *db.Store, account, character string, kind uint16) (setupReceipt, error) {
	fail := func(err error) (setupReceipt, error) { return setupReceipt{}, err }
	policy, supported := startingStates[kind]
	if !supported {
		return fail(fmt.Errorf("unsupported Director unlock quest %d", kind))
	}
	owner, err := store.Character(ctx, character)
	if err != nil || owner.AccountID != account {
		return fail(fmt.Errorf("exact character is not owned by the specified account"))
	}
	var nativeValues []int32
	if policy.Questline != nil {
		nativeValues, err = investment.CharacterNativeValues(owner.ProgressionJSON)
		if err != nil || len(nativeValues) != investment.NativeValueEntryCount {
			return fail(fmt.Errorf("a complete trusted native-value baseline is required"))
		}
		before := nativeValues[policy.Questline.NativeValueSlot]
		if before != 0 && before != policy.Questline.Stage {
			return fail(fmt.Errorf("refusing to replace existing authored questline progression"))
		}
	}
	hash := policy.Objective
	definition, ok := investment.QuestByRawKind(kind)
	if !ok || len(definition.Objectives) != 1 || definition.Objectives[0].Hash != hash || definition.Objectives[0].Target != 1 {
		return fail(fmt.Errorf("quest catalog does not match the native incomplete-objective producer"))
	}
	if policy.PublicHash != 0 && definition.PublicHash != policy.PublicHash {
		return fail(fmt.Errorf("quest item differs from the installed starting step"))
	}
	itemDefinition, ok := investment.APIItemByRawKind(kind)
	if !ok || itemDefinition.Hash != definition.PublicHash {
		return fail(fmt.Errorf("item catalog does not match the quest definition"))
	}
	items, err := store.ItemsForCharacter(ctx, character)
	if err != nil {
		return fail(err)
	}
	var key string
	for _, item := range items {
		if item.CharacterID != character || item.RawBAPKind != int(kind) {
			continue
		}
		if key != "" || item.PublicHash != int64(definition.PublicHash) || item.Container != "inventory" || item.Bucket != "quest" {
			return fail(fmt.Errorf("ambiguous or incompatible existing unlock item"))
		}
		key = item.RuntimeKeyHex
	}
	progress, err := store.ListQuestProgress(ctx, character)
	if err != nil {
		return fail(err)
	}
	initialized := false
	for _, state := range progress {
		if state.Definition.RawKind != kind {
			continue
		}
		if initialized || key == "" || state.RuntimeKeyHex != key || state.Values != [8]int32{} || state.ObjectivesComplete {
			return fail(fmt.Errorf("refusing to replace or reset existing quest progress"))
		}
		initialized = true
	}
	receipt := setupReceipt{RawKind: kind, Objective: hash, RuntimeKey: key}
	if key == "" {
		item, err := store.GrantItem(ctx, db.GrantItemInput{
			OwnerAccountID: account, CharacterID: character, PublicHash: int64(definition.PublicHash),
			RawBAPKind: int(kind), Name: itemDefinition.Name, Bucket: "quest", Container: "inventory", StackCount: 1,
		})
		if err != nil {
			return fail(err)
		}
		receipt.RuntimeKey, receipt.ItemGranted = item.RuntimeKeyHex, true
	}
	if !initialized {
		state, applied, err := store.ApplyQuestProgress(ctx, db.QuestProgressMutation{
			CharacterID: character, RuntimeKeyHex: receipt.RuntimeKey, EventID: fmt.Sprintf("strike-unlock-setup/%d", kind), Mode: "set",
			Objectives: []db.QuestObjectiveChange{{Hash: hash, Value: 0}},
		})
		if err != nil {
			return fail(err)
		}
		if state.Values != [8]int32{} || state.ObjectivesComplete {
			return fail(fmt.Errorf("setup did not retain an incomplete zero-valued objective"))
		}
		receipt.ProgressMade = applied
	}
	if policy.Questline != nil {
		index := policy.Questline.NativeValueSlot
		receipt.Questline = &questlineSetupReceipt{NativeValueSlot: index, Before: nativeValues[index], After: policy.Questline.Stage}
		if receipt.Questline.Before != receipt.Questline.After {
			next := slices.Clone(nativeValues)
			next[index] = policy.Questline.Stage
			if _, err := store.UpdateCharacterProgression(ctx, character, map[string]any{investment.NativeValuesProgressionKey: next}); err != nil {
				return fail(err)
			}
			receipt.Questline.Changed = true
		}
	}
	return receipt, nil
}
