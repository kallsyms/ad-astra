package db

import (
	"context"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Caller owns the character lock and source receipt. Use the ordinary grant
// path so runtime identity, talents, inventory limits and references stay shared
// with the talent-node transformation and other inventory mutations.
func grantQuestRelicTx(ctx context.Context, tx *transaction, account, character string, kind uint16) (string, error) {
	definition, known := investment.APIItemByRawKind(kind)
	if !known {
		return "", fmt.Errorf("unknown quest relic definition")
	}
	key, err := nextItemRuntimeKeyTx(ctx, tx)
	if err != nil {
		return "", err
	}
	runtimeKey := fmt.Sprintf("%016x", key)
	err = grantItemWithPoliciesTx(ctx, tx, GrantItemInput{
		OwnerAccountID: account, CharacterID: character, RuntimeKeyHex: runtimeKey,
		PublicHash: int64(definition.Hash), RawBAPKind: int(kind), Name: definition.Name,
		Bucket: investment.BucketName(definition.BucketHash), Container: "backpack", StackCount: 1,
	}, time.Now().UTC().Format(time.RFC3339Nano), true, false, grantDeliveryImmediate)
	return runtimeKey, err
}

func ownedQuestRelicsTx(ctx context.Context, tx *transaction, account, character string) (map[uint16][]string, error) {
	rows, err := tx.QueryContext(ctx, `SELECT i.raw_bap_kind,i.public_hash,i.bucket,i.runtime_key_hex
 FROM items i JOIN selected_item_references r ON r.runtime_key_hex=i.runtime_key_hex
 AND r.character_id=i.character_id AND r.raw_bap_kind=i.raw_bap_kind
 WHERE i.owner_account_id=? AND i.character_id=? AND i.container IN ('backpack','inventory')
 AND i.raw_bap_kind BETWEEN 37353 AND 37374`, account, character)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make(map[uint16][]string)
	for rows.Next() {
		var kind uint16
		var hash uint32
		var bucket, key string
		if err := rows.Scan(&kind, &hash, &bucket, &key); err != nil {
			return nil, err
		}
		definition, known := investment.APIItemByRawKind(kind)
		if !known || definition.Hash != hash || investment.BucketName(definition.BucketHash) != bucket {
			return nil, fmt.Errorf("owned quest relic differs from installed definition")
		}
		items[kind] = append(items[kind], key)
	}
	return items, rows.Err()
}

func relicHistoryFlag(runtime uint16) (investment.QuestNativeFlag, error) {
	definition, known := investment.QuestNativeFlagDefinitionByRuntimeID(runtime)
	if !known || definition.Scope != "character_history" {
		return investment.QuestNativeFlag{}, fmt.Errorf("relic policy requires installed character history")
	}
	return investment.QuestNativeFlag{RuntimeID: runtime, Scope: definition.Scope, SourceSlot: definition.SourceSlot, Value: 3}, nil
}

func applyRelicActivityRewardTx(ctx context.Context, tx *transaction, request QuestFactRequest, evidence questFactEvidence, result *QuestVendorActionResult) error {
	policy, known := investment.RelicActivityRewardFor(evidence.activityKind, evidence.activityHash)
	if request.Kind != "activity-completed" || !known {
		return nil
	}
	if policy.AwardKind == 37367 {
		return applyRelicComponentRewardTx(ctx, tx, request.AccountID, request.CharacterID, policy.AwardKind, result)
	}
	character, err := lockQuestCharacterTx(ctx, tx, request.AccountID, request.CharacterID)
	if err != nil {
		return err
	}
	for _, requirement := range []struct {
		ids      []uint16
		required bool
	}{{policy.RequiredFlags, true}, {policy.BlockedFlags, false}} {
		for _, runtime := range requirement.ids {
			flag, err := relicHistoryFlag(runtime)
			if err != nil {
				return err
			}
			value, available, err := questNativeFlagValueTx(ctx, tx, request.AccountID, character, flag)
			if err != nil {
				return err
			}
			if !available || (value == 3) != requirement.required {
				return nil
			}
		}
	}
	items, err := ownedQuestRelicsTx(ctx, tx, request.AccountID, request.CharacterID)
	if err != nil {
		return err
	}
	if policy.RequiredItem != 0 && len(items[policy.RequiredItem]) != 1 {
		return nil
	}
	for _, excluded := range policy.ExcludedItems {
		if len(items[excluded]) != 0 {
			return nil
		}
	}
	if policy.ConsumeItem {
		key := items[policy.RequiredItem][0]
		if _, err := tx.ExecContext(ctx, `DELETE FROM items WHERE runtime_key_hex=? AND owner_account_id=? AND character_id=?`, key, request.AccountID, request.CharacterID); err != nil {
			return err
		}
		result.RetiredKeys = append(result.RetiredKeys, key)
	}
	key, err := grantQuestRelicTx(ctx, tx, request.AccountID, request.CharacterID, policy.AwardKind)
	if err != nil {
		return err
	}
	result.GrantedKeys = append(result.GrantedKeys, key)
	if policy.CompletionFlag != 0 {
		flag, err := relicHistoryFlag(policy.CompletionFlag)
		if err != nil {
			return err
		}
		return applyQuestNativeFlagsTx(ctx, tx, request.AccountID, request.CharacterID, []investment.QuestNativeFlag{flag})
	}
	return nil
}
