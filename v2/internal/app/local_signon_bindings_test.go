package app

import (
	"bytes"
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/wire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
)

func localSignOnRequest(t *testing.T, handler http.Handler, remote, forwarded string, status int) []byte {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "https://www1.signon.deadorbit.net/SignOn", nil)
	request.RemoteAddr = remote
	request.Header.Set("X-Forwarded-For", forwarded)
	request.Header.Set("Forwarded", "for="+forwarded)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != status {
		t.Fatalf("SignOn status = %d, want %d", recorder.Code, status)
	}
	if status != http.StatusOK {
		return nil
	}
	root, err := wire.Parse(recorder.Body.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range root {
		if field.Number != 2 {
			continue
		}
		success, err := wire.Parse(field.Bytes)
		if err != nil {
			t.Fatal(err)
		}
		for _, field := range success {
			if field.Number == 4 && len(field.Bytes) == 32 {
				return field.Bytes
			}
		}
	}
	t.Fatal("SignOn did not return a typed login credential")
	return nil
}

func TestLocalSignOnUsesObservedPeerBindings(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "bindings.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	first, err := store.EnsureDefaultAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	seed, err := store.IssueLogin(ctx, "fixture-issuer", "second", "Second fixture", time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	second, err := store.AuthenticateLogin(ctx, seed)
	if err != nil {
		t.Fatal(err)
	}
	bindings, err := normalizeLocalAccountBindings(map[string]string{
		"::ffff:192.0.2.10":      first.ID,
		"192.0.2.11":             second,
		"192.0.2.13":             "unavailable-account",
		"2001:0db8:0:0:0:0:0:10": first.ID,
		"2001:db8::11":           second,
	})
	if err != nil {
		t.Fatal(err)
	}
	handler, err := newGameHTTPHandler(Config{InsecureLocalAuth: true, BAPMainAddr: "127.0.0.1:10000", HTTPAddr: "127.0.0.1:8080"}, bindings, store)
	if err != nil {
		t.Fatal(err)
	}
	var previous []byte
	for _, test := range []struct{ remote, forwarded, account string }{
		{"192.0.2.10:1000", "192.0.2.11", first.ID},
		{"192.0.2.11:1001", "192.0.2.10", second},
		{"[::ffff:192.0.2.10]:1002", "192.0.2.11", first.ID},
		{"[2001:db8::10]:1003", "2001:db8::11", first.ID},
		{"[2001:0db8:0:0:0:0:0:11]:1004", "2001:db8::10", second},
	} {
		token := localSignOnRequest(t, handler, test.remote, test.forwarded, http.StatusOK)
		account, err := store.AuthenticateLogin(ctx, token)
		if err != nil || account != test.account || bytes.Equal(token, previous) {
			t.Fatal("SignOn credential has wrong ownership or was reused", err)
		}
		previous = token
	}
	for _, remote := range []string{"192.0.2.99:1003", "malformed", "hostname:1004", "192.0.2.13:1005"} {
		var before, after int
		if err := store.DB().QueryRowContext(ctx, "SELECT count(*) FROM login_sessions").Scan(&before); err != nil {
			t.Fatal(err)
		}
		localSignOnRequest(t, handler, remote, "192.0.2.10", http.StatusServiceUnavailable)
		if err := store.DB().QueryRowContext(ctx, "SELECT count(*) FROM login_sessions").Scan(&after); err != nil || before != after {
			t.Fatal("unbound peer created a credential", err)
		}
	}
	if _, err := store.CurrentAccount(ctx); !errors.Is(err, db.ErrAmbiguousAccount) {
		t.Fatal("request login changed the unscoped database selection", err)
	}
}

func TestNormalizeLocalAccountBindings(t *testing.T) {
	for _, test := range []struct {
		name     string
		bindings map[string]string
		want     map[string]string
		wantErr  bool
	}{
		{name: "absent"},
		{name: "configured empty", bindings: map[string]string{}, want: map[string]string{}},
		{name: "IPv6 aliases", bindings: map[string]string{"2001:0db8:0:0:0:0:0:10": "first", "2001:db8::10": "first"}, want: map[string]string{"2001:db8::10": "first"}},
		{name: "mapped IPv4 aliases", bindings: map[string]string{"::ffff:192.0.2.10": "first", "192.0.2.10": "first"}, want: map[string]string{"192.0.2.10": "first"}},
		{name: "conflicting IPv6 aliases", bindings: map[string]string{"2001:0db8:0:0:0:0:0:10": "first", "2001:db8::10": "second"}, wantErr: true},
		{name: "conflicting mapped IPv4", bindings: map[string]string{"::ffff:192.0.2.10": "first", "192.0.2.10": "second"}, wantErr: true},
		{name: "malformed address", bindings: map[string]string{"hostname": "first"}, wantErr: true},
		{name: "missing account", bindings: map[string]string{"192.0.2.10": ""}, wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := normalizeLocalAccountBindings(test.bindings)
			if (err != nil) != test.wantErr {
				t.Fatalf("normalization error = %v, want error %v", err, test.wantErr)
			}
			if test.wantErr {
				return
			}
			if (got == nil) != (test.want == nil) || len(got) != len(test.want) {
				t.Fatalf("normalized binding extent = %v, want %v", got, test.want)
			}
			for address, account := range test.want {
				if got[address] != account {
					t.Fatal("normalized binding has wrong account")
				}
				// BAP receives the canonical host from the actual TCP peer address.
				peer := (&net.TCPAddr{IP: net.ParseIP(address), Port: 10000}).String()
				host, _, err := net.SplitHostPort(peer)
				if err != nil || got[host] != account {
					t.Fatal("canonical binding does not match the TCP peer host", err)
				}
			}
		})
	}
}

func TestLocalSignOnSoleAccountFallbackRequiresAbsentBindings(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "sole.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	account, err := store.EnsureDefaultAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	cfg := Config{InsecureLocalAuth: true, BAPMainAddr: "127.0.0.1:10000", HTTPAddr: "127.0.0.1:8080"}
	handler, err := newGameHTTPHandler(cfg, nil, store)
	if err != nil {
		t.Fatal(err)
	}
	token := localSignOnRequest(t, handler, "192.0.2.10:1000", "", http.StatusOK)
	if got, err := store.AuthenticateLogin(ctx, token); err != nil || got != account.ID {
		t.Fatal("sole-account local login was not preserved", err)
	}
	configured, err := newGameHTTPHandler(cfg, map[string]string{}, store)
	if err != nil {
		t.Fatal(err)
	}
	localSignOnRequest(t, configured, "192.0.2.10:1000", "", http.StatusServiceUnavailable)
}
