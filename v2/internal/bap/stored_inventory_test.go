package bap

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

func assertStoredInventory(t *testing.T, store *db.Store, cid string, payload []byte) {
	t.Helper()
	ctx := context.Background()
	items, err := store.ItemsForCharacter(ctx, cid)
	if err != nil {
		t.Fatal(err)
	}
	owned := map[uint64]db.Item{}
	for _, i := range items {
		k, e := parseHexUint64(i.RuntimeKeyHex)
		if e != nil {
			t.Fatal(e)
		}
		owned[k] = i
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[uint64]bool{}
	for _, p := range list.Parents {
		if p.Type != 4 || p.Key != defaultAccountParentKey {
			continue
		}
		for _, ch := range p.Children {
			if ch.Token == runtimeItemChildToken {
				i, ok := owned[ch.Key]
				if !ok {
					t.Fatalf("unowned captured item %016x", ch.Key)
				}
				state, e := DecodeRuntimeItemState(ch.Body)
				if e != nil {
					t.Fatal(e)
				}
				if state.Key != ch.Key || state.RawKind != uint16(i.RawBAPKind) {
					t.Fatal("item identity differs from DB")
				}
				if seen[ch.Key] {
					t.Fatal("duplicate item state")
				}
				seen[ch.Key] = true
			}
			if ch.Token == selectedCharacterSummaryChildToken {
				_, refs, present, e := decodeSelectedReferencePrefix(ch.Body)
				if e != nil {
					t.Fatal(e)
				}
				if present {
					for _, ref := range refs {
						if ref.Key == nil || *ref.Key == 0 {
							continue
						}
						i, ok := owned[*ref.Key]
						if !ok || i.Container == "vault" {
							t.Fatalf("stale membership: %+v", ref)
						}
					}
				}
			}
		}
	}
	if len(seen) != len(owned) {
		t.Fatalf("rendered %d of %d stored items", len(seen), len(owned))
	}
}

func TestStoredInventoryProjectsEveryObjectiveFromDefinitionsAndProgress(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "objectives.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	a, c, err := store.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	const key = "600100000000fffe"
	const kind = 0x9887
	d, ok := investment.QuestByRawKind(kind)
	if !ok || len(d.Objectives) != 6 {
		t.Fatal("missing six-objective definition")
	}
	_, err = store.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: a.ID, CharacterID: c.ID, RuntimeKeyHex: key, RawBAPKind: kind, Bucket: "quest", Container: "backpack", StackCount: 1})
	if err != nil {
		t.Fatal(err)
	}
	var changes []db.QuestObjectiveChange
	for i, o := range d.Objectives {
		changes = append(changes, db.QuestObjectiveChange{Hash: o.Hash, Value: int32(i + 1)})
	}
	progress, _, err := store.ApplyQuestProgress(ctx, db.QuestProgressMutation{CharacterID: c.ID, RuntimeKeyHex: key, EventID: "projection-test", Mode: "set", Objectives: changes})
	if err != nil {
		t.Fatal(err)
	}
	payload, err := ProjectCharacterInventory(ctx, store, c.ID, 99)
	if err != nil {
		t.Fatal(err)
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range list.Parents {
		for _, ch := range p.Children {
			if ch.Token != runtimeItemChildToken || ch.Key != 0x600100000000fffe {
				continue
			}
			st, err := DecodeRuntimeItemState(ch.Body)
			if err != nil {
				t.Fatal(err)
			}
			if st.Objectives != progress.Values {
				t.Fatal("objective progress changed in projection")
			}
			for i, o := range d.Objectives {
				if st.ValueSelectors[i] != o.Selector {
					t.Fatalf("objective %d selector %d want %d", i, st.ValueSelectors[i], o.Selector)
				}
			}
			for i := len(d.Objectives); i < len(st.ValueSelectors); i++ {
				if st.ValueSelectors[i] != -1 {
					t.Fatal("stale trailing selector")
				}
			}
			return
		}
	}
	t.Fatal("missing stored quest item")
}
func TestStoredInventoryDoesNotResurrectAcrossDestinationsAndRestart(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "stored.sqlite")
	store, err := dbfixture.Open(ctx, path, "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	a, c, err := store.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if removed, e := store.DeleteItemByRuntimeKey(ctx, "60000019d4579372"); e != nil || !removed {
		t.Fatal(removed, e)
	}
	scoped, err := store.WithAccount(ctx, a.ID)
	if err != nil {
		t.Fatal(err)
	}
	replacement, err := store.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: a.ID, CharacterID: c.ID, RawBAPKind: 0x8e0e, Bucket: "primary", Container: "backpack", StackCount: 1})
	if err != nil {
		t.Fatal(err)
	}
	if err = scoped.APIMutate(ctx, db.APIMutation{Action: "EquipItem", CharacterID: c.ID, ItemKey: replacement.RuntimeKeyHex}); err != nil {
		t.Fatal(err)
	}
	if err = scoped.APIMutate(ctx, db.APIMutation{Action: "TransferItem", CharacterID: c.ID, ItemKey: "60000019d4484597", ToVault: true, Amount: 1}); err != nil {
		t.Fatal(err)
	}
	_, err = store.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: a.ID, CharacterID: c.ID, RuntimeKeyHex: "600100000000ffff", RawBAPKind: 0x8825, Bucket: "heavy", Container: "backpack", StackCount: 1})
	if err != nil {
		t.Fatal(err)
	}
	for attempt := range 2 {
		for _, destination := range []string{"earth", "moon", "venus", "mars", "reef"} {
			if _, err = store.UpdateCharacterProgression(ctx, c.ID, map[string]any{"last_destination": destination}); err != nil {
				t.Fatal(err)
			}
			payload, e := ProjectCharacterInventory(ctx, store, c.ID, 99)
			if e != nil {
				t.Fatal(destination, e)
			}
			assertStoredInventory(t, store, c.ID, payload)
		}
		if err = store.Close(); err != nil {
			t.Fatal(err)
		}
		if attempt == 0 {
			store, err = dbfixture.Open(ctx, path, "tower-solo-gold")
			if err != nil {
				t.Fatal(err)
			}
		}
	}
}
