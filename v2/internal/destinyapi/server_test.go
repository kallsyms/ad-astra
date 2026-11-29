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
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"membershipId":"`+id(a.ParentKeyHex)+`"`) {
		t.Fatal(w.Code, w.Body.String())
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
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"itemInstanceId":"`+id(item.RuntimeKeyHex)+`"`) {
		t.Fatal(w.Code, w.Body.String())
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
	body := w.Body.String()
	if !strings.Contains(body, `"itemInstanceId":"`+id(carried.RuntimeKeyHex)+`"`) {
		t.Fatalf("carried item missing from /Account/{id}/Items/: %s", body)
	}
	if strings.Contains(body, `"itemInstanceId":"`+id(vaulted.RuntimeKeyHex)+`"`) {
		t.Fatalf("private vault item leaked in anonymous /Account/{id}/Items/: %s", body)
	}

	vaultResp := call(s, "GET", "/D1/Platform/Destiny/2/MyAccount/Vault/?membershipId="+id(a.ParentKeyHex), "alice", "")
	if vaultResp.Code != 200 || !strings.Contains(vaultResp.Body.String(), `"itemInstanceId":"`+id(vaulted.RuntimeKeyHex)+`"`) {
		t.Fatalf("authenticated MyAccount/Vault missing vaulted item: %d %s", vaultResp.Code, vaultResp.Body.String())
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
