package http

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	nethttp "net/http"
	"net/http/httptest"
	"testing"

	"github.com/kallsyms/d1-server/v2/internal/signon"
	"github.com/kallsyms/d1-server/v2/internal/wire"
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
	fields, err := wire.Parse(rec.Body.Bytes())
	if err != nil {
		t.Fatalf("parse manifest: %v", err)
	}
	if len(fields) != 1 || fields[0].Number != 5 || string(fields[0].Bytes) != "d1-local-config" {
		t.Fatalf("manifest fields = %s", wire.Summary(fields))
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
