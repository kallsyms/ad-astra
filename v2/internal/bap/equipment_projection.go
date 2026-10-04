package bap

import (
	"context"
	"fmt"

	"github.com/kallsyms/ad-astra/internal/bapwire"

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
			for range investment.SelectedReferenceCapacity {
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

// BuildEquippedWeaponUpdate emits only the equipped weapons and their membership
// and equipment references. Gameplay changes omit participation and activity
// initialization so that an equipment action preserves the active mission.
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
	parentKey, characterKey, err := ownedInvestmentKeys(ctx, store, cid)
	if err != nil {
		return nil, err
	}
	parent := ResourceParent{Type: ResourceParentInvestment, Key: parentKey, Sequence: sequence}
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
			if child.Token == selectedCharacterSummaryChildToken && child.Key == characterKey {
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
	parent.Children = append(parent.Children, ResourceChild{Token: selectedCharacterSummaryChildToken, Key: characterKey, Body: body}, ResourceChild{Token: selectedCharacterSummaryChildToken, Key: characterKey, Body: buildSelectedEquipmentBody(keys)})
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
		bapwire.ReadAppearance(r.u)
	}
}

func selectedReferencePrefix(body []byte) (map[uint64]SelectedReferenceEntry, error) {
	_, references, _, err := decodeSelectedReferencePrefix(body)
	if err != nil {
		return nil, err
	}
	entries := map[uint64]SelectedReferenceEntry{}
	for _, entry := range references {
		if entry.Key != nil && *entry.Key != 0 && entry.Kind != nil {
			entries[*entry.Key] = entry
		}
	}
	return entries, nil
}

// Page0 token30d274d2 uses schema808017fd, not selector-card80801954.
// Its field3.6 is twenty sparse gameplay equipment records8080183c. Inventory
// membership alone does not update these world-facing key/kind pairs.
func buildGameplayEquipmentBody(items []db.Item, classes ...string) ([]byte, error) {
	slots := map[int]equipmentRecord{}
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
		class := investment.ClassTitan.String()
		if len(classes) > 0 {
			class = classes[0]
		}
		v, err := equipmentRecordForItem(item, items, class)
		if err != nil {
			return nil, err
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
		if v.dyes == nil {
			v.dyes = []db.ItemDye{}
		}
		v.write(&w)
	}
	for range 9 {
		w.WriteBit(false)
	}
	w.WriteBit(false)
	return w.Bytes(), nil
}
