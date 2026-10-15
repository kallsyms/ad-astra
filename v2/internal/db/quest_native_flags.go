package db

import (
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func validateQuestNativeFlag(flag investment.QuestNativeFlag) error {
	definition, known := investment.QuestNativeFlagDefinitionByRuntimeID(flag.RuntimeID)
	if !known || definition.Scope != flag.Scope || definition.SourceSlot != flag.SourceSlot || flag.Value > 3 {
		return fmt.Errorf("quest flag does not match its active scoped source definition")
	}
	return nil
}

func questAccountStateTx(ctx context.Context, tx *transaction, account string, descriptor accountEnumState) ([]uint8, error) {
	var raw string
	err := tx.QueryRowContext(ctx, `SELECT state_hex FROM `+descriptor.table+` WHERE account_id=?`, account).Scan(&raw)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	return descriptor.decode(raw)
}

func writeQuestAccountFlagsTx(ctx context.Context, tx *transaction, account string, descriptor accountEnumState, changes map[int]uint8) error {
	if len(changes) == 0 {
		return nil
	}
	values, err := questAccountStateTx(ctx, tx, account, descriptor)
	if err != nil {
		return err
	}
	if values == nil {
		return fmt.Errorf("quest flag update requires a trusted %s baseline", descriptor.table)
	}
	for slot, value := range changes {
		if slot < 0 || slot >= len(values) || value > 3 {
			return fmt.Errorf("quest flag lies outside its scoped baseline")
		}
		values[slot] = value
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO `+descriptor.table+`(account_id,state_hex) VALUES(?,?) ON CONFLICT(account_id) DO UPDATE SET state_hex=excluded.state_hex`, account, hex.EncodeToString(values))
	return err
}

// Callers own the account-before-character lock and the mutation transaction.
// Every flag identity is checked against the active source map. Account and
// character values never borrow a similarly numbered slot in the other scope.
func applyQuestNativeFlagsTx(ctx context.Context, tx *transaction, account, character string, flags []investment.QuestNativeFlag) error {
	characterChanges, historyChanges, offerChanges := map[int]uint8{}, map[int]uint8{}, map[int]uint8{}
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
			offerChanges[flag.SourceSlot] = flag.Value
		default:
			return fmt.Errorf("unsupported quest flag scope")
		}
	}
	if err := writeQuestAccountFlagsTx(ctx, tx, account, historyState, historyChanges); err != nil {
		return err
	}
	if err := writeQuestAccountFlagsTx(ctx, tx, account, offersState, offerChanges); err != nil {
		return err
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
		values, err = questAccountStateTx(ctx, tx, account, historyState)
	case "account_offer":
		values, err = questAccountStateTx(ctx, tx, account, offersState)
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
