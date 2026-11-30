package bap

import (
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestInstalledGhostEquipmentRosterAndGameplay(t *testing.T) {
	t.Parallel()
	c := db.Character{ID: "character", AccountID: "account", Class: "titan"}
	for _, tc := range []struct {
		kind                uint16
		hash                uint32
		pattern, apiPattern int
	}{{0x91c7, 523184150, 137, 149}, {0x91c8, 523184151, 138, 150}, {0x95b3, 3606232300, 139, 151}} {
		item := db.Item{CharacterID: c.ID, OwnerAccountID: c.AccountID, Container: "equipped", Bucket: "ghost", RuntimeKeyHex: "60000019d757b338", RawBAPKind: int(tc.kind), PublicHash: int64(tc.hash), Dyes: []db.ItemDye{{PaletteLookupIndex: 2, Color: 9}}}
		items := []db.Item{item}
		var roster SchemaBitWriter
		if err := writeRosterEquipment(&roster, c, items); err != nil {
			t.Fatal(err)
		}
		preview := readRosterEquipment(t, newBubbleReader(roster.Bytes()))
		gameplayBody, err := buildGameplayEquipmentBody(items, c.Class)
		if err != nil {
			t.Fatal(err)
		}
		gameplayReader := newBubbleReader(gameplayBody)
		if gameplayReader.u(10) != 0x40 {
			t.Fatal("unexpected gameplay prefix")
		}
		gameplay := readRosterEquipment(t, gameplayReader)
		want := previewEquipment{0x60000019d757b338, int(tc.kind), tc.pattern, -1}
		if preview[11] != want || gameplay[11] != want {
			t.Fatalf("Ghost %04x roster=%+v gameplay=%+v", tc.kind, preview[11], gameplay[11])
		}
		if preview[9] != (previewEquipment{0, 0x8dbd, 18, 2321}) || preview[10] != (previewEquipment{0, 0x8dc9, 41, -1}) {
			t.Fatal("default vehicle preview changed")
		}
		record, err := equipmentRecordForItem(item, items, c.Class)
		// The existing locked Ghost palette is channel15/color8853, also
		// present in the independently retained native Crimson equipment row.
		wantDyes := []db.ItemDye{{PaletteLookupIndex: 2, Color: 9}, {PaletteLookupIndex: 15, Color: 8853}}
		if err != nil || record.key != want.key || record.kind != want.kind || record.arrangement != -1 || !reflect.DeepEqual(record.dyes, wantDyes) {
			t.Fatalf("item identity/appearance changed: %+v/%v", record, err)
		}
		api, _ := investment.APIItemByRawKind(tc.kind)
		if api.Hash != tc.hash || api.Visual.WeaponPattern != tc.apiPattern {
			t.Fatal("public visual metadata changed")
		}
		// Legacy rows without a public hash still resolve the exact installed kind.
		item.PublicHash = 0
		if e, err := equipmentRecordForItem(item, []db.Item{item}, c.Class); err != nil || e.pattern != tc.pattern {
			t.Fatal("missing stored public identity did not resolve exact kind", err)
		}
		for _, foreign := range []int64{int64(tc.hash ^ 1), 0x100000000 + int64(tc.hash), -1} {
			item.PublicHash = foreign
			var w SchemaBitWriter
			if err := writeRosterEquipment(&w, c, []db.Item{item}); err == nil {
				t.Fatal("roster accepted conflicting public identity")
			}
			if _, err := buildGameplayEquipmentBody([]db.Item{item}, c.Class); err == nil {
				t.Fatal("gameplay accepted conflicting public identity")
			}
		}
	}
}

func TestInstalledGhostMappingLeavesOtherEquipmentUnchanged(t *testing.T) {
	t.Parallel()
	for _, kind := range []uint16{0x835e, 0x8e0e, 0x87e1, 0x8dbd, 0x8dc9} {
		api, ok := investment.APIItemByRawKind(kind)
		if !ok || api.Visual == nil {
			t.Fatal("missing independent equipment control")
		}
		item := db.Item{RuntimeKeyHex: "6000000000000001", RawBAPKind: int(kind), PublicHash: int64(api.Hash)}
		record, err := equipmentRecordForItem(item, []db.Item{item}, "titan")
		if err != nil || record.pattern != api.Visual.WeaponPattern || record.arrangement != api.Visual.ArrangementForClass("titan") {
			t.Fatalf("unrelated %04x equipment changed: %+v/%v", kind, record, err)
		}
	}
}
