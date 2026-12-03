package bap

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func orbisWeaponFixture(t *testing.T) (db.Character, []db.Item, []db.ItemTalentState) {
	t.Helper()
	character := db.Character{ID: "hunter", AccountID: "owner", Class: "hunter", Level: 40, Light: 300}
	var items []db.Item
	var talents []db.ItemTalentState
	for index, hash := range []uint32{1475134443, 1703777169, 602786655} {
		definition, known := investment.APIItemByHash(hash)
		if !known {
			t.Fatal("missing fixture identity")
		}
		item := db.Item{OwnerAccountID: character.AccountID, CharacterID: character.ID,
			RuntimeKeyHex: fmt.Sprintf("60000000000000%02x", index+1), PublicHash: int64(hash), RawBAPKind: int(definition.RawKind),
			Bucket: []string{"primary", "special", "heavy"}[index], Container: "equipped", PowerLevel: 7}
		items = append(items, item)
		state := investment.InitialTalentState(definition.RawKind)
		state.ItemLevel, state.RequiredLevel, state.QualityLevel = 50, 40, index*50
		talents = append(talents, db.ItemTalentState{RuntimeKeyHex: item.RuntimeKeyHex, State: state})
	}
	return character, items, talents
}

func orbisWeaponVector(t *testing.T, fields []selectedFieldSpan, number int) map[int8]int32 {
	t.Helper()
	vector := fields[number]
	if !vector.Present || len(vector.Children) != 16 {
		t.Fatal("native world omitted explicit16-entry weapon vector", number)
	}
	result := map[int8]int32{}
	for _, entry := range vector.Children {
		if !entry.Present || len(entry.Children) != 2 {
			t.Fatal("native weapon entry shape differs")
		}
		id, value := entry.Children[0], entry.Children[1]
		if !id.Present || !value.Present {
			t.Fatal("native weapon entry omitted its reset/value")
		}
		stat := int8(uint8(id.Value) ^ 0x80)
		if stat == -1 {
			if value.Value != 0x80000000 {
				t.Fatal("empty native stat retained a value")
			}
			continue
		}
		if _, duplicate := result[stat]; duplicate {
			t.Fatal("duplicate native weapon stat")
		}
		result[stat] = int32(uint32(value.Value) ^ 0x80000000)
	}
	return result
}

func TestOrbisWorldWeaponsUseOwnedCreationAndInstalledRawInputs(t *testing.T) {
	character, items, talents := orbisWeaponFixture(t)
	child, err := orbisWorldCharacter(CharacterInvestmentState{Character: character, Items: items}, talents, 1, bapwire.CharacterDisplay{})
	if err != nil {
		t.Fatal(err)
	}
	build := orbisInvestmentSpans(t, child.Body, SchemaWorldCharacter)[3].Children
	for index := range items {
		got := orbisWeaponVector(t, build, 13+index)
		if len(got) != 12 || got[11] != int32(300+index*50) {
			t.Fatal("native Attack used mixed-origin stored Power instead of creation curve", got)
		}
		if _, retained := got[0]; retained {
			t.Fatal("weapon vector overwrote aggregate Light")
		}
	}
	primary := orbisWeaponVector(t, build, 13)
	if primary[23] != 64 || primary[28] != 20 {
		t.Fatal("display magazine/bar replaced native raw inputs", primary)
	}
	if !build[6].Children[6].Children[2].Present || build[12].Children[0].Children[1].Value != uint64(uint32(300)^0x80000000) {
		t.Fatal("weapon projection discarded qualified visuals or equipped Light")
	}
}

func TestOrbisWeaponCachesClearUnqualifiedOrUnequippedRows(t *testing.T) {
	for _, mutation := range []string{"foreign", "character", "vault", "missing-creation", "foreign-creation", "wrong-kind", "wrong-bucket", "unknown", "invalid-level", "invalid-quality", "empty"} {
		t.Run(mutation, func(t *testing.T) {
			character, items, talents := orbisWeaponFixture(t)
			items, talents = items[:1], talents[:1]
			switch mutation {
			case "foreign":
				items[0].OwnerAccountID = "other"
			case "character":
				items[0].CharacterID = "other"
			case "vault":
				items[0].Container = "vault"
			case "missing-creation":
				talents = nil
			case "foreign-creation":
				talents[0].RuntimeKeyHex = "60000000000000ff"
			case "wrong-kind":
				items[0].RawBAPKind = 0x9498
			case "wrong-bucket":
				items[0].Bucket = "heavy"
			case "unknown":
				items[0].PublicHash = 2455559914
			case "invalid-level":
				talents[0].State.ItemLevel = 1
			case "invalid-quality":
				talents[0].State.QualityLevel = 101
			case "empty":
				items = nil
			}
			child, err := orbisWorldCharacter(CharacterInvestmentState{Character: character, Items: items}, talents, 1, bapwire.CharacterDisplay{})
			if err != nil {
				t.Fatal(err)
			}
			build := orbisInvestmentSpans(t, child.Body, SchemaWorldCharacter)[3].Children
			for field := 13; field <= 15; field++ {
				if got := orbisWeaponVector(t, build, field); len(got) != 0 {
					t.Fatal("unqualified weapon inherited a cache", got)
				}
			}
		})
	}
}

func TestOrbisWeaponAmbiguousOwnershipIsRejected(t *testing.T) {
	character, items, talents := orbisWeaponFixture(t)
	if _, err := orbisOwnedWeaponStats(character, append(items, items[0]), talents); err == nil {
		t.Fatal("duplicate equipped slot accepted")
	}
	if _, err := orbisOwnedWeaponStats(character, items, append(talents, talents[0])); err == nil {
		t.Fatal("duplicate creation state accepted")
	}
}
