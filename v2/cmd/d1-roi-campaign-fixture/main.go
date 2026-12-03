// d1-roi-campaign-fixture prepares a disclosed offline Director prerequisite.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
	"github.com/kallsyms/ad-astra/v2/internal/persistence"
)

type suppliedStep struct {
	Hash       uint32                         `json:"step_hash"`
	Kind       uint16                         `json:"raw_kind"`
	Name       string                         `json:"name"`
	Objectives []db.QuestObjectiveChange      `json:"supplied_objectives,omitempty"`
	Vendor     *investment.QuestVendorBinding `json:"source_vendor,omitempty"`
}

type receipt struct {
	Fixture                bool           `json:"fixture"`
	Evidence               string         `json:"evidence"`
	Supplied               []suppliedStep `json:"supplied_steps"`
	MainClaims             int            `json:"main_quest_claims"`
	NativeBaselineAdopted  bool           `json:"native_baseline_adopted"`
	CampaignScalar         int32          `json:"campaign_terminal_scalar"`
	CacheKeysAdded         int            `json:"siva_cache_keys_added"`
	SwordAdded             bool           `json:"sword_added"`
	EarnedCampaignGameplay bool           `json:"earned_campaign_gameplay"`
	ActivityAwardsSupplied bool           `json:"activity_awards_supplied"`
	NativeEventsSupplied   bool           `json:"native_gameplay_events_supplied"`
}

func main() {
	path := flag.String("db", "", "existing stopped local fixture database")
	account := flag.String("account", "", "owning local account ID")
	character := flag.String("character", "", "verified locally created character ID")
	evidence := flag.String("evidence", "", "retained local character/fixture provenance")
	local := flag.Bool("local-store-fixture", false, "attest this copied fixture is locally created, not an imported/unknown save")
	complete := flag.Bool("supply-main-campaign", false, "supply all13 quest objectives/dialog claims as a disclosed prerequisite fixture, not gameplay")
	flag.Parse()
	if !*local || !*complete || *path == "" || *account == "" || *character == "" || *evidence == "" {
		fmt.Fprintln(os.Stderr, "require -local-store-fixture -supply-main-campaign -db -account -character -evidence; stop writers and preserve a backup first")
		os.Exit(2)
	}
	result, err := run(*path, *account, *character, *evidence)
	if encodeErr := json.NewEncoder(os.Stdout).Encode(result); encodeErr != nil {
		fmt.Fprintln(os.Stderr, encodeErr)
		os.Exit(1)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(path, accountID, characterID, evidence string) (receipt, error) {
	result := receipt{Fixture: true, Evidence: evidence}
	if err := persistence.ExistingSource(path); err != nil {
		return result, err
	}
	ctx := context.Background()
	root, err := db.Open(ctx, path, "none")
	if err != nil {
		return result, err
	}
	defer root.Close()
	store, err := root.WithAccount(ctx, accountID)
	if err != nil {
		return result, err
	}
	character, err := store.Character(ctx, characterID)
	if err != nil {
		return result, err
	}
	if character.Level < 40 || strings.TrimSpace(evidence) == "" || len(evidence) > 512 {
		return result, fmt.Errorf("require a qualified level40 local fixture and bounded provenance")
	}
	var profile map[string]json.RawMessage
	if err := json.Unmarshal([]byte(character.ProgressionJSON), &profile); err != nil {
		return result, err
	}
	for key := range profile {
		if strings.HasPrefix(key, "bungie_") || string(profile["created_by"]) == `"bungie-import"` {
			return result, fmt.Errorf("imported character is outside this local prerequisite fixture")
		}
	}
	steps := investment.ROICampaignQuestSteps()
	prior, err := store.ListQuestRewardClaims(ctx, characterID)
	if err != nil {
		return result, err
	}
	missing := false
	for _, step := range steps {
		claimed := false
		for _, claim := range prior {
			claimed = claimed || claim.StepHash == step.Item.Hash
		}
		if claimed && missing {
			return result, fmt.Errorf("existing main quest claims are not an ordered prefix")
		}
		missing = missing || !claimed
	}
	result.NativeBaselineAdopted, err = store.AdoptLocalROICampaignNativeDefaults(ctx, characterID, evidence)
	if err != nil {
		return result, err
	}
	beforeItems, err := store.ItemsForCharacter(ctx, characterID)
	if err != nil {
		return result, err
	}
	for index, step := range steps {
		claims, err := store.ListQuestRewardClaims(ctx, characterID)
		if err != nil {
			return result, err
		}
		alreadyClaimed := false
		for _, claim := range claims {
			alreadyClaimed = alreadyClaimed || claim.StepHash == step.Item.Hash
		}
		if alreadyClaimed {
			continue
		}
		items, err := store.ItemsForCharacter(ctx, characterID)
		if err != nil {
			return result, err
		}
		var key string
		for _, item := range items {
			if uint32(item.PublicHash) == step.Item.Hash {
				if key != "" || item.RawBAPKind != int(step.Item.RawKind) {
					return result, fmt.Errorf("ambiguous source campaign step")
				}
				key = item.RuntimeKeyHex
			}
		}
		if key == "" && index == 0 {
			item, err := store.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: accountID, CharacterID: characterID,
				PublicHash: int64(step.Item.Hash), RawBAPKind: int(step.Item.RawKind), Name: step.Item.Name,
				Bucket: "quest", Container: "backpack", StackCount: 1})
			if err != nil {
				return result, err
			}
			key = item.RuntimeKeyHex
		}
		if key == "" {
			return result, fmt.Errorf("source campaign successor is not owned")
		}
		event := fmt.Sprintf("explicit-offline-mainquest-fixture/%s/%08x", characterID, step.Item.Hash)
		provided := suppliedStep{Hash: step.Item.Hash, Kind: step.Item.RawKind, Name: step.Item.Name, Vendor: step.Vendor}
		if step.Vendor != nil {
			v := step.Vendor
			action, applied, err := store.ApplyQuestVendorActionRequest(ctx, db.QuestVendorActionRequest{
				AccountID: accountID, CharacterID: characterID, RequestID: event + "/source-dialog",
				Vendor: v.VendorIndex, Event: v.EventIndex, Action: v.ActionIndex, Sale: v.SaleIndex})
			if err != nil {
				return result, fmt.Errorf("prepared source vendor step%d: %w", index, err)
			}
			if !applied || len(action.Claims) != 1 || action.Claims[0].StepHash != step.Item.Hash {
				return result, fmt.Errorf("prepared source vendor step%d did not claim once", index)
			}
		} else {
			definition, known := investment.QuestByRawKind(step.Item.RawKind)
			if !known {
				return result, fmt.Errorf("source quest objective unavailable")
			}
			for _, objective := range definition.Objectives {
				provided.Objectives = append(provided.Objectives, db.QuestObjectiveChange{Hash: objective.Hash, Value: objective.Target})
			}
			if _, _, err := store.ApplyQuestProgress(ctx, db.QuestProgressMutation{CharacterID: characterID,
				RuntimeKeyHex: key, EventID: event + "/supplied-targets", Mode: "set", Objectives: provided.Objectives}); err != nil {
				return result, err
			}
			claim, applied, err := store.ClaimQuestReward(ctx, accountID, characterID, key, step.Item.RawKind, 0, false)
			if err != nil {
				return result, fmt.Errorf("prepared source automatic step%d: %w", index, err)
			}
			if !applied || claim.StepHash != step.Item.Hash {
				return result, fmt.Errorf("prepared source automatic step%d did not claim once", index)
			}
		}
		result.Supplied = append(result.Supplied, provided)
	}
	claims, err := store.ListQuestRewardClaims(ctx, characterID)
	if err != nil {
		return result, err
	}
	for _, claim := range claims {
		for _, step := range steps {
			if claim.StepHash == step.Item.Hash {
				result.MainClaims++
			}
		}
	}
	after, err := store.Character(ctx, characterID)
	if err != nil {
		return result, err
	}
	values, err := investment.OrbisCharacterNativeValues(after.ProgressionJSON)
	if err != nil {
		return result, fmt.Errorf("terminal native vector: %w", err)
	}
	if len(values) != 1024 {
		return result, fmt.Errorf("terminal native vector unavailable")
	}
	result.CampaignScalar = values[investment.ROICampaignScalarSlot]
	afterItems, err := store.ItemsForCharacter(ctx, characterID)
	if err != nil {
		return result, err
	}
	quantity := func(items []db.Item, hash int64) int {
		count := 0
		for _, item := range items {
			if item.PublicHash == hash {
				count += item.StackCount
			}
		}
		return count
	}
	result.CacheKeysAdded = quantity(afterItems, 3815757277) - quantity(beforeItems, 3815757277)
	result.SwordAdded = quantity(afterItems, 1623420384) != quantity(beforeItems, 1623420384)
	if result.MainClaims != len(steps) || result.CampaignScalar != -1 || result.SwordAdded {
		return result, fmt.Errorf("prepared terminal fixture failed its ordered source invariant")
	}
	return result, nil
}
