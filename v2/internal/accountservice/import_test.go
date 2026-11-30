package accountservice

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/destinyapi"
	"github.com/kallsyms/ad-astra/v2/internal/identity"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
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
	var sourceWeapon map[string]any
	weaponJSON, e := os.ReadFile("../db/testdata/bungie_weapon_roll.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(weaponJSON, &sourceWeapon); e != nil {
		t.Fatal(e)
	}
	sourceWeapon["dyes"] = []map[string]uint32{{"channelHash": 1667433279, "dyeHash": 3302544747}}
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
			response = map[string]any{"data": map[string]any{"inventory": map[string]any{"currencies": []map[string]any{{"itemHash": uint32(3159615086), "value": 12345}}}, "characters": []map[string]any{{"characterBase": map[string]any{"membershipId": "member", "characterId": "char", "classType": 0, "raceHash": uint32(3887404748), "genderType": 0, "powerLevel": 100}, "characterLevel": 20}}}}
		case "/D1/Platform/Destiny/1/Account/member/Character/char/Inventory/":
			// Provider order differs from the PS3 objective slot order.
			quest, _ := investment.QuestByRawKind(0x9738)
			sourceQuest := map[string]any{"itemHash": quest.PublicHash, "itemInstanceId": "source-quest", "stackSize": 1, "state": 2, "objectives": []map[string]any{
				{"objectiveHash": uint32(2392690548), "progress": 500, "isComplete": true},
				{"objectiveHash": uint32(2634200877), "progress": 8, "isComplete": false},
			}}
			response = map[string]any{"data": map[string]any{"buckets": map[string]any{
				"Equippable": []map[string]any{{"bucketHash": 1498876634, "items": []map[string]any{sourceWeapon}}},
				"Item":       []map[string]any{{"bucketHash": 1801258597, "items": []map[string]any{sourceQuest}}},
			}}}

		case "/D1/Platform/Destiny/1/MyAccount/Vault/":
			vaultWeapon := map[string]any{}
			for k, v := range sourceWeapon {
				vaultWeapon[k] = v
			}
			vaultWeapon["itemInstanceId"] = "vault-weapon"
			vaultWeapon["isEquipped"] = false
			response = map[string]any{"data": map[string]any{"buckets": []any{map[string]any{"bucketHash": uint32(4046403665), "items": []any{vaultWeapon}}}}}

		case "/D1/Platform/Destiny/1/Account/member/Character/char/Progression/":
			response = map[string]any{"data": map[string]any{"levelProgression": map[string]any{"progressionHash": uint32(1716568313), "currentProgress": 150000}, "progressions": []any{map[string]any{"progressionHash": uint32(3233510749), "currentProgress": 1500, "dailyProgress": 50, "weeklyProgress": 100, "level": 1}}}}
		case "/D1/Platform/Destiny/1/Account/member/Character/char/Activities/":
			response = map[string]any{"data": map[string]any{"available": []any{map[string]any{"activityHash": uint32(123), "canLead": true, "isCompleted": true}}}}
		case "/D1/Platform/Destiny/1/Account/member/Character/char/Advisors/V2/":
			response = map[string]any{"data": map[string]any{"quests": map[string]any{"456": map[string]any{"questHash": uint32(456), "completed": true}}}}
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
		if resp.StatusCode != 200 || e != nil || out.Response.ImportedItems != 3 || out.Response.AlreadyImported != (i == 1) {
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
	talents, e := scoped.ItemTalentsForCharacter(ctx, chars[0].ID)
	var firearms []db.ItemTalentState
	for _, talent := range talents {
		if talent.State.Grid == 326 {
			firearms = append(firearms, talent)
		}
	}
	if e != nil || len(firearms) != 2 || firearms[0].State.Rolls != [8]byte{0, 1, 1, 1, 0, 2, 0, 0} {
		t.Fatal(talents, e)
	}
	progress, e := scoped.ListQuestProgress(ctx, chars[0].ID)
	if e != nil || len(progress) != 1 || progress[0].Values != [8]int32{8, 500} {
		t.Fatal(progress, e)
	}
	balances, e := scoped.AccountCurrencies(ctx)
	if e != nil || len(balances) != 1 || balances[0].Value != 12345 {
		t.Fatal(balances, e)
	}
	reputation, e := scoped.ListRewardProgressions(ctx, chars[0].ID)
	if e != nil || len(reputation) != 2 || reputation[0].Slot != 5 || reputation[0].Values != [3]int32{150000, 0, 0} || reputation[1].Slot != 17 || reputation[1].Values != [3]int32{1500, 50, 100} {
		t.Fatal(reputation, e)
	}
	history, e := scoped.ImportedQuestHistory(ctx, chars[0].ID)
	if e != nil || len(history) != 1 {
		t.Fatal(history, e)
	}
	activities, e := scoped.ImportedActivityAccess(ctx, chars[0].ID)
	if e != nil || len(activities) != 1 {
		t.Fatal(activities, e)
	}
	items, e := scoped.ItemsForCharacter(ctx, chars[0].ID)
	if e != nil {
		t.Fatal(e)
	}
	foundDyes := false
	for _, item := range items {
		if item.RuntimeKeyHex == talents[0].RuntimeKeyHex {
			foundDyes = len(item.Dyes) == 1 && item.Dyes[0].PaletteLookupIndex == 5 && item.Dyes[0].Color == 4276
		}
	}
	if !foundDyes {
		t.Fatal("equipment dye state was lost across provider/account/game boundary")
	}
	// The source JSON says 8, but API reads must reflect later gameplay. Keep
	// the step incomplete: reaching 10 now automatically replaces this item.
	if _, _, e = scoped.ApplyQuestProgress(ctx, db.QuestProgressMutation{CharacterID: chars[0].ID, RuntimeKeyHex: progress[0].RuntimeKeyHex, EventID: "after-import-pickup", Mode: "increment", Objectives: []db.QuestObjectiveChange{{Hash: 2634200877, Value: 1}}}); e != nil {
		t.Fatal(e)
	}
	memberID, _ := strconv.ParseUint(a.ParentKeyHex, 16, 64)
	characterID, _ := strconv.ParseUint(chars[0].RuntimeKeyHex, 16, 64)
	inventoryResponse, e := http.Get(fmt.Sprintf("%s/D1/Platform/Destiny/2/Account/%d/Character/%d/Inventory/", game.URL, memberID, characterID))
	if e != nil {
		t.Fatal(e)
	}
	var inventory struct {
		Response struct {
			Data identity.Inventory `json:"data"`
		}
	}
	e = json.NewDecoder(inventoryResponse.Body).Decode(&inventory)
	inventoryResponse.Body.Close()
	if e != nil || inventoryResponse.StatusCode != 200 {
		t.Fatal(e, inventoryResponse.StatusCode)
	}
	foundCounter := false
	for _, buckets := range inventory.Response.Data.Buckets {
		for _, bucket := range buckets {
			for _, item := range bucket.Items {
				for _, objective := range item.Objectives {
					if objective.Hash == 2634200877 {
						foundCounter = objective.Progress != nil && *objective.Progress == 9 && !objective.Complete
					}
				}
			}
		}
	}
	if !foundCounter {
		t.Fatal("API restored stale source counters")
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

func linkMockBungieCharacter(t *testing.T, s *Server, username, membershipID, characterID string) {
	t.Helper()
	ctx := context.Background()
	var uid string
	if err := s.Store.row(ctx, `SELECT id FROM aa_users WHERE username=?`, username).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	bt, _ := json.Marshal(oauth2.Token{AccessToken: "provider-token", TokenType: "Bearer", Expiry: time.Now().Add(time.Hour)})
	if err := s.Store.link(ctx, uid, "bungie", "bungie.net", "bungie-"+username, username, s.Store.encrypt(bt)); err != nil {
		t.Fatal(err)
	}
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var response any
		switch r.URL.Path {
		case "/Platform/User/GetMembershipsForCurrentUser/":
			response = map[string]any{"destinyMemberships": []map[string]any{{"membershipType": 1, "membershipId": membershipID}}}
		case "/D1/Platform/Destiny/1/Account/" + membershipID + "/":
			response = map[string]any{"data": map[string]any{
				"inventory":  map[string]any{"currencies": []map[string]any{}},
				"characters": []map[string]any{{"characterBase": map[string]any{"membershipId": membershipID, "characterId": characterID, "classType": 0, "raceHash": uint32(3887404748), "genderType": 0, "powerLevel": 100}, "characterLevel": 20}},
			}}
		case "/D1/Platform/Destiny/1/MyAccount/Vault/":
			response = map[string]any{"data": map[string]any{"buckets": []any{}}}
		case "/D1/Platform/Destiny/1/Account/" + membershipID + "/Character/" + characterID + "/Inventory/":
			response = map[string]any{"data": map[string]any{"buckets": map[string]any{}}}
		case "/D1/Platform/Destiny/1/Account/" + membershipID + "/Character/" + characterID + "/Progression/":
			response = map[string]any{"data": map[string]any{"levelProgression": map[string]any{"progressionHash": uint32(1716568313), "currentProgress": 150000}}}
		default:
			http.NotFound(w, r)
			return
		}
		send(w, http.StatusOK, map[string]any{"ErrorCode": 1, "Response": response})
	}))
	t.Cleanup(provider.Close)
	s.Config.BungieBaseURL = provider.URL
	s.Config.BungieAPIKey = "test-key"
}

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
	if err := auth.Store.link(ctx, uid, "rpcn", "issuer", "42", "Alice", ""); err != nil {
		t.Fatal(err)
	}
	linkMockBungieCharacter(t, auth, "alice", "member", "char")

	gameDB, err := db.Open(ctx, filepath.Join(t.TempDir(), "game.sqlite"), "none")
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
		"character":   {`{"membershipType":1,"membershipId":"member","characterId":"char"}`},
		"rpcn":        {`{"issuer":"issuer","user_id":"42","online_id":"Alice"}`},
	})
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("browser import status = %d, want 303", resp.StatusCode)
	}
	if got := internalImportCalls.Load(); got != 0 {
		t.Fatalf("browser import re-entered /internal/import %d times, want 0", got)
	}
	a, err := gameDB.FindRPCNAccount(ctx, "issuer", "42")
	if err != nil {
		t.Fatalf("imported RPCN account missing: %v", err)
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
