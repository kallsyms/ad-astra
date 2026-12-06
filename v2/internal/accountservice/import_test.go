package accountservice

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/destinyapi"
	"github.com/kallsyms/ad-astra/v2/internal/identity"
)

func TestBrowserImportPushesSignedSnapshotWithoutReenteringInternalImport(t *testing.T) {
	store, err := Open(authTestPath(t), []byte(strings.Repeat("k", 32)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.SQL.Close() })
	auth, err := New(store, Config{
		Origin: "http://127.0.0.1:8090",
		Consumers: []Consumer{{
			ID:          "live",
			Name:        "Live",
			Secret:      strings.Repeat("l", 32),
			RedirectURI: "http://127.0.0.1:8080/callback",
			APIURL:      "http://127.0.0.1:8080",
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var internalImportCalls atomic.Int32
	authServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/internal/import" {
			internalImportCalls.Add(1)
		}
		auth.ServeHTTP(w, r)
	}))
	t.Cleanup(authServer.Close)

	client, csrf := registerBrowser(t, authServer, "alice")
	ctx := context.Background()
	var uid string
	if err := auth.Store.row(ctx, `SELECT id FROM aa_users WHERE username='alice'`).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	if err := auth.Store.link(ctx, uid, "issuer", "42", "Alice"); err != nil {
		t.Fatal(err)
	}
	linkMockBungieCharacter(t, auth, "alice", "12345678901234567", "2305843009213693960")

	gameDB, err := db.Open(ctx, filepath.Join(t.TempDir(), "game.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { gameDB.Close() })
	c := auth.Config.Consumers[0]
	ic := identity.Client{URL: authServer.URL, ID: c.ID, Secret: c.Secret}
	game := httptest.NewServer(&destinyapi.Server{Store: gameDB, Auth: ic, Identity: ic})
	t.Cleanup(game.Close)
	auth.Config.Consumers[0].APIURL = game.URL

	resp, err := client.PostForm(authServer.URL+"/imports", url.Values{
		"csrf":        {csrf},
		"environment": {c.ID},
		"character":   {`{"membershipType":2,"membershipId":"12345678901234567","characterId":"2305843009213693960"}`},
		"shadnet":     {`{"issuer":"issuer","user_id":"42","online_id":"Alice"}`},
	})
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("browser import status = %d, want 303", resp.StatusCode)
	}
	accountPage, err := client.Get(authServer.URL + "/account")
	if err != nil {
		t.Fatal(err)
	}
	page, err := io.ReadAll(accountPage.Body)
	accountPage.Body.Close()
	if err != nil || !strings.Contains(string(page), "Character imported.") {
		t.Fatalf("unexpected import feedback: %s: %v", htmlText(parseHTMLDoc(t, string(page))), err)
	}
	if got := internalImportCalls.Load(); got != 0 {
		t.Fatalf("browser import re-entered /internal/import %d times, want 0", got)
	}
	// An API client can import the same source through a fresh authenticated
	// provider pull. The game returns its existing receipt.
	token, err := auth.issueForUI(ctx, uid, c)
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPost, game.URL+"/AdAstra/Import/", strings.NewReader(`{"membershipType":2,"membershipId":"12345678901234567","characterId":"2305843009213693960","shadnetIssuer":"issuer","shadnetUserId":"42"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	res, err := game.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var envelope struct {
		Response struct {
			AlreadyImported bool `json:"alreadyImported"`
		}
	}
	if err := json.NewDecoder(res.Body).Decode(&envelope); err != nil || res.StatusCode != http.StatusOK || !envelope.Response.AlreadyImported || internalImportCalls.Load() != 1 {
		t.Fatalf("repeat API import returned %d, already imported %t, pull count %d: %v", res.StatusCode, envelope.Response.AlreadyImported, internalImportCalls.Load(), err)
	}
	a, err := gameDB.FindShadNetAccount(ctx, "issuer", "42")
	if err != nil {
		t.Fatalf("imported shadNet account missing: %v", err)
	}
	scoped, err := gameDB.WithAccount(ctx, a.ID)
	if err != nil {
		t.Fatal(err)
	}
	chars, err := scoped.ListCharacters(ctx)
	if err != nil || len(chars) != 1 || chars[0].Level != 20 {
		t.Fatalf("imported character unexpected: chars=%+v err=%v", chars, err)
	}
}
