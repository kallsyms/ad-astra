package destinyapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/identity"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

type testAuth struct{}

func (testAuth) Authenticate(ctx context.Context, token string) (identity.Principal, error) {
	if token != "alice" {
		return identity.Principal{}, nil
	}
	return identity.Principal{Active: true, Subject: "aa-alice", RPCN: []identity.RPCNLink{{Issuer: "issuer", UserID: "alice", OnlineID: "Alice"}}}, nil
}
func apiSetup(t *testing.T) (*Server, db.Character, db.Character) {
	t.Helper()
	ctx := context.Background()
	store, e := db.Open(ctx, filepath.Join(t.TempDir(), "game.sqlite"), "none")
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { store.Close() })
	chars := []db.Character{}
	for _, name := range []string{"alice", "bob"} {
		a, e := store.ResolveRPCNAccount(ctx, "issuer", name, name)
		if e != nil {
			t.Fatal(e)
		}
		scoped, e := store.WithAccount(ctx, a.ID)
		if e != nil {
			t.Fatal(e)
		}
		c, e := scoped.CreateCharacter(ctx, db.CreateCharacterInput{Class: "titan"})
		if e != nil {
			t.Fatal(e)
		}
		chars = append(chars, c.Character)
	}
	return &Server{Store: store, Auth: testAuth{}, Sandbox: true}, chars[0], chars[1]
}
func call(s *Server, method, path, token, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w
}
func TestAnonymousProjectionAndOwnedMutations(t *testing.T) {
	s, alice, bob := apiSetup(t)
	ctx := context.Background()
	a, _ := s.Store.Account(ctx, alice.AccountID)
	path := "/D1/Platform/Destiny/2/Account/" + id(a.ParentKeyHex) + "/"
	w := call(s, "GET", path, "", "")
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var accountResp struct {
		Response struct {
			Data struct {
				MembershipID string `json:"membershipId"`
			} `json:"data"`
		} `json:"Response"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &accountResp); err != nil || accountResp.Response.Data.MembershipID != id(a.ParentKeyHex) {
		t.Fatalf("unexpected account membershipId: %+v err=%v", accountResp, err)
	}
	summary := call(s, "GET", path+"Character/"+id(alice.RuntimeKeyHex)+"/Inventory/Summary/", "", "")
	var summaryData struct{ Response struct{ Data map[string]any } }
	if json.Unmarshal(summary.Body.Bytes(), &summaryData) != nil || summaryData.Response.Data["items"] == nil || summaryData.Response.Data["buckets"] != nil {
		t.Fatal("inventory summary must use flat items", summary.Body.String())
	}
	for _, secret := range []string{"service_token", "appearance_json", a.ServiceTokenHex} {
		if strings.Contains(w.Body.String(), secret) {
			t.Fatal("private field leaked")
		}
	}
	scoped, _ := s.Store.WithAccount(ctx, a.ID)
	item, e := scoped.GrantItem(ctx, db.GrantItemInput{CharacterID: alice.ID, PublicHash: 0x1cba8a98, RawBAPKind: 0x8e0e, Bucket: "primary", Container: "backpack", StackCount: 1})
	if e != nil {
		t.Fatal(e)
	}
	body := `{"membershipType":2,"characterId":"` + id(alice.RuntimeKeyHex) + `","itemId":"` + id(item.RuntimeKeyHex) + `","state":true}`
	for _, token := range []string{"", "bad"} {
		w = call(s, "POST", "/D1/Platform/Destiny/SetLockState/", token, body)
		if w.Code != 401 {
			t.Fatal("unauthenticated mutation", w.Code)
		}
	}
	w = call(s, "POST", "/D1/Platform/Destiny/SetLockState/", "alice", strings.Replace(body, id(alice.RuntimeKeyHex), id(bob.RuntimeKeyHex), 1))
	if w.Code != 403 {
		t.Fatal("foreign character", w.Code, w.Body.String())
	}
	w = call(s, "POST", "/D1/Platform/Destiny/SetLockState/", "alice", body)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	stored, _ := scoped.ItemByRuntimeKey(ctx, item.RuntimeKeyHex)
	if !stored.Locked {
		t.Fatal("lock was not persisted")
	}
	w = call(s, "GET", path+"Character/"+id(alice.RuntimeKeyHex)+"/Inventory/", "", "")
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var invResp struct {
		Response struct {
			Data struct {
				Buckets map[string][]struct {
					Items []struct {
						ItemInstanceID string `json:"itemInstanceId"`
					} `json:"items"`
				} `json:"buckets"`
			} `json:"data"`
		} `json:"Response"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &invResp); err != nil {
		t.Fatalf("decode inventory: %v", err)
	}
	foundItem := false
	for _, group := range invResp.Response.Data.Buckets {
		for _, bucket := range group {
			for _, it := range bucket.Items {
				if it.ItemInstanceID == id(item.RuntimeKeyHex) {
					foundItem = true
				}
			}
		}
	}
	if !foundItem {
		t.Fatalf("granted item %s missing from inventory response", id(item.RuntimeKeyHex))
	}
}
func TestSandboxFlagAndNestedOwnership(t *testing.T) {
	s, alice, bob := apiSetup(t)
	body := `{"type":"grant_item","payload":{"character_id":"` + alice.ID + `","raw_bap_kind":36366,"public_hash":481674904,"bucket":"primary","container":"backpack"}}`
	s.Sandbox = false
	w := call(s, "POST", "/Sandbox/events", "alice", body)
	if w.Code != 404 {
		t.Fatal("sandbox exposed in live")
	}
	s.Sandbox = true
	w = call(s, "POST", "/Sandbox/events", "", body)
	if w.Code != 401 {
		t.Fatal("sandbox auth bypass")
	}
	w = call(s, "POST", "/Sandbox/events", "alice", strings.Replace(body, alice.ID, bob.ID, 1))
	if w.Code != 403 {
		t.Fatal("foreign grant", w.Code, w.Body.String())
	}
	w = call(s, "POST", "/Sandbox/events", "alice", strings.Replace(body, `"character_id"`, `"CHARACTER_ID"`, 1))
	if w.Code != 202 {
		t.Fatal(w.Code, w.Body.String())
	}
	w = call(s, "POST", "/Sandbox/events", "alice", strings.Replace(body, `"grant_item"`, `"raw_bap"`, 1))
	if w.Code != 400 {
		t.Fatal("raw event API exposed")
	}
	// Go's JSON decoder matches tags without regard to case. Uppercase must not
	// bypass the ownership check, nor duplicate fields merged by a typed decoder.
	foreign := strings.Replace(strings.Replace(body, alice.ID, bob.ID, 1), `"character_id"`, `"CHARACTER_ID"`, 1)
	w = call(s, "POST", "/Sandbox/events", "alice", foreign)
	if w.Code != 403 {
		t.Fatal("case-fold ownership bypass", w.Code)
	}
	var parsed any
	if e := json.Unmarshal(w.Body.Bytes(), &parsed); e != nil {
		t.Fatal(e)
	}
}

func TestSandboxScriptReloadRequiresHotReloadFlag(t *testing.T) {
	s, _, _ := apiSetup(t)
	s.Sandbox = true
	w := call(s, "POST", "/Sandbox/reload_scripts", "alice", "")
	if w.Code != http.StatusNotFound {
		t.Fatalf("global script reload exposed without hot-reload flag: %d %s", w.Code, w.Body.String())
	}
	s.AllowScriptReload = true
	w = call(s, "POST", "/Sandbox/reload_scripts", "alice", "")
	if w.Code == http.StatusNotFound {
		t.Fatalf("script reload unavailable with hot-reload flag: %s", w.Body.String())
	}
}

func TestVaultFullResponseIncludesEmptyDefinedGroups(t *testing.T) {
	s, alice, _ := apiSetup(t)
	a, err := s.Store.Account(context.Background(), alice.AccountID)
	if err != nil {
		t.Fatal(err)
	}
	path := "/D1/Platform/Destiny/2/MyAccount/Vault/?membershipId=" + id(a.ParentKeyHex) + "&definitions=true"
	w := call(s, "GET", path, "alice", "")
	if w.Code != 200 {
		t.Fatalf("vault status = %d: %s", w.Code, w.Body.String())
	}
	var result struct {
		Response struct {
			Data struct {
				Buckets []struct {
					Hash  uint32 `json:"bucketHash"`
					Items []any  `json:"items"`
				} `json:"buckets"`
			} `json:"data"`
			Definitions struct {
				Buckets map[uint32]struct {
					Name     string `json:"bucketName"`
					Capacity int    `json:"itemCount"`
				} `json:"buckets"`
			} `json:"definitions"`
		} `json:"Response"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Response.Data.Buckets) != len(investment.VaultBuckets) {
		t.Fatalf("vault buckets = %d, want %d", len(result.Response.Data.Buckets), len(investment.VaultBuckets))
	}
	for _, group := range investment.VaultBuckets {
		found := false
		for _, returned := range result.Response.Data.Buckets {
			if returned.Hash == group.Hash {
				found = true
				if len(returned.Items) != 0 {
					t.Fatalf("new vault group %d has items", returned.Hash)
				}
			}
		}
		definition := result.Response.Definitions.Buckets[group.Hash]
		if !found || definition.Name != group.Name || definition.Capacity <= 0 {
			t.Fatalf("vault group %d: found=%v, definition=%+v", group.Hash, found, definition)
		}
	}
}

func TestAccountItemsExcludesPrivateVault(t *testing.T) {
	s, alice, _ := apiSetup(t)
	ctx := context.Background()
	a, err := s.Store.Account(ctx, alice.AccountID)
	if err != nil {
		t.Fatal(err)
	}
	scoped, err := s.Store.WithAccount(ctx, a.ID)
	if err != nil {
		t.Fatal(err)
	}
	carried, err := scoped.GrantItem(ctx, db.GrantItemInput{CharacterID: alice.ID, PublicHash: 0x1cba8a98, RawBAPKind: 0x8e0e, Bucket: "primary", Container: "backpack", StackCount: 1})
	if err != nil {
		t.Fatal(err)
	}
	vaulted, err := scoped.GrantItem(ctx, db.GrantItemInput{CharacterID: alice.ID, PublicHash: 0x1cba8a98, RawBAPKind: 0x8e0e, Bucket: "primary", Container: "vault", StackCount: 1})
	if err != nil {
		t.Fatal(err)
	}

	w := call(s, "GET", "/D1/Platform/Destiny/2/Account/"+id(a.ParentKeyHex)+"/Items/", "", "")
	if w.Code != 200 {
		t.Fatalf("status = %d body = %s", w.Code, w.Body.String())
	}
	var accountItemsResp struct {
		Response struct {
			Data struct {
				Items []struct {
					ItemInstanceID string `json:"itemInstanceId"`
				} `json:"items"`
			} `json:"data"`
		} `json:"Response"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &accountItemsResp); err != nil {
		t.Fatalf("decode account items: %v", err)
	}
	foundCarried, foundVaulted := false, false
	for _, it := range accountItemsResp.Response.Data.Items {
		if it.ItemInstanceID == id(carried.RuntimeKeyHex) {
			foundCarried = true
		}
		if it.ItemInstanceID == id(vaulted.RuntimeKeyHex) {
			foundVaulted = true
		}
	}
	if !foundCarried {
		t.Fatalf("carried item %s missing from /Account/{id}/Items/", id(carried.RuntimeKeyHex))
	}
	if foundVaulted {
		t.Fatalf("private vault item %s leaked in anonymous /Account/{id}/Items/", id(vaulted.RuntimeKeyHex))
	}

	vaultResp := call(s, "GET", "/D1/Platform/Destiny/2/MyAccount/Vault/?membershipId="+id(a.ParentKeyHex), "alice", "")
	if vaultResp.Code != 200 {
		t.Fatalf("authenticated MyAccount/Vault failed: %d %s", vaultResp.Code, vaultResp.Body.String())
	}
	var vaultData struct {
		Response struct {
			Data struct {
				Buckets []struct {
					Items []struct {
						ItemInstanceID string `json:"itemInstanceId"`
					} `json:"items"`
				} `json:"buckets"`
			} `json:"data"`
		} `json:"Response"`
	}
	if err := json.Unmarshal(vaultResp.Body.Bytes(), &vaultData); err != nil {
		t.Fatalf("decode vault response: %v", err)
	}
	vaultHasItem := false
	for _, bucket := range vaultData.Response.Data.Buckets {
		for _, it := range bucket.Items {
			if it.ItemInstanceID == id(vaulted.RuntimeKeyHex) {
				vaultHasItem = true
			}
		}
	}
	if !vaultHasItem {
		t.Fatalf("authenticated MyAccount/Vault missing vaulted item %s", id(vaulted.RuntimeKeyHex))
	}
}

type failingRoundTripper struct{}

func (failingRoundTripper) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("dial tcp 10.99.0.5:8090: connect: connection refused")
}

func TestImportSanitizesIdentityTransportErrors(t *testing.T) {
	s, _, _ := apiSetup(t)
	s.Identity = identity.Client{
		URL:    "http://internal-auth.local:8090",
		ID:     "live",
		Secret: strings.Repeat("s", 32),
		HTTP:   &http.Client{Transport: failingRoundTripper{}},
	}
	body := `{"membershipType":1,"membershipId":"member","characterId":"char","rpcnIssuer":"issuer","rpcnUserId":"alice"}`
	w := call(s, "POST", "/AdAstra/Import/", "alice", body)
	if w.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502 (body=%s)", w.Code, w.Body.String())
	}
	for _, secret := range []string{"internal-auth.local", "10.99.0.5", "8090", "connection refused"} {
		if strings.Contains(w.Body.String(), secret) {
			t.Fatalf("internal identity transport detail %q leaked in response: %s", secret, w.Body.String())
		}
	}
}

func TestDeclarativeRoutingPrefixesTrailingSlashesAndEnvelopes(t *testing.T) {
	s, alice, _ := apiSetup(t)
	ctx := context.Background()
	a, err := s.Store.Account(ctx, alice.AccountID)
	if err != nil {
		t.Fatal(err)
	}
	memberID := id(a.ParentKeyHex)
	charID := id(alice.RuntimeKeyHex)
	scoped, err := s.Store.WithAccount(ctx, a.ID)
	if err != nil {
		t.Fatal(err)
	}
	item, err := scoped.GrantItem(ctx, db.GrantItemInput{
		CharacterID: alice.ID,
		PublicHash:  0x1cba8a98,
		RawBAPKind:  0x8e0e,
		Bucket:      "primary",
		Container:   "backpack",
		StackCount:  1,
	})
	if err != nil {
		t.Fatal(err)
	}
	itemID := id(item.RuntimeKeyHex)

	// Verify both /D1 and non-/D1 prefixes, and both with and without trailing slashes.
	getPaths := []string{
		"/Platform/Destiny/SearchDestinyPlayer/2/alice",
		"/D1/Platform/Destiny/SearchDestinyPlayer/2/alice/",
		"/Platform/Destiny/2/Account/" + memberID,
		"/D1/Platform/Destiny/2/Account/" + memberID + "/",
		"/Platform/Destiny/2/Account/" + memberID + "/Summary",
		"/D1/Platform/Destiny/2/Account/" + memberID + "/Summary/",
		"/Platform/Destiny/2/Account/" + memberID + "/Items",
		"/D1/Platform/Destiny/2/Account/" + memberID + "/Items/",
		"/Platform/Destiny/2/Account/" + memberID + "/Character/" + charID,
		"/D1/Platform/Destiny/2/Account/" + memberID + "/Character/" + charID + "/",
		"/Platform/Destiny/2/Account/" + memberID + "/Character/" + charID + "/Inventory",
		"/D1/Platform/Destiny/2/Account/" + memberID + "/Character/" + charID + "/Inventory/",
		"/Platform/Destiny/2/Account/" + memberID + "/Character/" + charID + "/Inventory/Summary",
		"/D1/Platform/Destiny/2/Account/" + memberID + "/Character/" + charID + "/Inventory/Summary/",
		"/Platform/Destiny/2/Account/" + memberID + "/Character/" + charID + "/Inventory/" + itemID,
		"/D1/Platform/Destiny/2/Account/" + memberID + "/Character/" + charID + "/Inventory/" + itemID + "/",
		"/Platform/Destiny/2/Account/" + memberID + "/Character/" + charID + "/Activities",
		"/D1/Platform/Destiny/2/Account/" + memberID + "/Character/" + charID + "/Activities/",
		"/Platform/Destiny/2/Account/" + memberID + "/Character/" + charID + "/Progression",
		"/D1/Platform/Destiny/2/Account/" + memberID + "/Character/" + charID + "/Progression/",
	}
	for _, p := range getPaths {
		w := call(s, http.MethodGet, p, "", "")
		if w.Code != http.StatusOK {
			t.Fatalf("GET %s: status=%d body=%s", p, w.Code, w.Body.String())
		}
		var env apiResponse
		if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil || env.ErrorCode != 1 || env.ErrorStatus != "Success" {
			t.Fatalf("GET %s: invalid envelope: %s", p, w.Body.String())
		}
	}

	// Authenticated GET endpoints (with and without /D1 and trailing slash where supported).
	authGetPaths := []string{
		"/Platform/User/GetMembershipsForCurrentUser/",
		"/D1/Platform/User/GetMembershipsForCurrentUser/",
		"/Platform/Destiny/2/MyAccount/Vault",
		"/D1/Platform/Destiny/2/MyAccount/Vault/",
		"/Platform/Destiny/2/MyAccount/Vault/Summary",
		"/D1/Platform/Destiny/2/MyAccount/Vault/Summary/",
	}
	for _, p := range authGetPaths {
		if w := call(s, http.MethodGet, p, "", ""); w.Code != http.StatusUnauthorized {
			t.Fatalf("unauthenticated GET %s: status=%d, want 401", p, w.Code)
		}
		if w := call(s, http.MethodGet, p, "alice", ""); w.Code != http.StatusOK {
			t.Fatalf("authenticated GET %s: status=%d body=%s", p, w.Code, w.Body.String())
		}
	}

	// 405 Method Not Allowed must always return the Destiny JSON error envelope.
	methodErrors := []struct {
		method, path string
	}{
		{http.MethodPost, "/D1/Platform/Destiny/2/Account/" + memberID + "/"},
		{http.MethodGet, "/D1/Platform/Destiny/EquipItem/"},
		{http.MethodPost, "/Platform/User/GetMembershipsForCurrentUser/"},
		{http.MethodDelete, "/AdAstra/Import/"},
		{http.MethodPost, "/AdAstra/Authorize/"},
	}
	for _, tc := range methodErrors {
		w := call(s, tc.method, tc.path, "alice", "")
		if w.Code != http.StatusMethodNotAllowed {
			t.Fatalf("%s %s: status=%d, want 405 (body=%s)", tc.method, tc.path, w.Code, w.Body.String())
		}
		var env apiError
		if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil || env.ErrorCode != http.StatusMethodNotAllowed || env.ErrorStatus != "Method Not Allowed" {
			t.Fatalf("%s %s: invalid 405 JSON envelope: %s", tc.method, tc.path, w.Body.String())
		}
	}

	// 404 Not Found must always return the Destiny JSON error envelope (never plain text or 301).
	for _, p := range []string{"/Unknown/", "/Sandbox", "/D1/Platform/Destiny/UnknownRoute/"} {
		w := call(s, http.MethodGet, p, "alice", "")
		if w.Code != http.StatusNotFound {
			t.Fatalf("GET %s: status=%d, want 404 (body=%s)", p, w.Code, w.Body.String())
		}
		var env apiError
		if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil || env.ErrorCode != http.StatusNotFound {
			t.Fatalf("GET %s: invalid 404 JSON envelope: %s", p, w.Body.String())
		}
	}
}

func TestInventoryProjectsMultipleQuestObjectivesWithHoistedCache(t *testing.T) {
	s, alice, _ := apiSetup(t)
	ctx := context.Background()
	a, err := s.Store.Account(ctx, alice.AccountID)
	if err != nil {
		t.Fatal(err)
	}
	scoped, err := s.Store.WithAccount(ctx, a.ID)
	if err != nil {
		t.Fatal(err)
	}
	const bountyKey = "60000019f2000010"
	const questKey = "60000019f2000011"
	if _, err := scoped.GrantItem(ctx, db.GrantItemInput{
		OwnerAccountID: alice.AccountID, CharacterID: alice.ID,
		RuntimeKeyHex: bountyKey, RawBAPKind: 0x96fe, PublicHash: 1005944510,
		Bucket: "bounty", Container: "inventory", StackCount: 1,
	}); err != nil {
		t.Fatal(err)
	}
	questDef, ok := investment.QuestByRawKind(0x9738)
	if !ok {
		t.Fatal("missing quest definition 0x9738")
	}
	if _, err := scoped.GrantItem(ctx, db.GrantItemInput{
		OwnerAccountID: alice.AccountID, CharacterID: alice.ID,
		RuntimeKeyHex: questKey, RawBAPKind: 0x9738, PublicHash: int64(questDef.PublicHash),
		Bucket: "quest", Container: "inventory", StackCount: 1,
	}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := scoped.ApplyQuestProgress(ctx, db.QuestProgressMutation{
		CharacterID: alice.ID, RuntimeKeyHex: bountyKey, EventID: "b1", Mode: "set",
		Objectives: []db.QuestObjectiveChange{{Hash: 1730759188, Value: 12}},
	}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := scoped.ApplyQuestProgress(ctx, db.QuestProgressMutation{
		CharacterID: alice.ID, RuntimeKeyHex: questKey, EventID: "q1", Mode: "set",
		Objectives: []db.QuestObjectiveChange{
			{Hash: 2634200877, Value: 4},
			{Hash: 2392690548, Value: 100},
		},
	}); err != nil {
		t.Fatal(err)
	}

	path := "/D1/Platform/Destiny/2/Account/" + id(a.ParentKeyHex) + "/Character/" + id(alice.RuntimeKeyHex) + "/Inventory/Summary/"
	w := call(s, http.MethodGet, path, "", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var summaryResp struct {
		Response struct {
			Data struct {
				Items []struct {
					Objectives []struct {
						ObjectiveHash uint32 `json:"objectiveHash"`
						Progress      int32  `json:"progress"`
					} `json:"objectives"`
				} `json:"items"`
			} `json:"data"`
		} `json:"Response"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &summaryResp); err != nil {
		t.Fatalf("decode inventory summary: %v", err)
	}
	gotProgress := map[uint32]int32{}
	for _, it := range summaryResp.Response.Data.Items {
		for _, obj := range it.Objectives {
			gotProgress[obj.ObjectiveHash] = obj.Progress
		}
	}
	if gotProgress[1730759188] != 12 {
		t.Fatalf("bounty objective 1730759188 progress = %d, want 12 (all=%v)", gotProgress[1730759188], gotProgress)
	}
	if gotProgress[2634200877] != 4 {
		t.Fatalf("quest objective 2634200877 progress = %d, want 4 (all=%v)", gotProgress[2634200877], gotProgress)
	}
}
