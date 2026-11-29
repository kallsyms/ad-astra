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
	"sync"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/destinyapi"
	"github.com/kallsyms/ad-astra/v2/internal/identity"
)

func TestInventoryWebsiteUsesOwnedGameAPI(t *testing.T) {
	s, ts := testService(t)
	client, csrf := registerBrowser(t, ts, "alice")
	ctx := context.Background()
	var uid string
	if err := s.Store.row(ctx, `SELECT id FROM aa_users WHERE username='alice'`).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	if err := s.Store.link(ctx, uid, "rpcn", "issuer", "alice", "Alice", ""); err != nil {
		t.Fatal(err)
	}
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "game.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	a, _ := store.ResolveRPCNAccount(ctx, "issuer", "alice", "Alice")
	scoped, _ := store.WithAccount(ctx, a.ID)
	created, _ := scoped.CreateCharacter(ctx, db.CreateCharacterInput{Class: "titan"})
	item, err := scoped.GrantItem(ctx, db.GrantItemInput{CharacterID: created.Character.ID, PublicHash: 0x1cba8a98, RawBAPKind: 0x8e0e, Bucket: "primary", Container: "backpack", PowerLevel: 123})
	if err != nil {
		t.Fatal(err)
	}
	c := s.Config.Consumers[0]
	api := &destinyapi.Server{Store: store, Auth: identity.Client{URL: ts.URL, ID: c.ID, Secret: c.Secret}}
	var tokens []string
	game := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tokens = append(tokens, r.Header.Get("Authorization"))
		if !strings.HasPrefix(r.URL.Path, "/D1/Platform/") {
			t.Error("website used private inventory API", r.URL.Path)
		}
		api.ServeHTTP(w, r)
	}))
	defer game.Close()
	s.Config.Consumers[0].APIURL = game.URL
	get := func(path string) *http.Response {
		t.Helper()
		resp, err := client.Get(ts.URL + "/inventory/api?" + url.Values{"environment": {c.ID}, "path": {path}, "definitions": {"true"}}.Encode())
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}
	resp := get("/D1/Platform/User/GetMembershipsForCurrentUser/")
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(string(raw), publicTestID(a.ParentKeyHex)) {
		t.Fatalf("memberships: %d %s", resp.StatusCode, raw)
	}
	resp = get("/D1/Platform/Destiny/2/Account/" + publicTestID(a.ParentKeyHex) + "/Character/" + publicTestID(created.Character.RuntimeKeyHex) + "/Inventory/Summary/")
	var snapshot struct {
		Response struct {
			Data        struct{ Items []map[string]any }
			Definitions struct {
				Items map[string]struct{ Icon string }
			}
		}
	}
	if err := json.NewDecoder(resp.Body).Decode(&snapshot); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.HasPrefix(snapshot.Response.Definitions.Items["481987224"].Icon, "/common/") {
		t.Fatal("missing public inventory definitions", resp.StatusCode)
	}
	itemID := publicTestID(item.RuntimeKeyHex)
	body, _ := json.Marshal(map[string]any{"membershipType": 2, "itemId": itemID, "characterId": publicTestID(created.Character.RuntimeKeyHex), "itemReferenceHash": item.PublicHash, "stackSize": 1, "transferToVault": true})
	form := url.Values{"environment": {c.ID}, "path": {"/D1/Platform/Destiny/TransferItem/"}, "payload": {string(body)}}
	resp, err = client.PostForm(ts.URL+"/inventory/api", form)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 403 {
		t.Fatal("inventory action bypassed CSRF", resp.StatusCode)
	}
	form.Set("csrf", csrf)
	resp, err = client.PostForm(ts.URL+"/inventory/api", form)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("transfer: %d %s", resp.StatusCode, raw)
	}
	moved, _ := scoped.ItemByRuntimeKey(ctx, item.RuntimeKeyHex)
	if moved.Container != "vault" {
		t.Fatal("UI transfer did not persist")
	}
	resp = get("/D1/Platform/Destiny/2/MyAccount/Vault/")
	var vault struct {
		Response struct {
			Data struct {
				Buckets []struct {
					Items []map[string]any `json:"items"`
				} `json:"buckets"`
			} `json:"data"`
		} `json:"Response"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&vault); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 || len(vault.Response.Data.Buckets) != 3 {
		t.Fatal("full public vault route unavailable", resp.StatusCode)
	}
	// Each call uses the same session's OAuth token, without user token vending.
	if len(tokens) != 4 || tokens[0] == "" || tokens[0] != tokens[1] || tokens[0] != tokens[2] || tokens[0] != tokens[3] {
		t.Fatal("website did not reuse OAuth credential")
	}
	// Expiry uses the existing refresh grant, with no manual token screen or
	// another authorization-code grant. The old refresh credential is consumed.
	oldAccess := strings.TrimPrefix(tokens[0], "Bearer ")
	old, err := s.Store.GetByAccess(ctx, oldAccess)
	if err != nil || old == nil {
		t.Fatal("missing stored OAuth credential", err)
	}
	oldRefresh := old.GetRefresh()
	if err := s.Store.RemoveByAccess(ctx, oldAccess); err != nil {
		t.Fatal(err)
	}
	old.SetAccessCreateAt(time.Now().Add(-time.Hour))
	if err := s.Store.Create(ctx, old); err != nil {
		t.Fatal(err)
	}
	resp = get("/D1/Platform/User/GetMembershipsForCurrentUser/")
	resp.Body.Close()
	if resp.StatusCode != 200 || tokens[len(tokens)-1] == tokens[0] {
		t.Fatal("expired access credential was not refreshed")
	}
	if _, err := s.Manager.LoadRefreshToken(ctx, oldRefresh); err == nil {
		t.Fatal("old refresh token still usable")
	}
	resp, err = client.Get(ts.URL + "/inventory")
	if err != nil {
		t.Fatal(err)
	}
	raw, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(raw), "aria-current=\"page\"") || !strings.Contains(string(raw), "inventory.js") || strings.Contains(string(raw), c.Secret) {
		t.Fatal("invalid inventory page")
	}
	// Browser cannot supply an arbitrary proxy target or select an unregistered environment.
	form.Set("path", "https://example.org/")
	resp, err = client.PostForm(ts.URL+"/inventory/api", form)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 400 {
		t.Fatal("arbitrary proxy action accepted")
	}
}

func TestFirstAndSubsequentLoginDestinations(t *testing.T) {
	_, ts := testService(t)
	client, csrf := browser(t, ts)
	form := url.Values{"csrf": {csrf}, "username": {"new-user"}, "password": {"a long test password"}}
	resp, err := client.PostForm(ts.URL+"/register", form)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.Header.Get("Location") != "/account" {
		t.Fatal("registration must open account linking")
	}
	resp, err = client.Get(ts.URL + "/account")
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	csrf = string(csrfPattern.FindSubmatch(raw)[1])
	resp, err = client.PostForm(ts.URL+"/logout", url.Values{"csrf": {csrf}})
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	client, csrf = browser(t, ts)
	form.Set("csrf", csrf)
	resp, err = client.PostForm(ts.URL+"/login", form)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.Header.Get("Location") != "/inventory" {
		t.Fatal("returning login must open inventory")
	}
	resp, err = http.Get(ts.URL + "/inventory/api?environment=live")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 401 {
		t.Fatal("unauthenticated inventory access")
	}
}

func TestInventoryAPIConcurrentRefreshSingleTokenPair(t *testing.T) {
	s, ts := testService(t)
	client, _ := registerBrowser(t, ts, "concurrent-inv")
	ctx := context.Background()
	c := s.Config.Consumers[0]

	var mu sync.Mutex
	var seen []string
	game := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seen = append(seen, r.Header.Get("Authorization"))
		mu.Unlock()
		send(w, 200, map[string]any{"ErrorCode": 1, "Response": map[string]any{}})
	}))
	defer game.Close()
	s.Config.Consumers[0].APIURL = game.URL

	reqURL := ts.URL + "/inventory/api?" + url.Values{"environment": {c.ID}, "path": {"/D1/Platform/User/GetMembershipsForCurrentUser/"}}.Encode()

	// Concurrent cold requests must mint only one OAuth token pair.
	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for range 8 {
		wg.Go(func() {
			resp, err := client.Get(reqURL)
			if err != nil {
				errs <- err
				return
			}
			resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				errs <- http.ErrHandlerTimeout
			}
		})
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent cold inventory request failed: %v", err)
	}

	var tokenCount int
	if err := s.Store.row(ctx, `SELECT count(*) FROM aa_tokens`).Scan(&tokenCount); err != nil || tokenCount != 1 {
		t.Fatalf("cold concurrent requests left %d tokens in aa_tokens (want 1), err=%v", tokenCount, err)
	}
	mu.Lock()
	initialAuth := seen[0]
	for _, auth := range seen {
		if auth != initialAuth {
			mu.Unlock()
			t.Fatalf("cold concurrent requests used mismatched tokens: %q vs %q", auth, initialAuth)
		}
	}
	seen = nil
	mu.Unlock()

	// Expire the access token while keeping the refresh token valid, then fire concurrent requests.
	oldAccess := strings.TrimPrefix(initialAuth, "Bearer ")
	old, err := s.Store.GetByAccess(ctx, oldAccess)
	if err != nil || old == nil {
		t.Fatalf("missing initial token: %v", err)
	}
	if err := s.Store.RemoveByAccess(ctx, oldAccess); err != nil {
		t.Fatal(err)
	}
	old.SetAccessCreateAt(time.Now().Add(-time.Hour))
	if err := s.Store.Create(ctx, old); err != nil {
		t.Fatal(err)
	}

	errs = make(chan error, 8)
	for range 8 {
		wg.Go(func() {
			resp, err := client.Get(reqURL)
			if err != nil {
				errs <- err
				return
			}
			resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				errs <- http.ErrHandlerTimeout
			}
		})
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent refresh inventory request failed: %v", err)
	}
	if err := s.Store.row(ctx, `SELECT count(*) FROM aa_tokens`).Scan(&tokenCount); err != nil || tokenCount != 1 {
		t.Fatalf("concurrent refresh left %d tokens in aa_tokens (want 1), err=%v", tokenCount, err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(seen) != 8 || seen[0] == initialAuth {
		t.Fatalf("expected 8 refreshed calls with new token, got %d (same=%v)", len(seen), len(seen) > 0 && seen[0] == initialAuth)
	}
	for _, auth := range seen {
		if auth != seen[0] {
			t.Fatalf("concurrent refresh requests used mismatched tokens: %q vs %q", auth, seen[0])
		}
	}
}
