package identity

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestClientAuthenticate(t *testing.T) {
	const (
		clientID     = "game-server-1"
		clientSecret = "0123456789abcdef0123456789abcdef"
	)

	futureExp := time.Now().Add(time.Hour).Unix()

	cases := []struct {
		name       string
		statusCode int
		rawBody    string
		principal  *Principal
		wantErr    bool
	}{
		{
			name:       "active principal succeeds",
			statusCode: http.StatusOK,
			principal: &Principal{
				Active:   true,
				Subject:  "acct-42",
				ClientID: clientID,
				Scope:    "destiny",
				Expires:  futureExp,
				ShadNet: []ShadNetLink{
					{Issuer: "shadnet:test", UserID: "u-1", OnlineID: "GuardianOne"},
				},
			},
			wantErr: false,
		},
		{
			name:       "inactive token rejected",
			statusCode: http.StatusOK,
			principal: &Principal{
				Active:   false,
				Subject:  "acct-42",
				ClientID: clientID,
				Scope:    "destiny",
				Expires:  futureExp,
			},
			wantErr: true,
		},
		{
			name:       "wrong audience client_id rejected",
			statusCode: http.StatusOK,
			principal: &Principal{
				Active:   true,
				Subject:  "acct-42",
				ClientID: "other-server",
				Scope:    "destiny",
				Expires:  futureExp,
			},
			wantErr: true,
		},
		{
			name:       "wrong scope rejected",
			statusCode: http.StatusOK,
			principal: &Principal{
				Active:   true,
				Subject:  "acct-42",
				ClientID: clientID,
				Scope:    "admin",
				Expires:  futureExp,
			},
			wantErr: true,
		},
		{
			name:       "expired token rejected",
			statusCode: http.StatusOK,
			principal: &Principal{
				Active:   true,
				Subject:  "acct-42",
				ClientID: clientID,
				Scope:    "destiny",
				Expires:  time.Now().Add(-time.Minute).Unix(),
			},
			wantErr: true,
		},
		{
			name:       "empty subject rejected",
			statusCode: http.StatusOK,
			principal: &Principal{
				Active:   true,
				Subject:  "",
				ClientID: clientID,
				Scope:    "destiny",
				Expires:  futureExp,
			},
			wantErr: true,
		},
		{
			name:       "non-200 status rejected",
			statusCode: http.StatusUnauthorized,
			rawBody:    `{"error":"unauthorized"}`,
			wantErr:    true,
		},
		{
			name:       "malformed JSON rejected",
			statusCode: http.StatusOK,
			rawBody:    `{"active":true,`,
			wantErr:    true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var gotPath, gotMethod, gotUser, gotPass, gotToken string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotPath = r.URL.Path
				gotMethod = r.Method
				gotUser, gotPass, _ = r.BasicAuth()
				var body map[string]string
				_ = json.NewDecoder(r.Body).Decode(&body)
				gotToken = body["token"]

				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.statusCode)
				if tc.principal != nil {
					_ = json.NewEncoder(w).Encode(tc.principal)
				} else {
					_, _ = w.Write([]byte(tc.rawBody))
				}
			}))
			defer srv.Close()

			c := Client{
				URL:    srv.URL + "/",
				ID:     clientID,
				Secret: clientSecret,
				HTTP:   srv.Client(),
			}

			got, err := c.Authenticate(context.Background(), "tok-abc")
			if gotMethod != http.MethodPost || gotPath != "/internal/introspect" {
				t.Fatalf("request = %s %s, want POST /internal/introspect", gotMethod, gotPath)
			}
			if gotUser != clientID || gotPass != clientSecret {
				t.Fatalf("basic auth = (%q, %q), want (%q, %q)", gotUser, gotPass, clientID, clientSecret)
			}
			if gotToken != "tok-abc" {
				t.Fatalf("sent token = %q, want tok-abc", gotToken)
			}

			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got principal %+v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Subject != tc.principal.Subject || len(got.ShadNet) != 1 || got.ShadNet[0].OnlineID != "GuardianOne" {
				t.Fatalf("unexpected principal: %+v", got)
			}
		})
	}
}

func TestClientCall(t *testing.T) {
	t.Run("posts json and decodes response", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if ct := r.Header.Get("Content-Type"); ct != "application/json" {
				t.Errorf("Content-Type = %q", ct)
			}
			var in struct {
				Name string `json:"name"`
			}
			if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]string{"greeting": "hello " + in.Name})
		}))
		defer srv.Close()

		c := Client{
			URL:    srv.URL,
			ID:     "svc",
			Secret: "0123456789abcdef0123456789abcdef",
			HTTP:   srv.Client(),
		}
		var out struct {
			Greeting string `json:"greeting"`
		}
		if err := c.Call(context.Background(), "/internal/greet", map[string]string{"name": "guardian"}, &out); err != nil {
			t.Fatalf("Call failed: %v", err)
		}
		if out.Greeting != "hello guardian" {
			t.Fatalf("greeting = %q, want %q", out.Greeting, "hello guardian")
		}
	})

	t.Run("default client rejects redirects instead of following", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/other", http.StatusFound)
		}))
		defer srv.Close()

		c := Client{
			URL:    srv.URL,
			ID:     "svc",
			Secret: "0123456789abcdef0123456789abcdef",
		}
		var out map[string]any
		if err := c.Call(context.Background(), "/internal/redirect", map[string]string{}, &out); err == nil {
			t.Fatal("expected error for 302 redirect response")
		}
	})
}

func TestBearer(t *testing.T) {
	cases := []struct {
		header string
		want   string
	}{
		{"Bearer token123", "token123"},
		{"bearer   token456  ", "token456"},
		{"BEARER abc.def.ghi", "abc.def.ghi"},
		{"", ""},
		{"Basic dXNlcjpwYXNz", ""},
		{"Bearer", ""},
		{"Bearer a b", ""},
	}
	for _, tc := range cases {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		if tc.header != "" {
			req.Header.Set("Authorization", tc.header)
		}
		if got := Bearer(req); got != tc.want {
			t.Errorf("Bearer(%q) = %q, want %q", tc.header, got, tc.want)
		}
	}
}
