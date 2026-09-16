package db

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestInventoryMoveRollbackReplacementAndOwnership(t *testing.T) {
	ctx := context.Background()
	root, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "move.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	a, err := root.ResolveRPCNAccount(ctx, "issuer", "alice", "Alice")
	if err != nil {
		t.Fatal(err)
	}
	s, _ := root.WithAccount(ctx, a.ID)
	one, _ := s.CreateCharacter(ctx, CreateCharacterInput{Class: "titan"})
	two, _ := s.CreateCharacter(ctx, CreateCharacterInput{Class: "warlock"})
	grant := func(character string, power int) Item {
		t.Helper()
		i, err := s.GrantItem(ctx, GrantItemInput{CharacterID: character, PublicHash: 0x1cba8a98, RawBAPKind: 0x8e0e, Bucket: "primary", Container: "backpack", StackCount: 1, PowerLevel: power})
		if err != nil {
			t.Fatal(err)
		}
		return i
	}
	gun := grant(one.Character.ID, 90)
	spare := grant(one.Character.ID, 12)
	if err := s.APIMutate(ctx, APIMutation{Action: "EquipItem", CharacterID: one.Character.ID, ItemKey: gun.RuntimeKeyHex}); err != nil {
		t.Fatal(err)
	}
	var targetItems []Item
	for n := 0; n < 9; n++ {
		targetItems = append(targetItems, grant(two.Character.ID, 8))
	}
	if err := s.MoveInventoryItem(ctx, gun.RuntimeKeyHex, two.Character.ID, false, true); err == nil || !strings.Contains(err.Error(), "full") {
		t.Fatalf("want capacity failure, got %v", err)
	}
	after, _ := s.ItemByRuntimeKey(ctx, gun.RuntimeKeyHex)
	afterSpare, _ := s.ItemByRuntimeKey(ctx, spare.RuntimeKeyHex)
	if after.CharacterID != one.Character.ID || after.Container != "equipped" || afterSpare.Container != "backpack" {
		t.Fatal("failed move left partial transfer/replacement")
	}
	// Free a destination slot, then the exact same drag should work completely.
	if err := s.MoveInventoryItem(ctx, targetItems[0].RuntimeKeyHex, "", true, false); err != nil {
		t.Fatal(err)
	}
	if err := s.MoveInventoryItem(ctx, gun.RuntimeKeyHex, two.Character.ID, false, true); err != nil {
		t.Fatal(err)
	}
	after, _ = s.ItemByRuntimeKey(ctx, gun.RuntimeKeyHex)
	afterSpare, _ = s.ItemByRuntimeKey(ctx, spare.RuntimeKeyHex)
	if after.CharacterID != two.Character.ID || after.Container != "equipped" || afterSpare.Container != "equipped" {
		t.Fatal("move/equip/replacement missing")
	}
	current, _ := s.Character(ctx, two.Character.ID)
	equipped, _ := s.ItemsForCharacter(ctx, two.Character.ID)
	powers := map[string]int{}
	for _, item := range equipped {
		if item.Container == "equipped" {
			powers[item.Bucket] = item.PowerLevel
		}
	}
	if current.Light != investment.EquippedLight(powers) {
		t.Fatal("Light did not update with equipment")
	}
	b, _ := root.ResolveRPCNAccount(ctx, "issuer", "bob", "Bob")
	other, _ := root.WithAccount(ctx, b.ID)
	foreign, _ := other.CreateCharacter(ctx, CreateCharacterInput{Class: "hunter"})
	if err := s.MoveInventoryItem(ctx, gun.RuntimeKeyHex, foreign.Character.ID, false, false); err == nil {
		t.Fatal("accepted foreign destination")
	}
	if err := other.MoveInventoryItem(ctx, gun.RuntimeKeyHex, foreign.Character.ID, false, false); err == nil {
		t.Fatal("accepted foreign item")
	}
}
