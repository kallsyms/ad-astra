package bap

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// ExportDemoInventorySeed is an offline catalog generator, never a login path.
func ExportDemoInventorySeed(intro bool) (investment.DemoInventorySeed, error) {
	var out investment.DemoInventorySeed
	name := DefaultCharacterInventoryFixtureName
	if intro {
		name = "guardian-inventory"
	}
	f, ok, err := LoadNamedResourceFixture(name)
	if err != nil || !ok {
		return out, fmt.Errorf("seed fixture %s: %v", name, err)
	}
	payload, err := f.List.MarshalPayload()
	if err != nil {
		return out, err
	}
	out.Source = name
	out.PayloadSHA256 = fmt.Sprintf("%x", sha256.Sum256(payload))
	refs := map[uint64]SelectedReferenceEntry{}
	equipped := map[uint64]bool{}
	for _, p := range f.List.Parents {
		for _, c := range p.Children {
			if c.Token != selectedCharacterSummaryChildToken {
				continue
			}
			spans, e := selectedFieldSpans(c.Body)
			if e != nil {
				return out, e
			}
			display := newBubbleReader(c.Body)
			display.Position = spans[17].Start + 1
			for range 2 {
				if display.bit() {
					display.u(32)
				}
			}
			if display.bit() {
				if display.bit() {
					display.u(32)
				}
				if display.bit() {
					out.GrimoireScore = int(int32(uint32(display.u(32)) ^ 0x80000000))
				}
			}
			rState := newBubbleReader(c.Body)
			rState.Position = spans[8].Start + 1
			count := int(rState.u(7))
			for range count {
				var values [3]int32
				for n := range values {
					if rState.bit() {
						values[n] = int32(uint32(rState.u(32)) ^ 0x80000000)
					}
				}
				if rState.bit() {
					rState.u(16)
				}
				out.Progressions = append(out.Progressions, values)
			}
			rState.Position = spans[11].Start + 1
			for range 2048 {
				v := uint8(0)
				if rState.bit() {
					v = uint8(rState.u(2))
				}
				out.History = append(out.History, v)
			}
			if rState.err != nil {
				return out, rState.err
			}
			refs, e = selectedReferencePrefix(c.Body)
			if e != nil {
				return out, e
			}
			keys, _, e := selectedEquipmentPrefix(c.Body)
			if e != nil {
				return out, e
			}
			for _, k := range keys {
				equipped[k] = true
			}
			r := newBubbleReader(c.Body)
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
			if r.bit() {
				var w SchemaBitWriter
				for range bapwire.AppearanceBits {
					w.WriteBit(r.bit())
				}
				out.Appearance = hex.EncodeToString(w.Bytes())
			}
		}
	}
	// Full inventory snapshots carry the Director's raw selected flag array.
	// Keep values as initial demo data; subsequent projection reads the DB.
	out.UnlockFlags, err = CharacterUnlockFlagValues(payload)
	if err != nil {
		return out, err
	}
	for _, p := range f.List.Parents {
		for _, c := range p.Children {
			if c.Token != runtimeItemChildToken {
				continue
			}
			s, e := DecodeRuntimeItemState(c.Body)
			if e != nil {
				return out, e
			}
			d, ok := investment.APIItemByRawKind(s.RawKind)
			if !ok {
				return out, fmt.Errorf("missing seed kind %04x", s.RawKind)
			}
			ref, ok := refs[s.Key]
			if !ok {
				return out, fmt.Errorf("missing seed membership %016x", s.Key)
			}
			i := investment.DemoInventoryItem{Key: fmt.Sprintf("%016x", s.Key), Kind: s.RawKind, Bucket: investment.BucketName(d.BucketHash), Equipped: equipped[s.Key], Slot: ref.Slot, Talents: s.Talents, Objectives: s.Objectives}
			if ref.Meta[0] != nil {
				i.Count = int(*ref.Meta[0])
			}
			if ref.Meta[1] != nil {
				i.Order = int(*ref.Meta[1])
			}
			out.Items = append(out.Items, i)
		}
	}
	return out, nil
}
