package accountservice

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/destinyapi"
	"github.com/kallsyms/ad-astra/v2/internal/identity"
	"golang.org/x/oauth2"
)

func TestAccountServiceToGameImport(t *testing.T) {
	auth, server := testService(t)
	addUser(t, auth, "alice")
	ctx := context.Background()
	if e := auth.Store.link(ctx, "alice", "rpcn", "issuer", "42", "Alice", ""); e != nil {
		t.Fatal(e)
	}
	bt, _ := json.Marshal(oauth2.Token{AccessToken: "provider-token", TokenType: "Bearer", Expiry: time.Now().Add(time.Hour)})
	if e := auth.Store.link(ctx, "alice", "bungie", "bungie.net", "99", "Alice", auth.Store.encrypt(bt)); e != nil {
		t.Fatal(e)
	}
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer provider-token" || r.Header.Get("X-API-Key") != "test-key" {
			http.Error(w, "missing provider credentials", http.StatusUnauthorized)
			return
		}
		var response any
		switch r.URL.Path {
		case "/Platform/User/GetMembershipsForCurrentUser/":
			response = map[string]any{"destinyMemberships": []map[string]any{{"membershipType": 1, "membershipId": "member"}}}
		case "/D1/Platform/Destiny/1/Account/member/":
			response = map[string]any{"data": map[string]any{"characters": []map[string]any{{"characterBase": map[string]any{"membershipId": "member", "characterId": "char", "classType": 0, "raceHash": uint32(3887404748), "genderType": 0, "powerLevel": 100}, "characterLevel": 20}}}}
		case "/D1/Platform/Destiny/1/Account/member/Character/char/Inventory/":
			response = map[string]any{"data": map[string]any{"buckets": map[string]any{"Equippable": []map[string]any{{"bucketHash": 1498876634, "items": []map[string]any{{"itemHash": uint32(0x1cba8a98), "itemInstanceId": "source-item", "stackSize": 1, "isEquipped": true}}}}}}}
		case "/D1/Platform/Destiny/1/Account/member/Character/char/Progression/":
			response = map[string]any{"data": map[string]any{"progressions": []any{}}}
		default:
			http.NotFound(w, r)
			return
		}
		send(w, 200, map[string]any{"ErrorCode": 1, "Response": response})
	}))
	defer provider.Close()
	auth.Config.BungieBaseURL = provider.URL
	auth.Config.BungieAPIKey = "test-key"
	gameDB, e := db.Open(ctx, filepath.Join(t.TempDir(), "game.sqlite"), "none")
	if e != nil {
		t.Fatal(e)
	}
	defer gameDB.Close()
	c := auth.Config.Consumers[0]
	ic := identity.Client{URL: server.URL, ID: c.ID, Secret: c.Secret}
	game := httptest.NewServer(&destinyapi.Server{Store: gameDB, Auth: ic, Identity: ic})
	defer game.Close()
	token, e := auth.issueForUI(ctx, "alice", c)
	if e != nil {
		t.Fatal(e)
	}
	body := `{"membershipType":1,"membershipId":"member","characterId":"char","rpcnIssuer":"issuer","rpcnUserId":"42"}`
	for i := 0; i < 2; i++ {
		r, _ := http.NewRequest("POST", game.URL+"/AdAstra/Import/", strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+token)
		resp, e := http.DefaultClient.Do(r)
		if e != nil {
			t.Fatal(e)
		}
		var out struct{ Response db.ImportResult }
		e = json.NewDecoder(resp.Body).Decode(&out)
		resp.Body.Close()
		if resp.StatusCode != 200 || e != nil || out.Response.ImportedItems != 1 || out.Response.AlreadyImported != (i == 1) {
			t.Fatal(resp.StatusCode, out, e)
		}
	}
	a, e := gameDB.FindRPCNAccount(ctx, "issuer", "42")
	if e != nil {
		t.Fatal(e)
	}
	scoped, _ := gameDB.WithAccount(ctx, a.ID)
	chars, e := scoped.ListCharacters(ctx)
	if e != nil || len(chars) != 1 || chars[0].Level != 20 {
		t.Fatal(chars, e)
	}
	// The same signed RPCN identity used by game SignOn selects the imported DB
	// account; a fresh login bearer must not create a second account/roster.
	login, e := gameDB.IssueLogin(ctx, "issuer", "42", "Alice", time.Now().Add(time.Hour))
	if e != nil {
		t.Fatal(e)
	}
	account, e := gameDB.AuthenticateLogin(ctx, login)
	if e != nil || account != a.ID {
		t.Fatal(account, e)
	}
}
