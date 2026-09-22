package http

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/httpcommon"
	"github.com/kallsyms/ad-astra/internal/wire"
	"github.com/kallsyms/ad-astra/v2/internal/rpcnauth"
)

func TestSecureHTTPRejectsUnauthenticatedRequests(t *testing.T) {
	// Public key from RipleyTom/rpcn ticket_public.pem, not a private credential.
	key, err := os.ReadFile("testdata/rpcn-public.pem")
	if err != nil {
		t.Fatal(err)
	}
	verifier, err := rpcnauth.New(key, "UP0002-BLUS31181_00")
	if err != nil {
		t.Fatal(err)
	}
	server := New(Config{RPCN: verifier, IssueLogin: func(context.Context, string, string, string, time.Time) ([]byte, error) {
		t.Fatal("issued login without verified identity")
		return nil, nil
	}})
	duplicate := wire.NewEncoder()
	duplicate.Bytes(2, []byte("one"))
	duplicate.Bytes(2, []byte("two"))
	for _, c := range []struct {
		name, url string
		body      []byte
		status    int
	}{
		{"missing", "https://www1.signon.deadorbit.net/SignOn", nil, 401},
		{"duplicate", "https://www1.signon.deadorbit.net/SignOn", duplicate.BytesValue(), 400},
		{"cleartext", "http://www1.signon.deadorbit.net/SignOn", nil, 403},
		{"bdAuth", "https://panther-ps3-auth3.dev.demonware.net/auth/", []byte(`{"extra_data":{"token":"AAAA"}}`), 401},
		{"oversized", "https://www1.signon.deadorbit.net/SignOn", bytes.Repeat([]byte{0}, httpcommon.MaxRequestBody+1), 413},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, c.url, bytes.NewReader(c.body))
			w := httptest.NewRecorder()
			server.ServeHTTP(w, r)
			if w.Code != c.status {
				t.Fatalf("status %d want %d", w.Code, c.status)
			}
		})
	}
}
