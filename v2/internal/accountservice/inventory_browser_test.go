package accountservice

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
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
	"golang.org/x/oauth2"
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
	gameStore, err := db.Open(ctx, filepath.Join(t.TempDir(), "game.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer gameStore.Close()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	origin := "http://" + listener.Addr().String()
	consumer := Consumer{ID: "sandbox", Name: "Sandbox", Secret: strings.Repeat("s", 32), RedirectURI: "http://127.0.0.1:8080/callback"}
	game := httptest.NewServer(&destinyapi.Server{Store: gameStore, Auth: identity.Client{URL: origin, ID: consumer.ID, Secret: consumer.Secret}})
	defer game.Close()
	consumer.APIURL = game.URL
	s, err := New(store, Config{Origin: origin, Consumers: []Consumer{consumer}})
	if err != nil {
		t.Fatal(err)
	}
	password := "disposable inventory browser password"
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if _, err := store.exec(ctx, `INSERT INTO aa_users(id,username,password_hash,created_at) VALUES(?,?,?,?)`, "demo", "inventory-demo", string(hash), time.Now().Unix()); err != nil {
		t.Fatal(err)
	}
	if err := store.link(ctx, "demo", "rpcn", "test-issuer", "demo", "Inventory Demo", ""); err != nil {
		t.Fatal(err)
	}
	a, err := gameStore.ResolveRPCNAccount(ctx, "test-issuer", "demo", "Inventory Demo")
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
	for classIndex, class := range []string{"titan", "hunter", "warlock"} {
		created, err := scoped.CreateCharacter(ctx, db.CreateCharacterInput{Class: class, Race: []string{"exo", "human", "awoken"}[classIndex]})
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
	// The Account page sees three upstream characters, one already imported,
	// and a full local roster. Use a fake provider; never call Bungie in CI.
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var data any
		switch r.URL.Path {
		case "/Platform/User/GetMembershipsForCurrentUser/":
			data = map[string]any{"destinyMemberships": []map[string]any{{"membershipType": 1, "membershipId": "provider-account", "displayName": "Provider"}}}
		case "/D1/Platform/Destiny/1/Account/provider-account/":
			chars := []any{}
			for i, id := range []string{"already-imported", "fresh-hunter", "fresh-warlock"} {
				chars = append(chars, map[string]any{"characterBase": map[string]any{"characterId": id, "membershipId": "provider-account", "classType": i}, "characterLevel": 40})
			}
			data = map[string]any{"data": map[string]any{"characters": chars}}
		default:
			http.NotFound(w, r)
			return
		}
		send(w, 200, map[string]any{"ErrorCode": 1, "Response": data})
	}))
	defer provider.Close()
	s.Config.BungieBaseURL = provider.URL
	tokenJSON, _ := json.Marshal(oauth2.Token{AccessToken: "fake-provider-token", Expiry: time.Now().Add(time.Hour)})
	if err := store.link(ctx, "demo", "bungie", "bungie.net", "fake-bungie-user", "Provider", store.encrypt(tokenJSON)); err != nil {
		t.Fatal(err)
	}
	if _, err := gameStore.DB().ExecContext(ctx, `INSERT INTO bungie_imports(membership_type,membership_id,source_character_id,account_id,character_id,snapshot_json,result_json,created_at) VALUES(?,?,?,?,?,?,?,?)`, 1, "provider-account", "already-imported", a.ID, "fixture-import", "{}", "{}", time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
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

func publicTestID(key string) string {
	var n uint64
	if _, err := fmt.Sscanf(key, "%x", &n); err != nil {
		panic(err)
	}
	return fmt.Sprint(n)
}
