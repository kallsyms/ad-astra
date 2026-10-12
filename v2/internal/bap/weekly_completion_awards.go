package bap

import (
	"context"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

// Rebuild committed weekly rewards before the ordinary delivered-loot early
// return. A prior receipt gates entitlement; current DB state owns publication,
// so retries cannot rewind reputation earned after that completion.
func (s *Session) pushWeeklyCompletionAwards(ctx context.Context, characterID string, receipt db.ActivityAward) error {
	if len(receipt.AccountWeekly) == 0 && len(receipt.Weekly) == 0 {
		return nil
	}
	if err := s.pushInventoryAndHistory(ctx, characterID, nil); err != nil {
		return err
	}
	progressionBundle := false
	for _, bundle := range receipt.Weekly {
		progressionBundle = progressionBundle || len(bundle.Progressions) != 0
	}
	if !progressionBundle {
		return nil
	}
	selected, err := s.selectedCharacterID(ctx)
	if err != nil {
		return err
	}
	if s.role != "main" || selected != characterID {
		return fmt.Errorf("weekly progression publication requires the owned main character")
	}
	progressions, err := s.server.Store.ListRewardProgressions(ctx, characterID)
	if err != nil {
		return err
	}
	parentKey, characterKey, err := ownedInvestmentKeys(ctx, s.server.Store, characterID)
	if err != nil {
		return err
	}
	sequence, err := s.nextResourceSeq(ctx)
	if err != nil {
		return err
	}
	payload, err := (ResourceList{Parents: []ResourceParent{{
		Type: ResourceParentInvestment, Key: parentKey, Sequence: sequence,
		Children: []ResourceChild{{Token: selectedCharacterSummaryChildToken, Key: characterKey,
			Body: buildBountyProgressionDelta(progressions, nil)}},
	}}}).MarshalPayload()
	if err != nil {
		return err
	}
	return s.enqueueBatchAndWait(ctx, []outboundMessage{outboundEncryptedMessage(MsgResourceList, s.nextAppSeq(ctx), payload)})
}
