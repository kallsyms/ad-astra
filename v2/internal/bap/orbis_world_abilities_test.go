package bap

import (
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestOrbisWorldPublishesOnlyQualifiedOwnedSubclassAbilities(t *testing.T) {
	for _, test := range []struct {
		hash  uint32
		class string
		melee int8
	}{
		{2455559914, "titan", 7}, {3828867689, "warlock", 16},
	} {
		definition, known := investment.APIItemByHash(test.hash)
		if !known {
			t.Fatal("source subclass definition missing")
		}
		character := db.Character{ID: "character", AccountID: "account", Class: test.class, Race: "human", Gender: "male", Level: 20}
		item := db.Item{OwnerAccountID: character.AccountID, CharacterID: character.ID,
			RuntimeKeyHex: "6000000000000001", PublicHash: int64(test.hash), RawBAPKind: int(definition.RawKind), Bucket: "subclass", Container: "equipped"}
		talent := db.ItemTalentState{RuntimeKeyHex: item.RuntimeKeyHex, State: investment.InitialTalentState(definition.RawKind)}
		world := func(items []db.Item, talents []db.ItemTalentState) [5]int8 {
			t.Helper()
			child, err := orbisWorldCharacter(CharacterInvestmentState{Character: character, Items: items}, talents, 0x2000000000000001, bapwire.CharacterDisplay{})
			if err != nil {
				t.Fatal(err)
			}
			fields := orbisInvestmentSpans(t, child.Body, SchemaWorldCharacter)
			build := fields[3].Children
			if !build[4].Present || !build[6].Present || build[5].Present {
				t.Fatal("native ability update changed unqualified world fields")
			}
			for field := 13; field <= 15; field++ {
				if len(orbisWeaponVector(t, build, field)) != 0 {
					t.Fatal("subclass-only state invented a weapon cache")
				}
			}
			var result [5]int8
			for slot, ability := range build[4].Children {
				fields := ability.Children
				result[slot] = int8(uint8(fields[0].Value) ^ 0x80)
				if len(fields[1].Children) != 16 {
					t.Fatal("native ability modifier shape differs from executable")
				}
				for _, hash := range fields[1].Children {
					if hash.Value != EmptyDefinitionHash {
						t.Fatal("ability cache borrowed unqualified modifier hashes")
					}
				}
			}
			return result
		}
		got := world([]db.Item{item}, []db.ItemTalentState{talent})
		if got[2] != test.melee || got[4] != 13 {
			t.Fatal("native world omitted the independently observed initial melee/movement patterns", got)
		}
		selected := talent.State.Abilities[2]
		talent.State.Nodes[selected[0]] = 0
		if world([]db.Item{item}, []db.ItemTalentState{talent})[2] != -1 {
			t.Fatal("inactive stored node published a native ability")
		}
		talent.State = investment.InitialTalentState(definition.RawKind)
		talent.State.Grid = -1
		if got := world([]db.Item{item}, []db.ItemTalentState{talent}); got != [5]int8{-1, -1, -1, -1, -1} {
			t.Fatal("mismatched stored grid inherited native abilities", got)
		}
		talent.State = investment.InitialTalentState(definition.RawKind)
		item.Bucket = "class_ability"
		if got := world([]db.Item{item}, []db.ItemTalentState{talent}); got != [5]int8{-1, -1, -1, -1, -1} {
			t.Fatal("alternate subclass cache overrode actual equipped subclass", got)
		}
		if got := world(nil, nil); got != [5]int8{-1, -1, -1, -1, -1} {
			t.Fatal("unequipped abilities survived full native world refresh", got)
		}
	}
}
