package bap

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/kallsyms/d1-server/v2/internal/db"
	"github.com/kallsyms/d1-server/v2/internal/investment"
)

func TestCreatedLoadoutUsesClassDefinitionsAndUniqueKeys(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "create.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.EnsureDefaultAccount(ctx); err != nil {
		t.Fatal(err)
	}
	for classID, class := range []string{"titan", "hunter", "warlock"} {
		created, err := store.CreateCharacter(ctx, db.CreateCharacterInput{Class: class, Race: "awoken", Gender: "feminine"})
		if err != nil {
			t.Fatal(err)
		}
		byKey := map[uint64]db.Item{}
		for _, item := range created.Items {
			key, _ := parseHexUint64(item.RuntimeKeyHex)
			if key < 0x6001000000000000 {
				t.Fatal("starter key collides with fixture range")
			}
			byKey[key] = item
			d, ok := investment.APIItemByRawKind(uint16(item.RawBAPKind))
			if !ok || d.Hash != uint32(item.PublicHash) || d.ClassType != 3 && d.ClassType != classID {
				t.Fatalf("wrong %s starter: %+v", class, item)
			}
		}
		for _, name := range []string{ResourceFixtureCreateInitialLoadout, "guardian-inventory"} {
			f, ok, err := LoadNamedResourceFixture(name)
			if err != nil || !ok {
				t.Fatal(err)
			}
			payload, err := projectCreatedLoadout(ctx, store, created.Character, f.Payload)
			if err != nil {
				t.Fatal(err)
			}
			list, err := ParseResourceListPayload(payload)
			if err != nil {
				t.Fatal(err)
			}
			found := 0
			for _, p := range list.Parents {
				for _, child := range p.Children {
					if child.Token == BAP7BTokenRuntimeItem {
						if item, ok := byKey[child.Key]; ok && readMSBUintBits(child.Body, itemKindBitOffset, 16) != uint64(item.RawBAPKind) {
							t.Fatalf("wrong projected kind for %s", item.Bucket)
						}
					}
					if child.Token != BAP7BTokenSelectedActivity {
						continue
					}
					keys, present, err := selectedEquipmentPrefix(child.Body)
					if err != nil {
						t.Fatal(err)
					}
					if !present {
						continue
					}
					for slot := range 6 {
						if _, ok := byKey[keys[slot]]; !ok {
							t.Fatalf("%s/%s slot%d not DB item: %x", class, name, slot, keys[slot])
						}
						found++
					}
				}
			}
			if found == 0 {
				t.Fatal("missing equipped starter table")
			}
		}
		f, ok, err := LoadNamedResourceFixture(ResourceFixtureCreateAckGateTwo)
		if err != nil || !ok {
			t.Fatal(err)
		}
		payload, err := projectCreatedLoadout(ctx, store, created.Character, f.Payload)
		if err != nil {
			t.Fatal(err)
		}
		list, err := ParseResourceListPayload(payload)
		if err != nil {
			t.Fatal(err)
		}
		foundWorld := 0
		for _, p := range list.Parents {
			for _, child := range p.Children {
				if child.Token != BAP7BTokenCharacterState {
					continue
				}
				for bit := 0; bit+81 <= len(child.Body)*8; bit++ {
					key := readMSBUintBits(child.Body, bit, 64)
					item, ok := byKey[key]
					if !ok {
						continue
					}
					if readMSBUintBits(child.Body, bit+64, 1) != 1 || readMSBUintBits(child.Body, bit+65, 16) != uint64(item.RawBAPKind) {
						t.Fatalf("wrong world kind for %s/%s", class, item.Bucket)
					}
					foundWorld++
				}
			}
		}
		if foundWorld < 6 {
			t.Fatalf("only %d projected world items", foundWorld)
		}
	}
}
