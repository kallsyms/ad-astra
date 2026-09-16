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
	"testing"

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
	game := httptest.NewServer(&destinyapi.Server{Store: store, Auth: identity.Client{URL: ts.URL, ID: c.ID, Secret: c.Secret}})
	defer game.Close()
	s.Config.Consumers[0].APIURL = game.URL
	resp, err := client.Get(ts.URL + "/inventory/data?environment=" + c.ID)
	if err != nil {
		t.Fatal(err)
	}
	var snapshot struct {
		Response struct {
			Data struct {
				Items      []map[string]any
				Characters []map[string]any
			}
		}
	}
	if err := json.NewDecoder(resp.Body).Decode(&snapshot); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 || len(snapshot.Response.Data.Characters) != 1 {
		t.Fatalf("snapshot: %d %+v", resp.StatusCode, snapshot)
	}
	var itemID string
	for _, view := range snapshot.Response.Data.Items {
		if view["name"] == "Khvostov 7G-02" && view["container"] == "backpack" {
			itemID = view["itemInstanceId"].(string)
			if !strings.HasPrefix(view["icon"].(string), "/common/") {
				t.Fatal("catalog icon missing")
			}
		}
	}
	if itemID == "" {
		t.Fatal("missing granted item")
	}
	body, _ := json.Marshal(map[string]any{"itemId": itemID, "toVault": true})
	form := url.Values{"environment": {c.ID}, "operation": {"move"}, "payload": {string(body)}}
	resp, err = client.PostForm(ts.URL+"/inventory/action", form)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 403 {
		t.Fatal("inventory action bypassed CSRF", resp.StatusCode)
	}
	form.Set("csrf", csrf)
	resp, err = client.PostForm(ts.URL+"/inventory/action", form)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("move: %d %s", resp.StatusCode, raw)
	}
	moved, _ := scoped.ItemByRuntimeKey(ctx, item.RuntimeKeyHex)
	if moved.Container != "vault" {
		t.Fatal("UI transfer did not persist")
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
	// A foreign membership cannot be read even though public Destiny reads exist.
	resp, err = client.Get(ts.URL + "/inventory/data?environment=" + c.ID + "&membershipId=42")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 403 {
		t.Fatal("foreign account inventory accepted", resp.StatusCode)
	}
	// Browser cannot supply an arbitrary proxy target or select an unregistered environment.
	form.Set("operation", "https://example.org/")
	resp, err = client.PostForm(ts.URL+"/inventory/action", form)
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
	resp, err = http.Get(ts.URL + "/inventory/data?environment=live")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 401 {
		t.Fatal("unauthenticated inventory access")
	}
}
