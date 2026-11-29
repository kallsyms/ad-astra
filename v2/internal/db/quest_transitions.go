package db

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

type questCharacter struct {
	Class           string
	Level           int
	ProgressionJSON string
}

// Lock the account before the character, including across characters sharing a
// wallet. The no-op update creates a PostgreSQL row version: a serializable
// contender whose snapshot predates this mutation retries instead of reading a
// pre-lock snapshot and racing a once receipt.
// PostgreSQL contenders retry the whole serializable transaction; SQLite's
// configured single connection already serializes these operations.
func lockAccountTx(ctx context.Context, tx *transaction, account string) error {
	accountQuery := `SELECT id FROM accounts WHERE id=?`
	if tx.postgres {
		accountQuery = `UPDATE accounts SET updated_at=updated_at WHERE id=? RETURNING id`
	}
	var accountID string
	return tx.QueryRowContext(ctx, accountQuery, account).Scan(&accountID)
}

func lockQuestCharacterTx(ctx context.Context, tx *transaction, account, character string) (questCharacter, error) {
	if err := lockAccountTx(ctx, tx, account); err != nil {
		return questCharacter{}, err
	}
	return questCharacterTx(ctx, tx, account, character, true)
}

func questCharacterTx(ctx context.Context, tx *transaction, account, character string, lock bool) (questCharacter, error) {
	query := `SELECT account_id,class,level,progression_json FROM characters WHERE id=?`
	if tx.postgres && lock {
		query += ` FOR UPDATE`
	}
	var owner string
	var result questCharacter
	if err := tx.QueryRowContext(ctx, query, character).Scan(&owner, &result.Class, &result.Level, &result.ProgressionJSON); err != nil {
		return questCharacter{}, err
	}
	if account == "" || owner != account {
		return questCharacter{}, fmt.Errorf("quest character ownership mismatch")
	}
	return result, nil
}

// A new runtime quest has a known complete zero baseline, unlike an imported
// or legacy instance with unknown counters. Resolve the declared chain and
// numeric definition again inside the transaction before allocating its item.
func insertQuestStepTx(ctx context.Context, tx *transaction, account, character string, step investment.QuestChainStep, parent uint32, now string) (string, error) {
	declared, declaredParent, known := investment.QuestChainStepByKind(step.RawKind)
	item, itemKnown := investment.APIItemByHash(step.PublicHash)
	definition, defined := investment.QuestByRawKind(step.RawKind)
	if !known || !itemKnown || !defined || declaredParent != parent || !reflect.DeepEqual(declared, step) ||
		item.RawKind != step.RawKind || item.QuestlineHash != parent || definition.PublicHash != step.PublicHash {
		return "", fmt.Errorf("quest step has no matching active chain and objective definition")
	}
	key, err := nextItemRuntimeKeyTx(ctx, tx)
	if err != nil {
		return "", err
	}
	runtimeKey := fmt.Sprintf("%016x", key)
	if err := insertItemTx(ctx, tx, GrantItemInput{OwnerAccountID: account, CharacterID: character,
		RuntimeKeyHex: runtimeKey, RawBAPKind: int(step.RawKind), PublicHash: int64(step.PublicHash),
		Name: item.Name, Bucket: "quest", Container: "inventory", StackCount: 1}, now); err != nil {
		return "", err
	}
	if err := initializeNewQuestStepTx(ctx, tx, character, runtimeKey, definition, now); err != nil {
		return "", err
	}

	return runtimeKey, nil
}

func validateQuestPolicyVersion(progress QuestProgress, transition investment.QuestStepTransition) error {
	if progress.DefinitionVersion != "" && progress.DefinitionVersion != transition.DefinitionVersion {
		return fmt.Errorf("stored quest policy changed; explicit migration required")
	}
	return nil
}

func completeQuestFlagsTx(ctx context.Context, tx *transaction, character string, flags []uint16) error {
	indices := make([]int, 0, len(flags))
	for _, runtimeID := range flags {
		definition, known := investment.DefinitionByRuntimeID(runtimeID)
		if !known {
			return fmt.Errorf("quest completion flag has no active character history definition")
		}
		indices = append(indices, definition.SourceSlot)
	}
	return completeNativeHistoryTx(ctx, tx, character, indices)
}

func initializeNewQuestStepTx(ctx context.Context, tx *transaction, character, runtimeKey string, definition investment.QuestDefinition, now string) error {
	encodedDefinition, err := json.Marshal(definition)
	if err != nil {
		return err
	}
	values, err := json.Marshal([8]int32{})
	if err != nil {
		return err
	}
	version := ""
	if transition, known := investment.QuestStepTransitionByKind(definition.RawKind); known {
		version = transition.DefinitionVersion
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO quest_progress(character_id,runtime_key_hex,definition_json,values_json,revision,updated_at,policy_version) VALUES(?,?,?,?,1,?,?)`, character, runtimeKey, string(encodedDefinition), string(values), now, version); err != nil {
		return err
	}
	if stage, known := investment.QuestStageByKind(definition.RawKind); known {
		_, err = applyQuestNativeValuesTx(ctx, tx, character, []investment.QuestNativeValue{stage})
	}
	return err
}

func validateQuestProgressPolicyTx(ctx context.Context, tx *transaction, cid, key string, state QuestProgress, transition investment.QuestStepTransition, supported bool) error {
	if state.DefinitionVersion == "" {
		return nil
	}
	if supported {
		return validateQuestPolicyVersion(state, transition)
	}
	var raw string
	// A source-approved acquisition may intentionally start an objective whose
	// automatic/manual transition is still unclassified. Its receipt pins the
	// version without granting that missing transition authority.
	rows, err := tx.QueryContext(ctx, `SELECT receipt_json FROM quest_acquisitions WHERE character_id=?`, cid)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		if err := rows.Scan(&raw); err != nil {
			return err
		}
		var receipt QuestAcquisitionReceipt
		if err := json.Unmarshal([]byte(raw), &receipt); err != nil {
			return err
		}
		if receipt.RuntimeKeyHex != key || receipt.RawKind != state.Definition.RawKind {
			continue
		}
		policy, known := investment.QuestAcquisitionByID(receipt.PolicyID)
		if known && policy.DefinitionVersion == state.DefinitionVersion && receipt.DefinitionVersion == state.DefinitionVersion {
			return nil
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	return fmt.Errorf("stored quest policy changed; explicit migration required")
}
