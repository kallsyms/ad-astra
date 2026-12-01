package bap

import (
	"context"
	"fmt"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Orbis 56578's account wrapper (native 0x130a440) describes 25 optional
// fields. The first two hold the SOID and the bounded character key list.
const orbisAccountChecksum uint32 = 0x6b30d2b4
const orbisAccountFields = 25
const orbisRosterCharacterChecksum uint32 = 0x3431f1ba
const orbisProfileChecksum uint32 = 0x003bc6e5

// A selected profile and its item rows must use the same instance keys and
// native content indices. 56578 has 340 reference slots and 2,560 history slots.
func orbisCharacterRows(ctx context.Context, store *db.Store, key uint64) ([]ResourceChild, error) {
	character, err := store.CharacterByRuntimeKey(ctx, fmt.Sprintf("%016x", key))
	if err != nil {
		return nil, err
	}
	state, err := loadCharacterInvestmentState(ctx, store, character.ID)
	if err != nil {
		return nil, err
	}
	itemStates, err := loadRuntimeItemStates(ctx, store, character.ID, state.Items)
	if err != nil {
		return nil, err
	}
	indices := make(map[uint64]uint16, len(state.Items))
	rows := make([]ResourceChild, 1, 1+len(state.Items))
	var equipped [20]uint64
	for _, item := range state.Items {
		instance, err := parseHexUint64(item.RuntimeKeyHex)
		if err != nil || instance == 0 {
			return nil, fmt.Errorf("invalid Orbis item instance")
		}
		index, ok := investment.OrbisItemIndex(uint32(item.PublicHash))
		if !ok {
			return nil, fmt.Errorf("missing native definition for item %d", item.PublicHash)
		}
		raw := uint16(index) ^ 0x8000
		indices[instance] = raw
		if slot, ok := rosterEquipmentSlots[item.Bucket]; ok && item.Container == "equipped" {
			if equipped[slot] != 0 {
				return nil, fmt.Errorf("duplicate equipped slot %d", slot)
			}
			equipped[slot] = instance
		}
		itemState := itemStates[instance]
		var w SchemaBitWriter
		writeOptionalSelectedUint64(&w, &instance)
		w.WriteBit(true)
		w.WriteUint(itemState.Metadata, 64)
		w.WriteUint(uint64(itemState.MetadataState), 2)
		w.WriteBit(true)
		w.WriteBit(true)
		w.WriteUint(uint64(uint32(itemState.Talents.ItemLevel)^0x80000000), 32)
		w.WriteBit(true)
		w.WriteUint(uint64(uint32(itemState.Talents.RequiredLevel)^0x80000000), 32)
		w.WriteBit(true)
		w.WriteUint(uint64(uint16(itemState.Talents.QualityLevel)^0x8000), 16)
		writeOptionalSelectedUint16(&w, &raw)
		w.WriteUint(0, 4) // Optional build-specific talent and stat subobjects.
		rows = append(rows, ResourceChild{Token: orbisItemChecksum, Key: instance, Body: w.Bytes()})
	}
	refs, err := storedReferenceEntries(state.Items, state.References, state.TrackedItems)
	if err != nil {
		return nil, err
	}
	var w SchemaBitWriter
	writeCharacterIdentity(&w, key, state.Character, state.Appearance)
	w.WriteBit(true)
	next := int32(state.NextItemOrder)
	writeOptionalSelectedBiasedInt32(&w, &next)
	w.WriteBit(true)
	empty := uint16(0x7fff)
	for slot := range 340 {
		entry := SelectedReferenceEntry{Kind: &empty}
		if slot < len(refs) {
			entry = refs[slot]
		}
		if entry.Key != nil && *entry.Key != 0 {
			raw, ok := indices[*entry.Key]
			if !ok {
				return nil, fmt.Errorf("missing owned item for Orbis inventory reference")
			}
			entry.Kind = &raw
		}
		entry.writeTo(&w)
	}
	w.WriteBit(false)
	w.WriteBit(true)
	for _, k := range equipped {
		w.WriteUint(k, 64)
	}
	w.WriteUint(0, 2) // Selection and network state belong to the activity session.
	progressions := investment.OrbisProgressions()
	w.WriteBit(true)
	w.WriteUint(uint64(len(progressions)), 7)
	for _, native := range progressions {
		var entry CharacterProgression
		if known, ok := investment.ProgressionByHash(native.PublicHash); ok && known.Slot < len(state.Progressions) {
			entry = state.Progressions[known.Slot]
		}
		entry.DefinitionIndex = native.Index
		entry.writeTo(&w)
	}
	w.WriteUint(0, 2) // Play time and acquisition notifications.
	w.WriteBit(true)
	for _, value := range investment.OrbisCharacterHistory(state.History) {
		w.WriteBit(true)
		w.WriteUint(uint64(value), 2)
	}
	w.WriteUint(0, 5) // Fields 12 through 16.
	w.WriteBit(true)
	level, light := int32(character.Level), int32(character.Light)
	display := orbisCharacterDisplay(state)
	(bapwire.CharacterLevelDisplay{Level: &level, Light: &light, Display: &display}).WriteTo(&w)
	rows[0] = ResourceChild{Token: orbisProfileChecksum, Key: key, Body: w.Bytes()}
	return rows, nil
}

func orbisCharacterDisplay(state CharacterInvestmentState) bapwire.CharacterDisplay {
	display := storedCharacterDisplay(state.Character, nil, nil)
	for _, item := range state.Items {
		if item.Bucket == "emblem" && item.Container == "equipped" {
			if index, ok := investment.OrbisItemIndex(uint32(item.PublicHash)); ok {
				display.Emblem = &index
			}
		}
	}
	return display
}

func orbisSelectedInvestment(ctx context.Context, store *db.Store, characterID string, sequence uint32) ([]byte, error) {
	account, err := store.CurrentAccount(ctx)
	if err != nil {
		return nil, err
	}
	character, err := store.Character(ctx, characterID)
	if err != nil {
		return nil, err
	}
	if character.AccountID != account.ID {
		return nil, fmt.Errorf("selected Orbis character belongs to a different account")
	}
	key, err := parseHexUint64(character.RuntimeKeyHex)
	if err != nil {
		return nil, err
	}
	state, err := loadAccountInvestmentState(ctx, store, account, key)
	if err != nil {
		return nil, err
	}
	return orbisAccountSubscription(ctx, store, state, sequence)
}

func orbisAccountSubscription(ctx context.Context, store *db.Store, account AccountInvestmentState, sequence uint32) ([]byte, error) {
	if len(account.CharacterKeys) > 10 {
		return nil, fmt.Errorf("selected Orbis roster exceeds 10 characters")
	}
	var w SchemaBitWriter
	w.WriteBit(true)
	w.WriteUint(account.Key, 64)
	w.WriteBit(true)
	w.WriteUint(uint64(len(account.CharacterKeys)), 4)
	for _, key := range account.CharacterKeys {
		w.WriteUint(key, 64)
	}
	w.WriteBit(false) // Account serial.
	w.WriteBit(account.SelectedCharacter != 0)
	if account.SelectedCharacter != 0 {
		w.WriteUint(account.SelectedCharacter, 64)
	}
	w.WriteBit(false) // Notifications.
	w.WriteBit(len(account.Preferences) > 0)
	if len(account.Preferences) > 0 {
		spans, err := schemaFieldSpans(account.Preferences, SchemaAccountPreferences)
		if err != nil {
			return nil, err
		}
		copySchemaBits(&w, account.Preferences, 0, spans[len(spans)-1].End)
	}
	w.WriteUint(0, orbisAccountFields-6)
	parent := ResourceParent{Type: ResourceParentInvestment, Key: account.Key, Sequence: sequence, Flags: 1, Children: []ResourceChild{{Token: orbisAccountChecksum, Key: account.Key, Body: w.Bytes()}}}
	if account.SelectedCharacter != 0 {
		rows, err := orbisCharacterRows(ctx, store, account.SelectedCharacter)
		if err != nil {
			return nil, err
		}
		parent.Children = append(parent.Children, rows...)
	}
	return (ResourceList{Parents: []ResourceParent{parent}}).MarshalPayload()
}

const orbisItemChecksum uint32 = 0xef38431d

const orbisWorldCharacterChecksum uint32 = 0x67d97fc4
const orbisCompactChecksum uint32 = 0x0444d2d9

func accountInvestmentChecksum(build bapwire.ClientBuild) uint32 {
	if build == bapwire.ClientBuildOrbis56578 {
		return orbisAccountChecksum
	}
	return BAP7BTokenAccountContainer
}

func accountInvestmentFieldCount(build bapwire.ClientBuild) int {
	if build == bapwire.ClientBuildOrbis56578 {
		return orbisAccountFields
	}
	return len(selectedSchemas[SchemaAccountInvestment].Fields)
}

func compactActivityChecksum(build bapwire.ClientBuild) uint32 {
	if build == bapwire.ClientBuildOrbis56578 {
		return orbisCompactChecksum
	}
	return BAP7BTokenCompactActivity
}

// 8080183c fields 0 and 1 identify the instance and its definition. The
// renderer-specific pattern, arrangement, metadata and dyes use separate
// catalogs. Leave those optional fields absent until their indices are mapped.
func writeOrbisRosterEquipment(w *SchemaBitWriter, c db.Character, items []db.Item) error {
	var slots [20]*db.Item
	for i := range items {
		item := &items[i]
		slot, ok := rosterEquipmentSlots[item.Bucket]
		if !ok || item.Container != "equipped" || item.CharacterID != c.ID || item.OwnerAccountID != c.AccountID {
			continue
		}
		if slots[slot] != nil {
			return fmt.Errorf("duplicate Orbis equipment slot %d", slot)
		}
		slots[slot] = item
	}
	w.WriteBit(true)
	for _, item := range slots {
		index := int16(-1)
		var key uint64
		if item != nil {
			var err error
			key, err = parseHexUint64(item.RuntimeKeyHex)
			if err != nil || key == 0 {
				return fmt.Errorf("invalid Orbis equipment key")
			}
			var ok bool
			index, ok = investment.OrbisItemIndex(uint32(item.PublicHash))
			if !ok {
				return fmt.Errorf("missing Orbis item definition %d", item.PublicHash)
			}
		}
		w.WriteBit(true)
		w.WriteUint(key, 64)
		w.WriteBit(true)
		w.WriteUint(uint64(uint16(index)^0x8000), 16)
		w.WriteUint(0, 5)
	}
	return nil
}

func orbisWorldCharacter(state CharacterInvestmentState, key uint64, display bapwire.CharacterDisplay) (ResourceChild, error) {
	var w SchemaBitWriter
	writeCharacterIdentity(&w, key, state.Character, state.Appearance)
	if err := writeVisibleBuild(&w, state.Character, bapwire.ClientBuildOrbis56578, state.Items); err != nil {
		return ResourceChild{}, err
	}
	w.WriteBit(true)
	display.WriteTo(&w)
	return ResourceChild{Token: orbisWorldCharacterChecksum, Key: key, Body: w.Bytes()}, nil
}
