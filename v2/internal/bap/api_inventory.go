package bap

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

// BuildAPIInventoryUpdate strips initialization-only activity/Director state
// from the existing inventory projection. API updates must never replay those
// fields into a running mission. Rebuild membership/equipment prefixes sparsely.
func BuildAPIInventoryUpdate(ctx context.Context, store *db.Store, cid string, sequence uint32) ([]byte, error) {
	payload, e := ProjectCharacterInventory(ctx, store, cid, sequence)
	if e != nil {
		return nil, e
	}
	list, e := ParseResourceListPayload(payload)
	if e != nil {
		return nil, e
	}
	c, err := store.Character(ctx, cid)
	if err != nil {
		return nil, err
	}
	account, err := store.Account(ctx, c.AccountID)
	if err != nil {
		return nil, err
	}
	accountKey, err := parseHexUint64(account.ParentKeyHex)
	if err != nil {
		return nil, err
	}
	characterKey, err := parseHexUint64(c.RuntimeKeyHex)
	if err != nil {
		return nil, err
	}
	parent := ResourceParent{Type: ResourceParentInvestment, Key: accountKey, Sequence: sequence}
	for _, p := range list.Parents {
		if p.Type != ResourceParentInvestment {
			continue
		}
		for _, child := range p.Children {
			switch child.Token {
			case runtimeItemChildToken:
				parent.Children = append(parent.Children, child)
			case selectedCharacterSummaryChildToken:
				if child.Key != characterKey {
					continue
				}
				count, entries, present, e := decodeSelectedReferencePrefix(child.Body)
				if e != nil {
					return nil, e
				}
				if present {
					body, e := buildSelectedReferenceDeltaBody(count, entries)
					if e != nil {
						return nil, e
					}
					parent.Children = append(parent.Children, ResourceChild{Token: child.Token, Key: child.Key, Body: body})
				}
				equipment, has, e := selectedEquipmentPrefix(child.Body)
				if e != nil {
					return nil, e
				}
				if has {
					parent.Children = append(parent.Children, ResourceChild{Token: child.Token, Key: child.Key, Body: buildSelectedEquipmentBody(equipment)})
				}
			}
		}
	}
	items, err := store.ItemsForCharacter(ctx, cid)
	if err != nil {
		return nil, err
	}
	c, err = store.Character(ctx, cid)
	if err != nil {
		return nil, err
	}
	accountStore, err := store.WithAccount(ctx, c.AccountID)
	if err != nil {
		return nil, err
	}
	currencies, err := accountStore.AccountCurrencies(ctx)
	if err != nil {
		return nil, err
	}
	accountBody, err := buildStoredAccountReferences(items, currencies)
	if err != nil {
		return nil, err
	}
	parent.Children = append(parent.Children, ResourceChild{Token: accountSummaryChildToken, Key: accountKey, Body: accountBody})
	if len(parent.Children) == 0 {
		return nil, fmt.Errorf("no inventory delta")
	}
	return (ResourceList{Parents: []ResourceParent{parent}}).MarshalPayload()
}
func (s *Session) pushAPIInventory(ctx context.Context, event DebugEvent) error {
	if s.role != "main" {
		return nil
	}
	s.questSyncMu.Lock()
	defer s.questSyncMu.Unlock()
	cid, e := s.selectedCharacterID(ctx)
	if e != nil {
		return e
	}
	var requested struct {
		CharacterID string `json:"character_id"`
	}
	if len(event.Payload) > 0 {
		if e = json.Unmarshal(event.Payload, &requested); e != nil {
			return e
		}
		if requested.CharacterID != "" && requested.CharacterID != cid {
			return nil
		}
	}
	if err := s.server.Store.DeliverPendingStackAwards(ctx, cid); err != nil {
		return err
	}
	account, _, e := s.accountProjectionState(ctx)
	if e != nil {
		return e
	}
	questChanges, questsChanged, e := s.reconcileCurrentQuestState(ctx, account.ID, cid)
	if e != nil {
		return e
	}
	questChanges, retainedClaims, e := s.currentQuestPublication(ctx, cid, questChanges)
	if e != nil {
		return e
	}
	resourceSequence, sequenceErr := s.nextResourceSeq(ctx)
	if sequenceErr != nil {
		return sequenceErr
	}
	var payload []byte
	if questsChanged || retainedClaims {
		payload, e = BuildQuestInventoryUpdate(ctx, s.server.Store, cid, resourceSequence, questChanges.RetiredKeys, questChanges.NativeValuesUpdated)
	} else {
		payload, e = BuildAPIInventoryUpdate(ctx, s.server.Store, cid, resourceSequence)
	}
	if e != nil {
		return e
	}
	items, e := s.server.Store.ItemsForCharacter(ctx, cid)
	if e != nil {
		return e
	}
	character, e := s.server.Store.Character(ctx, cid)
	if e != nil {
		return e
	}
	body, e := buildGameplayEquipmentBody(items, character.Class)
	if e != nil {
		return e
	}
	// Equipment identity alone leaves the previous gun's stats and intrinsic
	// perks active (the first Khvostov then used a 12-round default magazine).
	// Publish the new owned build in the same world delta as its equipment.
	talents, e := s.server.Store.ItemTalentsForCharacter(ctx, cid)
	if e != nil {
		return e
	}
	values, _, e := loadCharacterProgressions(ctx, s.server.Store, character)
	if e != nil {
		return e
	}
	body, e = projectStoredWorldMetadata(body, character, values, items, talents, true)
	if e != nil {
		return e
	}
	parentKey, characterKey, err := ownedInvestmentKeys(ctx, s.server.Store, cid)
	if err != nil {
		return err
	}
	messages := []outboundMessage{}
	if len(body) > 0 {
		world := ResourceList{Parents: []ResourceParent{{Type: ResourceParentWorld, Key: parentKey, Sequence: s.nextResourceSeqForParent(ctx, 0, parentKey, 1), Children: []ResourceChild{{Token: BAP7BTokenCharacterState, Key: characterKey, Body: body}}}}}
		worldPayload, e := world.MarshalPayload()
		if e != nil {
			return e
		}
		messages = append(messages, outboundEncryptedMessage(MsgResourceList, s.nextAppSeq(ctx), worldPayload))
	}
	messages = append(messages, outboundEncryptedMessage(MsgResourceList, s.nextAppSeq(ctx), payload))
	return s.enqueueBatchAndWait(ctx, messages)
}

// Project committed inventory and discovery together through the ordinary
// investment codecs. Retries always read current DB state; no captured item
// identities or initial activity state are restored into the running client.
func (s *Session) pushInventoryAndHistory(ctx context.Context, characterID string, slots []int) error {
	selected, err := s.selectedCharacterID(ctx)
	if err != nil {
		return err
	}
	if s.role != "main" || selected != characterID {
		return nil
	}
	payload, _ := json.Marshal(map[string]string{"character_id": characterID})
	if err := s.pushAPIInventory(ctx, DebugEvent{Type: "api_inventory_sync", Payload: payload}); err != nil {
		return err
	}
	if len(slots) == 0 {
		return nil
	}
	sequence, err := s.nextResourceSeq(ctx)
	if err != nil {
		return err
	}
	inventory, err := ProjectCharacterInventory(ctx, s.server.Store, characterID, sequence)
	if err != nil {
		return err
	}
	history, err := selectedHistoryDeltaFromInventory(inventory, slots)
	if err != nil {
		return err
	}
	parentKey, characterKey, err := ownedInvestmentKeys(ctx, s.server.Store, characterID)
	if err != nil {
		return err
	}
	update, err := (ResourceList{Parents: []ResourceParent{{Type: ResourceParentInvestment, Key: parentKey, Sequence: sequence, Children: []ResourceChild{{Token: selectedCharacterSummaryChildToken, Key: characterKey, Body: history}}}}}).MarshalPayload()
	if err != nil {
		return err
	}
	return s.enqueueBatchAndWait(ctx, []outboundMessage{outboundEncryptedMessage(MsgResourceList, s.nextAppSeq(ctx), update)})
}
