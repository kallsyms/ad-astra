package db

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// ApplyQuestActivityStart is called after normal activity admission has created
// its owned persistent instance. Catalog bindings, rather than mission-ID
// branches, authorize retail automatic acquisition at that boundary.
func (s *Store) ApplyQuestActivityStart(ctx context.Context, account, cid, instanceID string) (QuestVendorActionResult, bool, error) {
	return retryReceipt(ctx, func(ctx context.Context) (QuestVendorActionResult, bool, error) {
		fail := func(err error) (QuestVendorActionResult, bool, error) { return QuestVendorActionResult{}, false, err }
		if instanceID == "" || s.accountID != "" && s.accountID != account {
			return fail(fmt.Errorf("invalid quest activity admission"))
		}
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return fail(err)
		}
		defer tx.Rollback()
		character, err := lockQuestCharacterTx(ctx, tx, account, cid)
		if err != nil {
			return fail(err)
		}
		var raw string
		if err := tx.QueryRowContext(ctx, `SELECT state_json FROM game_instances WHERE id=?`, instanceID).Scan(&raw); err != nil {
			return fail(err)
		}
		var snapshot game.Snapshot
		if err := json.Unmarshal([]byte(raw), &snapshot); err != nil {
			return fail(err)
		}
		participant, err := gameParticipantTx(ctx, tx, instanceID, snapshot.Owner, account, cid, true)
		if err != nil {
			return fail(err)
		}
		if snapshot.ID != instanceID || !participant || snapshot.Activity == "" {
			return fail(fmt.Errorf("owned admitted activity instance required"))
		}
		identity := "activity-start/" + instanceID
		request, err := marshalReceiptRequest(struct {
			Account, Character, Instance, Activity string
			Hash                                   uint32
		}{account, cid, instanceID, snapshot.Activity, snapshot.ActivityHash})
		if err != nil {
			return fail(err)
		}
		existing, found, err := loadCheckedJSONReceiptTx[QuestVendorActionResult](
			ctx, tx, request, "quest activity admission identity changed",
			`SELECT request_json,receipt_json FROM quest_fact_receipts WHERE character_id=? AND event_id=?`,
			cid, identity,
		)
		if err != nil {
			return fail(err)
		}
		if found {
			return existing, false, nil
		}
		result := QuestVendorActionResult{CharacterID: cid, Outcome: "acquired"}
		parents := map[uint32]bool{}
		for _, policy := range investment.QuestAcquisitions() {
			matched := false
			for _, binding := range policy.ActivityBindings {
				if (binding.Kind == "" || binding.Kind == snapshot.Activity) && (binding.ActivityHash == 0 || binding.ActivityHash == snapshot.ActivityHash) {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
			eligible, _, err := questAcquisitionEligibilityTx(ctx, tx, account, cid, character, policy, "")
			if err != nil {
				return fail(err)
			}
			if !eligible {
				continue
			}
			if parents[policy.QuestHash] {
				return fail(fmt.Errorf("ambiguous quest activity acquisition"))
			}
			parents[policy.QuestHash] = true
			receipt, _, err := acquireQuestTx(ctx, tx, account, cid, policy, "")
			if err != nil {
				return fail(err)
			}
			result.GrantedKeys = append(result.GrantedKeys, receipt.RuntimeKeyHex)
			result.Acquisitions = append(result.Acquisitions, receipt)
			result.NativeValuesUpdated = result.NativeValuesUpdated || receipt.NativeValuesUpdated
		}
		if len(result.GrantedKeys) == 1 {
			result.AcquiredKey = result.GrantedKeys[0]
		}
		if err := saveQuestFactReceiptTx(ctx, tx, cid, identity, request, result); err != nil {
			return fail(err)
		}
		if err := tx.Commit(); err != nil {
			return fail(err)
		}
		return result, len(result.GrantedKeys) != 0, nil
	})
}
