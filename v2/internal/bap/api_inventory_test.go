package bap

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

func TestAccountDispatcherDoesNotBroadcast(t *testing.T) {
	t.Parallel()
	r := NewRegistry()
	r.sessions["bob"] = &Session{id: "bob", authenticatedAccountID: "bob"}
	result, e := r.DispatchAccountEvent(context.Background(), "alice", DebugEvent{Type: "raw_bap"})
	if e != nil || result["sessions"] != 0 {
		t.Fatal(result, e)
	}
}

func TestAPIMembershipKeepsSlotRemoval(t *testing.T) {
	t.Parallel()
	zero := uint64(0)
	body, e := BuildSelectedReferenceDeltaBody(100, []SelectedReferenceEntry{{Slot: 93, Key: &zero}})
	if e != nil {
		t.Fatal(e)
	}
	count, entries, present, e := decodeSelectedReferencePrefix(body)
	if e != nil || !present || count == nil || *count != 100 || len(entries) != 1 || entries[0].Slot != 93 || entries[0].Key == nil || *entries[0].Key != 0 {
		t.Fatal(count, entries, present, e)
	}
}

func TestAPIInventoryProjectsLock(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "inventory.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	a, c, err := store.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	store, err = store.WithAccount(ctx, a.ID)
	if err != nil {
		t.Fatal(err)
	}
	const key = "6000000000001234"
	_, err = store.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: a.ID, CharacterID: c.ID, RuntimeKeyHex: key, RawBAPKind: 0x8e0e, Bucket: "primary", Container: "backpack", StackCount: 1, PowerLevel: 52})
	if err != nil {
		t.Fatal(err)
	}
	for _, locked := range []bool{true, false} {
		if err = store.APIMutate(ctx, db.APIMutation{Action: "SetLockState", CharacterID: c.ID, ItemKey: key, State: locked}); err != nil {
			t.Fatal(err)
		}
		payload, err := BuildAPIInventoryUpdate(ctx, store, c.ID, 12)
		if err != nil {
			t.Fatal(err)
		}
		list, err := ParseResourceListPayload(payload)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, p := range list.Parents {
			for _, ch := range p.Children {
				if ch.Token != selectedCharacterSummaryChildToken {
					continue
				}
				_, refs, _, err := decodeSelectedReferencePrefix(ch.Body)
				if err != nil {
					t.Fatal(err)
				}
				for _, ref := range refs {
					if ref.Key != nil && *ref.Key == 0x6000000000001234 {
						found = true
						if ref.Meta[2] == nil || (*ref.Meta[2]&1 != 0) != locked {
							t.Fatalf("lock=%t flags=%v", locked, ref.Meta[2])
						}
					}
				}
				spans, err := selectedFieldSpans(ch.Body)
				if err != nil {
					t.Fatal(err)
				}
				for _, n := range []int{6, 7, 8} {
					if spans[n].Present {
						t.Fatalf("API delta initializes gameplay field %d", n)
					}
				}
			}
		}
		if !found {
			t.Fatal("missing item reference")
		}
	}
	if inventoryReferenceFlags(3, false) != 2 || inventoryReferenceFlags(2, true) != 3 {
		t.Fatal("lock projection overwrites independent flags")
	}
}
