package bap

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

func TestNativeIntroEquipUsesPrimarySlotSix(t *testing.T) {
	t.Parallel()
	f, ok, err := LoadNamedResourceFixture("guardian-grant-p4")
	if err != nil || !ok {
		t.Fatal(err)
	}
	found := false
	for _, p := range f.List.Parents {
		for _, c := range p.Children {
			if c.Token == selectedCharacterSummaryChildToken {
				keys, has, err := selectedEquipmentPrefix(c.Body)
				if err != nil {
					t.Fatal(err)
				}
				if has {
					found = true
					if keys[6] != 0x60000019d4579372 {
						t.Fatalf("intro equip keys %x", keys)
					}
				}
			}
		}
	}
	if !found {
		t.Fatal("missing native equipment table")
	}
}

func TestGameplayEquipmentUsesDistinctCharacterSchema(t *testing.T) {
	t.Parallel()
	body, err := buildGameplayEquipmentBody([]db.Item{{RuntimeKeyHex: "60000019d4579372", RawBAPKind: 0x8e0e, Bucket: "primary", Container: "equipped"}})
	if err != nil {
		t.Fatal(err)
	}
	keys, kinds := decodeGameplayEquipmentForTest(t, body)
	for slot := range keys {
		if slot == 6 {
			if keys[slot] != 0x60000019d4579372 || kinds[slot] != 0x8e0e {
				t.Fatal("primary mismatch")
			}
		} else if keys[slot] != 0 || kinds[slot] != 0x7fff {
			t.Fatal("captured equipment survived", slot)
		}
	}
}
func decodeGameplayEquipmentForTest(t *testing.T, body []byte) ([20]uint64, [20]uint16) {
	t.Helper()
	r := newBubbleReader(body)
	var keys [20]uint64
	var kinds [20]uint16
	if r.u(11) != 0x81 {
		t.Fatal("wrong gameplay equipment prefix")
	}
	for slot := range keys {
		if !r.bit() {
			t.Fatal("missing equipment key", slot)
		}
		keys[slot] = r.u(64)
		if !r.bit() {
			t.Fatal("missing equipment kind", slot)
		}
		kinds[slot] = uint16(r.u(16))
		for range 2 {
			if !r.bit() {
				t.Fatal("missing visual selector")
			}
			v := r.u(16)
			if kinds[slot] == 0x7fff && v != 0x7fff {
				t.Fatal("empty equipment retained visual")
			}
		}
		if !r.bit() {
			t.Fatal("metadata absent")
		}
		if !r.bit() || r.u(32) != EmptyDefinitionHash || !r.bit() || r.u(32) != 0x80000000 {
			t.Fatal("equipment metadata not reset")
		}
		if r.bit() {
			for range 6 {
				if r.bit() {
					r.u(8)
				}
				if r.bit() {
					r.u(16)
				}
			}
		}
	}
	if r.u(10) != 0 {
		t.Fatal("wrong equipment tail")
	}
	if err := storyPadding(r, len(body)); err != nil {
		t.Fatal(err)
	}
	return keys, kinds
}
