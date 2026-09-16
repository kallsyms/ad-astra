package destinyapi

import (
	"context"
	"encoding/json"
	"testing"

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
	for _, links := range [][]identity.RPCNLink{nil, {{Issuer: "issuer", UserID: "never-played", OnlineID: "alice"}}} {
		s.Auth = membershipAuth{identity.Principal{Active: true, Subject: "new-user", RPCN: links}}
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
