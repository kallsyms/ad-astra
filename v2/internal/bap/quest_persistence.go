package bap

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

// Sync only reads saved progress. Persistence happens once before dispatch,
// never once per connected session. A failed send can safely be retried.
func (s *Session) pushPersistedQuestProgress(ctx context.Context, payload json.RawMessage) error {
	var request struct {
		CharacterID string `json:"character_id"`
	}
	if err := json.Unmarshal(payload, &request); err != nil {
		return err
	}
	return s.pushPersistedQuestMutation(ctx, request.CharacterID, db.QuestVendorActionResult{})
}

// Source callers retain their own transaction receipt across write failures.
// Character-only refreshes publish current membership without borrowing old
// deletions from unrelated claims.
func (s *Session) pushPersistedQuestMutation(ctx context.Context, requestedCharacter string, changes db.QuestVendorActionResult) error {
	s.questSyncMu.Lock()
	defer s.questSyncMu.Unlock()
	if s.role != "main" {
		return nil
	}
	account, character, err := s.accountProjectionState(ctx)
	characterID := character.ID
	if err != nil {
		return err
	}
	if requestedCharacter == "" {
		return fmt.Errorf("character_id required")
	}
	if characterID != requestedCharacter {
		return nil
	}
	reconciled, _, err := s.reconcileCurrentQuestState(ctx, account.ID, characterID)
	if err != nil {
		return err
	}
	changes, err = mergeQuestMutationResults(changes, reconciled)
	if err != nil {
		return err
	}
	changes, retained, err := s.currentQuestPublication(ctx, characterID, changes)
	if err != nil {
		return err
	}
	progress, err := s.server.Store.ListQuestProgress(ctx, characterID)
	if err != nil {
		return err
	}
	if len(progress) == 0 && !retained && len(changes.RetiredKeys) == 0 && len(changes.GrantedKeys) == 0 {
		return nil
	}
	resourceSequence, sequenceErr := s.nextResourceSeq(ctx)
	if sequenceErr != nil {
		return sequenceErr
	}
	body, err := BuildQuestInventoryUpdateForBuild(ctx, s.server.Store, characterID, resourceSequence, changes.RetiredKeys, changes.NativeValuesUpdated, s.activityBuild())
	if err != nil {
		return err
	}
	return s.enqueueBatchAndWait(ctx, []outboundMessage{outboundEncryptedMessage(MsgResourceList, s.nextAppSeq(ctx), body)})
}
