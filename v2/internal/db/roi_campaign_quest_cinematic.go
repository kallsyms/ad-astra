package db

import (
	"context"
	"fmt"
	"reflect"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

const roiSwordSourceStepHash uint32 = 1176783853
const roiSwordCinematicHash uint32 = 2839046506
const roiSwordCinematicKind = "orbis56578_roi_cinematic_peace"
const roiSwordRewardEvent = "roi-cinematic-reward/1176783853"

type preparedNativeCinematicReward struct {
	SourceKey         string                       `json:"source_key"`
	SourceStepHash    uint32                       `json:"source_step_hash"`
	DefinitionVersion string                       `json:"definition_version"`
	Items             []investment.QuestRewardItem `json:"items"`
}

func roiSwordSourceClaimTx(ctx context.Context, tx *transaction, cid string) (QuestRewardClaim, investment.QuestRewardPolicy, bool, error) {
	definition, known := investment.OrbisQuestByPublicHash(roiSwordSourceStepHash)
	if !known {
		return QuestRewardClaim{}, investment.QuestRewardPolicy{}, false, fmt.Errorf("sword source definition unavailable")
	}
	transition, known := investment.QuestStepTransitionByKind(definition.RawKind)
	if !known || transition.Reward == nil || transition.Reward.Cinematic == nil || transition.Reward.Cinematic.Kind != roiSwordCinematicKind || transition.Reward.Cinematic.ActivityHash != roiSwordCinematicHash {
		return QuestRewardClaim{}, investment.QuestRewardPolicy{}, false, fmt.Errorf("sword cinematic policy unavailable")
	}
	claim, found, err := loadJSONReceiptTx[QuestRewardClaim](ctx, tx,
		`SELECT receipt_json FROM quest_reward_claims WHERE character_id=? AND step_hash=?`, cid, roiSwordSourceStepHash)
	if err != nil || !found {
		return claim, *transition.Reward, found, err
	}
	if claim.CharacterID != cid || claim.StepHash != roiSwordSourceStepHash || claim.RuntimeKeyHex == "" || claim.DefinitionVersion != transition.DefinitionVersion || !claim.CompletedProgress.ObjectivesComplete || !reflect.DeepEqual(claim.CompletedProgress.Definition, definition) {
		return QuestRewardClaim{}, investment.QuestRewardPolicy{}, false, fmt.Errorf("earned sword source claim changed")
	}
	return claim, *transition.Reward, true, nil
}

func prepareROICinematicRewardTx(ctx context.Context, tx *transaction, request NativeActivityResultRequest, kind string) (*preparedNativeQuest, bool, error) {
	if request.ActivityHash != roiSwordCinematicHash || kind != roiSwordCinematicKind {
		return nil, false, nil
	}
	claim, policy, found, err := roiSwordSourceClaimTx(ctx, tx, request.CharacterID)
	if err != nil || !found {
		// An empty prepared decision is deliberate. A claim earned after this
		// film's native publication was prepared cannot acquire old credit.
		return nil, true, err
	}
	_, delivered, err := loadJSONReceiptTx[QuestVendorActionResult](ctx, tx,
		`SELECT receipt_json FROM quest_fact_receipts WHERE character_id=? AND event_id=?`, request.CharacterID, roiSwordRewardEvent)
	if err != nil || delivered {
		return nil, true, err
	}
	return &preparedNativeQuest{Cinematic: &preparedNativeCinematicReward{
		SourceKey: claim.RuntimeKeyHex, SourceStepHash: claim.StepHash,
		DefinitionVersion: claim.DefinitionVersion, Items: policy.Items,
	}}, true, nil
}

func commitROICinematicRewardTx(ctx context.Context, tx *transaction, request NativeActivityResultRequest, kind string, prepared preparedNativeCinematicReward) (QuestVendorActionResult, error) {
	if request.ActivityHash != roiSwordCinematicHash || kind != roiSwordCinematicKind || prepared.SourceStepHash != roiSwordSourceStepHash {
		return QuestVendorActionResult{}, fmt.Errorf("prepared cinematic reward identity changed")
	}
	claim, policy, found, err := roiSwordSourceClaimTx(ctx, tx, request.CharacterID)
	if err != nil {
		return QuestVendorActionResult{}, err
	}
	if !found || prepared.SourceKey != claim.RuntimeKeyHex || prepared.DefinitionVersion != claim.DefinitionVersion || !reflect.DeepEqual(prepared.Items, policy.Items) {
		return QuestVendorActionResult{}, fmt.Errorf("prepared cinematic reward source changed")
	}
	encodedRequest, err := marshalReceiptRequest(prepared)
	if err != nil {
		return QuestVendorActionResult{}, err
	}
	result, delivered, err := loadCheckedJSONReceiptTx[QuestVendorActionResult](ctx, tx, encodedRequest,
		"cinematic reward source reused with changed parameters",
		`SELECT request_json,receipt_json FROM quest_fact_receipts WHERE character_id=? AND event_id=?`, request.CharacterID, roiSwordRewardEvent)
	if err != nil || delivered {
		return result, err
	}
	result = QuestVendorActionResult{CharacterID: request.CharacterID, Outcome: "cinematic-reward"}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	for _, reward := range prepared.Items {
		definition, known := investment.APIItemByHash(reward.Hash)
		if !known || definition.RawKind != reward.RawKind || reward.Quantity != 1 {
			return QuestVendorActionResult{}, fmt.Errorf("invalid prepared cinematic item")
		}
		allocated, err := nextItemRuntimeKeyTx(ctx, tx)
		if err != nil {
			return QuestVendorActionResult{}, err
		}
		key := fmt.Sprintf("%016x", allocated)
		if err := insertQuestRewardWithOverflowTx(ctx, tx, backpackGrant(definition, request.AccountID, request.CharacterID, key, reward.Quantity, reward.ItemLevel), reward.PostmasterOverflow, now); err != nil {
			return QuestVendorActionResult{}, err
		}
		if err := applyQuestRewardTalentsTx(ctx, tx, key, reward); err != nil {
			return QuestVendorActionResult{}, err
		}
		result.GrantedKeys = append(result.GrantedKeys, key)
	}
	if err := saveQuestFactReceiptTx(ctx, tx, request.CharacterID, roiSwordRewardEvent, encodedRequest, result); err != nil {
		return QuestVendorActionResult{}, err
	}
	return result, nil
}
