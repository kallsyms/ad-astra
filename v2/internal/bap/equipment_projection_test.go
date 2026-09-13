package bap

import (
	"bytes"
	"context"
	"github.com/kallsyms/d1-server/v2/internal/db"
	"path/filepath"
	"testing"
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
	keys, has, err := selectedEquipmentPrefix(p.Children[len(p.Children)-1].Body)
	if err != nil || !has || keys[8] != 0x60000019d600010e {
		t.Fatal(keys, err)
	}
	keys[8] = baseline[8]
	if keys != baseline {
		t.Fatal("changed unrelated equipped slots")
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
	// Hardware intro frame1201 starts with the same sparse root3.6 slot6
	// key/kind prefix; its remaining fields include gun stats and perk data.
	f, ok, err := LoadNamedResourceFixture("guardian-grant-p0")
	if err != nil || !ok {
		t.Fatal(err)
	}
	var native []byte
	for _, p := range f.List.Parents {
		for _, c := range p.Children {
			if c.Token == BAP7BTokenCharacterState {
				native = c.Body
			}
		}
	}
	if native == nil || !bitRangeEqual(native, 0, body, 0x81) {
		t.Fatalf("gameplay key/kind prefix does not match native intro: %x", body)
	}
	r := newBubbleReader(body)
	if r.u(11) != 0x81 {
		t.Fatal("wrong gameplay root/array presence bits")
	}
	for slot := range 20 {
		present := slot == 6
		if r.bit() != present {
			t.Fatal("key presence", slot)
		}
		if present && r.u(64) != 0x60000019d4579372 {
			t.Fatal("key")
		}
		if r.bit() != present {
			t.Fatal("kind presence", slot)
		}
		if present && r.u(16) != 0x8e0e {
			t.Fatal("kind")
		}
		if r.u(4) != 0 {
			t.Fatal("overwrote unrelated gameplay equipment metadata")
		}
	}
	if r.u(10) != 0 || r.err != nil {
		t.Fatal("invalid gameplay row tail", r.err)
	}
}
