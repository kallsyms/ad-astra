package bap

import (
	"context"
	"encoding/json"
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
const orbisAccountOfferEntryCount = 512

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
	return orbisInventoryRows(ctx, store, key, state)
}

func orbisInventoryRows(ctx context.Context, store *db.Store, key uint64, state CharacterInvestmentState) ([]ResourceChild, error) {
	character := state.Character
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
		body, err := orbisRuntimeItemBody(item, itemState, raw)
		if err != nil {
			return nil, err
		}
		rows = append(rows, ResourceChild{Token: orbisItemChecksum, Key: instance, Body: body})
	}
	pendingAwards, err := store.PendingActivityAwards(ctx, character.ID)
	if err != nil {
		return nil, err
	}
	refs, err := orbisStoredReferenceEntries(state.Items, state.References, state.TrackedItems, pendingAwards)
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
	for slot := range investment.OrbisSelectedReferenceCapacity {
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
	var profile struct {
		CreatedBy           string   `json:"created_by"`
		WrathCompleted      bool     `json:"orbis_wrath_normal_completed"`
		ImportedCompletions []uint32 `json:"orbis_import_completed_activities"`
	}
	if err := json.Unmarshal([]byte(character.ProgressionJSON), &profile); err != nil {
		return nil, err
	}
	var imported map[uint32][3]int32
	if profile.CreatedBy == "bungie-import" {
		imported, err = store.ImportedProgressionCounters(ctx, character.ID)
		if err != nil {
			return nil, err
		}
	}
	progressions := investment.OrbisProgressions()
	w.WriteBit(true)
	w.WriteUint(uint64(len(progressions)), 7)
	for _, native := range progressions {
		var entry CharacterProgression
		if known, ok := investment.ProgressionByHash(native.PublicHash); ok && known.Slot < len(state.Progressions) {
			entry = state.Progressions[known.Slot]
		} else {
			entry.Values = imported[native.PublicHash]
		}
		entry.DefinitionIndex = native.Index
		entry.writeTo(&w)
	}
	w.WriteUint(0, 2) // Play time and acquisition notifications.
	w.WriteBit(true)
	history, err := roiTempleCharacterHistory(ctx, store, character, investment.OrbisCharacterHistory(state.History))
	if err != nil {
		return nil, err
	}
	for _, activity := range profile.ImportedCompletions {
		public, ok := investment.OrbisActivityCompletionFlag(activity)
		if !ok {
			continue
		}
		slot, _ := investment.OrbisCharacterHistoryIndex(public)
		history[slot] = investment.HistoryTrue
	}
	if profile.WrathCompleted {
		slot, known := investment.OrbisCharacterHistoryIndex(investment.ROIRaidNormalCompletionFlag)
		if !known || slot < 0 || int(slot) >= len(history) {
			return nil, fmt.Errorf("normal Wrath completion flag lacks its native character source")
		}
		history[slot] = investment.HistoryTrue
	}
	for _, value := range history {
		w.WriteBit(true)
		w.WriteUint(uint64(value), 2)
	}
	values, err := investment.OrbisCharacterNativeValues(character.ProgressionJSON)
	if err != nil {
		return nil, err
	}
	w.WriteBit(values != nil)
	for _, value := range values {
		w.WriteUint(uint64(uint32(value)^0x80000000), 32)
	}
	w.WriteUint(0, 4) // Fields 13 through 16 remain outside the recovered owned state.
	w.WriteBit(true)
	level, light := int32(character.Level), int32(character.Light)
	display := orbisCharacterDisplay(state)
	(bapwire.CharacterLevelDisplay{Level: &level, Light: &light, Display: &display}).WriteTo(&w)
	rows[0] = ResourceChild{Token: orbisProfileChecksum, Key: key, Body: w.Bytes()}
	return rows, nil
}

// Native 80801732 adds an eight-short subobject at field 4. Its meaning and
// native talent/grid indices are not qualified. Quest selectors and positional
// counters are separate fields 6 and 7 and come from the installed item policy.
func orbisRuntimeItemBody(item db.Item, state RuntimeItemState, raw uint16) ([]byte, error) {
	var w SchemaBitWriter
	writeOptionalSelectedUint64(&w, &state.Key)
	w.WriteBit(true)
	w.WriteUint(state.Metadata, 64)
	w.WriteUint(uint64(state.MetadataState), 2)
	w.WriteBit(true)
	w.WriteBit(true)
	w.WriteUint(uint64(uint32(state.Talents.ItemLevel)^0x80000000), 32)
	w.WriteBit(true)
	w.WriteUint(uint64(uint32(state.Talents.RequiredLevel)^0x80000000), 32)
	w.WriteBit(true)
	w.WriteUint(uint64(uint16(state.Talents.QualityLevel)^0x8000), 16)
	writeOptionalSelectedUint16(&w, &raw)
	w.WriteBit(false) // Native field 4 remains unqualified.
	if qualified, ok := orbisQualifiedItemTalents(item, state); ok {
		qualified.writeTalents(&w)
	} else {
		w.WriteBit(false)
	}
	quest, known := investment.OrbisQuestByPublicHash(uint32(item.PublicHash))
	w.WriteBit(known)
	if known {
		if len(quest.Objectives) > len(state.ValueSelectors) {
			return nil, fmt.Errorf("too many native objectives for item %d", item.PublicHash)
		}
		for slot := range state.ValueSelectors {
			selector := int16(-1)
			if slot < len(quest.Objectives) {
				selector = quest.Objectives[slot].Selector
			}
			w.WriteUint(uint64(uint16(selector)^0x8000), 16)
		}
	}
	w.WriteBit(known)
	if known {
		for _, value := range state.Objectives {
			w.WriteUint(uint64(uint32(value)^0x80000000), 32)
		}
	}
	return w.Bytes(), nil
}

func orbisQualifiedItemTalents(item db.Item, state RuntimeItemState) (RuntimeItemState, bool) {
	definition, known := investment.APIItemByHash(uint32(item.PublicHash))
	if !known {
		return state, false
	}
	legacy, known := investment.TalentGridByHash(definition.TalentGridHash)
	grid, progression, qualified := investment.OrbisTalentIndices(definition.TalentGridHash)
	if !known || !qualified || state.Talents.Grid != legacy.Index || state.Talents.Progression != legacy.Progression {
		return state, false
	}
	state.Talents.Grid, state.Talents.Progression = int(grid), int(progression)
	return state, true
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

func orbisSelectedInvestment(ctx context.Context, store *db.Store, characterID string, sequence uint32, feature ...*bool) ([]byte, error) {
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
	return accountInvestmentForBuild(ctx, store, account, key, sequence, bapwire.ClientBuildOrbis56578, feature...)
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
	for field := 6; field < orbisAccountFields; field++ {
		switch field {
		case 6:
			if err := writeAccountInventoryReferences(&w, account.Items, account.Currencies, bapwire.ClientBuildOrbis56578); err != nil {
				return nil, err
			}
		case 14:
			if err := writeOrbisAccountOffers(&w, account.PlatformOffers, account.PrivateMultiplayer); err != nil {
				return nil, err
			}
		default:
			w.WriteBit(false)
		}
	}
	parent := ResourceParent{Type: ResourceParentInvestment, Key: account.Key, Sequence: sequence, Flags: 1, Children: []ResourceChild{{Token: orbisAccountChecksum, Key: account.Key, Body: w.Bytes()}}}
	if account.SelectedCharacter != 0 {
		rows, err := orbisCharacterRows(ctx, store, account.SelectedCharacter)
		if err != nil {
			return nil, err
		}
		parent.Children = append(parent.Children, rows...)
	} else {
		rows, err := orbisVaultRows(ctx, store, account.Items)
		if err != nil {
			return nil, err
		}
		parent.Children = append(parent.Children, rows...)
	}
	return (ResourceList{Parents: []ResourceParent{parent}}).MarshalPayload()
}

// Without a selected profile the account still owns its vault item instances.
// Selected subscriptions already include these rows in orbisCharacterRows.
func orbisVaultRows(ctx context.Context, store *db.Store, items []db.Item) ([]ResourceChild, error) {
	var rows []ResourceChild
	var states map[string]investment.TalentState
	for _, item := range items {
		if item.Container != "vault" {
			continue
		}
		if states == nil {
			talents, err := store.ItemTalentsForAccount(ctx)
			if err != nil {
				return nil, err
			}
			states = make(map[string]investment.TalentState, len(talents))
			for _, talent := range talents {
				states[talent.RuntimeKeyHex] = talent.State
			}
		}
		key, err := parseHexUint64(item.RuntimeKeyHex)
		if err != nil || key == 0 {
			return nil, fmt.Errorf("invalid vault item instance %q", item.RuntimeKeyHex)
		}
		index, ok := investment.OrbisItemIndex(uint32(item.PublicHash))
		if !ok {
			return nil, fmt.Errorf("missing native definition for vault item %d", item.PublicHash)
		}
		body, err := orbisRuntimeItemBody(item, vaultItemState(item, states), uint16(index)^0x8000)
		if err != nil {
			return nil, err
		}
		rows = append(rows, ResourceChild{Token: orbisItemChecksum, Key: key, Body: body})
	}
	return rows, nil
}

func writeOrbisAccountOffers(w *SchemaBitWriter, platform []uint32, privateFeature ...*bool) error {
	var multiplayer *bool
	if len(privateFeature) > 0 {
		multiplayer = privateFeature[0]
	}
	if platform == nil && multiplayer == nil {
		w.WriteBit(false)
		return nil
	}
	slots, err := investment.OrbisPlatformOfferSlots(platform)
	if err != nil {
		return err
	}
	if platform != nil {
		// The array is sparse on the wire. Omitting a previously owned slot
		// would leave the native client's cached true value in place.
		for _, key := range []uint32{investment.OrbisRiseOfIronOffer, investment.OrbisTakenKingOffer} {
			definition, _ := investment.OrbisPlatformOffer(key)
			for _, target := range definition.Targets {
				if _, owned := slots[target.SourceSlot]; !owned {
					slots[target.SourceSlot] = 2 // enum1 (false) with schema bias1
				}
			}
		}
	}
	if multiplayer != nil {
		// Installed purchase4/public0a83cfa3 maps the CheckPlus-produced key
		// E0000002 to account source12/runtime834/publicaf32cee7. Enum1 is
		// false (wire2), enum2 true (wire3). No legacy or DLC inference.
		slots[12] = 2
		if *multiplayer {
			slots[12] = 3
		}
	}
	w.WriteBit(true)  // Account field 14.
	w.WriteBit(false) // Cached timestamp is not reconstructed.
	for slot := range orbisAccountOfferEntryCount {
		value, present := slots[slot]
		w.WriteBit(present)
		if present {
			w.WriteUint(uint64(value), 2)
		}
	}
	return nil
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

func profileChecksum(build bapwire.ClientBuild) uint32 {
	if build == bapwire.ClientBuildOrbis56578 {
		return orbisProfileChecksum
	}
	return selectedCharacterSummaryChildToken
}

func worldCharacterChecksum(build bapwire.ClientBuild) uint32 {
	if build == bapwire.ClientBuildOrbis56578 {
		return orbisWorldCharacterChecksum
	}
	return BAP7BTokenCharacterState
}

// 8080183c fields 0 and 1 identify the instance and its definition. The
// pattern and arrangement are published only for individually joined native
// item definitions. The eight-short subobject, metadata and dyes remain absent.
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
		pattern, arrangement, qualified := int16(-1), int16(-1), item == nil
		if item != nil {
			pattern, arrangement, qualified = investment.OrbisEquipmentVisual(uint32(item.PublicHash), c.Class)
		}
		for _, value := range []int16{pattern, arrangement} {
			w.WriteBit(qualified)
			if qualified {
				w.WriteUint(uint64(uint16(value)^0x8000), 16)
			}
		}
		w.WriteUint(0, 3)
	}
	return nil
}

func orbisWorldCharacter(state CharacterInvestmentState, talents []db.ItemTalentState, key uint64, display bapwire.CharacterDisplay) (ResourceChild, error) {
	abilities, err := orbisOwnedAbilities(state.Character, state.Items, talents)
	if err != nil {
		return ResourceChild{}, err
	}
	weaponStats, err := orbisOwnedWeaponStats(state.Character, state.Items, talents)
	if err != nil {
		return ResourceChild{}, err
	}
	var w SchemaBitWriter
	writeCharacterIdentity(&w, key, state.Character, state.Appearance)
	if err := writeVisibleBuildWithWeaponStats(&w, state.Character, bapwire.ClientBuildOrbis56578, state.Items, &abilities, weaponStats); err != nil {
		return ResourceChild{}, err
	}
	w.WriteBit(true)
	display.WriteTo(&w)
	return ResourceChild{Token: orbisWorldCharacterChecksum, Key: key, Body: w.Bytes()}, nil
}

func orbisOwnedAbilities(character db.Character, items []db.Item, talents []db.ItemTalentState) (worldAbilitySlots, error) {
	abilities := worldAbilitySlots{patterns: [5]int8{-1, -1, -1, -1, -1}}
	var subclass *db.Item
	for index := range items {
		item := &items[index]
		if item.Bucket != "subclass" || item.Container != "equipped" || item.CharacterID != character.ID || item.OwnerAccountID != character.AccountID {
			continue
		}
		if subclass != nil {
			return abilities, fmt.Errorf("duplicate equipped native subclass")
		}
		subclass = item
	}
	if subclass == nil {
		return abilities, nil
	}
	definition, known := investment.APIItemByHash(uint32(subclass.PublicHash))
	class, validClass := investment.ParseClass(character.Class)
	if !known || !validClass || definition.ClassType != int(class) {
		return abilities, nil
	}
	seen := false
	for _, talent := range talents {
		if talent.RuntimeKeyHex != subclass.RuntimeKeyHex {
			continue
		}
		if seen {
			return abilities, fmt.Errorf("duplicate stored native subclass talents")
		}
		seen = true
		if _, qualified := orbisQualifiedItemTalents(*subclass, RuntimeItemState{Talents: talent.State}); qualified {
			// Resolve pattern bytes from the persisted, independently matched grid.
			abilities.patterns = investment.ActiveAbilityPatterns(talent.State)
			if definition.TalentGridHash == investment.OrbisSunbreakerGridHash {
				lift := investment.OrbisSunbreakerLiftSlot
				if abilities.patterns[lift] == investment.OrbisSunbreakerLiftPattern {
					abilities.modifiers[lift] = orbisSunbreakerActiveModifier(talent.State,
						investment.OrbisSunbreakerLiftNode,
						[]int{investment.OrbisIncreasedControlNode, investment.OrbisIncreasedHeightNode, investment.OrbisCatapultNode},
						investment.OrbisSunbreakerLiftModifier)
				}
				hammer := investment.OrbisSunbreakerHammerSlot
				if abilities.patterns[hammer] == investment.OrbisSunbreakerHammerPattern {
					abilities.modifiers[hammer] = orbisSunbreakerActiveModifier(talent.State,
						investment.OrbisSunbreakerHammerNode,
						[]int{investment.OrbisSunchargeNode, investment.OrbisScorchedEarthNode, investment.OrbisForgemasterNode},
						investment.OrbisSunbreakerHammerModifier)
				}
			}
		}
	}
	return abilities, nil
}

func orbisSunbreakerActiveModifier(state investment.TalentState, baseNode int, variants []int, modifier func(int) uint32) uint32 {
	if state.Nodes[baseNode] != 1 {
		return 0
	}
	var selected uint32
	for _, node := range variants {
		if state.Nodes[node] == 0 {
			continue
		}
		if selected != 0 || state.Nodes[node] != 1 {
			return 0
		}
		selected = modifier(node)
		if selected == 0 {
			return 0
		}
	}
	return selected
}
