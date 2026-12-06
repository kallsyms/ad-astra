package http

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	nethttp "net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/internal/manifest"
	"github.com/kallsyms/ad-astra/internal/signon"
	"github.com/kallsyms/ad-astra/internal/wire"
	"github.com/kallsyms/ad-astra/v2/internal/shadnet"
)

const orbisSignOnURL = "https://local/SignOn?platform=orbis&build=" + orbisBuild

func orbisSignOnRequest() *nethttp.Request {
	body := wire.NewEncoder()
	body.Bytes(2, []byte(`{"access_token":"test-token"}`))
	return httptest.NewRequest(nethttp.MethodPost, orbisSignOnURL, bytes.NewReader(body.BytesValue()))
}
func testOrbisConfig(t *testing.T) Config {
	t.Helper()
	provider := httptest.NewServer(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		if r.URL.Path != shadnet.TokenPath+"/test-token" {
			nethttp.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(shadnet.Identity{UserID: "42", OnlineID: "Guardian", Audience: shadnet.ClientID, Expiry: time.Now().Add(time.Hour)})
	}))
	t.Cleanup(provider.Close)
	client, err := shadnet.New(provider.URL)
	if err != nil {
		t.Fatal(err)
	}
	return Config{ShadNet: client, OrbisManifest: &manifest.OrbisCatalog{Body: []byte("signed fixture"), GUID: "test"},
		IssueLogin: func(context.Context, string, string, string, time.Time) ([]byte, error) {
			return []byte("issued"), nil
		},
		LoginTokenKeys: func(context.Context, []byte) (bapwire.TokenKeys, error) { return bapwire.NewTokenKeys() },
	}
}
func TestPS4Routes(t *testing.T) {
	cfg := testOrbisConfig(t)
	srv := New(cfg)
	for _, trial := range []struct {
		method, url string
		status      int
	}{
		{"POST", "https://local/SignOn?platform=ps3_ppu", nethttp.StatusForbidden},
		{"POST", "https://local/SignOn?platform=orbis&build=other", nethttp.StatusForbidden},
		{"GET", "https://local/content/manifest", nethttp.StatusNotFound},
		{"POST", "https://panther-ps3-auth3.dev.demonware.net/auth/", nethttp.StatusNotFound},
		{"GET", "https://local" + orbisManifestPath, nethttp.StatusOK},
	} {
		w := httptest.NewRecorder()
		srv.ServeHTTP(w, httptest.NewRequest(trial.method, trial.url, nil))
		if w.Code != trial.status {
			t.Fatalf("%s: %d", trial.url, w.Code)
		}
		if trial.status == nethttp.StatusOK && !bytes.Equal(w.Body.Bytes(), cfg.OrbisManifest.Body) {
			t.Fatal("signed catalog bytes changed")
		}
	}
}

func TestSignOnHandlerLiveExpiry(t *testing.T) {
	for _, retail := range []bool{false, true} {
		var issuedExpiry time.Time
		credential := []byte("test-issued-credential")
		cfg := testOrbisConfig(t)
		cfg.SignOn = signon.Options{RetailRoot: retail, RefreshSeconds: 123, ServerTime: time.Unix(1, 0), SessionExpires: time.Unix(2, 0)}
		cfg.IssueLogin = func(_ context.Context, issuer, user, name string, expires time.Time) ([]byte, error) {
			if issuer != cfg.ShadNet.Issuer() || user != "42" || name != "Guardian" {
				t.Fatal("invalid login identity or build")
			}
			issuedExpiry = expires
			return credential, nil
		}
		srv := New(cfg)
		before := time.Now().Unix()
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, orbisSignOnRequest())
		after := time.Now().Unix()
		root, err := wire.Parse(rec.Body.Bytes())
		if err != nil {
			t.Fatal(err)
		}
		var now, expiry, lifetime uint64
		for _, f := range root {
			if f.Number == 12 {
				now = f.Value
			}
			if f.Number == 2 {
				fields, err := wire.Parse(f.Bytes)
				if err != nil {
					t.Fatal(err)
				}
				for _, child := range fields {
					if child.Number == 4 && !bytes.Equal(child.Bytes, credential) {
						t.Fatal("issued credential changed on wire")
					}
					if child.Number == 5 {
						expiry = child.Value
					}
					if child.Number == 11 {
						lifetime = child.Value
					}
				}
			}
		}
		if !issuedExpiry.Equal(time.Unix(int64(expiry), 0)) {
			t.Fatalf("persisted expiry %v differs from wire %d", issuedExpiry, expiry)
		}
		if lifetime != 123 || int64(expiry)-123 < before || int64(expiry)-123 > after {
			t.Fatalf("retail=%v stale expiry=%d lifetime=%d window=%d..%d", retail, expiry, lifetime, before, after)
		}
		if retail && (now+123 != expiry || int64(now) < before || int64(now) > after) {
			t.Fatalf("retail clock %d disagrees with expiry %d", now, expiry)
		}
	}
}

func TestSignOnObservedAddressUsesSocketPeer(t *testing.T) {
	for _, tc := range []struct {
		name    string
		remote  string
		want    uint64
		present bool
	}{
		{"ipv4", "107.130.99.10:12345", 0x6b82630a, true},
		{"mapped", "[::ffff:192.0.2.27]:12345", 0xc000021b, true},
		{"ipv6", "[2001:db8::27]:12345", 0, false},
		{"absent", "", 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := testOrbisConfig(t)
			cfg.SignOn = signon.Options{
				RetailRoot: true, BAPIP: net.IPv4(192, 0, 2, 99),
				ObservedClientIP: net.IPv4(198, 51, 100, 99),
			}
			srv := New(cfg)
			r := orbisSignOnRequest()
			r.RemoteAddr = tc.remote
			r.Header.Set("X-Forwarded-For", "203.0.113.55")
			w := httptest.NewRecorder()
			srv.ServeHTTP(w, r)
			root, err := wire.Parse(w.Body.Bytes())
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, f := range root {
				if f.Number == 14 {
					found = true
					if f.Value != tc.want {
						t.Fatalf("observed IPv4 = %x, want %x", f.Value, tc.want)
					}
				}
				if f.Number == 2 {
					success, err := wire.Parse(f.Bytes)
					if err != nil {
						t.Fatal(err)
					}
					for _, field := range success {
						if field.Number == 6 && field.Value != 0x630200c0 {
							t.Fatalf("advertised BAP IPv4 changed: %x", field.Value)
						}
					}
				}
			}
			if found != tc.present {
				t.Fatalf("observed address presence = %v, want %v", found, tc.present)
			}
		})
	}
}
