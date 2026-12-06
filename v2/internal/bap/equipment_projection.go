package bap

import (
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
