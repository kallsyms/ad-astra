package bap

import (
	"context"
	"encoding/json"
	"fmt"
)

// Sync only reads saved progress. Persistence happens once before dispatch,
// never once per connected session. A failed send can safely be retried.
func (s *Session) pushPersistedQuestProgress(ctx context.Context, payload json.RawMessage) error {
	s.questSyncMu.Lock()
	defer s.questSyncMu.Unlock()
	if s.role != "main" {
		return nil
	}
	var request struct {
		CharacterID string `json:"character_id"`
	}
	if err := json.Unmarshal(payload, &request); err != nil {
		return err
	}
	_, character, err := s.accountProjectionState(ctx)
	characterID := character.ID
	if err != nil {
		return err
	}
	if request.CharacterID == "" {
		return fmt.Errorf("character_id required")
	}
	if characterID != request.CharacterID {
		return nil
	}
	claims, err := s.server.Store.ListQuestRewardClaims(ctx, characterID)
	if err != nil {
		return err
	}
	if len(claims) > 0 {
		return s.pushCharacterInventory(ctx)
	}
	progress, err := s.server.Store.ListQuestProgress(ctx, characterID)
	if err != nil {
		return err
	}
	if len(progress) == 0 {
		return nil
	}
	parentKey, _, err := ownedInvestmentKeys(ctx, s.server.Store, characterID)
	if err != nil {
		return err
	}
	resourceSequence, sequenceErr := s.nextResourceSeq(ctx)
	if sequenceErr != nil {
		return sequenceErr
	}
	parent := ResourceParent{Type: ResourceParentInvestment, Key: parentKey, Sequence: resourceSequence}
	for _, state := range progress {
		key, err := parseHexUint64(state.RuntimeKeyHex)
		if err != nil {
			return err
		}
		body, err := BuildQuestObjectiveDelta(state.Values[:])
		if err != nil {
			return err
		}
		parent.Children = append(parent.Children, ResourceChild{Token: runtimeItemChildToken, Key: key, Body: body})
	}
	body, err := (ResourceList{Parents: []ResourceParent{parent}}).MarshalPayload()
	if err != nil {
		return err
	}
	return s.enqueue(ctx, outboundEncryptedMessage(MsgResourceList, s.nextAppSeq(ctx), body))
}

// Retired quest rows can still occur in capture-backed bootstrap packets. Keep
// stale rows out of later packets. A deletion is sent only at the live claim.
