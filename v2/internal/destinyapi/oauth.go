package destinyapi

import (
	"context"
	_ "embed"
	"html/template"
	"net/http"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/securetoken"
	"golang.org/x/oauth2"
)

//go:embed oauth_result.html
var oauthResultHTML string

var apiTokenTemplate = template.Must(template.New("token").Parse(oauthResultHTML))

func (s *Server) oauthConfig() *oauth2.Config {
	return &oauth2.Config{
		ClientID:     s.Identity.ID,
		ClientSecret: s.Identity.Secret,
		RedirectURL:  strings.TrimRight(s.APIOrigin, "/") + "/AdAstra/Callback/",
		Scopes:       []string{"destiny"},
		Endpoint: oauth2.Endpoint{
			AuthURL:   strings.TrimRight(s.Identity.URL, "/") + "/oauth/authorize",
			TokenURL:  strings.TrimRight(s.Identity.URL, "/") + "/oauth/token",
			AuthStyle: oauth2.AuthStyleInHeader,
		},
	}
}

func (s *Server) browserOAuthConfigured(w http.ResponseWriter) bool {
	if s.APIOrigin == "" || s.Identity.URL == "" {
		fail(w, http.StatusServiceUnavailable, "Browser OAuth is not configured; use the account service UI")
		return false
	}
	return true
}

func (s *Server) authorizeStart(w http.ResponseWriter, r *http.Request) {
	if !s.browserOAuthConfigured(w) {
		return
	}
	cfg := s.oauthConfig()
	state, cookie, verifier := securetoken.New(), securetoken.New(), oauth2.GenerateVerifier()
	if err := s.Store.SaveAPIAuthorization(r.Context(), state, cookie, verifier); err != nil {
		fail(w, http.StatusInternalServerError, "Authorization unavailable")
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "ad_astra_authorization",
		Value:    cookie,
		Path:     "/AdAstra/",
		HttpOnly: true,
		Secure:   strings.HasPrefix(s.APIOrigin, "https://"),
		SameSite: http.SameSiteLaxMode,
		MaxAge:   600,
	})
	http.Redirect(w, r, cfg.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier)), http.StatusFound)
}

func (s *Server) authorizeCallback(w http.ResponseWriter, r *http.Request) {
	if !s.browserOAuthConfigured(w) {
		return
	}
	cfg := s.oauthConfig()
	cookie, err := r.Cookie("ad_astra_authorization")
	if err != nil {
		fail(w, http.StatusBadRequest, "Missing authorization session")
		return
	}
	verifier, err := s.Store.ConsumeAPIAuthorization(r.Context(), r.URL.Query().Get("state"), cookie.Value)
	http.SetCookie(w, &http.Cookie{
		Name:     cookie.Name,
		Path:     "/AdAstra/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   strings.HasPrefix(s.APIOrigin, "https://"),
		SameSite: http.SameSiteLaxMode,
	})
	if err != nil {
		fail(w, http.StatusBadRequest, "Invalid or expired authorization state")
		return
	}
	if r.URL.Query().Get("error") != "" {
		fail(w, http.StatusBadRequest, "Authorization was declined")
		return
	}
	ctx := r.Context()
	if s.Identity.HTTP != nil {
		ctx = context.WithValue(ctx, oauth2.HTTPClient, s.Metrics.Client(s.Identity.HTTP, "accounts"))
	} else {
		client := &http.Client{
			Timeout:       15 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		}
		ctx = context.WithValue(ctx, oauth2.HTTPClient, s.Metrics.Client(client, "accounts"))
	}
	token, err := cfg.Exchange(ctx, r.URL.Query().Get("code"), oauth2.VerifierOption(verifier))
	if err != nil {
		fail(w, http.StatusBadRequest, "Authorization code exchange failed")
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'")
	_ = apiTokenTemplate.Execute(w, token.AccessToken)
}
