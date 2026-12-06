package accountservice

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

func linkMockBungieCharacter(t *testing.T, s *Server, username, membershipID, characterID string) {
	t.Helper()
	ctx := context.Background()
	var uid string
	if err := s.Store.row(ctx, `SELECT id FROM aa_users WHERE username=?`, username).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	bt, _ := json.Marshal(oauth2.Token{AccessToken: "provider-token", TokenType: "Bearer", Expiry: time.Now().Add(time.Hour)})
	if err := s.Store.linkBungie(ctx, uid, "bungie-"+username, username, s.Store.encrypt(bt)); err != nil {
		t.Fatal(err)
	}
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer provider-token" || r.Header.Get("X-API-Key") != "test-key" {
			t.Errorf("missing provider authorization")
		}
		var response any
		switch r.URL.Path {
		case "/Platform/User/GetMembershipsForCurrentUser/":
			response = map[string]any{"destinyMemberships": []map[string]any{{"membershipType": 2, "membershipId": membershipID}, {"membershipType": 1, "membershipId": "xbox-account"}}}
		case "/D1/Platform/Destiny/2/Account/" + membershipID + "/", "/D1/Platform/Destiny/1/Account/xbox-account/":
			accountID := membershipID
			if r.URL.Path == "/D1/Platform/Destiny/1/Account/xbox-account/" {
				accountID = "xbox-account"
			}
			response = map[string]any{"data": map[string]any{
				"inventory":  map[string]any{"currencies": []map[string]any{}},
				"characters": []map[string]any{{"characterBase": map[string]any{"membershipId": accountID, "characterId": characterID, "classType": 0, "raceHash": uint32(3887404748), "genderType": 0, "powerLevel": 100}, "characterLevel": 20}},
			}}
		case "/D1/Platform/Destiny/2/MyAccount/Vault/", "/D1/Platform/Destiny/1/MyAccount/Vault/":
			response = map[string]any{"data": map[string]any{"buckets": []any{}}}
		case "/D1/Platform/Destiny/2/Account/" + membershipID + "/Character/" + characterID + "/Inventory/", "/D1/Platform/Destiny/1/Account/xbox-account/Character/" + characterID + "/Inventory/":
			response = map[string]any{"data": map[string]any{"buckets": map[string]any{}}}
		case "/D1/Platform/Destiny/2/Account/" + membershipID + "/Character/" + characterID + "/Progression/", "/D1/Platform/Destiny/1/Account/xbox-account/Character/" + characterID + "/Progression/":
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

// A linked Bungie identity may own D1 accounts on more than one platform.
func TestImportRequiresOwnedSupportedMembershipAndCharacter(t *testing.T) {
	s, _ := testService(t)
	addUser(t, s, "alice")
	linkMockBungieCharacter(t, s, "alice", "ps4-account", "hunter")
	for _, request := range []importRequest{
		{MembershipType: 3, MembershipID: "pc-account", CharacterID: "hunter"},
		{MembershipType: 2, MembershipID: "xbox-account", CharacterID: "hunter"},
		{MembershipType: 2, MembershipID: "foreign", CharacterID: "hunter"},
		{MembershipType: 2, MembershipID: "ps4-account", CharacterID: "foreign"},
	} {
		if _, err := s.fetchSnapshot(t.Context(), "alice", request); err == nil {
			t.Fatalf("accepted invalid source %+v", request)
		}
	}
	for membershipType, id := range map[int]string{1: "xbox-account", 2: "ps4-account"} {
		snapshot, err := s.fetchSnapshot(t.Context(), "alice", importRequest{MembershipType: membershipType, MembershipID: id, CharacterID: "hunter"})
		if err != nil || snapshot.MembershipType != membershipType || snapshot.MembershipID != id || snapshot.Character.Base.CharacterID != "hunter" || snapshot.Account == nil || snapshot.Inventory.Buckets == nil {
			t.Fatalf("unexpected snapshot for %s: %+v, %v", id, snapshot, err)
		}
	}
}

func TestDisablingBungieKeepsLinkedPortalOffline(t *testing.T) {
	s, ts := testService(t)
	client, csrf := registerBrowser(t, ts, "disabled")
	linkMockBungieCharacter(t, s, "disabled", "source", "char")
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("disabled integration contacted provider at %s", r.URL.Path)
		http.Error(w, "unexpected call", http.StatusInternalServerError)
	}))
	t.Cleanup(provider.Close)
	s.Config.BungieBaseURL = provider.URL
	s.Config.BungieAPIKey = ""

	resp, err := client.Get(ts.URL + "/account")
	if err != nil {
		t.Fatal(err)
	}
	page, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil || resp.StatusCode != http.StatusOK || !bytes.Contains(page, []byte("Linked shadNet accounts")) || bytes.Contains(page, []byte("/links/bungie")) {
		t.Fatal("account portal did not remain available with Bungie disabled", err)
	}
	for _, route := range []struct{ method, path string }{
		{http.MethodPost, "/links/bungie"}, {http.MethodGet, "/oauth/bungie/callback"},
		{http.MethodPost, "/imports"}, {http.MethodGet, "/imports/status"}, {http.MethodPost, "/internal/import"},
	} {
		var res *http.Response
		if route.method == http.MethodPost {
			res, err = client.PostForm(ts.URL+route.path, url.Values{"csrf": {csrf}})
		} else {
			res, err = client.Get(ts.URL + route.path)
		}
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != http.StatusServiceUnavailable {
			t.Errorf("%s returned %d", route.path, res.StatusCode)
		}
	}
}
