package bap

import (
	"context"
	"fmt"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/identity"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// CharacterInvestmentState is a complete owned investment snapshot (80801714).
// Activity participation is initialized separately, so publishing inventory
// during play never replaces the active session with a historical participant.
type CharacterInvestmentState struct {
	Character    db.Character
	Items        []db.Item
	References   []db.SelectedItemReference
	TrackedItems map[string]bool
	// NextItemOrder is the per-character boundary for allocating entry ItemOrder,
	// separate from the membership count or the containing account resource.
	NextItemOrder           uint32
	Progressions            []CharacterProgression
	History                 []uint8
	NativeValues            []int32
	Appearance              *bapwire.Appearance
	InitializeParticipation bool
}

type CharacterProgression struct {
	Values          [3]int32
	DefinitionIndex int16
}

func (p CharacterProgression) writeTo(w *SchemaBitWriter) {
	for _, v := range p.Values {
		writeOptionalSelectedBiasedInt32(w, &v)
	}
	index := uint16(p.DefinitionIndex) ^ 0x8000
	writeOptionalSelectedUint16(w, &index)
}

// AccountInvestmentState holds the owned portions of 808018c7. Preferences are
// the validated, presence-aware native client settings stored by C02bd; they
// are current account data rather than a captured default.
type AccountInvestmentState struct {
	Key           uint64
	CharacterKeys []uint64
	// Unknown60 is the unsigned 32-bit native 808018c7 field 2 at +0x60.
	// Its meaning is unqualified; the literal 3 is separate from the DB roster limit.
	Unknown60          uint32 `json:"CharacterCapacity"`
	SelectedCharacter  uint64
	Preferences        []byte
	Items              []db.Item
	Currencies         []identity.Currency
	History, Offers    []uint8
	PlatformOffers     []uint32
	PrivateMultiplayer *bool // Current authenticated session feature; never stored.
}

func (s CharacterInvestmentState) Marshal() ([]byte, error) {
	if err := validatePS3InventoryItems(s.Items); err != nil {
		return nil, err
	}
	key, err := parseHexUint64(s.Character.RuntimeKeyHex)
	if err != nil {
		return nil, err
	}
	refs, err := storedReferenceEntries(s.Items, s.References, s.TrackedItems)
	if err != nil {
		return nil, err
	}
	refBody, err := BuildSelectedReferenceDeltaBody(s.NextItemOrder, refs)
	if err != nil {
		return nil, err
	}
	refSpans, err := selectedFieldSpans(refBody)
	if err != nil {
		return nil, err
	}
	var equipment [20]uint64
	for _, item := range s.Items {
		if item.Container != "equipped" {
			continue
		}
		slot, ok := rosterEquipmentSlots[item.Bucket]
		if !ok {
			continue
		}
		k, e := parseHexUint64(item.RuntimeKeyHex)
		if e != nil {
			return nil, e
		}
		if equipment[slot] != 0 {
			return nil, fmt.Errorf("duplicate equipment slot %d", slot)
		}
		equipment[slot] = k
	}
	var w SchemaBitWriter
	writeCharacterIdentity(&w, key, s.Character, s.Appearance)
	copySchemaBits(&w, refBody, refSpans[3].Start, refSpans[3].End)
	w.WriteBit(false) // acquisition notifications: no pending event in a snapshot
	w.WriteBit(true)
	for _, key := range equipment {
		w.WriteUint(key, 64)
	}
	w.WriteBit(false) // activity preparation is emitted by its session owner
	if s.InitializeParticipation {
		writeInitialParticipation(&w)
	} else {
		w.WriteBit(false)
	}
	if len(s.Progressions) > 127 {
		return nil, fmt.Errorf("progression capacity exceeded")
	}
	w.WriteBit(true)
	w.WriteUint(uint64(len(s.Progressions)), 7)
	values := make([][3]int32, len(s.Progressions))
	for i, p := range s.Progressions {
		values[i] = p.Values
		p.writeTo(&w)
	}
	w.WriteBit(false) // play time is not tracked by this server
	w.WriteBit(false) // acquisition metadata belongs to individual grant events
	if len(s.History) != investment.HistoryEntryCount {
		return nil, fmt.Errorf("invalid character history length")
	}
	w.WriteBit(true)
	for _, v := range s.History {
		if v > 3 {
			return nil, fmt.Errorf("invalid history value")
		}
		w.WriteBit(true)
		w.WriteUint(uint64(v), 2)
	}
	w.WriteBit(s.NativeValues != nil)
	if s.NativeValues != nil {
		if len(s.NativeValues) != 1024 {
			return nil, fmt.Errorf("invalid native values length")
		}
		for _, v := range s.NativeValues {
			w.WriteUint(uint64(uint32(v)^0x80000000), 32)
		}
	}
	for range 4 {
		w.WriteBit(false)
	} // ancillary counters, timestamps and notifications
	writeStoredSelectedMetadata(&w, 17, s.Character, values, s.Items)
	return w.Bytes(), nil
}

func writeCharacterIdentity(w *SchemaBitWriter, key uint64, c db.Character, a *bapwire.Appearance) {
	w.WriteBit(true)
	w.WriteUint(key, 64)
	w.WriteBit(true)
	for _, v := range characterIdentity(c) {
		w.WriteBit(true)
		w.WriteUint(v+128, 8)
	}
	w.WriteBit(a != nil)
	if a != nil {
		copySchemaBits(w, a.Encode(), 0, bapwire.AppearanceBits)
	}
}

func (s AccountInvestmentState) Marshal() ([]byte, error) {
	if err := validatePS3InventoryItems(s.Items); err != nil {
		return nil, err
	}
	if len(s.CharacterKeys) > 10 {
		return nil, fmt.Errorf("account character capacity exceeded")
	}
	refs, err := buildStoredAccountReferences(s.Items, s.Currencies)
	if err != nil {
		return nil, err
	}
	spans, err := schemaFieldSpans(refs, SchemaAccountInvestment)
	if err != nil {
		return nil, err
	}
	var w SchemaBitWriter
	w.WriteBit(true)
	w.WriteUint(s.Key, 64)
	w.WriteBit(true)
	w.WriteUint(uint64(len(s.CharacterKeys)), 4)
	for _, k := range s.CharacterKeys {
		w.WriteUint(k, 64)
	}
	w.WriteBit(true)
	w.WriteUint(uint64(s.Unknown60), 32)
	w.WriteBit(true)
	w.WriteUint(s.SelectedCharacter, 64)
	w.WriteBit(false) // account notification metadata
	w.WriteBit(len(s.Preferences) > 0)
	if len(s.Preferences) > 0 {
		fields, e := schemaFieldSpans(s.Preferences, SchemaAccountPreferences)
		if e != nil {
			return nil, e
		}
		copySchemaBits(&w, s.Preferences, 0, fields[len(fields)-1].End)
	}
	copySchemaBits(&w, refs, spans[6].Start, spans[6].End)
	for field := 7; field < 26; field++ {
		switch field {
		case 10:
			if err := writeStoredAccountHistory(&w, s.History); err != nil {
				return nil, err
			}
		case 14:
			if s.Offers == nil {
				w.WriteBit(false)
			} else if err := writeStoredAccountOffers(&w, s.Offers); err != nil {
				return nil, err
			}
		default:
			w.WriteBit(false)
		}
	}
	return w.Bytes(), nil
}

func validatePS3InventoryItems(items []db.Item) error {
	for _, item := range items {
		if item.PublicHash != 0 {
			if _, ok := investment.PS3ItemRawKind(uint32(item.PublicHash)); !ok {
				return fmt.Errorf("no PS3 definition for inventory item %d", item.PublicHash)
			}
			continue
		}
		definition, ok := investment.APIItemByRawKind(uint16(item.RawBAPKind))
		if !ok {
			return fmt.Errorf("no PS3 definition for inventory kind %04x", item.RawBAPKind)
		}
		if _, ok := investment.PS3ItemRawKind(definition.Hash); !ok {
			return fmt.Errorf("no PS3 definition for inventory kind %04x", item.RawBAPKind)
		}
	}
	return nil
}

func storedReferenceEntries(items []db.Item, refs []db.SelectedItemReference, tracked map[string]bool) ([]SelectedReferenceEntry, error) {
	locked := map[string]bool{}
	for _, i := range items {
		locked[i.RuntimeKeyHex] = i.Locked
	}
	entries := make([]SelectedReferenceEntry, investment.SelectedReferenceCapacity)
	for slot := range entries {
		kind, key, zero := uint16(0x7fff), uint64(0), int32(0)
		entries[slot] = SelectedReferenceEntry{Slot: slot, Kind: &kind, Key: &key, Meta: [3]*int32{&zero, &zero, &zero}}
	}
	for _, ref := range refs {
		if ref.Slot < 0 || ref.Slot >= len(entries) {
			return nil, fmt.Errorf("invalid stored reference slot")
		}
		key, err := parseHexUint64(ref.RuntimeKeyHex)
		if err != nil {
			return nil, err
		}
		kind := uint16(ref.RawBAPKind)
		entry := SelectedReferenceEntry{Slot: ref.Slot, Kind: &kind, Key: &key}
		for n, p := range []*int{ref.Meta0, ref.ItemOrder, ref.Meta2} {
			v := int32(0)
			if p != nil {
				v = int32(*p)
			}
			entry.Meta[n] = &v
		}
		flags := inventoryReferenceFlags(*entry.Meta[2], locked[ref.RuntimeKeyHex])
		if state, present := tracked[ref.RuntimeKeyHex]; present {
			flags = trackedReferenceFlags(flags, state)
		}
		entry.Meta[2] = &flags
		entries[ref.Slot] = entry
	}
	return entries, nil
}

func loadCharacterInvestmentState(ctx context.Context, store *db.Store, cid string) (CharacterInvestmentState, error) {
	var s CharacterInvestmentState
	c, err := store.Character(ctx, cid)
	if err != nil {
		return s, err
	}
	s.Character = c
	s.Items, err = store.ItemsForCharacter(ctx, cid)
	if err != nil {
		return s, err
	}
	// A cached character total may have been produced by another client
	// generation. Re-evaluate extended item powers in this connection's view;
	// existing legacy inventories retain their established presentation.
	powers, extended := map[string]int{}, false
	for _, item := range s.Items {
		if item.CharacterID == cid && item.Container == "equipped" {
			powers[item.Bucket] = item.PowerLevel
			extended = extended || item.PowerLevel > investment.MaxLightTakenKing
		}
	}
	if extended {
		light, err := store.EquippedLight(c, powers)
		if err != nil {
			return s, err
		}
		s.Character.Light, s.Character.Power = light, light
	}
	s.References, err = store.ListSelectedItemReferences(ctx, cid)
	if err != nil {
		return s, err
	}
	s.TrackedItems, err = store.ItemTrackedStates(ctx, cid)
	if err != nil {
		return s, err
	}
	nextItemOrder, err := store.NextItemOrder(ctx, cid)
	if err != nil {
		return s, err
	}
	s.NextItemOrder = uint32(nextItemOrder)
	raw, err := db.CharacterAppearance(c.AppearanceJSON)
	if err != nil {
		return s, err
	}
	if raw != nil {
		a, e := bapwire.DecodeAppearance(raw)
		if e != nil {
			return s, e
		}
		s.Appearance = &a
	}
	values, count, err := loadCharacterProgressions(ctx, store, c)
	if err != nil {
		return s, err
	}
	s.Progressions = make([]CharacterProgression, count)
	for i := range s.Progressions {
		s.Progressions[i].DefinitionIndex = -1
		s.Progressions[i].Values = values[i]
	}
	for _, d := range investment.ProgressionDefinitions() {
		s.Progressions[d.Slot].DefinitionIndex = int16(d.Runtime)
	}
	s.History, err = loadCharacterHistory(ctx, store, c)
	if err != nil {
		return s, err
	}
	s.NativeValues, err = investment.CharacterNativeValues(c.ProgressionJSON)
	return s, err
}

func loadAccountInvestmentState(ctx context.Context, store *db.Store, account db.Account, selected uint64) (AccountInvestmentState, error) {
	s := AccountInvestmentState{Unknown60: 3, SelectedCharacter: selected}
	var err error
	s.Key, err = parseHexUint64(account.ParentKeyHex)
	if err != nil {
		return s, err
	}
	chars, err := store.ListCharacters(ctx)
	if err != nil {
		return s, err
	}
	for _, c := range chars {
		if c.AccountID != account.ID {
			continue
		}
		key, e := parseHexUint64(c.RuntimeKeyHex)
		if e != nil {
			return s, e
		}
		s.CharacterKeys = append(s.CharacterKeys, key)
	}
	s.Preferences, err = store.AccountPreferences(ctx)
	if err != nil {
		return s, err
	}
	s.Items, err = store.ListItems(ctx)
	if err != nil {
		return s, err
	}
	s.Currencies, err = store.AccountCurrencies(ctx)
	if err != nil {
		return s, err
	}
	s.History, err = store.AccountHistory(ctx)
	if err != nil {
		return s, err
	}
	s.Offers, err = store.AccountOffers(ctx)
	if err != nil {
		return s, err
	}
	s.PlatformOffers, err = store.PlatformOffers(ctx, bapwire.ClientBuildOrbis56578)
	return s, err
}

// BuildCharacterInvestmentResources publishes the current account selection,
// complete character references and owned runtime instances. It is independent
// of destination captures and valid from a capture-free working directory.
func BuildCharacterInvestmentResources(ctx context.Context, store *db.Store, cid string, sequence uint32, initializeParticipation bool) ([]byte, error) {
	state, err := loadCharacterInvestmentState(ctx, store, cid)
	if err != nil {
		return nil, err
	}
	account, err := store.Account(ctx, state.Character.AccountID)
	if err != nil {
		return nil, err
	}
	key, err := parseHexUint64(account.ParentKeyHex)
	if err != nil {
		return nil, err
	}
	characterKey, err := parseHexUint64(state.Character.RuntimeKeyHex)
	if err != nil {
		return nil, err
	}
	state.InitializeParticipation = initializeParticipation
	body, err := state.Marshal()
	if err != nil {
		return nil, err
	}
	var selection SchemaBitWriter
	for field := range 26 {
		selection.WriteBit(field == 3)
		if field == 3 {
			selection.WriteUint(characterKey, 64)
		}
	}
	parent := ResourceParent{Type: ResourceParentInvestment, Key: key, Sequence: sequence, Children: []ResourceChild{
		{Token: BAP7BTokenAccountContainer, Key: key, Body: selection.Bytes()},
		{Token: BAP7BTokenSelectedActivity, Key: characterKey, Body: body},
	}}
	states, err := loadRuntimeItemStates(ctx, store, cid, state.Items)
	if err != nil {
		return nil, err
	}
	for _, item := range state.Items {
		k, e := parseHexUint64(item.RuntimeKeyHex)
		if e != nil {
			return nil, e
		}
		parent.Children = append(parent.Children, ResourceChild{Token: BAP7BTokenRuntimeItem, Key: k, Body: BuildRuntimeItemState(states[k])})
	}
	return (ResourceList{Parents: []ResourceParent{parent}}).MarshalPayload()
}

func BuildAccountInvestmentResources(ctx context.Context, store *db.Store, account db.Account, selected uint64, sequence uint32) ([]byte, error) {
	return accountInvestmentForBuild(ctx, store, account, selected, sequence, bapwire.ClientBuildPS3)
}

func accountInvestmentForBuild(ctx context.Context, store *db.Store, account db.Account, selected uint64, sequence uint32, build bapwire.ClientBuild, feature ...*bool) ([]byte, error) {
	scoped, err := store.WithAccount(ctx, account.ID)
	if err != nil {
		return nil, err
	}
	state, err := loadAccountInvestmentState(ctx, scoped, account, selected)
	if err != nil {
		return nil, err
	}
	if build == bapwire.ClientBuildOrbis56578 {
		if len(feature) > 0 {
			state.PrivateMultiplayer = feature[0]
		}
		return orbisAccountSubscription(ctx, scoped, state, sequence)
	}
	body, err := state.Marshal()
	if err != nil {
		return nil, err
	}
	parent := ResourceParent{Type: ResourceParentInvestment, Key: state.Key, Sequence: sequence, Flags: 1, Children: []ResourceChild{{Token: BAP7BTokenAccountContainer, Key: state.Key, Body: body}}}
	talents, err := scoped.ItemTalentsForAccount(ctx)
	if err != nil {
		return nil, err
	}
	states := map[string]investment.TalentState{}
	for _, t := range talents {
		states[t.RuntimeKeyHex] = t.State
	}
	for _, item := range state.Items {
		if item.Container != "vault" {
			continue
		}
		key, e := parseHexUint64(item.RuntimeKeyHex)
		if e != nil {
			return nil, e
		}
		parent.Children = append(parent.Children, ResourceChild{Token: BAP7BTokenRuntimeItem, Key: key, Body: storedVaultItemBody(item, states)})
	}
	return (ResourceList{Parents: []ResourceParent{parent}}).MarshalPayload()
}

// WorldCharacterState uses the same identity and stored appearance as the
// investment row, with gameplay build data from equipped items and talents.
type WorldCharacterState struct {
	Investment CharacterInvestmentState
	Talents    []db.ItemTalentState
}

func (s WorldCharacterState) Marshal() ([]byte, error) {
	body, err := buildGameplayEquipmentBody(s.Investment.Items, s.Investment.Character.Class)
	if err != nil {
		return nil, err
	}
	values := make([][3]int32, len(s.Investment.Progressions))
	for i, p := range s.Investment.Progressions {
		values[i] = p.Values
	}
	body, err = projectStoredWorldMetadata(body, s.Investment.Character, values, s.Investment.Items, s.Talents, true)
	if err != nil {
		return nil, err
	}
	spans, err := schemaFieldSpans(body, SchemaWorldCharacter)
	if err != nil {
		return nil, err
	}
	key, err := parseHexUint64(s.Investment.Character.RuntimeKeyHex)
	if err != nil {
		return nil, err
	}
	var w SchemaBitWriter
	writeCharacterIdentity(&w, key, s.Investment.Character, s.Investment.Appearance)
	for _, span := range spans[3:] {
		copySchemaBits(&w, body, span.Start, span.End)
	}
	return w.Bytes(), nil
}

func BuildWorldCharacterResource(ctx context.Context, store *db.Store, cid string) (ResourceChild, error) {
	return worldCharacterForBuild(ctx, store, cid, bapwire.ClientBuildPS3)
}

func worldCharacterForBuild(ctx context.Context, store *db.Store, cid string, build bapwire.ClientBuild) (ResourceChild, error) {
	state, err := loadCharacterInvestmentState(ctx, store, cid)
	if err != nil {
		return ResourceChild{}, err
	}
	return worldCharacterFromState(ctx, store, state, build)
}

func worldCharacterFromState(ctx context.Context, store *db.Store, state CharacterInvestmentState, build bapwire.ClientBuild) (ResourceChild, error) {
	var child ResourceChild
	key, err := parseHexUint64(state.Character.RuntimeKeyHex)
	if err != nil {
		return child, err
	}
	talents, err := store.ItemTalentsForCharacter(ctx, state.Character.ID)
	if err != nil {
		return child, err
	}
	if build == bapwire.ClientBuildOrbis56578 {
		return orbisWorldCharacter(state, talents, key, orbisCharacterDisplay(state))
	}
	body, err := (WorldCharacterState{Investment: state, Talents: talents}).Marshal()
	if err != nil {
		return child, err
	}
	return ResourceChild{Token: BAP7BTokenCharacterState, Key: key, Body: body}, nil
}
