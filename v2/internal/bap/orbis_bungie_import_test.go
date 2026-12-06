package bap

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/identity"
)

func TestImportedYearThreeGjallarhornInPS4CharacterInventory(t *testing.T) {
	// Build 56578 places the Year 3 weapon at index 6323. The Year 1 weapon
	// has its own public hash and cannot stand in for the imported instance.
	const nativeKind = 6323 ^ 0x8000
	const export = `{
		"membershipType":2,"membershipId":"12345",
		"character":{"characterBase":{"membershipId":"12345","characterId":"67890","classType":0,"powerLevel":400},"characterLevel":40},
		"inventory":{"buckets":{"Equippable":[{"bucketHash":953998645,"items":[{
			"itemHash":3564229425,"itemInstanceId":"987654321","stackSize":1,
			"isEquipped":true,"state":1,"itemLevel":40,"equipRequiredLevel":40,"primaryStat":{"value":400}
		}]}]}}, "progression":{"levelProgression":{"progressionHash":1716568313,"currentProgress":346000}}, "account":{"vault":[]}
	}`
	var snapshot identity.Snapshot
	if err := json.Unmarshal([]byte(export), &snapshot); err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "orbis.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	account, err := store.ResolveShadNetAccount(ctx, "import-test", "42", "Guardian")
	if err != nil {
		t.Fatal(err)
	}
	owner, err := store.WithAccount(ctx, account.ID)
	if err != nil {
		t.Fatal(err)
	}
	result, err := owner.ImportBungieCharacter(ctx, snapshot)
	if err != nil || result.ImportedItems != 1 {
		t.Fatalf("imported %d items, warnings %v, error %v", result.ImportedItems, result.Warnings, err)
	}
	character, err := owner.Character(ctx, result.CharacterID)
	if err != nil {
		t.Fatal(err)
	}
	items, err := owner.ItemsForCharacter(ctx, character.ID)
	if err != nil {
		t.Fatal(err)
	}
	if character.Level != 40 || character.Light != 400 || len(items) != 1 ||
		items[0].PowerLevel != 400 || !items[0].Locked || items[0].Container != "equipped" {
		t.Fatalf("imported level %d, Light %d, items %+v", character.Level, character.Light, items)
	}
	characterKey, err := parseHexUint64(character.RuntimeKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := orbisCharacterRows(ctx, owner, characterKey)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0].Token != orbisProfileChecksum || rows[1].Token != orbisItemChecksum {
		t.Fatalf("expected selected profile and its one imported item, got %d rows", len(rows))
	}
	profile := orbisInvestmentSpans(t, rows[0].Body, SchemaSelectedCharacter)
	item := orbisInvestmentSpans(t, rows[1].Body, 0x80801732)
	if !profile[12].Present || !item[3].Present || item[3].Value != nativeKind {
		t.Fatalf("native scalar baseline present=%t, item kind=%x", profile[12].Present, item[3].Value)
	}
	for _, reference := range profile[3].Children[1].Children {
		fields := reference.Children
		if fields[1].Value == rows[1].Key && fields[0].Value == nativeKind {
			return
		}
	}
	t.Fatal("imported item body is missing its PS4 inventory reference")
}
