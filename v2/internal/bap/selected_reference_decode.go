package bap

import "github.com/kallsyms/ad-astra/v2/internal/investment"

// Unlike selectedReferencePrefix's lookup map, keep explicit zero-key entries:
// these clear slots when an item leaves a character's inventory.
func decodeSelectedReferencePrefix(body []byte) (*uint32, []SelectedReferenceEntry, bool, error) {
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
