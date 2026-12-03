package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/bap"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/shadnet"
)

func TestPurchasedOffersAuthorityRequiresProviderSubjectAndReportedIntersection(t *testing.T) {
	expiration := time.Now().UTC().Add(time.Hour).Truncate(time.Millisecond)
	var includeTTK atomic.Bool
	includeTTK.Store(true)
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case shadnet.TokenPath + "/synthetic-access":
			_ = json.NewEncoder(w).Encode(shadnet.Identity{UserID: "101", OnlineID: "guardian", Audience: shadnet.ClientID, Expiry: expiration})
		case shadnet.TokenPath + "/synthetic-access/entitlements":
			rows := []shadnet.Entitlement{{ID: "DESTINYRISEIRON1", Type: "unified", Active: true, ActiveDate: 1}}
			if includeTTK.Load() {
				rows = append(rows, shadnet.Entitlement{ID: "DESTINYTAKENKING", Type: "unified", Active: true, ActiveDate: 1})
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
	store, err := db.Open(t.Context(), filepath.Join(t.TempDir(), "ownership.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	account, err := store.ResolveRPCNAccount(t.Context(), client.Issuer(), "101", "guardian")
	if err != nil {
		t.Fatal(err)
	}
	other, err := store.ResolveRPCNAccount(t.Context(), client.Issuer(), "102", "other")
	if err != nil {
		t.Fatal(err)
	}
	authority := shadnetPurchasedOffersAuthority{client: client, store: store}
	credential := []byte(`{"access_token":"synthetic-access","token_type":"bearer"}`)
	for _, test := range []struct {
		name           string
		reported, want []uint32
	}{
		{"RoI report cannot infer TTK", []uint32{0xe010002e}, []uint32{0xe010002e}},
		{"separate TTK report", []uint32{0xe010000c}, []uint32{0xe010000c}},
		{"both independently reported", []uint32{0xe010002e, 0xe010000c}, []uint32{0xe010002e, 0xe010000c}},
		{"unqualified label authority", []uint32{0xe0000001, 0xe0000002}, nil},
		{"no report is not provider discovery", nil, nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			approved, err := authority.AuthorizePurchasedOffers(t.Context(), account.ID, credential, test.reported)
			if err != nil || !reflect.DeepEqual(approved, test.want) {
				t.Fatal("provider ownership was not intersected with native report", approved, err)
			}
		})
	}
	includeTTK.Store(false)
	if approved, err := authority.AuthorizePurchasedOffers(t.Context(), account.ID, credential, []uint32{0xe010002e, 0xe010000c}); err != nil || !reflect.DeepEqual(approved, []uint32{0xe010002e}) {
		t.Fatal("reported TTK borrowed the separate RoI provider grant", approved, err)
	}
	if approved, err := authority.AuthorizePurchasedOffers(t.Context(), other.ID, credential, []uint32{0xe010002e}); err == nil || len(approved) != 0 {
		t.Fatal("another game's authenticated account borrowed platform subject", approved, err)
	}
	for _, invalid := range [][]byte{nil, []byte(`{"access_token":"synthetic-access","token_type":"basic"}`), []byte(`not-json`)} {
		if approved, err := authority.AuthorizePurchasedOffers(t.Context(), account.ID, invalid, []uint32{0xe010002e}); err == nil || len(approved) != 0 {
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
	store, err := db.Open(t.Context(), filepath.Join(t.TempDir(), "feature.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	account, err := store.ResolveRPCNAccount(t.Context(), client.Issuer(), "101", "guardian")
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
	other, err := store.ResolveRPCNAccount(t.Context(), client.Issuer(), "102", "other")
	if err != nil {
		t.Fatal(err)
	}
	if decision, err := authority.AuthorizePrivateMultiplayer(t.Context(), other.ID, credential); err == nil || decision.Allowed {
		t.Fatal("another game account inherited provider feature", decision, err)
	}
}
