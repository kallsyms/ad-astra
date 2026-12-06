package bap

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

type previewEquipment struct {
	key                        uint64
	kind, pattern, arrangement int
}

func readRosterEquipment(t *testing.T, r *bubbleReader) [20]previewEquipment {
	t.Helper()
	var out [20]previewEquipment
	if !r.bit() {
		t.Fatal("missing full equipment array")
	}
	for i := range out {
		if !r.bit() {
			t.Fatal("absent equipment key")
		}
		out[i].key = r.u(64)
		if !r.bit() {
			t.Fatal("absent equipment kind")
		}
		out[i].kind = int(r.u(16))
		if !r.bit() {
			t.Fatal("absent weapon pattern")
		}
		out[i].pattern = int(r.u(16)) - 32768
		if !r.bit() {
			t.Fatal("absent art arrangement")
		}
		out[i].arrangement = int(r.u(16)) - 32768
		statePresent, hashPresent := r.bit(), r.bit()
		if !statePresent || !hashPresent || r.u(32) != EmptyDefinitionHash || !r.bit() || r.u(32) != 0x80000000 {
			t.Fatal("missing/invalid initial equipment state")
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
	if r.err != nil {
		t.Fatal(r.err)
	}
	return out
}

func assertEmptyRosterSelectors(t *testing.T, r *bubbleReader) {
	t.Helper()
	if !r.bit() {
		t.Fatal("missing initial visual selector array")
	}
	for range 16 {
		if !r.bit() || r.u(16) != 0x7fff {
			t.Fatal("invalid unused visual selector")
		}
	}
}

func previewFromRoster(t *testing.T, payload []byte, key uint64) [20]previewEquipment {
	t.Helper()
	l, err := ParseCharacterRoster(payload)
	if err != nil {
		t.Fatal(err)
	}
	for _, child := range l.Parents[0].Children {
		if child.Token != rosterCharacterToken || child.Key != key {
			continue
		}
		r := newBubbleReader(child.Body)
		skipSelectedAppearancePrefix(r)
		if r.bit() || !r.bit() {
			t.Fatal("invalid summary prefix")
		}
		for range 4 {
			if !r.bit() {
				t.Fatal("missing progression")
			}
			r.u(32)
		}
		firstField, secondField := r.bit(), r.bit()
		if firstField || secondField {
			t.Fatal("unexpected summary fields")
		}
		e := readRosterEquipment(t, r)
		firstArray, secondArray := r.bit(), r.bit()
		if firstArray || secondArray {
			t.Fatal("unexpected summary arrays")
		}
		assertEmptyRosterSelectors(t, r)
		return e
	}
	t.Fatal("missing character preview")
	return [20]previewEquipment{}
}

func TestRosterPreviewUsesPersistedEquipment(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "roster.sqlite"), "account")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, tc := range []struct {
		class      string
		chest, art int
	}{{"titan", 0x80c8, 189}, {"hunter", 0x800c, 6}, {"warlock", 0x8184, 372}} {
		t.Run(tc.class, func(t *testing.T) {
			created, err := s.CreateCharacter(ctx, db.CreateCharacterInput{Class: tc.class, Race: "awoken", Gender: "feminine"})
			if err != nil {
				t.Fatal(err)
			}
			c := created.Character
			session := &Session{server: &Server{Store: s}}
			msg, err := session.characterRosterMessage(ctx, 1)
			if err != nil {
				t.Fatal(err)
			}
			e := previewFromRoster(t, msg.payload, mustHexKey(t, c.RuntimeKeyHex))
			if e[3].kind != tc.chest || e[3].arrangement != tc.art {
				t.Fatalf("chest=%+v", e[3])
			}
			if e[9] != (previewEquipment{0, 0x8dbd, 18, 2321}) || e[10] != (previewEquipment{0, 0x8dc9, 41, -1}) {
				t.Fatal("missing key-zero vehicle visual defaults")
			}
			for _, slot := range []int{6, 7, 8} {
				if e[slot].key != 0 || e[slot].kind != 0x7fff || e[slot].pattern != -1 || e[slot].arrangement != -1 {
					t.Fatal("starter received a captured weapon")
				}
			}
			items, err := s.ItemsForCharacter(ctx, c.ID)
			if err != nil {
				t.Fatal(err)
			}
			for _, item := range items {
				if item.CharacterID == c.ID && item.Bucket == "chest" && e[3].key != mustHexKey(t, item.RuntimeKeyHex) {
					t.Fatal("preview key not from DB")
				}
			}
			weapon, err := s.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: c.AccountID, CharacterID: c.ID, RuntimeKeyHex: "6001000000110000", RawBAPKind: 0x8e0e, Bucket: "primary", Container: "backpack", StackCount: 1})
			if err != nil {
				t.Fatal(err)
			}
			scoped, err := s.WithAccount(ctx, c.AccountID)
			if err != nil {
				t.Fatal(err)
			}
			if err = scoped.APIMutate(ctx, db.APIMutation{Action: "EquipItem", CharacterID: c.ID, ItemKey: weapon.RuntimeKeyHex}); err != nil {
				t.Fatal(err)
			}
			msg, err = session.characterRosterMessage(ctx, 2)
			if err != nil {
				t.Fatal(err)
			}
			e = previewFromRoster(t, msg.payload, mustHexKey(t, c.RuntimeKeyHex))
			if e[6] != (previewEquipment{mustHexKey(t, weapon.RuntimeKeyHex), 0x8e0e, 19, 2364}) {
				t.Fatalf("equipped weapon=%+v", e[6])
			}
			// Each subtest gets a distinct grant key; remove this test weapon.
			if _, err = s.DeleteItemByRuntimeKey(ctx, weapon.RuntimeKeyHex); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestRosterPreviewFiltersOwnershipAndRejectsDuplicateSlots(t *testing.T) {
	t.Parallel()
	c := db.Character{ID: "c", AccountID: "a", Class: "titan"}
	item := db.Item{CharacterID: "c", OwnerAccountID: "a", Container: "equipped", Bucket: "primary", RawBAPKind: 0x8e0e, RuntimeKeyHex: "6000000000000001"}
	for _, change := range []func(*db.Item){func(i *db.Item) { i.CharacterID = "other" }, func(i *db.Item) { i.OwnerAccountID = "other" }, func(i *db.Item) { i.Container = "backpack" }} {
		i := item
		change(&i)
		var w SchemaBitWriter
		if err := writeRosterEquipment(&w, c, []db.Item{i}); err != nil {
			t.Fatal(err)
		}
		if e := readRosterEquipment(t, newBubbleReader(w.Bytes())); e[6].key != 0 {
			t.Fatal("foreign/unequipped item leaked")
		}
	}
	var w SchemaBitWriter
	if err := writeRosterEquipment(&w, c, []db.Item{item, item}); err == nil {
		t.Fatal("accepted duplicate equipment")
	}
	item.RuntimeKeyHex = "broken"
	if err := writeRosterEquipment(&w, c, []db.Item{item}); err == nil {
		t.Fatal("accepted invalid key")
	}
}
