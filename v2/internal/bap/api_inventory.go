package bap

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sort"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// BuildAPIInventoryUpdate strips initialization-only activity/Director state
// from the existing inventory projection. API updates must never replay those
// fields into a running mission. Rebuild membership/equipment and only the
// represented buckets' stored discovery history sparsely.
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
	discoveries := make(map[int]bool)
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
					for _, entry := range entries {
						if entry.Kind == nil || entry.Key == nil || *entry.Key == 0 {
							continue
						}
						definition, known := investment.APIItemByRawKind(*entry.Kind)
						if !known {
							continue
						}
						if flag, known := investment.InventoryDiscoveryFlag(definition.BucketHash); known {
							discoveries[flag.SourceSlot] = true
						}
					}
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
	if len(discoveries) != 0 {
		// Publish acquired facts for this character's represented buckets.
		// False/unknown entries remain absent: inventory updates do not clear
		// history or infer discovery from initial baseline membership.
		slots := make([]int, 0, len(discoveries))
		for slot := range discoveries {
			slots = append(slots, slot)
		}
		sort.Ints(slots)
		values, err := selectedHistoryValuesFromInventory(payload, slots)
		if err != nil {
			return nil, err
		}
		for slot, value := range values {
			if value != uint64(investment.HistoryTrue) {
				delete(values, slot)
			}
		}
		if len(values) != 0 {
			parent.Children = append(parent.Children, ResourceChild{Token: selectedCharacterSummaryChildToken, Key: characterKey, Body: buildSelectedHistoryDelta(values)})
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
		payload, e = BuildQuestInventoryUpdateForBuild(ctx, s.server.Store, cid, resourceSequence, questChanges.RetiredKeys, questChanges.NativeValuesUpdated, s.activityBuild())
	} else {
		payload, e = BuildAPIInventoryUpdateForBuild(ctx, s.server.Store, cid, resourceSequence, s.activityBuild())
	}
	if e != nil {
		return e
	}
	worldChild, e := s.inventoryWorldUpdate(ctx, cid)
	if e != nil {
		return e
	}
	parentKey, _, err := ownedInvestmentKeys(ctx, s.server.Store, cid)
	if err != nil {
		return err
	}
	messages := []outboundMessage{}
	if len(worldChild.Body) > 0 {
		world := ResourceList{Parents: []ResourceParent{{Type: ResourceParentWorld, Key: parentKey, Sequence: s.nextResourceSeqForParent(ctx, 0, parentKey, 1), Children: []ResourceChild{worldChild}}}}
		worldPayload, e := world.MarshalPayload()
		if e != nil {
			return e
		}
		messages = append(messages, outboundEncryptedMessage(MsgResourceList, s.nextAppSeq(ctx), worldPayload))
	}
	messages = append(messages, outboundEncryptedMessage(MsgResourceList, s.nextAppSeq(ctx), payload))
	if err := s.enqueueBatchAndWait(ctx, messages); err != nil {
		return err
	}
	s.notePeerDetailsChanged()
	if err := s.refreshPeerProfiles(ctx); err != nil {
		// The caller's inventory is already committed. A remote observer's
		// failed publication must not turn a successful owned action into an error.
		slog.Warn("public profile update failed", "session_id", s.id, "err", err)
	}
	return nil
}

func (s *Session) inventoryWorldUpdate(ctx context.Context, cid string) (ResourceChild, error) {
	if s.activityBuild() == bapwire.ClientBuildOrbis56578 {
		return worldCharacterForBuild(ctx, s.server.Store, cid, s.activityBuild())
	}
	items, err := s.server.Store.ItemsForCharacter(ctx, cid)
	if err != nil {
		return ResourceChild{}, err
	}
	character, err := s.server.Store.Character(ctx, cid)
	if err != nil {
		return ResourceChild{}, err
	}
	body, err := buildGameplayEquipmentBody(items, character.Class)
	if err != nil {
		return ResourceChild{}, err
	}
	// Equipment identity alone leaves the previous weapon's stats active.
	// Keep the existing PS3 owned build projection with its equipment delta.
	talents, err := s.server.Store.ItemTalentsForCharacter(ctx, cid)
	if err != nil {
		return ResourceChild{}, err
	}
	values, _, err := loadCharacterProgressions(ctx, s.server.Store, character)
	if err != nil {
		return ResourceChild{}, err
	}
	body, err = projectStoredWorldMetadata(body, character, values, items, talents, true)
	if err != nil {
		return ResourceChild{}, err
	}
	key, err := parseHexUint64(character.RuntimeKeyHex)
	if err != nil {
		return ResourceChild{}, err
	}
	return ResourceChild{Token: BAP7BTokenCharacterState, Key: key, Body: body}, nil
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
	if len(slots) == 0 || s.activityBuild() == bapwire.ClientBuildOrbis56578 {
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
