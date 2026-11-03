package bap

import (
	"bytes"
	"context"
	"fmt"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
)

const (
	ResourceParentProfile   uint32 = 1
	BAP7BTokenProfileLink   uint32 = 0x536956f0 // native 8080191c, resource1/class0
	BAP7BTokenPlayerProfile uint32 = 0x58c09878 // native 808017a5, resource1/class1
)

// publicPeerProfile builds the public Inspect page from the selected character,
// never by forwarding the subject's private resource4. Native 00772a80 looks up
// resource1/class1 with the selected character key; its build is at +0xb60.
// Preview construction separately resolves the class0 link before class1.
// Profile fields3/6 and the link's unrelated optional record remain absent.
func publicPeerProfile(ctx context.Context, subject *Session, account uint64) (ResourceParent, error) {
	parent := ResourceParent{Type: ResourceParentProfile, Key: account, Flags: 1}
	_, character, err := subject.accountProjectionState(ctx)
	if err != nil {
		return parent, err
	}
	world, err := BuildWorldCharacterResource(ctx, subject.server.Store, character.ID)
	if err != nil {
		return parent, err
	}
	fields, err := schemaFieldSpans(world.Body, SchemaWorldCharacter)
	if err != nil {
		return parent, err
	}
	items, err := subject.server.Store.ItemsForCharacter(ctx, character.ID)
	if err != nil {
		return parent, err
	}
	var equipped [20]uint64
	var references [20]SelectedReferenceEntry
	for slot := range references {
		kind, key := uint16(0x7fff), uint64(0)
		references[slot] = SelectedReferenceEntry{Kind: &kind, Key: &key}
	}
	publicItems := make([]db.Item, 0, len(equipped))
	for _, item := range items {
		slot, ok := rosterEquipmentSlots[item.Bucket]
		if item.Container != "equipped" || !ok {
			continue
		}
		key, e := parseHexUint64(item.RuntimeKeyHex)
		if e != nil || key == 0 || equipped[slot] != 0 || item.RawBAPKind < 0x8000 || item.RawBAPKind > 0xffff {
			return parent, fmt.Errorf("invalid or duplicate public equipment slot%d", slot)
		}
		kind := uint16(item.RawBAPKind)
		equipped[slot] = key
		references[slot] = SelectedReferenceEntry{Kind: &kind, Key: &key}
		publicItems = append(publicItems, item)
	}
	var w SchemaBitWriter
	for _, field := range fields[:3] {
		copySchemaBits(&w, world.Body, field.Start, field.End)
	}
	w.WriteBit(false) // field3: unqualified auxiliary collection
	writePublicEquipmentReferences(&w, references)
	w.WriteBit(true) // field5: equipped keys, native 808045da
	for _, key := range equipped {
		w.WriteUint(key, 64)
	}
	w.WriteBit(false)                  // field6: unqualified auxiliary record
	for _, field := range fields[3:] { // exact shared Build/Display schemas
		copySchemaBits(&w, world.Body, field.Start, field.End)
	}
	link := bapwire.ResourceProfileLink{Key: &account, TargetKey: &world.Key}
	parent.Children = []ResourceChild{
		{Token: BAP7BTokenProfileLink, Key: account, Body: link.Marshal()},
		{Token: BAP7BTokenPlayerProfile, Key: world.Key, Body: w.Bytes()},
	}
	states, err := loadRuntimeItemStates(ctx, subject.server.Store, character.ID, publicItems)
	if err != nil {
		return parent, err
	}
	// Stable slot order makes the receipt compare the complete current projection.
	for _, key := range equipped {
		if key != 0 {
			parent.Children = append(parent.Children, ResourceChild{Token: BAP7BTokenRuntimeItem, Key: key, Body: BuildRuntimeItemState(states[key])})
		}
	}
	return parent, nil
}

// Native 008208b8 reads profile+0x830+index*0x20 before looking up that row's
// key in resource1/class3. These twenty 808016e0 references use the same
// equipment-slot order as field5's keys, rather than private inventory slots.
func writePublicEquipmentReferences(w *SchemaBitWriter, entries [20]SelectedReferenceEntry) {
	w.WriteBit(true)  // profile field4: 808047b7 at +828
	w.WriteBit(false) // unknown optional word at wrapper+0
	w.WriteBit(true)  // fixed twenty-reference array 808046fe at wrapper+8
	for _, entry := range entries {
		writeOptionalSelectedUint16(w, entry.Kind)
		writeOptionalSelectedUint64(w, entry.Key)
		for range 3 {
			w.WriteBit(false) // reference+10/+14/+18 are not public projection inputs
		}
	}
}

func peerPageSource(ctx context.Context, sub *peerDetailsSubscription) ([]byte, error) {
	if sub.kind == ResourceParentProfile {
		parent, err := publicPeerProfile(ctx, sub.scope.subject, sub.account)
		if err != nil {
			return nil, err
		}
		return (ResourceList{Parents: []ResourceParent{parent}}).MarshalPayload()
	}
	roster, err := publicDetailsRoster(ctx, sub.scope.subject, sub.account)
	if err != nil {
		return nil, err
	}
	return detailsRosterBytes(roster)
}

func (s *Session) sendPeerProfile(ctx context.Context, sub *peerDetailsSubscription) (bool, error) {
	parent := ResourceParent{Type: ResourceParentProfile, Key: sub.account, Flags: 1}
	receipt := &peerDetailsPublication{subscription: sub, withdrawal: !sub.active.Load()}
	if !receipt.withdrawal {
		var err error
		parent, err = publicPeerProfile(ctx, sub.scope.subject, sub.account)
		if err != nil {
			return false, err
		}
		receipt.source, err = (ResourceList{Parents: []ResourceParent{parent}}).MarshalPayload()
		if err != nil {
			return false, err
		}
		if bytes.Equal(receipt.source, sub.last) {
			return false, nil
		}
	}
	messages, err := s.ownedResourceMessages(ctx, ResourceList{Parents: []ResourceParent{parent}})
	if err != nil {
		return false, err
	}
	for i := range messages {
		messages[i].publicPeerResource = true
		messages[i].peerDetailsPublication = receipt
	}
	if err := s.enqueueBatchAndWait(ctx, messages); err != nil {
		return false, err
	}
	if receipt.written.Load() && !receipt.withdrawal {
		sub.last = append(sub.last[:0], receipt.source...)
	}
	return receipt.written.Load(), nil
}

func (s *Session) sendPeerPageWithdrawal(ctx context.Context, sub *peerDetailsSubscription) (bool, error) {
	if sub.kind == ResourceParentProfile {
		return s.sendPeerProfile(ctx, sub)
	}
	return s.sendPeerDetails(ctx, sub, nil)
}

// Called after committed owned equipment publication. Shared lifetime hooks
// already withdraw these pages on selection, departure and session retirement.
func (s *Session) refreshPeerProfiles(ctx context.Context) error {
	if s.server == nil || s.server.Registry == nil {
		return nil
	}
	for _, peer := range s.server.Registry.sessionsForRole("main") {
		if err := peer.refreshPeerDetails(ctx, s); err != nil {
			return err
		}
	}
	return nil
}
