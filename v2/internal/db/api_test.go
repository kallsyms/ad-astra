package db

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/identity"
)

func TestAPITransferAtomicityAndImportIdempotence(t *testing.T) {
	ctx := context.Background()
	root, e := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "api.sqlite"), "none")
	if e != nil {
		t.Fatal(e)
	}
	defer root.Close()
	a, e := root.ResolveRPCNAccount(ctx, "issuer", "alice", "Alice")
	if e != nil {
		t.Fatal(e)
	}
	s, _ := root.WithAccount(ctx, a.ID)
	created, e := s.CreateCharacter(ctx, CreateCharacterInput{Class: "titan"})
	if e != nil {
		t.Fatal(e)
	}
	c := created.Character
	item, e := s.GrantItem(ctx, GrantItemInput{CharacterID: c.ID, PublicHash: 0x1cba8a98, RawBAPKind: 0x8e0e, Bucket: "primary", Container: "backpack"})
	if e != nil {
		t.Fatal(e)
	}
	if e = s.APIMutate(ctx, APIMutation{Action: "EquipItems", CharacterID: c.ID, ItemKeys: []string{item.RuntimeKeyHex, "600000deadbeef00"}}); e == nil {
		t.Fatal("accepted unknown item")
	}
	i, _ := s.ItemByRuntimeKey(ctx, item.RuntimeKeyHex)
	if i.Container != "backpack" {
		t.Fatal("partial equipment transaction persisted")
	}
	if e = s.APIMutate(ctx, APIMutation{Action: "TransferItem", CharacterID: c.ID, ItemKey: item.RuntimeKeyHex, ToVault: true, Amount: 1}); e != nil {
		t.Fatal(e)
	}
	i, _ = s.ItemByRuntimeKey(ctx, item.RuntimeKeyHex)
	if i.Container != "vault" {
		t.Fatal("transfer not persisted")
	}
	if e = s.APIMutate(ctx, APIMutation{Action: "EquipItem", CharacterID: c.ID, ItemKey: item.RuntimeKeyHex}); e == nil {
		t.Fatal("equipped directly from vault")
	}
	if e = s.APIMutate(ctx, APIMutation{Action: "TransferItem", CharacterID: c.ID, ItemKey: item.RuntimeKeyHex, Amount: 1}); e != nil {
		t.Fatal(e)
	}
	snapshot := identity.Snapshot{MembershipType: 1, MembershipID: "source-account", Character: identity.Character{Base: identity.CharacterBase{MembershipID: "source-account", CharacterID: "source-char", ClassType: 2, PowerLevel: 200, RaceHash: 2803282938}, Level: 40}, Progression: json.RawMessage(`{"progressions":[]}`), Inventory: identity.Inventory{Buckets: map[string][]identity.Bucket{"Equippable": {{Hash: 1498876634, Items: []identity.Item{{Hash: 0x1cba8a98, ID: "source-item", Stack: 1, Equipped: true, Nodes: []identity.TalentNode{{Hash: 0, Activated: true}}}, {Hash: 123456, ID: "unsupported", Stack: 1}}}}}}}
	result, e := s.ImportBungieCharacter(ctx, snapshot)
	if e != nil {
		t.Fatal(e)
	}
	if result.ImportedItems != 1 || len(result.Skipped) != 1 {
		t.Fatal(result)
	}
	aAfter, e := s.Account(ctx, a.ID)
	if e != nil || aAfter.SelectedCharacterID != c.ID {
		t.Fatal("import changed existing selection", aAfter, e)
	}
	result2, e := s.ImportBungieCharacter(ctx, snapshot)
	if e != nil || !result2.AlreadyImported || result2.CharacterID != result.CharacterID {
		t.Fatal(result2, e)
	}
	chars, _ := s.ListCharacters(ctx)
	if len(chars) != 2 {
		t.Fatal("duplicate import", len(chars))
	}
	other, e := root.ResolveRPCNAccount(ctx, "issuer", "bob", "Bob")
	if e != nil {
		t.Fatal(e)
	}
	b, _ := root.WithAccount(ctx, other.ID)
	if _, e = b.ImportBungieCharacter(ctx, snapshot); e == nil {
		t.Fatal("import moved to another RPCN account")
	}
	foreign, _ := b.CreateCharacter(ctx, CreateCharacterInput{Class: "hunter"})
	if _, e = s.GrantItem(ctx, GrantItemInput{CharacterID: foreign.Character.ID, RuntimeKeyHex: item.RuntimeKeyHex, RawBAPKind: 1, Bucket: "primary", Container: "backpack"}); e == nil {
		t.Fatal("foreign grant")
	}
}
