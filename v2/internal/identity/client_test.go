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
				RPCN: []RPCNLink{
					{Issuer: "rpcn", UserID: "u-1", OnlineID: "GuardianOne"},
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
			if got.Subject != tc.principal.Subject || len(got.RPCN) != 1 || got.RPCN[0].OnlineID != "GuardianOne" {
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

func TestSnapshotAndItemUnmarshalJSON(t *testing.T) {
	t.Run("captures raw json when source omitted", func(t *testing.T) {
		raw := `{
			"membershipType": 2,
			"membershipId": "4611686018428388122",
			"character": {
				"characterLevel": 40,
				"characterBase": {
					"membershipId": "4611686018428388122",
					"characterId": "2305843009213693952",
					"classType": 0,
					"powerLevel": 320
				}
			},
			"inventory": {
				"buckets": {
					"Equippable": [{
						"bucketHash": 1498876634,
						"items": [{
							"itemHash": 3688594190,
							"itemInstanceId": "6917529027641081856",
							"isEquipped": true,
							"stackSize": 1,
							"primaryStat": {"value": 335},
							"objectives": [{"objectiveHash": 1001, "progress": 5, "isComplete": false}],
							"nodes": [{"nodeHash": 2002, "stepIndex": 1, "isActivated": true}]
						}]
					}]
				}
			}
		}`

		var snap Snapshot
		if err := json.Unmarshal([]byte(raw), &snap); err != nil {
			t.Fatalf("unmarshal snapshot: %v", err)
		}
		if snap.MembershipID != "4611686018428388122" || snap.Character.Level != 40 {
			t.Fatalf("unexpected snapshot header: %+v", snap)
		}
		if len(snap.Character.Raw) == 0 {
			t.Fatal("expected Character.Raw to be populated from JSON")
		}
		if snap.Account != nil {
			t.Fatalf("expected nil Account snapshot when omitted, got %+v", snap.Account)
		}

		items := snap.Inventory.Buckets["Equippable"][0].Items
		if len(items) != 1 {
			t.Fatalf("expected 1 item, got %d", len(items))
		}
		item := items[0]
		if item.Hash != 3688594190 || item.ID != "6917529027641081856" || !item.Equipped {
			t.Fatalf("unexpected item: %+v", item)
		}
		if item.PrimaryStat == nil || item.PrimaryStat.Value != 335 {
			t.Fatalf("unexpected primary stat: %+v", item.PrimaryStat)
		}
		if len(item.Objectives) != 1 || item.Objectives[0].Progress == nil || *item.Objectives[0].Progress != 5 {
			t.Fatalf("unexpected objectives: %+v", item.Objectives)
		}
		if len(item.Nodes) != 1 || !item.Nodes[0].Activated {
			t.Fatalf("unexpected nodes: %+v", item.Nodes)
		}
		if len(item.Raw) == 0 {
			t.Fatal("expected Item.Raw to be populated from JSON")
		}
	})

	t.Run("preserves explicit source field", func(t *testing.T) {
		var item Item
		if err := json.Unmarshal([]byte(`{"itemHash":123,"source":{"upstream":true}}`), &item); err != nil {
			t.Fatalf("unmarshal item: %v", err)
		}
		if string(item.Raw) != `{"upstream":true}` {
			t.Fatalf("Item.Raw = %s, want explicit source", item.Raw)
		}

		var ch Character
		if err := json.Unmarshal([]byte(`{"characterLevel":20,"source":{"orig":1}}`), &ch); err != nil {
			t.Fatalf("unmarshal character: %v", err)
		}
		if string(ch.Raw) != `{"orig":1}` {
			t.Fatalf("Character.Raw = %s, want explicit source", ch.Raw)
		}
	})
}
