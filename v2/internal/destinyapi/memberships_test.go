package destinyapi

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/identity"
)

type membershipAuth struct{ principal identity.Principal }

func (a membershipAuth) Authenticate(context.Context, string) (identity.Principal, error) {
	return a.principal, nil
}

func TestCurrentMembershipsAreOwnedAndDoNotProvision(t *testing.T) {
	s, alice, _ := apiSetup(t)
	path := "/D1/Platform/User/GetMembershipsForCurrentUser/"
	if got := call(s, "GET", path, "", ""); got.Code != 401 {
		t.Fatal("anonymous membership lookup accepted")
	}
	if got := call(s, "POST", path, "alice", ""); got.Code != 405 {
		t.Fatal("membership mutation accepted")
	}
	got := call(s, "GET", path, "alice", "")
	var envelope struct {
		Response struct {
			Memberships []struct {
				ID string `json:"membershipId"`
			} `json:"destinyMemberships"`
		}
	}
	if err := json.Unmarshal(got.Body.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	a, _ := s.Store.Account(context.Background(), alice.AccountID)
	if got.Code != 200 || len(envelope.Response.Memberships) != 1 || envelope.Response.Memberships[0].ID != id(a.ParentKeyHex) {
		t.Fatal("membership ownership mismatch", got.Body.String())
	}
	before, _ := s.Store.ListAccounts(context.Background())
	for _, links := range [][]identity.ShadNetLink{nil, {{Issuer: "issuer", UserID: "never-played", OnlineID: "alice"}}} {
		s.Auth = membershipAuth{identity.Principal{Active: true, Subject: "new-user", ShadNet: links}}
		got = call(s, "GET", path, "valid", "")
		if err := json.Unmarshal(got.Body.Bytes(), &envelope); err != nil {
			t.Fatal(err)
		}
		if got.Code != 200 || len(envelope.Response.Memberships) != 0 {
			t.Fatal("new identity acquired someone else's membership", got.Body.String())
		}
	}
	after, _ := s.Store.ListAccounts(context.Background())
	if len(before) != len(after) {
		t.Fatal("membership lookup provisioned a game account")
	}
	for _, path := range []string{"/AdAstra/Inventory/", "/AdAstra/Inventory/Move/"} {
		if got := call(s, "GET", path, "valid", ""); got.Code != 404 {
			t.Fatal("private inventory endpoint still exposed", path)
		}
	}
}

func TestAccountRelativeReadsNeverProvisionOrRename(t *testing.T) {
	s, alice, _ := apiSetup(t)
	ctx := context.Background()
	before, err := s.Store.ListAccounts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	// The principal's current display name differs from stored game state.
	s.Auth = membershipAuth{identity.Principal{Active: true, Subject: "aa-alice", ShadNet: []identity.ShadNetLink{{Issuer: "issuer", UserID: "alice", OnlineID: "New Provider Name"}}}}
	for _, path := range []string{"/D1/Platform/Destiny/2/MyAccount/Vault/", "/Sandbox/characters"} {
		if got := call(s, "GET", path, "valid", ""); got.Code != 200 {
			t.Fatal(path, got.Code, got.Body.String())
		}
	}
	after, err := s.Store.ListAccounts(ctx)
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatal("authenticated GET renamed account or touched timestamp", err)
	}
	s.Auth = membershipAuth{identity.Principal{Active: true, Subject: "new-user", ShadNet: []identity.ShadNetLink{{Issuer: "issuer", UserID: "never-played", OnlineID: "New Player"}}}}
	for _, path := range []string{"/D1/Platform/Destiny/2/MyAccount/Vault/", "/Sandbox/characters"} {
		got := call(s, "GET", path, "valid", "")
		if got.Code < 400 || !strings.Contains(got.Body.String(), "no game account") {
			t.Fatal("missing binding was silently created", path, got.Code, got.Body.String())
		}
	}
	after, err = s.Store.ListAccounts(ctx)
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatal("missing account read mutated storage", err)
	}
	// Game login is still an explicit creation boundary for a verified identity.
	token, err := s.Store.IssueLogin(ctx, "issuer", "never-played", "New Player", time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	accountID, err := s.Store.AuthenticateLogin(ctx, token)
	if err != nil || accountID == alice.AccountID {
		t.Fatal("first game login binding", err)
	}
	if got := call(s, "GET", "/D1/Platform/Destiny/2/MyAccount/Vault/", "valid", ""); got.Code != 200 {
		t.Fatal("bound empty account read failed", got.Code, got.Body.String())
	}
}

func TestPostmasterPullEndpointRequiresExactOwnedItem(t *testing.T) {
	s, alice, bob := apiSetup(t)
	scoped, err := s.Store.WithAccount(t.Context(), alice.AccountID)
	if err != nil {
		t.Fatal(err)
	}
	item, err := scoped.GrantItem(t.Context(), db.GrantItemInput{CharacterID: alice.ID, PublicHash: 0x1cba8a98,
		RawBAPKind: 0x8e0e, Bucket: "primary", Container: "postmaster", StackCount: 1})
	if err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(map[string]any{"membershipType": 2, "characterId": id(alice.RuntimeKeyHex),
		"itemId": id(item.RuntimeKeyHex), "stackSize": 1, "itemReferenceHash": uint32(item.PublicHash)})
	path := "/D1/Platform/Destiny/PullFromPostmaster/"
	if response := call(s, "POST", path, "", string(body)); response.Code != 401 {
		t.Fatal("anonymous Postmaster retrieval accepted", response.Code)
	}
	foreignBody, _ := json.Marshal(map[string]any{"membershipType": 2, "characterId": id(bob.RuntimeKeyHex),
		"itemId": id(item.RuntimeKeyHex), "stackSize": 1})
	if response := call(s, "POST", path, "alice", string(foreignBody)); response.Code != 403 {
		t.Fatal("foreign character Postmaster retrieval accepted", response.Code)
	}
	for attempt := 0; attempt < 2; attempt++ {
		response := call(s, "POST", path, "alice", string(body))
		if response.Code != 200 {
			t.Fatal("whole-item retrieval or retry failed", response.Code, response.Body.String())
		}
	}
	current, err := scoped.ItemByRuntimeKey(t.Context(), item.RuntimeKeyHex)
	if err != nil || current.Container != "backpack" || current.StackCount != 1 {
		t.Fatal("Postmaster API replaced or duplicated an owned item", current, err)
	}
}

func TestImportStatusUsesOwnedHistoryAndCurrentRoster(t *testing.T) {
	s, alice, bob := apiSetup(t)
	ctx := context.Background()
	for _, c := range []db.Character{alice, bob} {
		scoped, _ := s.Store.WithAccount(ctx, c.AccountID)
		_, err := scoped.ImportBungieCharacter(ctx, identity.Snapshot{MembershipType: 2, MembershipID: "source-" + c.AccountID, Character: identity.Character{Base: identity.CharacterBase{MembershipID: "source-" + c.AccountID, CharacterID: "source-" + c.ID, ClassType: 0}, Level: 1}, Progression: json.RawMessage(`{"levelProgression":{"progressionHash":1716568313,"currentProgress":0}}`)})
		if err != nil {
			t.Fatal(err)
		}
	}
	if got := call(s, "GET", "/AdAstra/Import/", "", ""); got.Code != 401 {
		t.Fatal("anonymous import history accepted")
	}
	got := call(s, "GET", "/AdAstra/Import/", "alice", "")
	var out struct {
		Response struct {
			Accounts []struct {
				Count int `json:"characterCount"`
				Limit int `json:"characterLimit"`
			}
			Imports []db.BungieImportSource
		}
	}
	if err := json.Unmarshal(got.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if got.Code != 200 || len(out.Response.Accounts) != 1 || out.Response.Accounts[0].Count != 2 || out.Response.Accounts[0].Limit != 3 || len(out.Response.Imports) != 1 || out.Response.Imports[0].CharacterID != "source-"+alice.ID {
		t.Fatal("wrong import eligibility", got.Body.String())
	}
	s.Auth = membershipAuth{identity.Principal{Active: true, Subject: "new", ShadNet: []identity.ShadNetLink{{Issuer: "issuer", UserID: "new"}}}}
	got = call(s, "GET", "/AdAstra/Import/", "valid", "")
	if err := json.Unmarshal(got.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if got.Code != 200 || len(out.Response.Accounts) != 1 || out.Response.Accounts[0].Count != 0 || len(out.Response.Imports) != 0 {
		t.Fatal("new account not empty", got.Body.String())
	}
	accounts, _ := s.Store.ListAccounts(ctx)
	if len(accounts) != 2 {
		t.Fatal("status read provisioned an account")
	}
}
