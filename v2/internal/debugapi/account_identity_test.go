package debugapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

// A Sandbox caller scoped to one account plans packets with that account's
// parent key and refuses to fall back to another account when it is missing.
func TestSandboxMutationsUseTheScopedAccountKey(t *testing.T) {
	ctx := context.Background()
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "identity.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	_, err = store.DB().ExecContext(ctx, `INSERT INTO accounts SELECT 'second','Second','4000000000001234',NULL,service_token_hex,created_at,updated_at FROM accounts WHERE id='local-account'`)
	if err != nil {
		t.Fatal(err)
	}
	second, err := store.WithAccount(ctx, "second")
	if err != nil {
		t.Fatal(err)
	}
	created, err := second.CreateCharacter(ctx, db.CreateCharacterInput{Class: "titan", Race: "exo", Gender: "masculine"})
	if err != nil {
		t.Fatal(err)
	}
	server := sandboxServerFor(t, store, "second", nil)
	requests := []struct {
		path string
		body string
	}{
		{"/Sandbox/quests", fmt.Sprintf(`{"character_id":%q,"action":"add","public_hash":"0x311c2f0e","dry_run":true}`, created.Character.ID)},
		{"/Sandbox/item_received", fmt.Sprintf(`{"character_id":%q,"compact_item_kind":"0x8644","runtime_key_hex":"6000000000000022","dry_run":true}`, created.Character.ID)},
	}
	for _, req := range requests {
		t.Run(req.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			serveSandbox(server, rec, httptest.NewRequest(http.MethodPost, req.path, strings.NewReader(req.body)))
			if rec.Code != http.StatusOK {
				t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
			}
			var response struct {
				Plan struct {
					Parents []struct {
						Key string `json:"key"`
					} `json:"parents"`
				} `json:"packet_plan"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
				t.Fatal(err)
			}
			if len(response.Plan.Parents) != 1 || strings.TrimPrefix(response.Plan.Parents[0].Key, "0x") != "4000000000001234" {
				t.Fatalf("wrong account in packet plan: %+v", response.Plan)
			}
		})
	}

	// Simulate unavailable identity data without removing the target character.
	for _, tc := range []struct {
		name    string
		queries []string
	}{
		{"missing-parent-key", []string{"UPDATE accounts SET parent_key_hex='' WHERE id='second'"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, query := range tc.queries {
				if _, err := store.DB().ExecContext(ctx, query); err != nil {
					t.Fatal(err)
				}
			}
			for _, req := range requests {
				rec := httptest.NewRecorder()
				serveSandbox(server, rec, httptest.NewRequest(http.MethodPost, req.path, strings.NewReader(req.body)))
				if rec.Code < 400 || !strings.Contains(rec.Body.String(), "character account") {
					t.Fatalf("%s silently fell back to selected account: status %d: %s", req.path, rec.Code, rec.Body.String())
				}
			}
		})
	}
}
