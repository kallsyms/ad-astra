package accountservice

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	oauth "github.com/go-oauth2/oauth2/v4"
	"github.com/kallsyms/ad-astra/v2/internal/identity"
	"github.com/kallsyms/ad-astra/v2/internal/securetoken"
	"golang.org/x/oauth2"
)

func testService(t *testing.T) (*Server, *httptest.Server) {
	t.Helper()
	store, e := Open(authTestPath(t), []byte(strings.Repeat("k", 32)))
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { store.SQL.Close() })
	s, e := New(store, Config{Origin: "http://127.0.0.1:8090", Consumers: []Consumer{{ID: "live", Name: "Live", Secret: strings.Repeat("l", 32), RedirectURI: "http://127.0.0.1:8080/callback", APIURL: "http://127.0.0.1:8080"}, {ID: "sandbox", Name: "Sandbox", Secret: strings.Repeat("s", 32), RedirectURI: "http://127.0.0.1:8081/callback", APIURL: "http://127.0.0.1:8081"}}})
	if e != nil {
		t.Fatal(e)
	}
	ts := httptest.NewServer(s)
	t.Cleanup(ts.Close)
	return s, ts
}

func TestStatelessRoutesDoNotCreateBrowserSessions(t *testing.T) {
	s, _ := testService(t)
	for _, request := range []struct{ method, path string }{
		{"GET", "/docs/openapi.json"}, {"GET", "/.well-known/oauth-authorization-server"},
		{"POST", "/internal/introspect"}, {"POST", "/internal/import"},
		{"POST", "/oauth/token"}, {"POST", "/oauth/revoke"},
		{"GET", "/assets/missing.js"}, {"GET", "/unknown"},
	} {
		w := httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest(request.method, request.path, nil))
		if len(w.Result().Cookies()) != 0 {
			t.Fatalf("stateless %s created cookies", request.path)
		}
	}
	var count int
	if err := s.Store.row(context.Background(), `SELECT count(*) FROM aa_sessions`).Scan(&count); err != nil || count != 0 {
		t.Fatal("stateless requests persisted sessions", count, err)
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest("GET", "/account", nil))
	if len(w.Result().Cookies()) == 0 {
		t.Fatal("browser flow lost its CSRF session")
	}
	if err := s.Store.row(context.Background(), `SELECT count(*) FROM aa_sessions`).Scan(&count); err != nil || count != 1 {
		t.Fatal(count, err)
	}
}
func addUser(t *testing.T, s *Server, id string) {
	t.Helper()
	_, e := s.Store.exec(context.Background(), `INSERT INTO aa_users(id,username,password_hash,created_at) VALUES(?,?,?,?)`, id, id, string(dummyHash), time.Now().Unix())
	if e != nil {
		t.Fatal(e)
	}
}
func grantCode(t *testing.T, s *Server, uid string) (string, string) {
	t.Helper()
	verifier := securetoken.New()
	h := sha256.Sum256([]byte(verifier))
	c := s.Config.Consumers[0]
	ti, e := s.Manager.GenerateAuthToken(context.Background(), oauth.Code, &oauth.TokenGenerateRequest{ClientID: c.ID, UserID: uid, RedirectURI: c.RedirectURI, Scope: "destiny", CodeChallenge: base64.RawURLEncoding.EncodeToString(h[:]), CodeChallengeMethod: oauth.CodeChallengeS256})
	if e != nil {
		t.Fatal(e)
	}
	return ti.GetCode(), verifier
}
func tokenRequest(t *testing.T, ts *httptest.Server, c Consumer, values url.Values) (int, map[string]any) {
	t.Helper()
	r, _ := http.NewRequest("POST", ts.URL+"/oauth/token", strings.NewReader(values.Encode()))
	r.SetBasicAuth(url.QueryEscape(c.ID), url.QueryEscape(c.Secret))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, e := http.DefaultClient.Do(r)
	if e != nil {
		t.Fatal(e)
	}
	defer resp.Body.Close()
	var out map[string]any
	if e = json.NewDecoder(resp.Body).Decode(&out); e != nil {
		t.Fatal(e)
	}
	return resp.StatusCode, out
}
func TestOAuthCodePKCERefreshIsolationAndRevocation(t *testing.T) {
	s, ts := testService(t)
	addUser(t, s, "alice")
	if e := s.Store.link(context.Background(), "alice", "rpcn", "issuer", "42", "Alice", ""); e != nil {
		t.Fatal(e)
	}
	code, verifier := grantCode(t, s, "alice")
	c := s.Config.Consumers[0]
	form := url.Values{"grant_type": {"authorization_code"}, "code": {code}, "redirect_uri": {c.RedirectURI}, "code_verifier": {securetoken.New()}}
	if status, _ := tokenRequest(t, ts, c, form); status != 400 {
		t.Fatal("accepted bad PKCE", status)
	}
	form.Set("code_verifier", verifier)
	status, tokens := tokenRequest(t, ts, c, form)
	if status != 200 {
		t.Fatal(status, tokens)
	}
	if status, _ = tokenRequest(t, ts, c, form); status == 200 {
		t.Fatal("authorization code replay")
	}
	access := tokens["access_token"].(string)
	refresh := tokens["refresh_token"].(string)
	client := identity.Client{URL: ts.URL, ID: c.ID, Secret: c.Secret}
	p, e := client.Authenticate(context.Background(), access)
	if e != nil || p.Subject != "alice" || len(p.RPCN) != 1 {
		t.Fatal(p, e)
	}
	client.ID = "sandbox"
	client.Secret = s.Config.Consumers[1].Secret
	if _, e = client.Authenticate(context.Background(), access); e == nil {
		t.Fatal("cross-environment access token accepted")
	}
	form = url.Values{"grant_type": {"refresh_token"}, "refresh_token": {refresh}}
	if status, _ = tokenRequest(t, ts, s.Config.Consumers[1], form); status == 200 {
		t.Fatal("cross-environment refresh accepted")
	}
	status, next := tokenRequest(t, ts, c, form)
	if status != 200 {
		t.Fatal(status, next)
	}
	if status, _ = tokenRequest(t, ts, c, form); status == 200 {
		t.Fatal("refresh replay")
	}
	if _, e = s.Manager.LoadAccessToken(context.Background(), access); e == nil {
		t.Fatal("old access not revoked")
	}
	r, _ := http.NewRequest("POST", ts.URL+"/oauth/revoke", strings.NewReader(url.Values{"token": {next["refresh_token"].(string)}}.Encode()))
	r.SetBasicAuth(url.QueryEscape(c.ID), url.QueryEscape(c.Secret))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, e := http.DefaultClient.Do(r)
	if e != nil {
		t.Fatal(e)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatal(resp.StatusCode)
	}
	if _, e = s.Manager.LoadAccessToken(context.Background(), next["access_token"].(string)); e == nil {
		t.Fatal("revocation left access token valid")
	}
}
func TestConcurrentCodeRedemption(t *testing.T) {
	s, ts := testService(t)
	addUser(t, s, "alice")
	code, verifier := grantCode(t, s, "alice")
	c := s.Config.Consumers[0]
	v := url.Values{"grant_type": {"authorization_code"}, "code": {code}, "redirect_uri": {c.RedirectURI}, "code_verifier": {verifier}}
	var wg sync.WaitGroup
	statuses := make(chan int, 8)
	for range 8 {
		wg.Go(func() { status, _ := tokenRequest(t, ts, c, v); statuses <- status })
	}
	wg.Wait()
	close(statuses)
	success := 0
	for status := range statuses {
		if status == 200 {
			success++
		}
	}
	if success != 1 {
		t.Fatalf("code redeemed %d times", success)
	}
}
func TestLinkOwnershipAndEncryptedStorage(t *testing.T) {
	s, _ := testService(t)
	addUser(t, s, "alice")
	addUser(t, s, "bob")
	ctx := context.Background()
	if e := s.Store.link(ctx, "alice", "rpcn", "key", "42", "Display", ""); e != nil {
		t.Fatal(e)
	}
	if e := s.Store.link(ctx, "bob", "rpcn", "key", "42", "Renamed", ""); e == nil {
		t.Fatal("stolen RPCN identity")
	}
	token, e := s.issueForUI(ctx, "alice", s.Config.Consumers[0])
	if e != nil {
		t.Fatal(e)
	}
	var stored string
	if e = s.Store.row(ctx, `SELECT data FROM aa_tokens WHERE access=?`, digest(token)).Scan(&stored); e != nil {
		t.Fatal(e)
	}
	if strings.Contains(stored, token) {
		t.Fatal("plaintext bearer persisted")
	}
	_, e = s.Manager.LoadAccessToken(ctx, token)
	if e != nil {
		t.Fatal(e)
	}
}

var csrfPattern = regexp.MustCompile(`name="csrf" value="([^"]+)"`)

func browser(t *testing.T, ts *httptest.Server) (*http.Client, string) {
	t.Helper()
	jar, _ := cookiejar.New(nil)
	c := &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, e := c.Get(ts.URL + "/")
	if e != nil {
		t.Fatal(e)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	m := csrfPattern.FindSubmatch(b)
	if len(m) != 2 {
		t.Fatal("no CSRF field")
	}
	return c, string(m[1])
}
func registerBrowser(t *testing.T, ts *httptest.Server, name string) (*http.Client, string) {
	t.Helper()
	c, csrf := browser(t, ts)
	resp, e := c.PostForm(ts.URL+"/register", url.Values{"csrf": {csrf}, "username": {name}, "password": {"a long test password"}})
	if e != nil {
		t.Fatal(e)
	}
	resp.Body.Close()
	if resp.StatusCode != 303 {
		t.Fatal("register", resp.StatusCode)
	}
	resp, e = c.Get(ts.URL + "/account")
	if e != nil {
		t.Fatal(e)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	m := csrfPattern.FindSubmatch(b)
	if len(m) != 2 {
		t.Fatal("no session CSRF")
	}
	return c, string(m[1])
}
func TestWebCSRFLoginAndOAuthConsent(t *testing.T) {
	s, ts := testService(t)
	c, csrf := registerBrowser(t, ts, "alice")
	resp, e := c.PostForm(ts.URL+"/logout", url.Values{"csrf": {"wrong"}})
	if e != nil {
		t.Fatal(e)
	}
	resp.Body.Close()
	if resp.StatusCode != 403 {
		t.Fatal("CSRF accepted")
	}
	consumer := s.Config.Consumers[0]
	v := url.Values{"client_id": {consumer.ID}, "redirect_uri": {consumer.RedirectURI}, "response_type": {"code"}, "scope": {"destiny"}, "state": {"request-state"}, "code_challenge": {strings.Repeat("a", 43)}, "code_challenge_method": {"S256"}, "csrf": {csrf}, "approve": {"yes"}}
	resp, e = c.PostForm(ts.URL+"/oauth/authorize", v)
	if e != nil {
		t.Fatal(e)
	}
	resp.Body.Close()
	if resp.StatusCode != 302 {
		t.Fatal("consent", resp.StatusCode)
	}
	u, _ := url.Parse(resp.Header.Get("Location"))
	if u.Query().Get("code") == "" || u.Query().Get("state") != "request-state" {
		t.Fatal("bad authorization redirect")
	}
	v.Set("redirect_uri", consumer.RedirectURI+"/attacker")
	resp, e = c.PostForm(ts.URL+"/oauth/authorize", v)
	if e != nil {
		t.Fatal(e)
	}
	resp.Body.Close()
	if resp.StatusCode != 400 {
		t.Fatal("non-exact redirect accepted")
	}
}
func TestBungiePublicExchangeOwnershipAndState(t *testing.T) {
	s, ts := testService(t)
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			r.ParseForm()
			if r.Form.Get("client_id") != "54896" || r.Form.Get("client_secret") != "" || r.Form.Get("scope") != "" || r.Form.Get("code") != "real-code" {
				t.Error("invalid public token exchange")
			}
			send(w, 200, map[string]any{"access_token": "provider-token", "token_type": "Bearer", "expires_in": 3600, "membership_id": "99"})
		case "/Platform/User/GetMembershipsForCurrentUser/":
			if r.Header.Get("Authorization") != "Bearer provider-token" {
				t.Error("missing provider authorization")
			}
			send(w, 200, map[string]any{"ErrorCode": 1, "Response": map[string]any{"bungieNetUser": map[string]string{"membershipId": "99", "displayName": "BungieAlice"}, "destinyMemberships": []map[string]any{{"membershipType": 1, "membershipId": "real-member"}}}})
		default:
			http.NotFound(w, r)
		}
	}))
	defer provider.Close()
	s.Config.BungieBaseURL = provider.URL
	s.Config.BungieAPIKey = "fake-api-key"
	s.Bungie.Endpoint = oauth2.Endpoint{AuthURL: provider.URL + "/authorize", TokenURL: provider.URL + "/token", AuthStyle: oauth2.AuthStyleInParams}
	c, csrf := registerBrowser(t, ts, "alice")
	resp, e := c.PostForm(ts.URL+"/links/bungie", url.Values{"csrf": {csrf}})
	if e != nil {
		t.Fatal(e)
	}
	resp.Body.Close()
	u, _ := url.Parse(resp.Header.Get("Location"))
	state := u.Query().Get("state")
	if state == "" || u.Query().Has("scope") {
		t.Fatal("bad Bungie authorize URL")
	}
	callback := ts.URL + "/oauth/bungie/callback?state=" + url.QueryEscape(state) + "&code=real-code"
	other, _ := browser(t, ts)
	resp, e = other.Get(callback)
	if e != nil {
		t.Fatal(e)
	}
	resp.Body.Close()
	if resp.StatusCode != 401 {
		t.Fatal("unbound callback accepted")
	}
	resp, e = c.Get(callback)
	if e != nil {
		t.Fatal(e)
	}
	resp.Body.Close()
	if resp.StatusCode != 303 {
		t.Fatal("callback", resp.StatusCode)
	}
	resp, e = c.Get(callback)
	if e != nil {
		t.Fatal(e)
	}
	resp.Body.Close()
	if resp.StatusCode != 400 {
		t.Fatal("state replay")
	}
	var uid string
	s.Store.row(context.Background(), `SELECT id FROM aa_users WHERE username='alice'`).Scan(&uid)
	if _, e = s.fetchSnapshot(context.Background(), uid, importRequest{MembershipType: 1, MembershipID: "someone-else", CharacterID: "char"}); e == nil {
		t.Fatal("foreign Bungie membership accepted")
	}
}

func authTestPath(t *testing.T) string {
	t.Helper()
	dsn := os.Getenv("D1_TEST_POSTGRES")
	if dsn == "" {
		return filepath.Join(t.TempDir(), "auth.sqlite")
	}
	u, e := url.Parse(dsn)
	if e != nil {
		t.Fatal(e)
	}
	name := "auth_" + digest(t.Name() + securetoken.New())[:24]
	admin, e := sql.Open("pgx", dsn)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = admin.Exec("CREATE SCHEMA " + name); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { admin.Exec("DROP SCHEMA " + name + " CASCADE"); admin.Close() })
	q := u.Query()
	q.Set("search_path", name)
	u.RawQuery = q.Encode()
	return u.String()
}

func TestTrustedProxyAddress(t *testing.T) {
	s, _ := testService(t)
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "192.0.2.1:1234"
	r.Header.Set("X-Real-IP", "198.51.100.20")
	if s.clientIP(r) != "192.0.2.1" {
		t.Fatal("trusted an unconfigured header")
	}
	s.Config.TrustedProxies = []netip.Prefix{netip.MustParsePrefix("192.0.2.0/24")}
	if s.clientIP(r) != "198.51.100.20" {
		t.Fatal("ignored trusted proxy")
	}
}

func TestOAuthBasicEscapedCredentials(t *testing.T) {
	s, ts := testService(t)
	s.Config.Consumers[0].Secret = "a-long-confidential-secret+with/special:characters"
	addUser(t, s, "alice")
	code, verifier := grantCode(t, s, "alice")
	c := s.Config.Consumers[0]
	status, body := tokenRequest(t, ts, c, url.Values{"grant_type": {"authorization_code"}, "code": {code}, "redirect_uri": {c.RedirectURI}, "code_verifier": {verifier}})
	if status != 200 {
		t.Fatal(status, body)
	}
}
