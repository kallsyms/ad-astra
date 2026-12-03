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

const roiBrazierStepHash uint32 = 1484598280
const roiTempleActivityHash uint32 = 2319702946

type ROITempleQuestState struct {
	StepKey string
	Active  bool
	Lit     [3]bool
}

// ROITempleBrazierNativeUse records the ordinary interaction's installed named
// incident and its admitted connection. Serial is the native producer's value;
// zero is valid. This record carries no device position or F4 acknowledgement.
type ROITempleBrazierNativeUse struct {
	NativeEvent     uint16 `json:"native_event"`
	PublicHash      uint32 `json:"public_hash"`
	Serial          uint32 `json:"serial"`
	SourceAdmission string `json:"source_admission"`
	SourceJoin      uint64 `json:"source_join"`
}

// NativeUse is produced by the admitted Temple ordinary-use consumer.
// Generation and Revision identify published interaction authority. Sequence is
// retained only for historical offline F4 scaffolding and must be zero when
// NativeUse is supplied; the authored Temple F4 producers are disabled.
type ROITempleBrazierRequest struct {
	AccountID     string                     `json:"account_id"`
	CharacterID   string                     `json:"character_id"`
	InstanceID    string                     `json:"instance_id"`
	StepKey       string                     `json:"step_key"`
	Slot          int                        `json:"slot"`
	Generation    int32                      `json:"generation"`
	Revision      int32                      `json:"revision"`
	Sequence      uint32                     `json:"sequence"`
	NativeUse     *ROITempleBrazierNativeUse `json:"native_use,omitempty"`
	PayloadSHA256 string                     `json:"payload_sha256"`
}

func validateROITempleBrazierUse(request ROITempleBrazierRequest) error {
	use := request.NativeUse
	if use == nil {
		if request.Sequence == 0 {
			return fmt.Errorf("historical Temple F4 fixture requires a sequence")
		}
		return nil
	}
	if request.Sequence != 0 || use.SourceJoin == 0 {
		return fmt.Errorf("invalid native Temple use source")
	}
	admission, err := hex.DecodeString(use.SourceAdmission)
	if err != nil || len(admission) != 32 || hex.EncodeToString(admission) != use.SourceAdmission {
		return fmt.Errorf("invalid native Temple use admission")
	}
	nonzero := false
	for _, value := range admission {
		nonzero = nonzero || value != 0
	}
	if !nonzero {
		return fmt.Errorf("invalid native Temple use admission")
	}
	var event uint16
	var identifier uint32
	switch request.Slot {
	case 9:
		event, identifier = 2884, 0xBC3294BF
	case 10:
		event, identifier = 2882, 0xBC3294BC
	case 11:
		event, identifier = 2883, 0xBC3294BD
	default:
		return fmt.Errorf("invalid native Temple use slot")
	}
	if use.NativeEvent != event || use.PublicHash != identifier {
		return fmt.Errorf("native Temple use incident does not match its brazier")
	}
	return nil
}

func roiBrazierEvent(key string, slot int) string {
	return fmt.Sprintf("roi-brazier/%s/%d", key, slot)
}

func (s *Store) ROITempleQuestState(ctx context.Context, account, cid string) (ROITempleQuestState, error) {
	var result ROITempleQuestState
	character, err := s.Character(ctx, cid)
	if err != nil {
		return result, err
	}
	if character.AccountID != account || s.accountID != "" && s.accountID != account {
		return result, fmt.Errorf("native Temple quest character ownership mismatch")
	}
	progress, err := s.ListQuestProgress(ctx, cid)
	if err != nil {
		return result, err
	}
	for _, state := range progress {
		if state.Definition.PublicHash == roiBrazierStepHash {
			if result.StepKey != "" {
				return result, fmt.Errorf("ambiguous Temple quest step")
			}
			result.StepKey, result.Active = state.RuntimeKeyHex, true
		}
	}
	if result.StepKey == "" {
		var raw string
		err := s.db.QueryRowContext(ctx, `SELECT receipt_json FROM quest_reward_claims WHERE character_id=? AND step_hash=?`, cid, roiBrazierStepHash).Scan(&raw)
		if errors.Is(err, sql.ErrNoRows) {
			return result, nil
		}
		if err != nil {
			return result, err
		}
		var claim QuestRewardClaim
		if err := json.Unmarshal([]byte(raw), &claim); err != nil {
			return result, err
		}
		result.StepKey = claim.RuntimeKeyHex
	}
	for index := range result.Lit {
		var count int
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM quest_fact_receipts WHERE character_id=? AND event_id=?`, cid, roiBrazierEvent(result.StepKey, index+9)).Scan(&count); err != nil {
			return result, err
		}
		result.Lit[index] = count == 1
	}
	return result, nil
}

func (s *Store) RecordROITempleBrazier(ctx context.Context, request ROITempleBrazierRequest) (QuestVendorActionResult, bool, error) {
	return retryReceipt(ctx, func(ctx context.Context) (QuestVendorActionResult, bool, error) {
		fail := func(err error) (QuestVendorActionResult, bool, error) { return QuestVendorActionResult{}, false, err }
		key, err := hex.DecodeString(request.StepKey)
		if err != nil || len(key) != 8 || request.Slot < 9 || request.Slot > 11 || request.Generation <= 0 || request.Revision <= 0 || s.accountID != "" && s.accountID != request.AccountID {
			return fail(fmt.Errorf("invalid native Temple brazier witness"))
		}
		if err := validateROITempleBrazierUse(request); err != nil {
			return fail(err)
		}
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return fail(err)
		}
		defer tx.Rollback()
		if _, err := lockQuestCharacterTx(ctx, tx, request.AccountID, request.CharacterID); err != nil {
			return fail(err)
		}
		event := roiBrazierEvent(request.StepKey, request.Slot)
		snapshot, err := nativeResultInstanceTx(ctx, tx, NativeActivityResultRequest{AccountID: request.AccountID, CharacterID: request.CharacterID,
			InstanceID: request.InstanceID, EventID: event, ActivityHash: roiTempleActivityHash, PayloadSHA256: request.PayloadSHA256})
		if err != nil || snapshot.Activity != "iron-temple" {
			if err == nil {
				err = fmt.Errorf("brazier requires the owned normal Iron Temple activity")
			}
			return fail(err)
		}
		result, found, err := loadJSONReceiptTx[QuestVendorActionResult](ctx, tx, `SELECT receipt_json FROM quest_fact_receipts WHERE character_id=? AND event_id=?`, request.CharacterID, event)
		if err != nil || found {
			return result, false, err
		}
		items, err := activeQuestItemsTx(ctx, tx, request.AccountID, request.CharacterID)
		if err != nil {
			return fail(err)
		}
		definition, known := investment.OrbisQuestByPublicHash(roiBrazierStepHash)
		owned := false
		for _, item := range items {
			owned = owned || item.key == request.StepKey && item.kind == definition.RawKind && item.publicHash == roiBrazierStepHash
		}
		if !known || !owned || len(definition.Objectives) != 1 || definition.Objectives[0].Target != 3 {
			return fail(fmt.Errorf("owned Lighting Our Way step required"))
		}
		count := int32(1)
		for slot := 9; slot <= 11; slot++ {
			var existing int
			if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM quest_fact_receipts WHERE character_id=? AND event_id=?`, request.CharacterID, roiBrazierEvent(request.StepKey, slot)).Scan(&existing); err != nil {
				return fail(err)
			}
			count += int32(existing)
		}
		if _, _, err := s.applyQuestProgressTx(ctx, tx, QuestProgressMutation{CharacterID: request.CharacterID, RuntimeKeyHex: request.StepKey,
			EventID: event, Mode: "set", Objectives: []QuestObjectiveChange{{Hash: definition.Objectives[0].Hash, Value: count}}}); err != nil {
			return fail(err)
		}
		result = QuestVendorActionResult{CharacterID: request.CharacterID, Outcome: "brazier-lit"}
		if count == 3 {
			if _, _, err := claimQuestRewardTx(ctx, tx, request.AccountID, request.CharacterID, request.StepKey, definition.RawKind, 0, false); err != nil {
				return fail(err)
			}
			if err := appendQuestClaimByKeyTx(ctx, tx, request.CharacterID, request.StepKey, &result); err != nil {
				return fail(err)
			}
		}
		encoded, err := marshalReceiptRequest(request)
		if err != nil {
			return fail(err)
		}
		if err := saveQuestFactReceiptTx(ctx, tx, request.CharacterID, event, encoded, result); err != nil {
			return fail(err)
		}
		if err := tx.Commit(); err != nil {
			return fail(err)
		}
		return result, true, nil
	})
}
