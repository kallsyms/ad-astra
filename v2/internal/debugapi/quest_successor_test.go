package debugapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

func TestQuestNextStepChainBoundary(t *testing.T) {
	for _, tc := range []struct {
		name   string
		kind   int
		hash   int64
		dryRun bool
		status int
	}{
		{"terminal", 0x98be, 3931214580, false, http.StatusAccepted},
		{"terminal preview", 0x98be, 3931214580, true, http.StatusOK},
		// Bounty Hunter is in the broader research catalog, but is not yet in
		// either embedded successor catalog. Never infer its successor numerically.
		{"uncatalogued", 0x972c, 0x62c1fca6, false, http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			const key = "60000019d5aaacaf"
			_, err = store.GrantItem(ctx, db.GrantItemInput{
				OwnerAccountID: "local-account", CharacterID: "titan-light8",
				RuntimeKeyHex: key, RawBAPKind: tc.kind, PublicHash: tc.hash,
				Bucket: "quest", Container: "inventory", StackCount: 1,
				SelectedRef: &db.SelectedItemReferenceInput{
					CharacterID: "titan-light8", RuntimeKeyHex: key,
					RawBAPKind: tc.kind, Slot: 278, SelectedCount: 99,
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			before, err := store.ItemsForCharacter(ctx, "titan-light8")
			if err != nil {
				t.Fatal(err)
			}
			dispatcher := &fakeDispatcher{}
			server := &Server{Store: store, Dispatcher: dispatcher}
			body, err := json.Marshal(map[string]any{
				"action": "next_step", "character_id": "titan-light8",
				"runtime_key_hex": key, "dry_run": tc.dryRun,
			})
			if err != nil {
				t.Fatal(err)
			}
			rec := httptest.NewRecorder()
			server.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/debug/quests", bytes.NewReader(body)))
			if rec.Code != tc.status {
				t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
			}
			removed := tc.status == http.StatusAccepted
			_, itemErr := store.ItemByRuntimeKey(ctx, key)
			_, refErr := store.SelectedItemReference(ctx, "titan-light8", key)
			if removed != (itemErr != nil) || removed != (refErr != nil) {
				t.Fatalf("removed=%v item=%v reference=%v", removed, itemErr, refErr)
			}
			after, err := store.ItemsForCharacter(ctx, "titan-light8")
			if err != nil {
				t.Fatal(err)
			}
			wantCount := len(before)
			if removed {
				wantCount--
			}
			if len(after) != wantCount {
				t.Fatal("unexpected successor or reward grant")
			}
			if !removed && len(dispatcher.events) != 0 {
				t.Fatal("unexpected dispatch")
			}
			if tc.status != http.StatusBadRequest {
				var response struct {
					ChainComplete bool `json:"chain_complete"`
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
					t.Fatal(err)
				}
				if !response.ChainComplete {
					t.Fatal("missing terminal result")
				}
			}
			if removed {
				if len(dispatcher.events) != 1 {
					t.Fatal("missing removal dispatch")
				}
				var payload map[string]any
				if err := json.Unmarshal(dispatcher.events[0].Payload, &payload); err != nil {
					t.Fatal(err)
				}
				if payload["old_runtime_key_hex"] != key || (payload["runtime_key_hex"] != nil && payload["runtime_key_hex"] != "") {
					t.Fatalf("expected tombstone only: %#v", payload)
				}
			}
		})
	}
}
