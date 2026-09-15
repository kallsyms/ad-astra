package bap

import (
	"bytes"
	"context"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

func TestNativeEquipmentTableAndWeaponOverride(t *testing.T) {
	f, ok, err := LoadNamedResourceFixture(ResourceFixtureMarsExclusionInventory)
	if err != nil || !ok {
		t.Fatal(err)
	}
	var baseline [20]uint64
	found := false
	for _, p := range f.List.Parents {
		for _, c := range p.Children {
			if c.Token == selectedCharacterSummaryChildToken {
				keys, has, err := selectedEquipmentPrefix(c.Body)
				if err != nil {
					t.Fatal(err)
				}
				if has {
					baseline, found = keys, true
				}
			}
		}
	}
	if !found || baseline[6] != 0x60000019d79050a6 || baseline[8] != 0x60000019d79aa28a {
		t.Fatalf("native weapon slots: %x", baseline)
	}
	p := f.List.Clone().Parents[0]
	item := db.Item{RuntimeKeyHex: "60000019d600010e", Bucket: "heavy", Container: "equipped"}
	if err := projectEquippedWeapons(&p, []db.Item{item}); err != nil {
		t.Fatal(err)
	}
	var keys [20]uint64
	var has bool
	for _, ch := range p.Children {
		if ch.Token == selectedCharacterSummaryChildToken {
			var present bool
			var v [20]uint64
			v, present, err = selectedEquipmentPrefix(ch.Body)
			if present {
				keys, has = v, true
			}
		}
	}
	if err != nil || !has || keys[8] != 0x60000019d600010e {
		t.Fatal(keys, err)
	}
	keys[8] = 0
	if keys != ([20]uint64{}) {
		t.Fatal("retained captured equipment outside DB")
	}
	if err := projectEquippedWeapons(&p, []db.Item{item, item}); err == nil {
		t.Fatal("accepted conflicting equipped weapons")
	}
}

func TestNativeIntroEquipUsesPrimarySlotSix(t *testing.T) {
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

func TestPersistedEquipmentSurvivesLaterCapturedUpdates(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "equipment.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	account, character, err := store.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = store.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: account.ID, CharacterID: character.ID, RuntimeKeyHex: "60000019d600010e", RawBAPKind: 0x8825, Bucket: "heavy", Container: "equipped", StackCount: 1, SelectedRef: &db.SelectedItemReferenceInput{Slot: 200, SelectedCount: 293}})
	if err != nil {
		t.Fatal(err)
	}
	f, ok, err := LoadNamedResourceFixture(ResourceFixtureMarsExclusionInventory)
	if err != nil || !ok {
		t.Fatal(err)
	}
	var keys [20]uint64
	for _, p := range f.List.Parents {
		for _, c := range p.Children {
			if c.Token == selectedCharacterSummaryChildToken {
				v, has, e := selectedEquipmentPrefix(c.Body)
				if e != nil {
					t.Fatal(e)
				}
				if has {
					keys = v
				}
			}
		}
	}
	delta, e := BuildEquippedWeaponUpdate(ctx, store, character.ID, 900)
	if e != nil {
		t.Fatal(e)
	}
	weaponList, e := ParseResourceListPayload(delta)
	if e != nil {
		t.Fatal(e)
	}
	if len(weaponList.Parents) != 1 || weaponList.Parents[0].Sequence != 900 {
		t.Fatal("wrong equipment resource owner/sequence")
	}
	rowFound := false
	for _, ch := range weaponList.Parents[0].Children {
		if ch.Token == runtimeItemChildToken && ch.Key == 0x60000019d600010e {
			rowFound = true
			if readMSBUintBits(ch.Body, itemKindBitOffset, 16) != 0x8825 {
				t.Fatal("equipment kind differs from DB")
			}
		}
		if ch.Token == selectedCharacterSummaryChildToken {
			if selectedProgressionPresent(ch.Body) {
				t.Fatal("equipment update included progression initialization")
			}
			// Only generated membership/equipment deltas are emitted, never the full
			// captured selected row (which contains activity status and Director state).
			if len(ch.Body) > 400 {
				t.Fatal("equipment update contains an initialization snapshot")
			}
		}
	}
	if !rowFound {
		t.Fatal("equipment row missing")
	}
	// A later progression update installs the captured equipment without repeating item rows.
	list := ResourceList{Parents: []ResourceParent{{Type: 4, Key: defaultAccountParentKey, Sequence: 81, Children: []ResourceChild{{Token: selectedCharacterSummaryChildToken, Key: selectedCharacterResourceKey, Body: buildSelectedEquipmentBody(keys)}}}}}
	input, _ := list.MarshalPayload()
	out, err := ProjectPersistedEquipment(ctx, store, character.ID, input)
	if err != nil {
		t.Fatal(err)
	}
	parsed, _ := ParseResourceListPayload(out)
	children := parsed.Parents[0].Children
	got, has, err := selectedEquipmentPrefix(children[len(children)-1].Body)
	if err != nil || !has || got[8] != 0x60000019d600010e {
		t.Fatal("captured heavy weapon restored", got, err)
	}
	again, err := ProjectPersistedEquipment(ctx, store, character.ID, out)
	if err != nil || !bytes.Equal(out, again) {
		t.Fatal("equipment projection not idempotent", err)
	}
	list.Parents[0].Children[0].Body = []byte{0, 0, 0} // no equipment table yet
	sparse, _ := list.MarshalPayload()
	gotSparse, err := ProjectPersistedEquipment(ctx, store, character.ID, sparse)
	if err != nil || !bytes.Equal(sparse, gotSparse) {
		t.Fatal("introduced equipment in an unrelated sparse update", err)
	}
}

func TestGameplayEquipmentUsesDistinctCharacterSchema(t *testing.T) {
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
