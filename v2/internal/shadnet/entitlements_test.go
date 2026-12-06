package shadnet

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestActiveEntitlementsRemainBoundToVerifiedOAuthScope(t *testing.T) {
	for _, test := range []struct {
		name   string
		change func(*entitlementResponse)
		bad    bool
		active int
	}{
		{name: "current scoped ownership", active: 1},
		{name: "missing entitlement list", change: func(r *entitlementResponse) { r.Entitlements = nil }, bad: true},
		{name: "verified empty list", change: func(r *entitlementResponse) { r.Entitlements = []Entitlement{} }},
		{name: "other subject", change: func(r *entitlementResponse) { r.UserID = "102" }, bad: true},
		{name: "other client", change: func(r *entitlementResponse) { r.ClientID = "other" }, bad: true},
		{name: "other title", change: func(r *entitlementResponse) { r.TitleID = "CUSA05042" }, bad: true},
		{name: "missing service", change: func(r *entitlementResponse) { r.ServiceLabel = nil }, bad: true},
		{name: "other service", change: func(r *entitlementResponse) { value := 1; r.ServiceLabel = &value }, bad: true},
		{name: "expired scope", change: func(r *entitlementResponse) { r.Expiration = time.Now().Add(-time.Minute) }, bad: true},
		{name: "extended grant", change: func(r *entitlementResponse) { r.Expiration = r.Expiration.Add(time.Minute) }, bad: true},
		{name: "future activation", change: func(r *entitlementResponse) { r.Entitlements[0].ActiveDate = time.Now().Add(time.Hour).Unix() }},
		{name: "inactive", change: func(r *entitlementResponse) { r.Entitlements[0].Active = false }},
		{name: "expired entitlement", change: func(r *entitlementResponse) {
			when := time.Now().Add(-time.Minute).Unix()
			r.Entitlements[0].InactiveDate = &when
		}},
		{name: "consumable", change: func(r *entitlementResponse) { r.Entitlements[0].Consumable = true }},
		{name: "other type", change: func(r *entitlementResponse) { r.Entitlements[0].Type = "service" }},
		{name: "duplicate identity", change: func(r *entitlementResponse) { r.Entitlements = append(r.Entitlements, r.Entitlements[0]) }, bad: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			expiration := time.Now().UTC().Add(time.Hour).Truncate(time.Millisecond)
			serviceLabel := 0
			who := Identity{UserID: "101", OnlineID: "guardian", Audience: ClientID, Expiry: expiration}
			scope := entitlementResponse{UserID: "101", ClientID: ClientID, TitleID: EntitlementTitle,
				ServiceLabel: &serviceLabel, Expiration: expiration, Entitlements: []Entitlement{{ID: "DESTINYRISEIRON1", Type: "unified", Active: true, ActiveDate: 1}}}
			if test.change != nil {
				test.change(&scope)
			}
			calls := 0
			provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				client, secret, basic := r.BasicAuth()
				if r.Method != http.MethodGet || !basic || client != ClientID || secret != "" {
					t.Error("provider request lost its application-bound authentication")
					w.WriteHeader(http.StatusUnauthorized)
					return
				}
				switch r.URL.Path {
				case TokenPath + "/synthetic-access":
					_ = json.NewEncoder(w).Encode(who)
				case TokenPath + "/synthetic-access/entitlements":
					calls++
					if r.URL.Query().Get("title_id") != EntitlementTitle || r.URL.Query().Get("service_label") != "0" {
						t.Error("entitlement lookup did not explicitly bind title and service")
					}
					_ = json.NewEncoder(w).Encode(scope)
				default:
					w.WriteHeader(http.StatusNotFound)
				}
			}))
			defer provider.Close()
			client, err := New(provider.URL)
			if err != nil {
				t.Fatal(err)
			}
			identity, rows, err := client.ActiveEntitlements(t.Context(), "synthetic-access")
			if (err != nil) != test.bad || !test.bad && (identity.UserID != "101" || len(rows) != test.active) || calls != 1 {
				t.Fatal("provider response crossed its verified scope or lifetime", identity, rows, err, calls)
			}
		})
	}
}

func TestActiveEntitlementsRejectsUnverifiedBearerBeforeLookup(t *testing.T) {
	calls := 0
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer provider.Close()
	client, err := New(provider.URL)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := client.ActiveEntitlements(t.Context(), "rejected-access"); err == nil || calls != 1 {
		t.Fatal("unverified bearer reached ownership lookup", err, calls)
	}
}
