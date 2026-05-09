package http

import (
	"encoding/base64"
	"encoding/json"
	nethttp "net/http"
	"net/http/httptest"
	"testing"

	"github.com/kallsyms/d1-server/internal/signon"
	"github.com/kallsyms/d1-server/internal/wire"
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
	if len(fields) != 4 {
		t.Fatalf("fields = %s", wire.Summary(fields))
	}
	if fields[0].Number != 1 || fields[0].Value != 0 {
		t.Fatalf("result field = %+v", fields[0])
	}
	if fields[1].Number != 2 || fields[1].Type != wire.TypeBytes {
		t.Fatalf("success field = %+v", fields[1])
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
