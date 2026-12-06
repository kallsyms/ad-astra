package accountservice

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/shadnet"
)

func testShadNet(t *testing.T) *shadnet.Client {
	t.Helper()
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != shadnet.TokenPath+"/valid" {
			http.NotFound(w, r)
			return
		}
		json.NewEncoder(w).Encode(shadnet.Identity{UserID: "42", OnlineID: "Verified", Audience: shadnet.ClientID, Expiry: time.Now().Add(time.Hour)})
	}))
	t.Cleanup(provider.Close)
	c, err := shadnet.New(provider.URL)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestShadNetLinkRequiresVerifiedGrantAndPreservesOwnership(t *testing.T) {
	s, ts := testService(t)
	s.Config.ShadNet = testShadNet(t)
	alice, csrf := registerBrowser(t, ts, "alice")
	bob, bobCSRF := registerBrowser(t, ts, "bob")
	post := func(client *http.Client, csrf, token string, status int) {
		t.Helper()
		form := url.Values{"csrf": {csrf}, "access_token": {token}, "issuer": {"untrusted"}, "user_id": {"forged"}}
		resp, err := client.PostForm(ts.URL+"/links/shadnet", form)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != status {
			t.Fatalf("link returned %d, want %d", resp.StatusCode, status)
		}
	}
	post(alice, "invalid", "valid", http.StatusForbidden)
	post(alice, csrf, "invalid", http.StatusUnauthorized)
	post(alice, csrf, "valid", http.StatusSeeOther)
	post(bob, bobCSRF, "valid", http.StatusConflict)
	var issuer, subject, displayName, username string
	err := s.Store.row(t.Context(), `SELECT issuer,external_id,display_name,username FROM aa_links JOIN aa_users ON aa_users.id=aa_links.user_id`).Scan(&issuer, &subject, &displayName, &username)
	if err != nil || issuer != s.Config.ShadNet.Issuer() || subject != "42" || displayName != "Verified" || username != "alice" {
		t.Fatalf("unexpected account link %s %s %s %s: %v", issuer, subject, displayName, username, err)
	}
}
