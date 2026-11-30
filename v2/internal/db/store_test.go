package db

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestOpenSeedsDomainState(t *testing.T) {
	ctx := context.Background()
	store := openTestStore(t, ctx)
	defer store.Close()

	account, character, err := store.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if account.ID != "local-account" || account.SelectedCharacterID != "titan-light8" {
		t.Fatalf("selected account = %+v", account)
	}
	if account.ParentKeyHex != "4000000007bad13f" {
		t.Fatalf("account parent key = %q", account.ParentKeyHex)
	}
	if account.ServiceTokenHex != "0000f1376a2dc728" {
		t.Fatalf("account service token = %q", account.ServiceTokenHex)
	}
	if character.Class != "titan" || character.RuntimeKeyHex != "200000000ef35ec8" {
		t.Fatalf("selected character = %+v", character)
	}
	items, err := store.ListItems(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 20 {
		t.Fatalf("seeded item count = %d, want 20", len(items))
	}
	for _, item := range items {
		if item.RuntimeKeyHex == "60000019d4484597" && item.Container != "equipped" {
			t.Fatalf("equipped primary container = %q, want equipped", item.Container)
		}
	}
}

func TestOpenSeedsD1ShowcaseWithoutChangingDefaultSeed(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "server.sqlite")
	store, err := openBackendStore(t, ctx, path, "d1-showcase")
	if err != nil {
		t.Fatal(err)
	}

	items, err := store.ListItems(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 39 {
		t.Fatalf("showcase item count = %d, want 39", len(items))
	}
	fatebringer, err := store.ItemByRuntimeKey(ctx, "60000019d4579372")
	if err != nil {
		t.Fatal(err)
	}
	if fatebringer.Name != "Fatebringer" || fatebringer.RawBAPKind != 0x88ad {
		t.Fatalf("showcase captured primary rewrite = %+v", fatebringer)
	}
	gjallarhorn, err := store.ItemByRuntimeKey(ctx, "60000019d600000d")
	if err != nil {
		t.Fatal(err)
	}
	if gjallarhorn.Name != "Gjallarhorn" || gjallarhorn.PublicHash != 0x4bf4be3f || gjallarhorn.RawBAPKind != 0x8825 {
		t.Fatalf("showcase Gjallarhorn = %+v", gjallarhorn)
	}
	regicide, err := store.ItemByRuntimeKey(ctx, "60000019d6000016")
	if err != nil {
		t.Fatal(err)
	}
	if regicide.Name != "The Taken King / Regicide" || regicide.PublicHash != 0x3b110443 || regicide.RawBAPKind != 0x980e {
		t.Fatalf("showcase Regicide = %+v", regicide)
	}
	refs, err := store.ListSelectedItemReferences(ctx, "titan-light8")
	if err != nil {
		t.Fatal(err)
	}
	if len(refs) != 39 {
		t.Fatalf("showcase selected-reference count = %d, want 39", len(refs))
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	// Reopening a showcase database reapplies the named seed idempotently.
	store, err = openBackendStore(t, ctx, path, "d1-showcase")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	items, err = store.ListItems(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 39 {
		t.Fatalf("reopened showcase item count = %d, want 39", len(items))
	}
}

func TestCreateCharacterBootstrapsAccountFromEmptyStore(t *testing.T) {
	ctx := context.Background()
	store, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "server.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	created, err := store.CreateCharacter(ctx, CreateCharacterInput{
		Class:          "hunter",
		Race:           "awoken",
		Gender:         "feminine",
		AppearanceJSON: `{"source":"test"}`,
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.Character.AccountID != "local-account" || created.Character.Class != "hunter" {
		t.Fatalf("created character = %+v", created.Character)
	}
	account, selected, err := store.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if account.ID != "local-account" || account.SelectedCharacterID != created.Character.ID {
		t.Fatalf("selected account = %+v", account)
	}
	if selected.ID != created.Character.ID || selected.RuntimeKeyHex != "200000000ef38648" {
		t.Fatalf("selected character = %+v", selected)
	}
	if len(created.Items) != len(starterLoadoutTemplates) {
		t.Fatalf("starter item count = %d, want %d", len(created.Items), len(starterLoadoutTemplates))
	}
}

func TestActivitySessionAndSequencePersistence(t *testing.T) {
	ctx := context.Background()
	store := openTestStore(t, ctx)
	defer store.Close()

	session, err := store.UpsertActivitySession(ctx, ActivitySessionInput{
		ID:                      "main-1",
		AccountID:               "local-account",
		CharacterID:             "titan-light8",
		Kind:                    "main",
		SelectedAccountTokenHex: "0000f1346a30ca84",
		TowerPhase:              "boot",
		ActivityEndpoint:        "127.0.0.1:30001",
		NextAppSequence:         7,
	})
	if err != nil {
		t.Fatal(err)
	}
	if session.NextAppSequence != 7 || session.TowerPhase != "boot" {
		t.Fatalf("activity session = %+v", session)
	}
	appSeq, err := store.NextAppSequence(ctx, "main-1", 1)
	if err != nil {
		t.Fatal(err)
	}
	if appSeq != 7 {
		t.Fatalf("first app sequence = %d, want 7", appSeq)
	}
	resourceSeq, err := store.NextResourceSequence(ctx, "main-1", 4, "4000000007bad13f", 0x62)
	if err != nil {
		t.Fatal(err)
	}
	if resourceSeq != 0x62 {
		t.Fatalf("first resource sequence = %#x, want 0x62", resourceSeq)
	}
	resourceSeq, err = store.NextResourceSequence(ctx, "main-1", 4, "4000000007bad13f", 0x62)
	if err != nil {
		t.Fatal(err)
	}
	if resourceSeq != 0x63 {
		t.Fatalf("second resource sequence = %#x, want 0x63", resourceSeq)
	}
	resourceSeq, err = store.NextResourceSequence(ctx, "main-1", 4, "4000000007bad13f", 0x70)
	if err != nil {
		t.Fatal(err)
	}
	if resourceSeq != 0x70 {
		t.Fatalf("resource sequence with higher seed = %#x, want 0x70", resourceSeq)
	}
	if _, err := store.UpsertActivitySession(ctx, ActivitySessionInput{
		ID:                      "main-1",
		AccountID:               "local-account",
		CharacterID:             "titan-light8",
		Kind:                    "main",
		SelectedAccountTokenHex: "0000f1346a30ca84",
		TowerPhase:              "boot",
		ActivityEndpoint:        "127.0.0.1:30001",
		NextAppSequence:         7,
	}); err != nil {
		t.Fatal(err)
	}
	resourceSeq, err = store.NextResourceSequence(ctx, "main-1", 4, "4000000007bad13f", 0x62)
	if err != nil {
		t.Fatal(err)
	}
	if resourceSeq != 0x62 {
		t.Fatalf("resource sequence after session reset = %#x, want 0x62", resourceSeq)
	}
	if err := store.UpdateActivitySessionRuntime(ctx, "main-1", "0102030405060708", "selected-account", ""); err != nil {
		t.Fatal(err)
	}
	session, err = store.ActivitySession(ctx, "main-1")
	if err != nil {
		t.Fatal(err)
	}
	if session.SelectedAccountTokenHex != "0102030405060708" || session.TowerPhase != "selected-account" || session.NextAppSequence != 7 {
		t.Fatalf("updated activity session = %+v", session)
	}
}

func TestCharacterClassConstraint(t *testing.T) {
	ctx := context.Background()
	store := openTestStore(t, ctx)
	defer store.Close()

	_, err := store.DB().ExecContext(ctx, `
INSERT INTO characters (
	id, account_id, runtime_key_hex, class, race, gender, level, light, power,
	appearance_json, progression_json, created_at, updated_at
) VALUES (
	'bad-class', 'local-account', '2000000000000001', 'mage', '', '', 1, 0, 0,
	'{}', '{}', 'now', 'now'
)`)
	if err == nil {
		t.Fatal("characters.class accepted a value outside titan|hunter|warlock")
	}
}

func TestCreateCharacterPersistsAllClassesWithStarterLoadout(t *testing.T) {
	ctx := context.Background()
	store, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "three-classes.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	expectedSubclass := map[string]string{
		"titan":   "striker",
		"hunter":  "gunslinger",
		"warlock": "voidwalker",
	}
	for _, class := range []string{"titan", "hunter", "warlock"} {
		created, err := store.CreateCharacter(ctx, CreateCharacterInput{
			Class:          class,
			Race:           "human",
			Gender:         "masculine",
			AppearanceJSON: `{"source":"test"}`,
		})
		if err != nil {
			t.Fatalf("%s create: %v", class, err)
		}
		if created.Character.Class != class || created.Character.Level != 1 || created.Character.Power != 0 {
			t.Fatalf("%s character = %+v", class, created.Character)
		}
		var prog map[string]any
		if err := json.Unmarshal([]byte(created.Character.ProgressionJSON), &prog); err != nil {
			t.Fatalf("%s decode progression_json: %v", class, err)
		}
		if prog["default_subclass"] != expectedSubclass[class] {
			t.Fatalf("%s default_subclass = %#v, want %q", class, prog["default_subclass"], expectedSubclass[class])
		}
		if len(created.Items) != len(starterLoadoutTemplates) {
			t.Fatalf("%s starter item count = %d, want %d", class, len(created.Items), len(starterLoadoutTemplates))
		}
		_, selected, err := store.SelectedAccount(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if selected.ID != created.Character.ID {
			t.Fatalf("%s selected character = %s, want %s", class, selected.ID, created.Character.ID)
		}
		foundSubclass := false
		for _, item := range created.Items {
			if item.Bucket == "subclass" && item.Container == "equipped" {
				foundSubclass = true
				if strings.ToLower(item.Name) != expectedSubclass[class] {
					t.Fatalf("%s subclass item name = %q", class, item.Name)
				}
				break
			}
		}
		if !foundSubclass {
			t.Fatalf("%s starter loadout did not include equipped subclass", class)
		}
	}

	characters, err := store.ListCharacters(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(characters) != MaxCharactersPerAccount {
		t.Fatalf("character count = %d, want 3 created", len(characters))
	}
}

func TestItemGrantEquipMoveTransactions(t *testing.T) {
	ctx := context.Background()
	store := openTestStore(t, ctx)
	defer store.Close()

	nextKey, err := store.NextItemRuntimeKey(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if nextKey != "60000019d457b32f" {
		t.Fatalf("next item runtime key = %s, want 60000019d457b32f", nextKey)
	}

	item, err := store.GrantItem(ctx, GrantItemInput{
		OwnerAccountID: "local-account",
		CharacterID:    "titan-light8",
		RuntimeKeyHex:  "60000019d4999999",
		PublicHash:     0,
		RawBAPKind:     0x8e0e,
		Name:           "Debug Rifle",
		Bucket:         "primary",
		Container:      "backpack",
		PowerLevel:     40,
		StackCount:     1,
		Plugs: []GrantPlugInput{{
			Socket:   0,
			PlugHash: 0xabcdef,
			Enabled:  true,
		}},
		SelectedRef: &SelectedItemReferenceInput{
			Slot:          59,
			NextItemOrder: 112,
			RawBAPKind:    0x8e0e,
			Source:        "test-grant",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if item.Container != "backpack" || item.PowerLevel != 40 {
		t.Fatalf("granted item = %+v", item)
	}
	nextKey, err = store.NextItemRuntimeKey(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if nextKey != "60000019d499999a" {
		t.Fatalf("next item runtime key after grant = %s, want 60000019d499999a", nextKey)
	}
	ref, err := store.SelectedItemReference(ctx, "titan-light8", item.RuntimeKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	if ref.Slot != 95 || ref.NextItemOrder != 113 || ref.ItemOrder == nil || *ref.ItemOrder != 112 || ref.RawBAPKind != 0x8e0e || ref.Source != "test-grant" {
		t.Fatalf("selected item reference = %+v", ref)
	}
	refs, err := store.ListSelectedItemReferences(ctx, "titan-light8")
	if err != nil {
		t.Fatal(err)
	}
	if len(refs) != 21 {
		t.Fatalf("selected item references = %+v", refs)
	}

	if err := testInventoryMutation(t, store, APIMutation{Action: "EquipItem", CharacterID: "titan-light8", ItemKey: item.RuntimeKeyHex}); err != nil {
		t.Fatal(err)
	}
	equipped, err := store.ItemByRuntimeKey(ctx, item.RuntimeKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	if equipped.Container != "equipped" {
		t.Fatalf("equipped item container = %q, want equipped", equipped.Container)
	}
	oldPrimary, err := store.ItemByRuntimeKey(ctx, "60000019d4484597")
	if err != nil {
		t.Fatal(err)
	}
	if oldPrimary.Container != "backpack" {
		t.Fatalf("old primary container = %q, want backpack", oldPrimary.Container)
	}

	if err := testInventoryMutation(t, store, APIMutation{Action: "EquipItem", CharacterID: "titan-light8", ItemKey: oldPrimary.RuntimeKeyHex}); err != nil {
		t.Fatal(err)
	}
	if err := testInventoryMutation(t, store, APIMutation{Action: "TransferItem", CharacterID: "titan-light8", ItemKey: item.RuntimeKeyHex, ToVault: true, Amount: 1}); err != nil {
		t.Fatal(err)
	}
	moved, err := store.ItemByRuntimeKey(ctx, item.RuntimeKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	if moved.Container != "vault" {
		t.Fatalf("moved item container = %q, want vault", moved.Container)
	}

	deleted, err := store.DeleteItemByRuntimeKey(ctx, item.RuntimeKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	if !deleted {
		t.Fatal("DeleteItemByRuntimeKey returned false for existing item")
	}
	if _, err := store.ItemByRuntimeKey(ctx, item.RuntimeKeyHex); err == nil {
		t.Fatal("deleted item still exists")
	}
	if _, err := store.SelectedItemReference(ctx, "titan-light8", item.RuntimeKeyHex); err == nil {
		t.Fatal("selected item reference survived item delete")
	}
	deleted, err = store.DeleteItemByRuntimeKey(ctx, item.RuntimeKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	if deleted {
		t.Fatal("DeleteItemByRuntimeKey returned true for missing item")
	}
}

func TestUpdateCharacterProgressionMergesPatch(t *testing.T) {
	ctx := context.Background()
	store := openTestStore(t, ctx)
	defer store.Close()

	updated, err := store.UpdateCharacterProgression(ctx, "titan-light8", map[string]any{
		"last_destination": "moon",
		"quest_marker":     map[string]any{"kind": "0x98b4", "step": 2},
	})
	if err != nil {
		t.Fatal(err)
	}
	var progression map[string]any
	if err := json.Unmarshal([]byte(updated.ProgressionJSON), &progression); err != nil {
		t.Fatal(err)
	}
	if progression["first_run_cinematics_played"] != true {
		t.Fatalf("existing progression field was not preserved: %s", updated.ProgressionJSON)
	}
	if progression["last_destination"] != "moon" {
		t.Fatalf("last_destination = %#v", progression["last_destination"])
	}
	if _, ok := progression["quest_marker"].(map[string]any); !ok {
		t.Fatalf("quest_marker = %#v", progression["quest_marker"])
	}

	updated, err = store.UpdateCharacterProgression(ctx, "titan-light8", map[string]any{
		"last_destination": nil,
	})
	if err != nil {
		t.Fatal(err)
	}
	progression = map[string]any{}
	if err := json.Unmarshal([]byte(updated.ProgressionJSON), &progression); err != nil {
		t.Fatal(err)
	}
	if _, ok := progression["last_destination"]; ok {
		t.Fatalf("last_destination was not removed: %s", updated.ProgressionJSON)
	}
}

func openTestStore(t *testing.T, ctx context.Context) *Store {
	t.Helper()
	store, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	return store
}

// Fixtures use the same account-scoped mutations as native and public API
// callers. Preserve an explicitly scoped store for ownership rejection tests.
func testInventoryMutation(t *testing.T, store *Store, mutation APIMutation) error {
	t.Helper()
	if store.accountID == "" {
		character, err := store.Character(t.Context(), mutation.CharacterID)
		if err != nil {
			return err
		}
		store, err = store.WithAccount(t.Context(), character.AccountID)
		if err != nil {
			return err
		}
	}
	return store.APIMutate(t.Context(), mutation)
}
