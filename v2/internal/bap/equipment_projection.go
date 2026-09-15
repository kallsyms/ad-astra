package bap

import (
	"context"
	"fmt"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Selected-character schema80801714 field5 is the complete twenty-key equipped
// table (808045da). Weapon slots6/7/8 are primary/special/heavy. Use the same decoded slot mapping as the roster for armor, cosmetics and
// weapons; empty stored slots explicitly clear previous equipment.
func selectedEquipmentPrefix(body []byte) ([20]uint64, bool, error) {
	var keys [20]uint64
	r := newBubbleReader(body)
	skipSelectedAppearancePrefix(r)
	if r.bit() { // selected inventory reference array80804a18
		if r.bit() {
			r.u(32)
		}
		if r.bit() {
			for range 320 {
				for _, n := range []int{16, 64, 32, 32, 32} {
					if r.bit() {
						r.u(n)
					}
				}
			}
		}
	}
	if r.bit() { // acquisition ring808019ff
		for range 2 {
			if r.bit() {
				r.u(16)
			}
		}
		if r.bit() {
			for range 16 {
				for _, n := range []int{16, 32, 4, 2} {
					if r.bit() {
						r.u(n)
					}
				}
			}
		}
	}
	present := r.bit()
	if present {
		for i := range keys {
			keys[i] = r.u(64)
		}
	}
	return keys, present, r.err
}

func buildSelectedEquipmentBody(keys [20]uint64) []byte {
	var w SchemaBitWriter
	for range 5 {
		w.WriteBit(false)
	}
	w.WriteBit(true)
	for _, k := range keys {
		w.WriteUint(k, 64)
	}
	for range 12 {
		w.WriteBit(false)
	}
	return w.Bytes()
}

func projectEquippedWeapons(parent *ResourceParent, items []db.Item) error {
	overrides := map[int]uint64{}
	for _, item := range items {
		if item.Container != "equipped" {
			continue
		}
		slot, ok := rosterEquipmentSlots[strings.ToLower(item.Bucket)]
		if !ok {
			continue
		}
		key, err := parseHexUint64(item.RuntimeKeyHex)
		if err != nil || key == 0 {
			return fmt.Errorf("invalid equipped weapon %q", item.RuntimeKeyHex)
		}
		if _, exists := overrides[slot]; exists {
			return fmt.Errorf("multiple equipped weapons in slot%d", slot)
		}
		overrides[slot] = key
	}
	var keys [20]uint64
	for slot, key := range overrides {
		keys[slot] = key
	}
	replacement := buildSelectedEquipmentBody(keys)
	for i := range parent.Children {
		ch := &parent.Children[i]
		if ch.Token != selectedCharacterSummaryChildToken || len(ch.Body) == 0 {
			continue
		}
		var err error
		ch.Body, err = replaceSelectedField(ch.Body, 5, replacement)
		if err != nil {
			return err
		}
	}
	return nil
}

// ProjectPersistedEquipment prevents later capture-backed progression updates
// from reinstalling captured equipment. Sparse updates with no equipment table
// retain their original initialization order.
func ProjectPersistedEquipment(ctx context.Context, store *db.Store, cid string, payload []byte) ([]byte, error) {
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		return nil, err
	}
	var items []db.Item
	loaded := false
	for i := range list.Parents {
		parent := &list.Parents[i]
		if parent.Key != defaultAccountParentKey {
			continue
		}
		if parent.Type == ResourceParentWorld {
			hasCharacter := false
			for _, child := range parent.Children {
				hasCharacter = hasCharacter || (child.Token == BAP7BTokenCharacterState && child.Key == selectedCharacterResourceKey && len(child.Body) > 0)
			}
			if !hasCharacter {
				continue
			}
			if !loaded {
				items, err = store.ItemsForCharacter(ctx, cid)
				if err != nil {
					return nil, err
				}
				loaded = true
			}
			character, e := store.Character(ctx, cid)
			if e != nil {
				return nil, e
			}
			body, e := buildGameplayEquipmentBody(items, character.Class)
			if e != nil {
				return nil, e
			}
			for ci := range parent.Children {
				ch := &parent.Children[ci]
				if ch.Token != BAP7BTokenCharacterState || ch.Key != selectedCharacterResourceKey || len(ch.Body) == 0 {
					continue
				}
				ch.Body, err = replaceSchemaPath(ch.Body, body, SchemaWorldCharacter, 3, 6)
				if err != nil {
					return nil, err
				}
			}
			continue
		}
		if parent.Type != ResourceParentInvestment {
			continue
		}
		has := false
		for _, c := range parent.Children {
			if c.Token != selectedCharacterSummaryChildToken || c.Key != selectedCharacterResourceKey {
				continue
			}
			_, present, e := selectedEquipmentPrefix(c.Body)
			if e != nil {
				return nil, e
			}
			has = has || present
		}
		if !has {
			continue
		}
		if !loaded {
			items, err = store.ItemsForCharacter(ctx, cid)
			if err != nil {
				return nil, err
			}
			loaded = true
		}
		if err := projectEquippedWeapons(parent, items); err != nil {
			return nil, err
		}
	}
	return list.MarshalPayload()
}

// BuildEquippedWeaponUpdate emits only the equipped weapons and their membership
// and equipment references. Refreshing the full inventory during gameplay also
// reinstalls captured activity/Director state, so an equipment action must not
// use that initialization snapshot as its transport delta.
func BuildEquippedWeaponUpdate(ctx context.Context, store *db.Store, cid string, sequence uint32) ([]byte, error) {
	items, err := store.ItemsForCharacter(ctx, cid)
	if err != nil {
		return nil, err
	}
	equipped := map[uint64]bool{}
	for _, item := range items {
		if item.Container == "equipped" && isWeaponDBItem(item) {
			key, e := parseHexUint64(item.RuntimeKeyHex)
			if e != nil {
				return nil, e
			}
			equipped[key] = true
		}
	}
	if len(equipped) == 0 {
		return nil, fmt.Errorf("no DB-equipped weapons")
	}
	projected, err := ProjectCharacterInventory(ctx, store, cid, sequence)
	if err != nil {
		return nil, err
	}
	inventory, err := ParseResourceListPayload(projected)
	if err != nil {
		return nil, err
	}
	parent := ResourceParent{Type: ResourceParentInvestment, Key: defaultAccountParentKey, Sequence: sequence}
	var keys [20]uint64
	found := false
	installed := map[uint64]bool{}
	memberships := map[uint64]SelectedReferenceEntry{}
	for _, p := range inventory.Parents {
		for _, child := range p.Children {
			if child.Token == runtimeItemChildToken && equipped[child.Key] {
				parent.Children = append(parent.Children, child)
				installed[child.Key] = true
			}
			if child.Token == selectedCharacterSummaryChildToken && child.Key == selectedCharacterResourceKey {
				entries, e := selectedReferencePrefix(child.Body)
				if e != nil {
					return nil, e
				}
				for key, entry := range entries {
					memberships[key] = entry
				}
				table, has, e := selectedEquipmentPrefix(child.Body)
				if e != nil {
					return nil, e
				}
				if has {
					keys, found = table, true
				}
			}
		}
	}
	if !found || len(installed) != len(equipped) {
		return nil, fmt.Errorf("equipped weapon state incomplete")
	}
	var entries []SelectedReferenceEntry
	for key := range equipped {
		entry, ok := memberships[key]
		if !ok {
			return nil, fmt.Errorf("equipped weapon membership incomplete: %016x", key)
		}
		entries = append(entries, entry)
	}
	body, err := BuildSelectedReferenceEntriesBody(entries)
	if err != nil {
		return nil, err
	}
	parent.Children = append(parent.Children, ResourceChild{Token: selectedCharacterSummaryChildToken, Key: selectedCharacterResourceKey, Body: body}, ResourceChild{Token: selectedCharacterSummaryChildToken, Key: selectedCharacterResourceKey, Body: buildSelectedEquipmentBody(keys)})
	return (ResourceList{Parents: []ResourceParent{parent}}).MarshalPayload()
}

func skipSelectedAppearancePrefix(r *bubbleReader) {
	if r.bit() {
		r.u(64)
	}
	if r.bit() {
		for range 3 {
			if r.bit() {
				r.u(8)
			}
		}
	}
	if r.bit() { // fixed appearance schema8080181a, including two s16[3] selector arrays
		for _, n := range []int{16, 8, 8, 8, 16, 16, 16, 48, 48, 16, 32, 2} {
			r.u(n)
		}
	}
}

func selectedReferencePrefix(body []byte) (map[uint64]SelectedReferenceEntry, error) {
	r := newBubbleReader(body)
	skipSelectedAppearancePrefix(r)
	entries := map[uint64]SelectedReferenceEntry{}
	if r.bit() {
		if r.bit() {
			r.u(32)
		}
		if r.bit() {
			for slot := 0; slot < 320; slot++ {
				e := SelectedReferenceEntry{Slot: slot}
				if r.bit() {
					v := uint16(r.u(16))
					e.Kind = &v
				}
				if r.bit() {
					v := r.u(64)
					e.Key = &v
				}
				for i := range e.Meta {
					if r.bit() {
						v := int32(uint32(r.u(32)) ^ 0x80000000)
						e.Meta[i] = &v
					}
				}
				if e.Key != nil && *e.Key != 0 && e.Kind != nil {
					entries[*e.Key] = e
				}
			}
		}
	}
	return entries, r.err
}

// Page0 token30d274d2 uses schema808017fd, not selector-card80801954.
// Its field3.6 is twenty sparse gameplay equipment records8080183c. Inventory
// membership alone does not update these world-facing key/kind pairs.
func buildGameplayEquipmentBody(items []db.Item, classes ...string) ([]byte, error) {
	type weapon struct {
		key                  uint64
		kind                 uint16
		dyes                 []db.ItemDye
		pattern, arrangement int
	}
	slots := map[int]weapon{}
	for _, item := range items {
		slot, ok := rosterEquipmentSlots[item.Bucket]
		if !ok || item.Container != "equipped" {
			continue
		}
		key, e := parseHexUint64(item.RuntimeKeyHex)
		if e != nil || key == 0 || item.RawBAPKind < 0x8000 || item.RawBAPKind > 0xffff {
			return nil, fmt.Errorf("invalid gameplay weapon %q", item.RuntimeKeyHex)
		}
		if _, exists := slots[slot]; exists {
			return nil, fmt.Errorf("duplicate gameplay equipment slot%d", slot)
		}
		v := weapon{key: key, kind: uint16(item.RawBAPKind), dyes: resolvedEquipmentDyes(item, items), pattern: -1, arrangement: -1}
		class := investment.ClassTitan.String()
		if len(classes) > 0 {
			class = classes[0]
		}
		if d, ok := investment.APIItemByRawKind(v.kind); ok && d.Visual != nil {
			v.pattern, v.arrangement = d.Visual.WeaponPattern, d.Visual.ArrangementForClass(class)
		}
		slots[slot] = v
	}
	var w SchemaBitWriter
	for range 3 {
		w.WriteBit(false)
	}
	w.WriteBit(true)
	for range 6 {
		w.WriteBit(false)
	}
	w.WriteBit(true)
	for slot := range 20 {
		v, ok := slots[slot]
		if !ok {
			v.kind, v.pattern, v.arrangement = 0x7fff, -1, -1
			v.dyes = []db.ItemDye{}
		}
		w.WriteBit(true)
		w.WriteUint(v.key, 64)
		w.WriteBit(true)
		w.WriteUint(uint64(v.kind), 16)
		for _, value := range []int{v.pattern, v.arrangement} {
			w.WriteBit(true)
			w.WriteUint(uint64(uint16(value)^0x8000), 16)
		}
		w.WriteBit(true)
		w.WriteBit(true)
		w.WriteUint(EmptyDefinitionHash, 32)
		w.WriteBit(true)
		w.WriteUint(0x80000000, 32)
		if v.dyes == nil {
			v.dyes = []db.ItemDye{}
		}
		writeEquipmentDyes(&w, v.dyes)
	}
	for range 9 {
		w.WriteBit(false)
	}
	w.WriteBit(false)
	return w.Bytes(), nil
}
