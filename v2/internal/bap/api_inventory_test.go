package bap

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/kallsyms/d1-server/v2/internal/db"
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
