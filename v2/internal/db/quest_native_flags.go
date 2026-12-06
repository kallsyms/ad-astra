package db

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func validateQuestNativeFlag(flag investment.QuestNativeFlag) error {
	definition, known := investment.QuestNativeFlagDefinitionByRuntimeID(flag.RuntimeID)
	if !known || definition.Scope != flag.Scope || definition.SourceSlot != flag.SourceSlot || flag.Value > 3 {
		return fmt.Errorf("quest flag does not match its active scoped source definition")
	}
	return nil
}

// Callers own the account-before-character lock and the mutation transaction.
// Every flag identity is checked against the active source map. Account and
// character values never borrow a similarly numbered slot in the other scope.
func applyQuestNativeFlagsTx(ctx context.Context, tx *transaction, account, character string, flags []investment.QuestNativeFlag) error {
	characterChanges, historyChanges := map[int]uint8{}, map[int]uint8{}
	for _, flag := range flags {
		if err := validateQuestNativeFlag(flag); err != nil {
			return err
		}
		switch flag.Scope {
		case "character_history":
			characterChanges[flag.SourceSlot] = flag.Value
		case "account_history":
			historyChanges[flag.SourceSlot] = flag.Value
		case "account_offer":
			return fmt.Errorf("a quest cannot write platform ownership")
		default:
			return fmt.Errorf("unsupported quest flag scope")
		}
	}
	if len(historyChanges) != 0 {
		if _, err := updateAccountHistoryTx(ctx, tx, account, historyChanges); err != nil {
			return err
		}
	}
	if len(characterChanges) == 0 {
		return nil
	}
	var raw string
	if err := tx.QueryRowContext(ctx, `SELECT progression_json FROM characters WHERE id=?`, character).Scan(&raw); err != nil {
		return err
	}
	history, err := investment.StoredCharacterHistory(raw)
	if err != nil {
		return err
	}
	legacy, err := investment.CharacterUnlockFlags(raw)
	if err != nil {
		return err
	}
	if legacy == nil {
		legacy = map[int]uint8{}
	}
	for slot, value := range characterChanges {
		if slot < 0 || slot >= len(history) {
			return fmt.Errorf("quest flag lies outside character history")
		}
		history[slot] = value
		if slot < investment.UnlockFlagCount {
			legacy[slot] = value<<1 | 1
		}
	}
	var profile map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &profile); err != nil {
		return err
	}
	if profile == nil {
		return fmt.Errorf("quest character profile must be a JSON object")
	}
	profile["native_history"], err = json.Marshal(history)
	if err != nil {
		return err
	}
	profile[investment.UnlockFlagProgressionKey], err = json.Marshal(legacy)
	if err != nil {
		return err
	}
	encoded, err := json.Marshal(profile)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE characters SET progression_json=? WHERE id=?`, string(encoded), character)
	return err
}

func questNativeFlagValueTx(ctx context.Context, tx *transaction, account string, character questCharacter, flag investment.QuestNativeFlag) (uint8, bool, error) {
	if err := validateQuestNativeFlag(flag); err != nil {
		return 0, false, err
	}
	var values []uint8
	var err error
	switch flag.Scope {
	case "character_history":
		values, err = investment.StoredCharacterHistory(character.ProgressionJSON)
	case "account_history":
		values, err = readAccountHistory(tx.QueryRowContext(ctx, selectAccountHistory, account))
	case "account_offer":
		// Shared quest rules identify TTK by public hash 78e1f4b5. The
		// installed Orbis purchase maps that hash to slot249. Other source
		// flags have no verified commercial provider mapping.
		source, _ := investment.QuestNativeFlagDefinitionByRuntimeID(flag.RuntimeID)
		if source.PublicHash != 0x78e1f4b5 {
			return 0, false, nil
		}
		keys, err := readPlatformOfferKeys(tx.QueryRowContext(ctx, selectPlatformOfferKeys, account))
		if err != nil || keys == nil {
			return 0, false, err
		}
		if slices.Contains(keys, investment.OrbisTakenKingOffer) {
			return investment.OrbisAccountOfferOwnedWire, true, nil
		}
		return 2, true, nil
	default:
		return 0, false, fmt.Errorf("unsupported quest flag scope")
	}
	if err != nil || values == nil {
		return 0, false, err
	}
	if flag.SourceSlot < 0 || flag.SourceSlot >= len(values) {
		return 0, false, fmt.Errorf("quest flag lies outside its scoped baseline")
	}
	return values[flag.SourceSlot], true, nil
}
