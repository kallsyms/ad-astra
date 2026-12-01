package shadnet

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestExchangeUsesVerifiedAccountAndBindsIDTokenToAudience(t *testing.T) {
	const bearer = "test-access-token"
	identity := Identity{UserID: "42", OnlineID: "Guardian", Audience: ClientID, Expiry: time.Now().Add(time.Hour)}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == TokenPath:
			if err := r.ParseForm(); err != nil || r.PostForm.Get("code") != "test-code" || r.PostForm.Has("client_secret") {
				t.Error("unexpected form sent upstream")
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			_ = json.NewEncoder(w).Encode(Tokens{Access: bearer, Type: "bearer", ExpiresIn: 3600})
		case r.Method == http.MethodGet && r.URL.Path == TokenPath+"/"+bearer:
			_ = json.NewEncoder(w).Encode(identity)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client, err := New(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	form := url.Values{"client_id": {ClientID}, "code": {"test-code"}, "grant_type": {"authorization_code"}, "redirect_uri": {"orbis://games"}, "client_secret": {"discard-me"}}
	tokens, err := client.Exchange(context.Background(), form)
	if err != nil {
		t.Fatal(err)
	}
	token, err := jwt.Parse(tokens.ID, func(*jwt.Token) (any, error) { return client.key[:], nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithAudience(ClientID), jwt.WithIssuer(client.Issuer()), jwt.WithSubject("42"), jwt.WithExpirationRequired())
	if err != nil || !token.Valid || tokens.Access != bearer {
		t.Fatalf("invalid identity grant: %v", err)
	}
}

func TestVerifyRejectsUnrelatedOrExpiredGrant(t *testing.T) {
	for _, tc := range []struct {
		name, audience string
		expiry         time.Time
	}{
		{"wrong game", "another-game", time.Now().Add(time.Hour)},
		{"expired", ClientID, time.Now().Add(-time.Minute)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = json.NewEncoder(w).Encode(Identity{UserID: "42", OnlineID: "Guardian", Audience: tc.audience, Expiry: tc.expiry})
			}))
			defer upstream.Close()
			client, err := New(upstream.URL)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = client.Verify(context.Background(), "test-token"); err == nil {
				t.Fatal("unrelated or expired grant accepted")
			}
		})
	}
}
