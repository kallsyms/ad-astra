package bap

import (
	"bytes"
	"context"
	"fmt"
	"strings"

	"github.com/kallsyms/d1-server/v2/internal/db"
)

// Selected-character schema80801714 field5 is the complete twenty-key equipped
// table (808045da). Weapon slots6/7/8 are primary/special/heavy. Preserve every
// other slot from the current fixture while the remaining equipment types are
// being decoded; never manufacture empty armor/subclass slots.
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
		slot, ok := map[string]int{"primary": 6, "special": 7, "heavy": 8}[strings.ToLower(item.Bucket)]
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
	if len(overrides) == 0 {
		return nil
	}
	var keys [20]uint64
	found := false
	for _, child := range parent.Children {
		if child.Token != selectedCharacterSummaryChildToken {
			continue
		}
		v, present, err := selectedEquipmentPrefix(child.Body)
		if err != nil {
			return fmt.Errorf("selected equipment prefix: %w", err)
		}
		if present {
			keys, found = v, true
		}
	}
	if !found {
		return fmt.Errorf("equipped weapon projection requires a baseline equipment table")
	}
	changed := false
	for slot, key := range overrides {
		changed = changed || keys[slot] != key
		keys[slot] = key
	}
	if !changed {
		return nil
	}
	parent.Children = append(parent.Children, ResourceChild{Token: selectedCharacterSummaryChildToken, Key: selectedCharacterResourceKey, Body: buildSelectedEquipmentBody(keys)})
	return nil
}

// ProjectPersistedEquipment prevents later capture-backed progression updates
// from reinstalling captured weapons. Sparse updates with no equipment table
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
		if parent.Type == 0 {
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
			body, e := buildGameplayEquipmentBody(items)
			if e != nil {
				return nil, e
			}
			if len(body) != 0 {
				last := parent.Children[len(parent.Children)-1]
				if last.Token != BAP7BTokenCharacterState || !bytes.Equal(last.Body, body) {
					parent.Children = append(parent.Children, ResourceChild{Token: BAP7BTokenCharacterState, Key: selectedCharacterResourceKey, Body: body})
				}
			}
			continue
		}
		if parent.Type != 4 {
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
	parent := ResourceParent{Type: 4, Key: defaultAccountParentKey, Sequence: sequence}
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
func buildGameplayEquipmentBody(items []db.Item) ([]byte, error) {
	type weapon struct {
		key  uint64
		kind uint16
	}
	slots := map[int]weapon{}
	for _, item := range items {
		slot, ok := map[string]int{"primary": 6, "special": 7, "heavy": 8}[item.Bucket]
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
		slots[slot] = weapon{key, uint16(item.RawBAPKind)}
	}
	if len(slots) == 0 {
		return nil, nil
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
		w.WriteBit(ok)
		if ok {
			w.WriteUint(v.key, 64)
		}
		w.WriteBit(ok)
		if ok {
			w.WriteUint(uint64(v.kind), 16)
		}
		for range 4 {
			w.WriteBit(false)
		}
	}
	for range 9 {
		w.WriteBit(false)
	}
	w.WriteBit(false)
	return w.Bytes(), nil
}
