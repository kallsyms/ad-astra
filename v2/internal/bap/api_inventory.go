package bap

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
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
				count, entries, present, e := apiMembershipPrefix(child.Body)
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
	payload, e := BuildAPIInventoryUpdate(ctx, s.server.Store, cid, s.nextResourceSeq(ctx))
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
	progressions, e := s.server.Store.ListRewardProgressions(ctx, cid)
	if e != nil {
		return e
	}
	var profile struct {
		Initial [][3]int32 `json:"initial_progressions"`
	}
	if e = json.Unmarshal([]byte(character.ProgressionJSON), &profile); e != nil {
		return e
	}
	values := make([][3]int32, 127)
	copy(values, profile.Initial)
	for _, p := range progressions {
		if p.Slot < 0 || p.Slot >= len(values) {
			return fmt.Errorf("invalid progression slot")
		}
		values[p.Slot] = p.Values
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

// Unlike selectedReferencePrefix's lookup map, keep explicit zero-key entries:
// these clear slots when an item leaves a character's inventory.
func apiMembershipPrefix(body []byte) (*uint32, []SelectedReferenceEntry, bool, error) {
	r := newBubbleReader(body)
	skipSelectedAppearancePrefix(r)
	if !r.bit() {
		return nil, nil, false, r.err
	}
	var count *uint32
	if r.bit() {
		v := uint32(r.u(32)) ^ 0x80000000
		count = &v
	}
	entries := []SelectedReferenceEntry{}
	present := r.bit()
	if present {
		for slot := 0; slot < investment.SelectedReferenceCapacity; slot++ {
			e := SelectedReferenceEntry{Slot: slot}
			if r.bit() {
				v := uint16(r.u(16))
				e.Kind = &v
			}
			if r.bit() {
				v := r.u(64)
				e.Key = &v
			}
			for n := range e.Meta {
				if r.bit() {
					v := int32(uint32(r.u(32)) ^ 0x80000000)
					e.Meta[n] = &v
				}
			}
			if e.Kind != nil || e.Key != nil || e.Meta[0] != nil || e.Meta[1] != nil || e.Meta[2] != nil {
				entries = append(entries, e)
			}
		}
	}
	return count, entries, present || count != nil, r.err
}
