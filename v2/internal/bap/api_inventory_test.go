package bap

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

func TestAPIInventoryDeltaHasNoMissionInitialization(t *testing.T) {
	ctx := context.Background()
	store, e := db.Open(ctx, filepath.Join(t.TempDir(), "game.sqlite"), "tower-solo-gold")
	if e != nil {
		t.Fatal(e)
	}
	defer store.Close()
	_, c, e := store.SelectedAccount(ctx)
	if e != nil {
		t.Fatal(e)
	}
	payload, e := BuildAPIInventoryUpdate(ctx, store, c.ID, 23)
	if e != nil {
		t.Fatal(e)
	}
	list, e := ParseResourceListPayload(payload)
	if e != nil {
		t.Fatal(e)
	}
	for _, p := range list.Parents {
		if p.Type != 4 {
			t.Fatal("unexpected resource parent")
		}
		for _, child := range p.Children {
			switch child.Token {
			case runtimeItemChildToken, 0xb5df2907:
			case selectedCharacterSummaryChildToken:
				if selectedProgressionPresent(child.Body) {
					t.Fatal("reinstalls captured progression")
				}
			default:
				t.Fatalf("initialization token %08x", child.Token)
			}
		}
	}
}
func TestAccountDispatcherDoesNotBroadcast(t *testing.T) {
	r := NewRegistry()
	r.sessions["bob"] = &Session{id: "bob", authenticatedAccountID: "bob"}
	result, e := r.DispatchAccountEvent(context.Background(), "alice", DebugEvent{Type: "raw_bap"})
	if e != nil || result["sessions"] != 0 {
		t.Fatal(result, e)
	}
}

func TestAPIMembershipKeepsSlotRemoval(t *testing.T) {
	zero := uint64(0)
	body, e := BuildSelectedReferenceDeltaBody(100, []SelectedReferenceEntry{{Slot: 93, Key: &zero}})
	if e != nil {
		t.Fatal(e)
	}
	count, entries, present, e := apiMembershipPrefix(body)
	if e != nil || !present || count == nil || *count != 100 || len(entries) != 1 || entries[0].Slot != 93 || entries[0].Key == nil || *entries[0].Key != 0 {
		t.Fatal(count, entries, present, e)
	}
}

func TestAPIInventoryProjectsLockAndCurrentDisplay(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "inventory.sqlite"), "tower-solo-gold")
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
		found, display := false, false
		for _, p := range list.Parents {
			for _, ch := range p.Children {
				if ch.Token != selectedCharacterSummaryChildToken {
					continue
				}
				_, refs, _, err := apiMembershipPrefix(ch.Body)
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
				for _, n := range []int{6, 7, 8, 11} {
					if spans[n].Present {
						t.Fatalf("API delta initializes gameplay field %d", n)
					}
				}
				if spans[17].Present {
					display = true
					r := newBubbleReader(ch.Body)
					r.nbit = spans[17].Start + 1
					if !r.bit() || int32(r.u(32)^0x80000000) != int32(c.Level) || !r.bit() || int32(r.u(32)^0x80000000) != int32(c.Light) {
						t.Fatal("display differs from current character")
					}
				}
			}
		}
		if !found || !display {
			t.Fatalf("missing item=%t/display=%t", found, display)
		}
	}
	if inventoryReferenceFlags(3, false) != 2 || inventoryReferenceFlags(2, true) != 3 {
		t.Fatal("lock projection overwrites independent flags")
	}
}
