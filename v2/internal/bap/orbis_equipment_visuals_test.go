package bap

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestOrbisOwnedEquipmentPublishesInstalledPatternsAndArrangements(t *testing.T) {
	character := db.Character{ID: "hunter", AccountID: "owner", Class: "hunter", Race: "human", Gender: "female", Level: 40, Light: 300}
	var items []db.Item
	// Independent installed source values; neither native inventory ordinals nor
	// API visual selectors may substitute for these equipment fields.
	for _, row := range []struct {
		hash                 uint32
		bucket               string
		pattern, arrangement int16
	}{
		{1475134443, "primary", 84, 3497},
		{1703777169, "special", 13, 3740},
		{602786655, "heavy", 14, 3745},
		{3907799187, "chest", -1, 2787},
	} {
		item := db.Item{OwnerAccountID: character.AccountID, CharacterID: character.ID,
			RuntimeKeyHex: fmt.Sprintf("60000000%08x", row.hash), PublicHash: int64(row.hash), Bucket: row.bucket, Container: "equipped"}
		items = append(items, item)
	}
	check := func(items []db.Item) []selectedFieldSpan {
		t.Helper()
		child, err := orbisWorldCharacter(CharacterInvestmentState{Character: character, Items: items}, nil, 0x2000000000000001, bapwire.CharacterDisplay{})
		if err != nil {
			t.Fatal(err)
		}
		fields := orbisInvestmentSpans(t, child.Body, SchemaWorldCharacter)
		build := fields[3].Children
		for _, field := range []int{13, 14, 15} {
			if !build[field].Present {
				t.Fatal("world projection omitted explicit native weapon cache reset")
			}
			for _, entry := range build[field].Children {
				if entry.Children[0].Value != 0x7f || entry.Children[1].Value != 0x80000000 {
					t.Fatal("visual-only item invented native weapon stats without owned creation state")
				}
			}
		}
		return build[6].Children
	}
	equipment := check(items)
	for _, expected := range []struct {
		slot                 int
		pattern, arrangement int16
	}{{6, 84, 3497}, {7, 13, 3740}, {8, 14, 3745}, {3, -1, 2787}} {
		fields := equipment[expected.slot].Children
		if !fields[2].Present || !fields[3].Present || int16(uint16(fields[2].Value)^0x8000) != expected.pattern || int16(uint16(fields[3].Value)^0x8000) != expected.arrangement {
			t.Fatalf("slot %d omitted or changed installed native selectors", expected.slot)
		}
		if fields[4].Present || fields[5].Present || fields[6].Present {
			t.Fatal("visual projection populated unqualified native metadata/dyes")
		}
	}
	// The native-only ceremony reward has its own installed join. Its server
	// canonical kind must never become either of these native visual selectors.
	sword := db.Item{OwnerAccountID: character.AccountID, CharacterID: character.ID,
		RuntimeKeyHex: "60000000000000ee", PublicHash: 1623420384, RawBAPKind: 0xa10e, Bucket: "heavy", Container: "equipped"}
	swordFields := check([]db.Item{sword})[8].Children
	if swordFields[1].Value != uint64(uint16(6361)^0x8000) || swordFields[2].Value != uint64(uint16(93)^0x8000) || swordFields[3].Value != uint64(uint16(4272)^0x8000) {
		t.Fatal("native-only reward borrowed a legacy/canonical visual ordinal")
	}
	// An unqualified but valid native item must not inherit a different item's
	// pattern. Foreign or unequipped rows must clear the previous owned slots.
	unknown := db.Item{OwnerAccountID: character.AccountID, CharacterID: character.ID,
		RuntimeKeyHex: "6000000000000001", PublicHash: 2455559914, Bucket: "subclass", Container: "equipped"}
	fields := check([]db.Item{unknown})[0].Children
	if fields[2].Present || fields[3].Present {
		t.Fatal("unqualified native item borrowed visual selectors")
	}
	for _, mutation := range []string{"foreign", "unequipped", "empty"} {
		copyItems := append([]db.Item(nil), items...)
		for index := range copyItems {
			if mutation == "foreign" {
				copyItems[index].OwnerAccountID = "other"
			} else {
				copyItems[index].Container = "inventory"
			}
		}
		if mutation == "empty" {
			copyItems = nil
		}
		for _, slot := range []int{3, 6, 7, 8} {
			fields := check(copyItems)[slot].Children
			if fields[0].Value != 0 || fields[1].Value != 0x7fff || !fields[2].Present || fields[2].Value != 0x7fff || !fields[3].Present || fields[3].Value != 0x7fff {
				t.Fatalf("%s retained an owned pattern/model in slot %d", mutation, slot)
			}
		}
	}
	if _, _, qualified := investment.OrbisEquipmentVisual(1, "hunter"); qualified {
		t.Fatal("unknown public item accepted")
	}
}
