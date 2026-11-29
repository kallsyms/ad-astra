package accountservice

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/alexedwards/scs/v2"
	oauth "github.com/go-oauth2/oauth2/v4"
	"github.com/go-oauth2/oauth2/v4/manage"
	"github.com/go-oauth2/oauth2/v4/models"
	osrv "github.com/go-oauth2/oauth2/v4/server"
	"github.com/kallsyms/ad-astra/v2/internal/identity"
	"github.com/kallsyms/ad-astra/v2/internal/observability"
	"github.com/kallsyms/ad-astra/v2/internal/rpcnauth"
	"github.com/kallsyms/ad-astra/v2/internal/securetoken"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/oauth2"
)

type Consumer struct {
	ID          string `json:"id"`
	Secret      string `json:"secret"`
	RedirectURI string `json:"redirect_uri"`
	APIURL      string `json:"api_url"`
	Name        string `json:"name"`
}
type Config struct {
	Metrics            *observability.Metrics
	TrustedProxies     []netip.Prefix
	Origin             string
	BungieClientID     string
	BungieAPIKey       string
	BungieBaseURL      string
	BungieAuthorizeURL string
	BungieTokenURL     string
	Consumers          []Consumer
	RPCN               *rpcnauth.Verifier
	HTTP               *http.Client
}
type Server struct {
	Store    *Store
	Config   Config
	Sessions *scs.SessionManager
	Manager  *manage.Manager
	OAuth    *osrv.Server
	Bungie   *oauth2.Config
	HTTP     *http.Client
	handler  http.Handler

	inventoryMu    sync.Mutex
	inventorySlots map[inventorySlotKey]*inventoryTokenSlot
}

func (s *Server) GetByID(ctx context.Context, id string) (oauth.ClientInfo, error) {
	for _, c := range s.Config.Consumers {
		if c.ID == id {
			return &models.Client{ID: c.ID, Secret: c.Secret, Domain: c.RedirectURI}, nil
		}
	}
	return nil, errors.New("unregistered client")
}
func (s *Server) consumer(id string) (Consumer, bool) {
	for _, c := range s.Config.Consumers {
		if c.ID == id {
			return c, true
		}
	}
	return Consumer{}, false
}

type generator struct{}

func (generator) Token(ctx context.Context, d *oauth.GenerateBasic, refresh bool) (string, string, error) {
	a := securetoken.New()
	r := ""
	if refresh {
		r = securetoken.New()
	}
	return a, r, nil
}

type codeGenerator struct{}

func (codeGenerator) Token(context.Context, *oauth.GenerateBasic) (string, error) {
	return securetoken.New(), nil
}
func New(store *Store, cfg Config) (*Server, error) {
	cfg.Origin = strings.TrimRight(cfg.Origin, "/")
	if e := identity.ValidateServiceURL(cfg.Origin); e != nil {
		return nil, e
	}
	seen := map[string]bool{}
	for _, c := range cfg.Consumers {
		if seen[c.ID] {
			return nil, errors.New("duplicate consumer")
		}
		seen[c.ID] = true
		if e := identity.ValidateClientCredentials(c.ID, c.Secret); e != nil {
			return nil, e
		}
		if e := identity.ValidateServiceURL(c.APIURL); e != nil {
			return nil, e
		}
		u, e := url.Parse(c.RedirectURI)
		if e != nil || u.Fragment != "" || u.RawQuery != "" {
			return nil, errors.New("invalid consumer redirect URI")
		}
		if e := identity.ValidateServiceURL(c.RedirectURI); e != nil {
			return nil, e
		}
	}
	if cfg.BungieClientID == "" {
		cfg.BungieClientID = "54896"
	}
	if cfg.BungieBaseURL == "" {
		cfg.BungieBaseURL = "https://www.bungie.net"
	}
	if cfg.BungieAuthorizeURL == "" {
		cfg.BungieAuthorizeURL = "https://www.bungie.net/en/OAuth/Authorize"
	}
	if cfg.BungieTokenURL == "" {
		cfg.BungieTokenURL = "https://www.bungie.net/platform/app/oauth/token/"
	}
	h := cfg.HTTP
	if h == nil {
		h = &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	}
	h = cfg.Metrics.Client(h, "providers_and_game")
	s := &Server{Store: store, Config: cfg, HTTP: h}
	s.Sessions = scs.New()
	s.Sessions.Store = store
	s.Sessions.HashTokenInStore = true
	s.Sessions.Cookie.Name = "ad_astra_session"
	s.Sessions.Cookie.Secure = strings.HasPrefix(cfg.Origin, "https://")
	if s.Sessions.Cookie.Secure {
		s.Sessions.Cookie.Name = "__Host-ad_astra_session"
	}
	s.Sessions.Cookie.SameSite = http.SameSiteLaxMode
	s.Sessions.Lifetime = 24 * time.Hour
	s.Sessions.IdleTimeout = 2 * time.Hour
	s.Bungie = &oauth2.Config{ClientID: cfg.BungieClientID, RedirectURL: cfg.Origin + "/oauth/bungie/callback", Endpoint: oauth2.Endpoint{AuthURL: cfg.BungieAuthorizeURL, TokenURL: cfg.BungieTokenURL, AuthStyle: oauth2.AuthStyleInParams}}
	m := manage.NewDefaultManager()
	m.MapClientStorage(s)
	m.MapTokenStorage(store)
	m.MapAccessGenerate(generator{})
	m.MapAuthorizeGenerate(codeGenerator{})
	m.SetAuthorizeCodeExp(5 * time.Minute)
	m.SetValidateURIHandler(func(base, redirect string) error {
		if base != redirect {
			return errors.New("redirect_uri must exactly match registration")
		}
		return nil
	})
	m.SetAuthorizeCodeTokenCfg(&manage.Config{AccessTokenExp: 15 * time.Minute, RefreshTokenExp: 24 * time.Hour, IsGenerateRefresh: true})
	m.SetRefreshTokenCfg(&manage.RefreshingConfig{AccessTokenExp: 15 * time.Minute, RefreshTokenExp: 24 * time.Hour, IsGenerateRefresh: true, IsRemoveAccess: true, IsRemoveRefreshing: true})
	s.Manager = m
	oc := osrv.NewConfig()
	oc.AllowedResponseTypes = []oauth.ResponseType{oauth.Code}
	oc.AllowedGrantTypes = []oauth.GrantType{oauth.AuthorizationCode, oauth.Refreshing}
	oc.ForcePKCE = true
	oc.AllowedCodeChallengeMethods = []oauth.CodeChallengeMethod{oauth.CodeChallengeS256}
	s.OAuth = osrv.NewServer(oc, m)
	s.OAuth.SetClientInfoHandler(func(r *http.Request) (string, string, error) {
		id, secret, ok := oauthBasic(r)
		if !ok {
			return "", "", errors.New("invalid client authentication")
		}
		return id, secret, nil
	})
	s.OAuth.SetClientScopeHandler(func(t *oauth.TokenGenerateRequest) (bool, error) { return t.Scope == "destiny", nil })
	s.OAuth.SetRefreshingScopeHandler(func(t *oauth.TokenGenerateRequest, old string) (bool, error) {
		return t.Scope == "" || t.Scope == old, nil
	})
	s.OAuth.SetUserAuthorizationHandler(func(w http.ResponseWriter, r *http.Request) (string, error) {
		uid := s.uid(r)
		if uid == "" {
			return "", errors.New("login required")
		}
		return uid, nil
	})
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.landing)
	mux.HandleFunc("GET /account", s.accountPage)
	mux.HandleFunc("GET /inventory", s.inventoryPage)
	mux.HandleFunc("GET /inventory/api", s.inventoryAPI)
	mux.HandleFunc("POST /inventory/api", s.inventoryAPI)
	mux.Handle("GET /assets/", http.StripPrefix("/assets/", http.FileServer(http.FS(webAssets))))
	mux.HandleFunc("GET /docs/{$}", s.apiDocs)
	mux.HandleFunc("GET /docs/openapi.json", s.apiDocs)
	mux.HandleFunc("GET /downloads/rpcn_link_ticket.py", s.downloadRPCNTicketHelper)
	mux.HandleFunc("POST /register", s.register)
	mux.HandleFunc("POST /login", s.login)
	mux.HandleFunc("POST /logout", s.logout)
	mux.HandleFunc("POST /links/rpcn", s.linkRPCN)
	mux.HandleFunc("POST /links/bungie", s.startBungie)
	mux.HandleFunc("GET /oauth/bungie/callback", s.finishBungie)
	mux.HandleFunc("POST /imports", s.importCharacter)
	mux.HandleFunc("GET /imports/status", s.importStatus)
	mux.HandleFunc("POST /tokens", s.apiToken)
	mux.HandleFunc("POST /tokens/revoke", s.revokeUserTokens)
	mux.HandleFunc("GET /oauth/authorize", s.authorize)
	mux.HandleFunc("POST /oauth/authorize", s.authorize)
	mux.HandleFunc("POST /oauth/token", s.token)
	mux.HandleFunc("POST /oauth/revoke", s.revoke)
	mux.HandleFunc("POST /internal/introspect", s.introspect)
	mux.HandleFunc("POST /internal/import", s.snapshot)
	mux.HandleFunc("GET /.well-known/oauth-authorization-server", s.discovery)
	browser := s.Sessions.LoadAndSave(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			if r.Header.Get("Origin") != "" && r.Header.Get("Origin") != cfg.Origin {
				http.Error(w, "invalid origin", http.StatusForbidden)
				return
			}
			csrf := s.Sessions.GetString(r.Context(), "csrf")
			if csrf == "" || r.ParseForm() != nil || subtle.ConstantTimeCompare([]byte(r.FormValue("csrf")), []byte(csrf)) != 1 {
				http.Error(w, "invalid CSRF token", http.StatusForbidden)
				return
			}
		}
		mux.ServeHTTP(w, r)
	}))
	s.handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin")
		formTargets := "'self' " + s.Config.BungieAuthorizeURL
		for _, c := range s.Config.Consumers {
			formTargets += " " + c.RedirectURI
		}
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' https://www.bungie.net; object-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action "+formTargets)
		r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
		if browserSessionRoute(r.URL.Path) {
			browser.ServeHTTP(w, r)
		} else {
			mux.ServeHTTP(w, r)
		}
	})
	return s, nil
}

// Only browser flows need cookies and CSRF state. Machine authentication,
// discovery and static resources must not create persistent sessions.
func browserSessionRoute(path string) bool {
	switch path {
	case "/", "/account", "/inventory", "/inventory/api", "/register", "/login", "/logout", "/links/rpcn", "/links/bungie", "/oauth/bungie/callback", "/imports", "/imports/status", "/tokens", "/tokens/revoke", "/oauth/authorize":
		return true
	default:
		return false
	}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) { s.handler.ServeHTTP(w, r) }
func (s *Server) uid(r *http.Request) string                       { return s.Sessions.GetString(r.Context(), "uid") }
func (s *Server) ensureCSRF(ctx context.Context) string {
	if token := s.Sessions.GetString(ctx, "csrf"); token != "" {
		return token
	}
	token := securetoken.New()
	s.Sessions.Put(ctx, "csrf", token)
	return token
}
func (s *Server) ensureRPCNLinkChallenge(ctx context.Context) string {
	if token := s.Sessions.GetString(ctx, "rpcn_link_challenge"); token != "" {
		return token
	}
	token := securetoken.New()
	s.Sessions.Put(ctx, "rpcn_link_challenge", token)
	return token
}
func (s *Server) require(w http.ResponseWriter, r *http.Request) string {
	u := s.uid(r)
	if u == "" {
		http.Error(w, "sign in first", http.StatusUnauthorized)
	}
	return u
}
func send(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
func (s *Server) notice(w http.ResponseWriter, r *http.Request, msg string) {
	s.Sessions.Put(r.Context(), "notice", msg)
	http.Redirect(w, r, "/account", http.StatusSeeOther)
}

var usernamePattern = regexp.MustCompile(`^[a-z0-9_][a-z0-9_.-]{2,31}$`)
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("nonexistent-account-password"), bcrypt.DefaultCost)

func (s *Server) passwordRequest(w http.ResponseWriter, r *http.Request) (string, string, bool) {
	host := s.clientIP(r)
	name := strings.ToLower(strings.TrimSpace(r.FormValue("username")))
	if !s.Store.allow(r.Context(), "ip:"+host) || !s.Store.allow(r.Context(), "ipuser:"+host+":"+name) {
		http.Error(w, "try again in a few minutes", http.StatusTooManyRequests)
		return "", "", false
	}
	pass := r.FormValue("password")
	if !usernamePattern.MatchString(name) || len(pass) < 12 || len(pass) > 72 {
		http.Error(w, "use a 3–32 character username and a 12–72 byte password", http.StatusBadRequest)
		return "", "", false
	}
	return name, pass, true
}
func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	name, pass, ok := s.passwordRequest(w, r)
	if !ok {
		return
	}
	hash, e := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	if e != nil {
		http.Error(w, "password processing failed", http.StatusInternalServerError)
		return
	}
	uid := securetoken.New()
	res, e := s.Store.exec(r.Context(), `INSERT INTO aa_users(id,username,password_hash,created_at) VALUES(?,?,?,?) ON CONFLICT(username) DO NOTHING`, uid, name, string(hash), time.Now().Unix())
	if e != nil {
		slog.ErrorContext(r.Context(), "register user failed", "err", e)
		http.Error(w, "registration unavailable", http.StatusInternalServerError)
		return
	}
	affected, e := res.RowsAffected()
	if e != nil {
		slog.ErrorContext(r.Context(), "register user rows affected failed", "err", e)
		http.Error(w, "registration unavailable", http.StatusInternalServerError)
		return
	}
	if affected == 0 {
		http.Error(w, "username unavailable", http.StatusConflict)
		return
	}
	s.signIn(w, r, uid, "/account")
}
func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	result := "rejected"
	defer func() { s.Config.Metrics.Auth("password", result) }()
	name, pass, ok := s.passwordRequest(w, r)
	if !ok {
		return
	}
	var uid, hash string
	e := s.Store.row(r.Context(), `SELECT id,password_hash FROM aa_users WHERE username=?`, name).Scan(&uid, &hash)
	if e != nil {
		hash = string(dummyHash)
	}
	valid := bcrypt.CompareHashAndPassword([]byte(hash), []byte(pass)) == nil
	if e != nil || !valid {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}
	result = "success"
	s.signIn(w, r, uid, "/inventory")
}
func (s *Server) signIn(w http.ResponseWriter, r *http.Request, uid, destination string) {
	if e := s.Sessions.RenewToken(r.Context()); e != nil {
		http.Error(w, "session unavailable", http.StatusInternalServerError)
		return
	}
	s.Sessions.Put(r.Context(), "uid", uid)
	s.Sessions.Put(r.Context(), "csrf", securetoken.New())
	s.Sessions.Put(r.Context(), "rpcn_link_challenge", securetoken.New())
	if target := s.Sessions.PopString(r.Context(), "return_to"); strings.HasPrefix(target, "/oauth/authorize?") {
		http.Redirect(w, r, target, http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, destination, http.StatusSeeOther)
}
func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if e := s.Sessions.Destroy(r.Context()); e != nil {
		http.Error(w, "session unavailable", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
func (s *Server) linkRPCN(w http.ResponseWriter, r *http.Request) {
	uid := s.require(w, r)
	if uid == "" {
		return
	}
	if s.Config.RPCN == nil {
		http.Error(w, "RPCN verification is not configured", http.StatusServiceUnavailable)
		return
	}
	ticket, e := base64.StdEncoding.DecodeString(strings.TrimSpace(r.FormValue("ticket")))
	if e != nil {
		http.Error(w, "ticket must be base64", http.StatusBadRequest)
		return
	}
	id, e := s.Config.RPCN.Verify(ticket, time.Now())
	linkChallenge := s.Sessions.GetString(r.Context(), "rpcn_link_challenge")
	if e == nil {
		if linkChallenge == "" || subtle.ConstantTimeCompare(id.Cookie, []byte("ad-astra:link:"+linkChallenge)) != 1 {
			e = fmt.Errorf("ticket is not bound to this account-linking session")
		}
	}
	result := "success"
	if e != nil {
		result = "rejected"
	}
	s.Config.Metrics.Auth("rpcn_link", result)
	if e != nil {
		http.Error(w, "RPCN signature, service or expiry check failed", http.StatusUnauthorized)
		return
	}
	if e = s.Store.link(r.Context(), uid, "rpcn", id.Issuer, id.UserID, id.OnlineID, ""); e != nil {
		http.Error(w, "RPCN account is already linked or could not be saved", http.StatusConflict)
		return
	}
	s.Sessions.Put(r.Context(), "rpcn_link_challenge", securetoken.New())
	s.notice(w, r, "RPCN account linked: "+id.OnlineID)
}
func (s *Server) links(ctx context.Context, uid string) ([]identity.RPCNLink, error) {
	rows, e := s.Store.SQL.QueryxContext(ctx, s.Store.SQL.Rebind(`SELECT issuer,external_id,display_name FROM aa_links WHERE user_id=? AND provider='rpcn' ORDER BY issuer,external_id`), uid)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []identity.RPCNLink{}
	for rows.Next() {
		var l identity.RPCNLink
		if e = rows.Scan(&l.Issuer, &l.UserID, &l.OnlineID); e != nil {
			return nil, e
		}
		out = append(out, l)
	}
	return out, rows.Err()
}
func (s *Server) principal(ctx context.Context, token, client string) (identity.Principal, error) {
	t, e := s.Manager.LoadAccessToken(ctx, token)
	if e != nil || t == nil || t.GetClientID() != client || t.GetScope() != "destiny" {
		return identity.Principal{}, errors.New("invalid access token")
	}
	links, e := s.links(ctx, t.GetUserID())
	return identity.Principal{Active: e == nil, Subject: t.GetUserID(), ClientID: client, Scope: t.GetScope(), Expires: t.GetAccessCreateAt().Add(t.GetAccessExpiresIn()).Unix(), RPCN: links}, e
}
func (s *Server) service(w http.ResponseWriter, r *http.Request) (Consumer, bool) {
	id, secret, ok := r.BasicAuth()
	if strings.HasPrefix(r.URL.Path, "/oauth/") {
		id, secret, ok = oauthBasic(r)
	}
	c, found := s.consumer(id)
	if !ok || !found || subtle.ConstantTimeCompare([]byte(secret), []byte(c.Secret)) != 1 {
		w.Header().Set("WWW-Authenticate", `Basic realm="Ad Astra"`)
		send(w, 401, map[string]string{"error": "invalid_client"})
		return c, false
	}
	return c, true
}
func (s *Server) introspect(w http.ResponseWriter, r *http.Request) {
	c, ok := s.service(w, r)
	if !ok {
		return
	}
	var body struct {
		Token string `json:"token"`
	}
	if json.NewDecoder(r.Body).Decode(&body) != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	p, e := s.principal(r.Context(), body.Token, c.ID)
	result := "success"
	if e != nil || !p.Active {
		result = "rejected"
	}
	s.Config.Metrics.Auth("introspection", result)
	if e != nil {
		send(w, 200, identity.Principal{Active: false})
		return
	}
	send(w, 200, p)
}

// Buffer the token response until the database transaction commits. The library
// does separate read/remove/create calls, so the transaction also prevents two
// replicas redeeming one code or refresh token concurrently.
func (s *Server) token(w http.ResponseWriter, r *http.Request) {
	result := "rejected"
	defer func() { s.Config.Metrics.Auth("oauth_exchange", result) }()
	if _, ok := s.service(w, r); !ok {
		return
	}
	var buf responseBuffer
	e := s.Store.atomic(r.Context(), func(ctx context.Context) error {
		buf = responseBuffer{}
		if r.FormValue("grant_type") == "refresh_token" {
			t, e := s.Manager.LoadRefreshToken(ctx, r.FormValue("refresh_token"))
			client, _, _ := oauthBasic(r)
			if e != nil || t.GetClientID() != client {
				return errors.New("invalid refresh audience")
			}
		}
		if e := s.OAuth.HandleTokenRequest(&buf, r.WithContext(ctx)); e != nil {
			return e
		}
		if buf.status >= 400 {
			return errors.New("token request rejected")
		}
		return nil
	})
	if e != nil {
		send(w, 400, map[string]string{"error": "invalid_grant"})
		return
	}
	result = "success"
	buf.copy(w)
}

type responseBuffer struct {
	bytes.Buffer
	header http.Header
	status int
}

func (b *responseBuffer) Header() http.Header {
	if b.header == nil {
		b.header = make(http.Header)
	}
	return b.header
}
func (b *responseBuffer) WriteHeader(n int) { b.status = n }
func (b *responseBuffer) copy(w http.ResponseWriter) {
	for k, v := range b.header {
		w.Header()[k] = v
	}
	if b.status != 0 {
		w.WriteHeader(b.status)
	}
	w.Write(b.Bytes())
}
func (s *Server) revoke(w http.ResponseWriter, r *http.Request) {
	c, ok := s.service(w, r)
	if !ok {
		return
	}
	if r.ParseForm() != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	token := r.FormValue("token")
	e := s.Store.atomic(r.Context(), func(ctx context.Context) error {
		t, e := s.Store.GetByAccess(ctx, token)
		if e != nil {
			return e
		}
		if t == nil {
			t, e = s.Store.GetByRefresh(ctx, token)
		}
		if e != nil {
			return e
		}
		if t == nil || t.GetClientID() != c.ID {
			return nil
		}
		return s.Store.RemoveByAccess(ctx, t.GetAccess())
	})
	if e != nil {
		http.Error(w, "revocation unavailable", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}
func (s *Server) authorize(w http.ResponseWriter, r *http.Request) {
	if r.ParseForm() != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	c, ok := s.consumer(r.FormValue("client_id"))
	if !ok || r.FormValue("redirect_uri") != c.RedirectURI || r.FormValue("response_type") != "code" || r.FormValue("scope") != "destiny" || r.FormValue("state") == "" || len(r.FormValue("state")) > 512 || len(r.URL.RawQuery) > 4096 || r.FormValue("code_challenge_method") != "S256" || len(r.FormValue("code_challenge")) != 43 {
		http.Error(w, "invalid OAuth request", http.StatusBadRequest)
		return
	}
	if s.uid(r) == "" {
		if r.Method != "GET" {
			http.Error(w, "sign in first", http.StatusUnauthorized)
			return
		}
		s.Sessions.Put(r.Context(), "return_to", r.URL.RequestURI())
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	if r.Method == "GET" {
		fields := url.Values{}
		query := r.URL.Query()
		for _, name := range []string{"client_id", "redirect_uri", "response_type", "scope", "state", "code_challenge", "code_challenge_method", "nonce"} {
			if query.Has(name) {
				fields.Set(name, query.Get(name))
			}
		}
		data := map[string]any{"CSRF": s.ensureCSRF(r.Context()), "Client": c.Name, "Fields": fields}
		consentTemplate.Execute(w, data)
		return
	}
	if r.FormValue("approve") != "yes" {
		http.Error(w, "authorization declined", http.StatusForbidden)
		return
	}
	if e := s.OAuth.HandleAuthorizeRequest(w, r); e != nil {
		http.Error(w, "authorization failed", http.StatusBadRequest)
	}
}
func (s *Server) discovery(w http.ResponseWriter, r *http.Request) {
	o := s.Config.Origin
	send(w, 200, map[string]any{"issuer": o, "authorization_endpoint": o + "/oauth/authorize", "token_endpoint": o + "/oauth/token", "revocation_endpoint": o + "/oauth/revoke", "response_types_supported": []string{"code"}, "grant_types_supported": []string{"authorization_code", "refresh_token"}, "code_challenge_methods_supported": []string{"S256"}, "token_endpoint_auth_methods_supported": []string{"client_secret_basic"}, "scopes_supported": []string{"destiny"}})
}
func (s *Server) issueForUI(ctx context.Context, uid string, c Consumer) (string, error) {
	verifier := securetoken.New()
	sum := sha256.Sum256([]byte(verifier))
	code, e := s.Manager.GenerateAuthToken(ctx, oauth.Code, &oauth.TokenGenerateRequest{ClientID: c.ID, UserID: uid, RedirectURI: c.RedirectURI, Scope: "destiny", CodeChallenge: base64.RawURLEncoding.EncodeToString(sum[:]), CodeChallengeMethod: oauth.CodeChallengeS256})
	if e != nil {
		return "", e
	}
	var token string
	e = s.Store.atomic(ctx, func(ctx context.Context) error {
		token = ""
		t, e := s.Manager.GenerateAccessToken(ctx, oauth.AuthorizationCode, &oauth.TokenGenerateRequest{ClientID: c.ID, ClientSecret: c.Secret, RedirectURI: c.RedirectURI, Code: code.GetCode(), CodeVerifier: verifier})
		if e == nil {
			token = t.GetAccess()
		}
		return e
	})
	return token, e
}

var consentTemplate = template.Must(template.New("consent").Parse(`<!doctype html><title>Authorize · Ad Astra</title><h1>Authorize {{.Client}}</h1><p>This environment may manage the Destiny account associated with your linked RPCN identity.</p><form method="post"><input type="hidden" name="csrf" value="{{.CSRF}}">{{range $key,$values:=.Fields}}{{range $values}}<input type="hidden" name="{{$key}}" value="{{.}}">{{end}}{{end}}<button name="approve" value="yes">Authorize</button></form><a href="/">Cancel</a>`))

// Ensure imported payload sizes remain bounded even if upstream misbehaves.
func decodeResponse(resp *http.Response, out any) error {
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("upstream HTTP %d", resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 16<<20)).Decode(out)
}

func (s *Server) apiToken(w http.ResponseWriter, r *http.Request) {
	uid := s.require(w, r)
	if uid == "" {
		return
	}
	c, ok := s.consumer(r.FormValue("environment"))
	if !ok {
		http.Error(w, "unknown environment", http.StatusBadRequest)
		return
	}
	token, e := s.issueForUI(r.Context(), uid, c)
	if e != nil {
		http.Error(w, "could not issue token", http.StatusInternalServerError)
		return
	}
	s.notice(w, r, "API token for "+c.Name+" (expires in 15 minutes):\n"+token)
}
func (s *Server) revokeUserTokens(w http.ResponseWriter, r *http.Request) {
	uid := s.require(w, r)
	if uid == "" {
		return
	}
	if e := s.Store.atomic(r.Context(), func(ctx context.Context) error {
		_, e := s.Store.exec(ctx, "DELETE FROM aa_tokens WHERE user_id=?", uid)
		return e
	}); e != nil {
		http.Error(w, "could not revoke tokens", http.StatusInternalServerError)
		return
	}
	s.notice(w, r, "All API tokens and pending authorization codes revoked.")
}

// Trust X-Real-IP only from explicitly configured proxy networks. The proxy
// must overwrite this header; never derive trust from a forwarded address.
func (s *Server) clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	remote, e := netip.ParseAddr(host)
	if e != nil {
		return host
	}
	remote = remote.Unmap()
	for _, prefix := range s.Config.TrustedProxies {
		if prefix.Contains(remote) {
			if client, e := netip.ParseAddr(strings.TrimSpace(r.Header.Get("X-Real-IP"))); e == nil {
				return client.Unmap().String()
			}
		}
	}
	return remote.String()
}

func oauthBasic(r *http.Request) (string, string, bool) {
	id, secret, ok := r.BasicAuth()
	if !ok {
		return "", "", false
	}
	id, e := url.QueryUnescape(id)
	if e != nil {
		return "", "", false
	}
	secret, e = url.QueryUnescape(secret)
	return id, secret, e == nil
}
