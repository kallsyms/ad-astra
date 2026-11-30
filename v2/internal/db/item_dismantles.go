package db

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

type ItemDismantleRequest struct {
	AccountID   string `json:"account_id"`
	CharacterID string `json:"character_id"`
	RequestID   string `json:"request_id"`
	ItemKey     string `json:"item_key"`
	RawKind     uint16 `json:"raw_kind"`
	Count       int32  `json:"count"`
}

type ItemDismantleResult struct {
	Inventory     QuestVendorActionResult `json:"inventory"`
	PolicyVersion string                  `json:"policy_version"`
	Glimmer       int                     `json:"glimmer,omitempty"`
	Marks         int                     `json:"marks,omitempty"`
	Materials     []StackAward            `json:"materials,omitempty"`
}

type itemDismantleDecision struct {
	Result    ItemDismantleResult `json:"result"`
	Rejection string              `json:"rejection,omitempty"`
}

// Native0192 represents both bounty use and weapon dismantling. Its typed
// definition, exact owned identity and quantity select this operation. It is
// never a generic delete-item endpoint or a toggle inferred from item location.
func (s *Store) DismantleWeapon(ctx context.Context, request ItemDismantleRequest) (ItemDismantleResult, bool, error) {
	return retryReceipt(ctx, func(ctx context.Context) (ItemDismantleResult, bool, error) {
		return s.dismantleWeaponAttempt(ctx, request)
	})
}

func (s *Store) dismantleWeaponAttempt(ctx context.Context, request ItemDismantleRequest) (ItemDismantleResult, bool, error) {
	fail := func(err error) (ItemDismantleResult, bool, error) { return ItemDismantleResult{}, false, err }
	if request.AccountID == "" || request.CharacterID == "" || strings.TrimSpace(request.RequestID) == "" || len(request.RequestID) > 256 || request.ItemKey == "" || request.Count != 1 || s.accountID != "" && s.accountID != request.AccountID {
		return fail(fmt.Errorf("invalid weapon dismantle identity"))
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fail(err)
	}
	defer tx.Rollback()
	if _, err := lockQuestCharacterTx(ctx, tx, request.AccountID, request.CharacterID); err != nil {
		return fail(err)
	}
	requestIdentity := fmt.Sprintf("dismantle-request/%x", sha256.Sum256([]byte(request.AccountID+"\x00"+request.RequestID)))
	encodedRequest, err := marshalReceiptRequest(request)
	if err != nil {
		return fail(err)
	}
	decision, found, err := loadCheckedJSONReceiptTx[itemDismantleDecision](
		ctx, tx, encodedRequest, "dismantle request identity reused with different action",
		`SELECT r.request_json,r.receipt_json FROM quest_fact_receipts r JOIN characters c ON c.id=r.character_id WHERE c.account_id=? AND r.event_id=?`,
		request.AccountID, requestIdentity,
	)
	if err != nil {
		return fail(err)
	}
	if found {
		if decision.Rejection != "" {
			return fail(fmt.Errorf("%s", decision.Rejection))
		}
		return decision.Result, false, nil
	}
	// A new RPC alias for a consumed runtime identity retains the old source
	// decision. Acquiring a core later cannot turn old salvage into a component.
	sourceIdentity := "dismantle-item/" + request.ItemKey
	sourceRequest := request
	sourceRequest.RequestID = ""
	encodedSource, err := marshalReceiptRequest(sourceRequest)
	if err != nil {
		return fail(err)
	}
	decision, found, err = loadCheckedJSONReceiptTx[itemDismantleDecision](
		ctx, tx, encodedSource, "dismantled source identity mismatch",
		`SELECT request_json,receipt_json FROM quest_fact_receipts WHERE character_id=? AND event_id=?`,
		request.CharacterID, sourceIdentity,
	)
	if err != nil {
		return fail(err)
	}
	applied := false
	if !found {
		decision, err = dismantleOwnedWeaponTx(ctx, tx, request)
		if err != nil {
			return fail(err)
		}
		if decision.Rejection == "" {
			applied = true
			if err := saveQuestFactReceiptTx(ctx, tx, request.CharacterID, sourceIdentity, encodedSource, decision); err != nil {
				return fail(err)
			}
		}
	}
	if err := saveQuestFactReceiptTx(ctx, tx, request.CharacterID, requestIdentity, encodedRequest, decision); err != nil {
		return fail(err)
	}
	if err := tx.Commit(); err != nil {
		return fail(err)
	}
	if decision.Rejection != "" {
		return fail(fmt.Errorf("%s", decision.Rejection))
	}
	return decision.Result, applied, nil
}

func dismantleOwnedWeaponTx(ctx context.Context, tx *transaction, request ItemDismantleRequest) (itemDismantleDecision, error) {
	var item Item
	var locked int
	var talentJSON sql.NullString
	err := tx.QueryRowContext(ctx, `SELECT i.id,i.public_hash,i.raw_bap_kind,i.bucket,i.container,i.stack_count,i.locked,t.state_json FROM items i LEFT JOIN item_talent_state t ON t.item_id=i.id WHERE i.runtime_key_hex=? AND i.owner_account_id=? AND i.character_id=?`, request.ItemKey, request.AccountID, request.CharacterID).Scan(&item.ID, &item.PublicHash, &item.RawBAPKind, &item.Bucket, &item.Container, &item.StackCount, &locked, &talentJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return itemDismantleDecision{Rejection: "owned carried weapon required"}, nil
	}
	if err != nil {
		return itemDismantleDecision{}, err
	}
	definition, known := investment.APIItemByRawKind(request.RawKind)
	if !known || item.RawBAPKind != int(request.RawKind) || definition.Hash != uint32(item.PublicHash) || definition.ItemType != 3 || !definition.Equippable || investment.BucketName(definition.BucketHash) != item.Bucket || (item.Bucket != "primary" && item.Bucket != "special" && item.Bucket != "heavy") {
		return itemDismantleDecision{Rejection: "weapon definition mismatch"}, nil
	}
	if locked != 0 || item.StackCount != 1 || item.Container != "inventory" && item.Container != "backpack" {
		return itemDismantleDecision{Rejection: "unlocked unequipped individual weapon required"}, nil
	}
	var state investment.TalentState
	if talentJSON.Valid {
		if err := json.Unmarshal([]byte(talentJSON.String), &state); err != nil {
			return itemDismantleDecision{}, err
		}
	}
	policy, err := investment.WeaponDismantlePolicy(request.RawKind, state)
	if err != nil {
		return itemDismantleDecision{Rejection: err.Error()}, nil
	}
	result := ItemDismantleResult{PolicyVersion: policy.Version, Inventory: QuestVendorActionResult{CharacterID: request.CharacterID, Outcome: "dismantled", RetiredKeys: []string{request.ItemKey}}}
	if _, err := tx.ExecContext(ctx, `DELETE FROM items WHERE id=?`, item.ID); err != nil {
		return itemDismantleDecision{}, err
	}
	if policy.Glimmer > 0 {
		result.Glimmer, err = grantCappedAccountCurrencyTx(ctx, tx, request.AccountID, questGlimmerHash, policy.Glimmer, questGlimmerCap)
		if err != nil {
			return itemDismantleDecision{}, err
		}
	}
	if policy.Marks > 0 {
		result.Marks, err = grantCappedAccountCurrencyTx(ctx, tx, request.AccountID, legendaryMarksHash, policy.Marks, legendaryMarksCap)
		if err != nil {
			return itemDismantleDecision{}, err
		}
	}
	for _, material := range policy.Items {
		result.Materials = append(result.Materials, StackAward{ItemHash: material.Hash, Quantity: material.Quantity})
	}
	if err := grantStacksTx(ctx, tx, request.AccountID, request.CharacterID, result.Materials, time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
		return itemDismantleDecision{}, err
	}
	if item.Bucket == "heavy" && (definition.TierType == 5 || definition.TierType == 6) {
		if err := applyRelicComponentRewardTx(ctx, tx, request.AccountID, request.CharacterID, 37368, &result.Inventory); err != nil {
			return itemDismantleDecision{}, err
		}
	}
	return itemDismantleDecision{Result: result}, nil
}
