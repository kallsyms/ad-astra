package accountservice

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

func introspectToken(t *testing.T, ts *httptest.Server, consumer Consumer, token string) struct {
	Active   bool   `json:"active"`
	Subject  string `json:"sub"`
	ClientID string `json:"client_id"`
	Scope    string `json:"scope"`
} {
	t.Helper()
	payload, _ := json.Marshal(map[string]string{"token": token})
	req, err := http.NewRequest(http.MethodPost, ts.URL+"/internal/introspect", strings.NewReader(string(payload)))
	if err != nil {
		t.Fatal(err)
	}
	req.SetBasicAuth(consumer.ID, consumer.Secret)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("introspect status = %d, want 200", resp.StatusCode)
	}
	var out struct {
		Active   bool   `json:"active"`
		Subject  string `json:"sub"`
		ClientID string `json:"client_id"`
		Scope    string `json:"scope"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode introspect: %v", err)
	}
	return out
}

func TestPersonalTokenMintAndRevokeLifecycle(t *testing.T) {
	s, ts := testService(t)
	client, csrf := registerBrowser(t, ts, "tokenuser")
	consumer := s.Config.Consumers[0]

	// Unauthenticated POST /tokens is rejected.
	anonResp, err := http.PostForm(ts.URL+"/tokens", url.Values{"environment": {consumer.ID}})
	if err != nil {
		t.Fatal(err)
	}
	anonResp.Body.Close()
	if anonResp.StatusCode != http.StatusForbidden {
		t.Fatalf("unauthenticated POST /tokens status = %d, want 403", anonResp.StatusCode)
	}

	// Unknown environment returns 400.
	badEnv, err := client.PostForm(ts.URL+"/tokens", url.Values{"csrf": {csrf}, "environment": {"no-such-env"}})
	if err != nil {
		t.Fatal(err)
	}
	badEnv.Body.Close()
	if badEnv.StatusCode != http.StatusBadRequest {
		t.Fatalf("unknown environment POST /tokens status = %d, want 400", badEnv.StatusCode)
	}

	// Valid POST /tokens mints a personal token shown in the one-time notice.
	resp, err := client.PostForm(ts.URL+"/tokens", url.Values{"csrf": {csrf}, "environment": {consumer.ID}})
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("POST /tokens status = %d, want 303", resp.StatusCode)
	}

	pageResp, err := client.Get(ts.URL + "/account")
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(pageResp.Body)
	pageResp.Body.Close()
	if pageResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /account status = %d", pageResp.StatusCode)
	}

	doc := parseHTMLDoc(t, string(raw))
	notices := findHTMLNodes(doc, func(n *html.Node) bool {
		return n.Type == html.ElementNode && htmlHasClass(n, "notice")
	})
	if len(notices) != 1 {
		t.Fatalf("expected 1 notice banner, got %d", len(notices))
	}
	lines := strings.Split(strings.TrimSpace(htmlText(notices[0])), "\n")
	if len(lines) < 2 {
		t.Fatalf("unexpected token notice text: %q", htmlText(notices[0]))
	}
	mintedToken := strings.TrimSpace(lines[len(lines)-1])
	if mintedToken == "" {
		t.Fatalf("empty minted token in notice: %q", htmlText(notices[0]))
	}

	// Verify the minted token is active via /internal/introspect.
	active := introspectToken(t, ts, consumer, mintedToken)
	if !active.Active || active.Subject == "" || active.ClientID != consumer.ID || active.Scope != "destiny" {
		t.Fatalf("minted token introspect = %+v, want active principal for %s", active, consumer.ID)
	}

	// Revoke all user tokens and confirm the minted token immediately becomes inactive.
	revokeResp, err := client.PostForm(ts.URL+"/tokens/revoke", url.Values{"csrf": {csrf}})
	if err != nil {
		t.Fatal(err)
	}
	revokeResp.Body.Close()
	if revokeResp.StatusCode != http.StatusSeeOther {
		t.Fatalf("POST /tokens/revoke status = %d, want 303", revokeResp.StatusCode)
	}

	afterRevoke := introspectToken(t, ts, consumer, mintedToken)
	if afterRevoke.Active {
		t.Fatalf("revoked token still active: %+v", afterRevoke)
	}
}

func TestWellKnownOAuthAuthorizationServerMetadata(t *testing.T) {
	s, ts := testService(t)
	resp, err := http.Get(ts.URL + "/.well-known/oauth-authorization-server")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	var meta struct {
		Issuer                            string   `json:"issuer"`
		AuthorizationEndpoint             string   `json:"authorization_endpoint"`
		TokenEndpoint                     string   `json:"token_endpoint"`
		RevocationEndpoint                string   `json:"revocation_endpoint"`
		ResponseTypesSupported            []string `json:"response_types_supported"`
		GrantTypesSupported               []string `json:"grant_types_supported"`
		CodeChallengeMethodsSupported     []string `json:"code_challenge_methods_supported"`
		TokenEndpointAuthMethodsSupported []string `json:"token_endpoint_auth_methods_supported"`
		ScopesSupported                   []string `json:"scopes_supported"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&meta); err != nil {
		t.Fatalf("decode discovery metadata: %v", err)
	}
	origin := s.Config.Origin
	if meta.Issuer != origin ||
		meta.AuthorizationEndpoint != origin+"/oauth/authorize" ||
		meta.TokenEndpoint != origin+"/oauth/token" ||
		meta.RevocationEndpoint != origin+"/oauth/revoke" {
		t.Fatalf("unexpected OAuth discovery endpoints: %+v (origin=%q)", meta, origin)
	}
	if !slices.Contains(meta.ResponseTypesSupported, "code") ||
		!slices.Contains(meta.GrantTypesSupported, "authorization_code") ||
		!slices.Contains(meta.GrantTypesSupported, "refresh_token") ||
		!slices.Contains(meta.CodeChallengeMethodsSupported, "S256") ||
		!slices.Contains(meta.TokenEndpointAuthMethodsSupported, "client_secret_basic") ||
		!slices.Contains(meta.ScopesSupported, "destiny") {
		t.Fatalf("incomplete OAuth discovery capabilities: %+v", meta)
	}
}
