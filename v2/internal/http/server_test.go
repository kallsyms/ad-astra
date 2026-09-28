package http

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	nethttp "net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/manifest"
	"github.com/kallsyms/ad-astra/internal/wire"
	"github.com/kallsyms/ad-astra/v2/internal/signon"
)

func TestSignOnHandler(t *testing.T) {
	srv := New(Config{
		SignOn: signon.Options{
			SiloID:         9,
			ContentVersion: "test-content",
			SessionBlob:    []byte("authority"),
			RefreshSeconds: 123,
		},
	})
	req := httptest.NewRequest(nethttp.MethodPost, "https://www6.signon.deadorbit.net/SignOn?platform=ps3_ppu&build=test", nil)
	req.Host = "www6.signon.deadorbit.net"
	rec := httptest.NewRecorder()

	srv.ServeHTTP(rec, req)

	if rec.Code != nethttp.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, nethttp.StatusOK)
	}
	fields, err := wire.Parse(rec.Body.Bytes())
	if err != nil {
		t.Fatalf("parse response: %v", err)
	}
	if len(fields) != 5 {
		t.Fatalf("fields = %s", wire.Summary(fields))
	}
	if fields[0].Number != 1 || fields[0].Value != 0 {
		t.Fatalf("result field = %+v", fields[0])
	}
	if fields[1].Number != 2 || fields[1].Type != wire.TypeBytes {
		t.Fatalf("success field = %+v", fields[1])
	}
	if fields[4].Number != 8 || fields[4].Type != wire.TypeVarint || fields[4].Value != 0x10 {
		t.Fatalf("flags field = %+v", fields[4])
	}
}

func TestSignOnHandlerOptOutSuppressesRootFlags(t *testing.T) {
	reqBody := wire.NewEncoder()
	reqBody.Varint(1, 2)
	reqBody.Bytes(11, nil)

	srv := New(Config{
		SignOn: signon.Options{
			ContentVersion: "test-content",
			SessionBlob:    []byte("authority"),
			RetailKeys:     true,
			RetailRoot:     true,
		},
	})
	req := httptest.NewRequest(nethttp.MethodPost, "https://www6.signon.deadorbit.net/SignOn", bytes.NewReader(reqBody.BytesValue()))
	req.Host = "www6.signon.deadorbit.net"
	rec := httptest.NewRecorder()

	srv.ServeHTTP(rec, req)

	if rec.Code != nethttp.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, nethttp.StatusOK)
	}
	fields, err := wire.Parse(rec.Body.Bytes())
	if err != nil {
		t.Fatalf("parse response: %v", err)
	}
	for _, field := range fields {
		if field.Number == 8 {
			t.Fatalf("opt-out response still has root field 8: %s", wire.Summary(fields))
		}
	}
}

func TestSignOnHandlerAccountDetailOnce(t *testing.T) {
	srv := New(Config{
		SignOn: signon.Options{
			Mode: signon.ModeAccountDetailOnce,
		},
	})
	req := httptest.NewRequest(nethttp.MethodPost, "https://www6.signon.deadorbit.net/SignOn", nil)
	req.Host = "www6.signon.deadorbit.net"

	first := httptest.NewRecorder()
	srv.ServeHTTP(first, req)
	fields, err := wire.Parse(first.Body.Bytes())
	if err != nil {
		t.Fatalf("parse first response: %v", err)
	}
	if fields[0].Number != 1 || fields[0].Value != 1 {
		t.Fatalf("first result field = %+v", fields[0])
	}

	second := httptest.NewRecorder()
	srv.ServeHTTP(second, req)
	fields, err = wire.Parse(second.Body.Bytes())
	if err != nil {
		t.Fatalf("parse second response: %v", err)
	}
	if fields[0].Number != 1 || fields[0].Value != 0 {
		t.Fatalf("second result field = %+v", fields[0])
	}
}

func TestContentManifestHandlerOnSignOnHost(t *testing.T) {
	t.Chdir(t.TempDir())
	srv := New(Config{})
	req := httptest.NewRequest(nethttp.MethodGet, "https://www1.signon.deadorbit.net/content/manifest", nil)
	req.Host = "www1.signon.deadorbit.net"
	rec := httptest.NewRecorder()

	srv.ServeHTTP(rec, req)

	if rec.Code != nethttp.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, nethttp.StatusOK)
	}
	if got := rec.Header().Get("X-D1-Private-Server"); got != "content-manifest" {
		t.Fatalf("route marker = %q", got)
	}
	document, err := manifest.Parse(rec.Body.Bytes())
	if err != nil {
		t.Fatalf("parse signed manifest: %v", err)
	}
	if document.Signature == nil || len(document.Content.Packages) != 855 {
		t.Fatal("default HTTP manifest lacks authenticated registered content")
	}

}

func TestInvalidContentManifestReturnsFailure(t *testing.T) {
	srv := New(Config{ContentManifest: manifest.Options{File: filepath.Join(t.TempDir(), "missing.json")}})
	req := httptest.NewRequest(nethttp.MethodGet, "https://www1.signon.deadorbit.net/content/manifest", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != nethttp.StatusInternalServerError {
		t.Fatalf("invalid configuration returned status %d", rec.Code)
	}
}

func TestDemonwareAuthHandler(t *testing.T) {
	srv := New(Config{})
	req := httptest.NewRequest(nethttp.MethodPost, "https://panther-ps3-auth3.dev.demonware.net/auth/", nil)
	req.Host = "panther-ps3-auth3.dev.demonware.net"
	rec := httptest.NewRecorder()

	srv.ServeHTTP(rec, req)

	if rec.Code != nethttp.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, nethttp.StatusOK)
	}
	var reply struct {
		AuthTask     int    `json:"auth_task"`
		Code         int    `json:"code"`
		ClientTicket string `json:"client_ticket"`
		ServerTicket string `json:"server_ticket"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&reply); err != nil {
		t.Fatalf("decode json: %v", err)
	}
	if reply.AuthTask != 19 || reply.Code != 700 {
		t.Fatalf("unexpected auth task/code: %+v", reply)
	}
	clientTicket, err := base64.StdEncoding.DecodeString(reply.ClientTicket)
	if err != nil {
		t.Fatalf("decode client ticket: %v", err)
	}
	serverTicket, err := base64.StdEncoding.DecodeString(reply.ServerTicket)
	if err != nil {
		t.Fatalf("decode server ticket: %v", err)
	}
	if len(clientTicket) != 0x91 || len(serverTicket) != 0x80 {
		t.Fatalf("ticket lengths = %d/%d", len(clientTicket), len(serverTicket))
	}
	wantMagic := []byte{0xde, 0xad, 0xbd, 0xef}
	if string(clientTicket[:4]) != string(wantMagic) {
		t.Fatalf("client ticket magic = %x", clientTicket[:4])
	}
}

func TestDemonwareAuthMintsIndependentSessionKeys(t *testing.T) {
	srv := New(Config{})
	var previous []byte
	for range 2 {
		r := httptest.NewRequest(nethttp.MethodPost, "https://panther-ps3-auth3.dev.demonware.net/auth/", nil)
		w := httptest.NewRecorder()
		srv.ServeHTTP(w, r)
		var reply struct {
			Client string `json:"client_ticket"`
			Server string `json:"server_ticket"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &reply); err != nil {
			t.Fatal(err)
		}
		client, e1 := base64.StdEncoding.DecodeString(reply.Client)
		server, e2 := base64.StdEncoding.DecodeString(reply.Server)
		if e1 != nil || e2 != nil || len(client) != 0x91 || len(server) != 0x80 {
			t.Fatal("invalid tickets")
		}
		key := client[0x61:0x79]
		if string(key) != string(server[0x20:0x38]) || string(key) == string(previous) || string(key) == string(make([]byte, 24)) {
			t.Fatal("session key reused or tickets disagree")
		}
		previous = append([]byte(nil), key...)
	}
}

// The retail branch must advertise the current server clock and the same
// configured credential lifetime as the local branch, not captured timestamps.
func TestSignOnHandlerLiveExpiry(t *testing.T) {
	for _, retail := range []bool{false, true} {
		srv := New(Config{SignOn: signon.Options{RetailRoot: retail, RetailKeys: retail, RefreshSeconds: 123}})
		before := time.Now().Unix()
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, httptest.NewRequest(nethttp.MethodPost, "https://local/SignOn", nil))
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
					if child.Number == 5 {
						expiry = child.Value
					}
					if child.Number == 11 {
						lifetime = child.Value
					}
				}
			}
		}
		if lifetime != 123 || int64(expiry)-123 < before || int64(expiry)-123 > after {
			t.Fatalf("retail=%v stale expiry=%d lifetime=%d window=%d..%d", retail, expiry, lifetime, before, after)
		}
		if retail && (now+123 != expiry || int64(now) < before || int64(now) > after) {
			t.Fatalf("retail clock %d disagrees with expiry %d", now, expiry)
		}
	}
}
