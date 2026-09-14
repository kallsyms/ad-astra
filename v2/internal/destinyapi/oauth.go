package destinyapi

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"html/template"
	"net/http"
	"strings"
	"time"

	"golang.org/x/oauth2"
)

func oauthRandom() string {
	b := make([]byte, 32)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}
func (s *Server) oauthConfig() *oauth2.Config {
	return &oauth2.Config{ClientID: s.Identity.ID, ClientSecret: s.Identity.Secret, RedirectURL: strings.TrimRight(s.APIOrigin, "/") + "/AdAstra/Callback/", Scopes: []string{"destiny"}, Endpoint: oauth2.Endpoint{AuthURL: strings.TrimRight(s.Identity.URL, "/") + "/oauth/authorize", TokenURL: strings.TrimRight(s.Identity.URL, "/") + "/oauth/token", AuthStyle: oauth2.AuthStyleInHeader}}
}
func (s *Server) browserAuthorization(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		fail(w, 405, "GET required")
		return
	}
	if s.APIOrigin == "" || s.Identity.URL == "" {
		fail(w, 503, "Browser OAuth is not configured; use the account service UI")
		return
	}
	cfg := s.oauthConfig()
	if r.URL.Path == "/AdAstra/Authorize/" {
		state, cookie, verifier := oauthRandom(), oauthRandom(), oauth2.GenerateVerifier()
		if e := s.Store.SaveAPIAuthorization(r.Context(), state, cookie, verifier); e != nil {
			fail(w, 500, "Authorization unavailable")
			return
		}
		http.SetCookie(w, &http.Cookie{Name: "ad_astra_authorization", Value: cookie, Path: "/AdAstra/", HttpOnly: true, Secure: strings.HasPrefix(s.APIOrigin, "https://"), SameSite: http.SameSiteLaxMode, MaxAge: 600})
		http.Redirect(w, r, cfg.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier)), http.StatusFound)
		return
	}
	cookie, e := r.Cookie("ad_astra_authorization")
	if e != nil {
		fail(w, 400, "Missing authorization session")
		return
	}
	verifier, e := s.Store.ConsumeAPIAuthorization(r.Context(), r.URL.Query().Get("state"), cookie.Value)
	http.SetCookie(w, &http.Cookie{Name: cookie.Name, Path: "/AdAstra/", MaxAge: -1, HttpOnly: true, Secure: strings.HasPrefix(s.APIOrigin, "https://"), SameSite: http.SameSiteLaxMode})
	if e != nil {
		fail(w, 400, "Invalid or expired authorization state")
		return
	}
	if r.URL.Query().Get("error") != "" {
		fail(w, 400, "Authorization was declined")
		return
	}
	ctx := r.Context()
	if s.Identity.HTTP != nil {
		ctx = context.WithValue(ctx, oauth2.HTTPClient, s.Metrics.Client(s.Identity.HTTP, "accounts"))
	} else {
		ctx = context.WithValue(ctx, oauth2.HTTPClient, s.Metrics.Client(&http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, "accounts"))
	}
	token, e := cfg.Exchange(ctx, r.URL.Query().Get("code"), oauth2.VerifierOption(verifier))
	if e != nil {
		fail(w, 400, "Authorization code exchange failed")
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'")
	apiTokenTemplate.Execute(w, token.AccessToken)
}

var apiTokenTemplate = template.Must(template.New("token").Parse(`<!doctype html><title>Ad Astra API access</title><style>body{max-width:720px;margin:64px auto;background:#101923;color:#e8edf2;font:16px/1.6 system-ui}textarea{width:100%;padding:16px;font:inherit}</style><h1>API access authorized</h1><p>Use this OAuth access token in the Authorization: Bearer header. It expires in 15 minutes and applies only to this environment.</p><textarea readonly aria-label="OAuth access token">{{.}}</textarea><p>You can close this page. Create another token or revoke existing tokens from your Ad Astra account.</p>`))
