package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/bap"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/shadnet"
)

func TestPurchasedOffersAuthorityReturnsCurrentProviderGrantsForAccount(t *testing.T) {
	expiration := time.Now().UTC().Add(time.Hour).Truncate(time.Millisecond)
	rowExpiry := expiration.Add(-time.Minute).Unix()
	var includeTTK atomic.Bool
	includeTTK.Store(true)
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case shadnet.TokenPath + "/synthetic-access":
			_ = json.NewEncoder(w).Encode(shadnet.Identity{UserID: "101", OnlineID: "guardian", Audience: shadnet.ClientID, Expiry: expiration})
		case shadnet.TokenPath + "/synthetic-access/entitlements":
			rows := []shadnet.Entitlement{{ID: "DESTINYRISEIRON1", Type: "unified", Active: true, ActiveDate: 1}}
			if includeTTK.Load() {
				rows = append(rows, shadnet.Entitlement{ID: "DESTINYTAKENKING", Type: "unified", Active: true, ActiveDate: 1, InactiveDate: &rowExpiry})
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"user_id": "101", "client_id": shadnet.ClientID,
				"title_id": "CUSA00219", "service_label": 0, "expiration": expiration, "entitlements": rows})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer provider.Close()
	client, err := shadnet.New(provider.URL)
	if err != nil {
		t.Fatal(err)
	}
	store, err := db.Open(t.Context(), filepath.Join(t.TempDir(), "ownership.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	account, err := store.ResolveShadNetAccount(t.Context(), client.Issuer(), "101", "guardian")
	if err != nil {
		t.Fatal(err)
	}
	other, err := store.ResolveShadNetAccount(t.Context(), client.Issuer(), "102", "other")
	if err != nil {
		t.Fatal(err)
	}
	authority := shadnetPurchasedOffersAuthority{client: client, store: store}
	credential := []byte(`{"access_token":"synthetic-access","token_type":"bearer"}`)
	grants, err := authority.AuthorizePurchasedOffers(t.Context(), account.ID, credential)
	if err != nil || len(grants) != 2 || !grants[0xe010002e].Equal(expiration) || !grants[0xe010000c].Equal(time.Unix(rowExpiry, 0)) {
		t.Fatal("provider's independent row and OAuth deadlines were lost", grants, err)
	}
	includeTTK.Store(false)
	if approved, err := authority.AuthorizePurchasedOffers(t.Context(), account.ID, credential); err != nil || len(approved) != 1 || !approved[0xe010002e].Equal(expiration) {
		t.Fatal("removed TTK grant survived provider refresh", approved, err)
	}
	if approved, err := authority.AuthorizePurchasedOffers(t.Context(), other.ID, credential); err == nil || len(approved) != 0 {
		t.Fatal("another account acquired platform grants", approved, err)
	}
	for _, invalid := range [][]byte{nil, []byte(`{"access_token":"synthetic-access","token_type":"basic"}`), []byte(`not-json`)} {
		if approved, err := authority.AuthorizePurchasedOffers(t.Context(), account.ID, invalid); err == nil || len(approved) != 0 {
			t.Fatal("invalid opaque platform credential acquired ownership", approved, err)
		}
	}
}

func TestPrivateMultiplayerAuthorityBindsProviderScopeAndExpiry(t *testing.T) {
	expiration := time.Now().UTC().Add(time.Hour).Truncate(time.Millisecond)
	feature := &shadnet.PrivateFeatures{MultiplayerAllowed: true, Policy: "authenticated-private-network", ExpiresAt: expiration}
	title, subject, service := "CUSA00219", "101", 0
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case shadnet.TokenPath + "/synthetic-access":
			_ = json.NewEncoder(w).Encode(shadnet.Identity{UserID: "101", OnlineID: "guardian", Audience: shadnet.ClientID, Expiry: expiration})
		case shadnet.TokenPath + "/synthetic-access/entitlements":
			_ = json.NewEncoder(w).Encode(map[string]any{"user_id": subject, "client_id": shadnet.ClientID,
				"title_id": title, "service_label": service, "expiration": expiration,
				"entitlements": []shadnet.Entitlement{}, "private_features": feature})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer provider.Close()
	client, err := shadnet.New(provider.URL)
	if err != nil {
		t.Fatal(err)
	}
	store, err := db.Open(t.Context(), filepath.Join(t.TempDir(), "feature.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	account, err := store.ResolveShadNetAccount(t.Context(), client.Issuer(), "101", "guardian")
	if err != nil {
		t.Fatal(err)
	}
	authority := shadnetPurchasedOffersAuthority{client: client, store: store}
	credential := []byte(`{"access_token":"synthetic-access","token_type":"bearer"}`)
	check := func() (bap.PrivateMultiplayerDecision, error) {
		return authority.AuthorizePrivateMultiplayer(t.Context(), account.ID, credential)
	}
	if decision, err := check(); err != nil || !decision.Allowed || decision.AccountID != account.ID || !decision.ExpiresAt.Equal(expiration) {
		t.Fatal("verified private provider feature was lost", decision, err)
	}
	feature.MultiplayerAllowed = false
	if decision, err := check(); err != nil || decision.Allowed {
		t.Fatal("provider revocation was lost", err)
	}
	feature = nil
	if decision, err := check(); err != nil || decision.Allowed {
		t.Fatal("old provider fabricated private access", err)
	}
	feature = &shadnet.PrivateFeatures{MultiplayerAllowed: true, Policy: "authenticated-private-network", ExpiresAt: expiration}
	for _, test := range []struct {
		name    string
		alter   func()
		restore func()
	}{
		{"subject", func() { subject = "102" }, func() { subject = "101" }},
		{"title", func() { title = "CUSA05042" }, func() { title = "CUSA00219" }},
		{"service", func() { service = 1 }, func() { service = 0 }},
		{"expired", func() { feature.ExpiresAt = time.Now().Add(-time.Second) }, func() { feature.ExpiresAt = expiration }},
		{"beyond grant", func() { feature.ExpiresAt = expiration.Add(time.Hour) }, func() { feature.ExpiresAt = expiration }},
		{"policy", func() { feature.Policy = "retail-subscription" }, func() { feature.Policy = "authenticated-private-network" }},
	} {
		t.Run(test.name, func(t *testing.T) {
			test.alter()
			defer test.restore()
			if decision, err := check(); err == nil || decision.Allowed {
				t.Fatal("unqualified feature scope accepted", decision, err)
			}
		})
	}
	other, err := store.ResolveShadNetAccount(t.Context(), client.Issuer(), "102", "other")
	if err != nil {
		t.Fatal(err)
	}
	if decision, err := authority.AuthorizePrivateMultiplayer(t.Context(), other.ID, credential); err == nil || decision.Allowed {
		t.Fatal("another game account inherited provider feature", decision, err)
	}
}
