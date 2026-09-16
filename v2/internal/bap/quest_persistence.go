package bap

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

// ProjectPersistedQuestProgress overlays only DB-managed active quest instances.
// Applying it at the outbound boundary also covers captured launch/catch-up
// packets, which otherwise restore stale counters or quest-slot membership.
func ProjectPersistedQuestProgress(ctx context.Context, store *db.Store, characterID string, payload []byte) ([]byte, error) {
	payload, err := projectActiveQuestProgress(ctx, store, characterID, payload)
	if err != nil {
		return nil, err
	}
	payload, err = projectQuestRewardClaims(ctx, store, characterID, payload)
	if err != nil {
		return nil, err
	}
	payload, err = projectBountyRedemptions(ctx, store, characterID, payload)
	if err != nil {
		return nil, err
	}
	payload, err = projectStoredCharacterReferences(ctx, store, characterID, payload)
	if err != nil {
		return nil, err
	}
	return ProjectStoredProgression(ctx, store, characterID, payload)
}
func projectActiveQuestProgress(ctx context.Context, store *db.Store, characterID string, payload []byte) ([]byte, error) {
	progress, err := store.ListQuestProgress(ctx, characterID)
	if err != nil || len(progress) == 0 {
		return payload, err
	}
	refs, err := store.ListSelectedItemReferences(ctx, characterID)
	if err != nil {
		return nil, err
	}
	refsByKey := map[string]db.SelectedItemReference{}
	for _, ref := range refs {
		refsByKey[ref.RuntimeKeyHex] = ref
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		return nil, err
	}
	for pi := range list.Parents {
		parent := &list.Parents[pi]
		if parent.Type != ResourceParentInvestment || parent.Key != defaultAccountParentKey {
			continue
		}
		summary := false
		membership := false
		for _, child := range parent.Children {
			if child.Token == selectedCharacterSummaryChildToken {
				summary = true
				_, _, present, e := apiMembershipPrefix(child.Body)
				if e != nil {
					return nil, e
				}
				membership = membership || present
			}
		}
		overlayRefs := []db.SelectedItemReference{}
		for _, state := range progress {
			ref, active := refsByKey[state.RuntimeKeyHex]
			if !active || ref.RawBAPKind != int(state.Definition.RawKind) {
				continue
			}
			key, err := parseHexUint64(state.RuntimeKeyHex)
			if err != nil {
				return nil, err
			}
			touched := false
			hasFull := false
			for _, child := range parent.Children {
				if child.Token != runtimeItemChildToken || child.Key != key {
					continue
				}
				touched = true
				if len(child.Body) == itemRowBodyLen && uint16(readMSBUintBits(child.Body, itemKindBitOffset, itemKindBitWidth)) == state.Definition.RawKind {
					hasFull = true
				}
			}
			if !summary && !touched {
				continue
			}
			kept := make([]ResourceChild, 0, len(parent.Children)+2)
			itemFields := []ResourceChild{}
			for _, child := range parent.Children {
				if child.Token == runtimeItemChildToken && child.Key == key {
					if len(child.Body) == 0 {
						continue
					} // DB still owns this active item.
					if _, err := DecodeQuestObjectiveDelta(child.Body); err == nil {
						continue
					}
					if len(child.Body) == itemRowBodyLen && uint16(readMSBUintBits(child.Body, itemKindBitOffset, itemKindBitWidth)) != state.Definition.RawKind {
						continue
					}
					itemFields = append(itemFields, child)
					continue
				}
				// Preserve unrelated item fields (e.g. progression/perk deltas).
				kept = append(kept, child)
			}
			kept = append(kept, itemFields...)
			if summary && !hasFull {
				kept = append(kept, ResourceChild{Token: runtimeItemChildToken, Key: key, Body: projectQuestRuntimeRow(key, state.Definition.RawKind, 0)})
			}
			body, err := BuildQuestObjectiveDelta(state.Values[:])
			if err != nil {
				return nil, err
			}
			kept = append(kept, ResourceChild{Token: runtimeItemChildToken, Key: key, Body: body})
			parent.Children = kept
			if summary && !membership {
				overlayRefs = append(overlayRefs, ref)
			}
		}
		if child, ok, err := buildSelectedReferenceOverlayChild(overlayRefs); err != nil {
			return nil, err
		} else if ok {
			// The inventory projector and outbound boundary may both apply this
			// overlay. Keep only one identical reference delta.
			kept := parent.Children[:0]
			for _, prior := range parent.Children {
				if prior.Token != child.Token || prior.Key != child.Key || !bytes.Equal(prior.Body, child.Body) {
					kept = append(kept, prior)
				}
			}
			parent.Children = kept
			parent.Children = append(parent.Children, child)
		}
	}
	return list.MarshalPayload()
}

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
	characterID, err := s.selectedCharacterID(ctx)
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
	parent := ResourceParent{Type: ResourceParentInvestment, Key: defaultAccountParentKey, Sequence: s.nextResourceSeq(ctx)}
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
func projectQuestRewardClaims(ctx context.Context, store *db.Store, cid string, payload []byte) ([]byte, error) {
	claims, err := store.ListQuestRewardClaims(ctx, cid)
	if err != nil || len(claims) == 0 {
		return payload, err
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		return nil, err
	}
	for i := range list.Parents {
		p := &list.Parents[i]
		if p.Type != ResourceParentInvestment || p.Key != defaultAccountParentKey {
			continue
		}
		retired := map[uint64]bool{}
		for _, c := range claims {
			key, err := parseHexUint64(c.RuntimeKeyHex)
			if err != nil {
				return nil, err
			}
			retired[key] = true
		}
		children := p.Children[:0]
		for _, child := range p.Children {
			if child.Token != runtimeItemChildToken || !retired[child.Key] {
				children = append(children, child)
			}
		}
		p.Children = children
	}
	return list.MarshalPayload()
}
