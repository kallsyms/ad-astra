package accountservice

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/destinyapi"
	"github.com/kallsyms/ad-astra/v2/internal/identity"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
	"golang.org/x/crypto/bcrypt"
)

// Opt-in fixture for tools/tests/inventory_browser.py. Both databases and all
// credentials are disposable; it never connects to a configured game server.
func TestInventoryBrowserFixture(t *testing.T) {
	dir := os.Getenv("D1_INVENTORY_BROWSER_DIR")
	if dir == "" {
		t.Skip("headless browser fixture is opt-in")
	}
	ctx := context.Background()
	store, err := Open(filepath.Join(t.TempDir(), "auth.sqlite"), []byte(strings.Repeat("k", 32)))
	if err != nil {
		t.Fatal(err)
	}
	defer store.SQL.Close()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	origin := "http://" + listener.Addr().String()
	sandbox, gameStore := browserGameService(t, origin, "sandbox", "Sandbox")
	live, _ := browserGameService(t, origin, "live", "Live")
	verifier := testShadNet(t)
	provider := browserImportProvider(t, origin)
	s, err := New(store, Config{
		Origin: origin, ShadNet: verifier, Consumers: []Consumer{sandbox, live},
		BungieAPIKey: "browser-api-key", BungieClientID: "browser-client",
		BungieBaseURL: provider.URL, BungieAuthorizeURL: provider.URL + "/authorize", BungieTokenURL: provider.URL + "/token",
	})
	if err != nil {
		t.Fatal(err)
	}
	password := "disposable inventory browser password"
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if _, err := store.exec(ctx, `INSERT INTO aa_users(id,username,password_hash,created_at) VALUES(?,?,?,?)`, "demo", "inventory-demo", string(hash), time.Now().Unix()); err != nil {
		t.Fatal(err)
	}
	if err := store.link(ctx, "demo", verifier.Issuer(), "42", "Inventory Demo"); err != nil {
		t.Fatal(err)
	}
	a, err := gameStore.ResolveShadNetAccount(ctx, verifier.Issuer(), "42", "Inventory Demo")
	if err != nil {
		t.Fatal(err)
	}
	scoped, _ := gameStore.WithAccount(ctx, a.ID)
	itemsFile, err := os.Open("../investment/api_items.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer itemsFile.Close()
	itemsReader, err := gzip.NewReader(itemsFile)
	if err != nil {
		t.Fatal(err)
	}
	defer itemsReader.Close()
	var catalog struct {
		Items []investment.APIItemDefinition
	}
	if err := json.NewDecoder(itemsReader).Decode(&catalog); err != nil {
		t.Fatal(err)
	}
	var characterIDs []string
	var testItem string
	for classIndex, class := range []string{"titan", "hunter"} {
		created, err := scoped.CreateCharacter(ctx, db.CreateCharacterInput{Class: class, Race: []string{"exo", "human"}[classIndex]})
		if err != nil {
			t.Fatal(err)
		}
		c := created.Character
		characterIDs = append(characterIDs, publicTestID(c.RuntimeKeyHex))
		if _, err := gameStore.DB().ExecContext(ctx, `UPDATE characters SET level=40 WHERE id=?`, c.ID); err != nil {
			t.Fatal(err)
		}
		for _, bucket := range []string{"primary", "special", "heavy", "helmet", "gauntlets", "chest", "legs", "class_item", "ghost", "artifact"} {
			count := 0
			for _, def := range catalog.Items {
				if _, present := investment.OrbisItemIndex(def.Hash); !present {
					continue
				}
				if investment.BucketName(def.BucketHash) != bucket || !def.Equippable || def.NonTransferable || def.Icon == "" || def.TierType < 4 || def.TierType > 5 || (def.ClassType != 3 && def.ClassType != classIndex) {
					continue
				}
				item, err := scoped.GrantItem(ctx, db.GrantItemInput{CharacterID: c.ID, PublicHash: int64(def.Hash), RawBAPKind: int(def.RawKind), Bucket: bucket, Container: "backpack", PowerLevel: 280 + 10*classIndex + count, StackCount: 1})
				if err != nil {
					t.Fatal(err)
				}
				if count == 0 {
					if err := scoped.APIMutate(ctx, db.APIMutation{Action: "EquipItem", CharacterID: c.ID, ItemKey: item.RuntimeKeyHex}); err != nil {
						t.Fatal(err)
					}
				}
				if classIndex == 0 && bucket == "primary" && count == 1 {
					testItem = publicTestID(item.RuntimeKeyHex)
				}
				if count == 3 {
					if err := scoped.APIMutate(ctx, db.APIMutation{Action: "TransferItem", CharacterID: c.ID, ItemKey: item.RuntimeKeyHex, ToVault: true, Amount: 1}); err != nil {
						t.Fatal(err)
					}
				}
				count++
				if count == 4 {
					break
				}
			}
		}
	}
	server := &http.Server{Handler: s, ReadHeaderTimeout: 5 * time.Second}
	go server.Serve(listener)
	defer server.Close()
	ready, _ := json.Marshal(map[string]any{"origin": origin, "username": "inventory-demo", "password": password, "itemId": testItem, "characters": characterIDs})
	if err := os.WriteFile(filepath.Join(dir, "ready.json"), ready, 0600); err != nil {
		t.Fatal(err)
	}
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	deadline := time.After(5 * time.Minute)
	for {
		select {
		case <-ticker.C:
			if _, err := os.Stat(filepath.Join(dir, "done")); err == nil {
				return
			}
		case <-deadline:
			t.Fatal("browser fixture timed out")
		}
	}
}

func browserGameService(t *testing.T, origin, id, name string) (Consumer, *db.Store) {
	t.Helper()
	store, err := db.Open(context.Background(), filepath.Join(t.TempDir(), "game.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	c := Consumer{ID: id, Name: name, Secret: "browser-fixture-" + strings.Repeat(id, 8), RedirectURI: origin + "/callback/" + id}
	client := identity.Client{URL: origin, ID: c.ID, Secret: c.Secret}
	game := httptest.NewServer(&destinyapi.Server{Store: store, Auth: client, Identity: client})
	t.Cleanup(game.Close)
	c.APIURL = game.URL
	return c, store
}

// The browser visits the provider and returns through the real OAuth callback.
// Only the loopback provider owns the source account and character snapshots.
func browserImportProvider(t *testing.T, origin string) *httptest.Server {
	t.Helper()
	const account = "/D1/Platform/Destiny/2/Account/777/"
	const character = account + "Character/901/"
	const xboxAccount = "/D1/Platform/Destiny/1/Account/888/"
	const xboxCharacter = xboxAccount + "Character/903/"
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/authorize":
			q := r.URL.Query()
			if r.Method != http.MethodGet || q.Get("client_id") != "browser-client" ||
				q.Get("redirect_uri") != origin+"/oauth/bungie/callback" || q.Get("state") == "" {
				http.Error(w, "invalid authorization request", http.StatusBadRequest)
				return
			}
			params := url.Values{"state": {q.Get("state")}, "code": {"browser-code"}}
			http.Redirect(w, r, origin+"/oauth/bungie/callback?"+params.Encode(), http.StatusSeeOther)
			return
		case "/token":
			if r.Method != http.MethodPost || r.FormValue("code") != "browser-code" {
				http.Error(w, "invalid authorization code", http.StatusBadRequest)
				return
			}
			send(w, http.StatusOK, map[string]any{"access_token": "browser-access", "token_type": "Bearer", "expires_in": 3600})
			return
		}
		if r.Header.Get("Authorization") != "Bearer browser-access" || r.Header.Get("X-API-Key") != "browser-api-key" {
			http.Error(w, "missing provider credentials", http.StatusUnauthorized)
			return
		}
		var body json.RawMessage
		switch r.URL.Path {
		case "/Platform/User/GetMembershipsForCurrentUser/":
			body = json.RawMessage(`{"bungieNetUser":{"membershipId":"99","displayName":"Browser Guardian"},"destinyMemberships":[{"membershipId":"777","membershipType":2,"displayName":"PS4 Guardian"},{"membershipId":"888","membershipType":1,"displayName":"Xbox Guardian"},{"membershipId":"999","membershipType":3,"displayName":"Steam Guardian"}]}`)
		case account:
			body = json.RawMessage(`{"data":{"characters":[{"characterBase":{"characterId":"901","membershipId":"777","classType":2,"raceHash":3887404748,"genderType":0},"characterLevel":23},{"characterBase":{"characterId":"902","membershipId":"777","classType":1},"characterLevel":12}]}}`)
		case xboxAccount:
			body = json.RawMessage(`{"data":{"characters":[{"characterBase":{"characterId":"903","membershipId":"888","classType":0,"raceHash":3887404748,"genderType":0},"characterLevel":10}]}}`)
		case "/D1/Platform/Destiny/3/Account/999/":
			body = json.RawMessage(`{"data":{"characters":[{"characterBase":{"characterId":"904","membershipId":"999","classType":1},"characterLevel":30}]}}`)
		case "/D1/Platform/Destiny/2/MyAccount/Vault/", "/D1/Platform/Destiny/1/MyAccount/Vault/":
			body = json.RawMessage(`{"data":{"buckets":[]}}`)
		case character + "Inventory/", xboxCharacter + "Inventory/":
			body = json.RawMessage(`{"data":{"buckets":{"Equippable":[],"Item":[]}}}`)
		case character + "Progression/":
			body = json.RawMessage(`{"data":{"levelProgression":{"progressionHash":1716568313,"currentProgress":175000,"level":23}}}`)
		case xboxCharacter + "Progression/":
			body = json.RawMessage(`{"data":{"levelProgression":{"progressionHash":1716568313,"currentProgress":58000,"level":10}}}`)
		case character + "Activities/", character + "Complete/", character + "Advisors/V2/", account + "Advisors/", account + "Triumphs/",
			xboxCharacter + "Activities/", xboxCharacter + "Complete/", xboxCharacter + "Advisors/V2/", xboxAccount + "Advisors/", xboxAccount + "Triumphs/":
			body = json.RawMessage(`{"data":{}}`)
		default:
			http.NotFound(w, r)
			return
		}
		send(w, http.StatusOK, map[string]any{"ErrorCode": 1, "Response": body})
	}))
	t.Cleanup(provider.Close)
	return provider
}

func publicTestID(key string) string {
	var n uint64
	if _, err := fmt.Sscanf(key, "%x", &n); err != nil {
		panic(err)
	}
	return fmt.Sprint(n)
}
