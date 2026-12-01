package http

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/base64"
	"encoding/binary"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/deatil/go-cryptobin/elliptic/koblitz"
	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/internal/httpcommon"
	"github.com/kallsyms/ad-astra/internal/wire"
	"github.com/kallsyms/ad-astra/v2/internal/observability"
	"github.com/kallsyms/ad-astra/v2/internal/rpcnauth"
	"github.com/prometheus/client_golang/prometheus/promhttp"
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
	server := New(Config{RPCN: verifier, IssueLogin: func(context.Context, string, string, string, time.Time, bapwire.ClientBuild) ([]byte, error) {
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

func signedTestRPCNTicket(t *testing.T, key *ecdsa.PrivateKey, cookie []byte) []byte {
	t.Helper()
	number := func(n uint64, size int) []byte {
		b := make([]byte, 8)
		binary.BigEndian.PutUint64(b, n)
		return b[8-size:]
	}
	pad := func(v string, size int) []byte { b := make([]byte, size); copy(b, v); return b }
	tlv := func(kind uint16, b []byte) []byte {
		out := make([]byte, 4)
		binary.BigEndian.PutUint16(out, kind)
		binary.BigEndian.PutUint16(out[2:], uint16(len(b)))
		return append(out, b...)
	}
	now := time.Now()
	fields := []struct {
		k uint16
		b []byte
	}{
		{8, pad("1", 20)},
		{1, number(256, 4)},
		{7, number(uint64(now.Add(-time.Minute).UnixMilli()), 8)},
		{7, number(uint64(now.Add(14*time.Minute).UnixMilli()), 8)},
		{2, number(42, 8)},
		{4, pad("AliceRPCN", 32)},
		{8, pad("us", 4)},
		{4, pad("un", 4)},
		{8, pad("UP0002-BLUS31181_00", 24)},
		{1, number(0, 4)},
	}
	if cookie != nil {
		fields = append(fields, struct {
			k uint16
			b []byte
		}{8, cookie})
	}
	fields = append(fields, struct {
		k uint16
		b []byte
	}{0, nil}, struct {
		k uint16
		b []byte
	}{0, nil})
	var body []byte
	for _, f := range fields {
		body = append(body, tlv(f.k, f.b)...)
	}
	body = tlv(0x3000, body)
	sum := sha256.Sum224(body)
	sig, err := ecdsa.SignASN1(rand.Reader, key, sum[:])
	if err != nil {
		t.Fatal(err)
	}
	trailer := tlv(0x3002, append(tlv(8, []byte("RPCN")), tlv(8, sig)...))
	header := append(number(0x21010000, 4), number(uint64(len(body)+len(trailer)), 4)...)
	return append(append(header, body...), trailer...)
}

func testRPCNVerifier(t *testing.T) (*rpcnauth.Verifier, *ecdsa.PrivateKey) {
	t.Helper()
	key, err := ecdsa.GenerateKey(koblitz.P224k1(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	oid, _ := asn1.Marshal(koblitz.OIDNamedCurveSecp224k1)
	//lint:ignore SA1019 RPCN requires secp224k1, unsupported by the modern standard-library ECDSA and ECDH key APIs.
	point := elliptic.Marshal(key.Curve, key.X, key.Y)
	der, err := asn1.Marshal(struct {
		Algorithm pkix.AlgorithmIdentifier
		Key       asn1.BitString
	}{
		pkix.AlgorithmIdentifier{
			Algorithm:  asn1.ObjectIdentifier{1, 2, 840, 10045, 2, 1},
			Parameters: asn1.RawValue{FullBytes: oid},
		},
		asn1.BitString{Bytes: point, BitLength: len(point) * 8},
	})
	if err != nil {
		t.Fatal(err)
	}
	v, err := rpcnauth.New(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}), "UP0002-BLUS31181_00")
	if err != nil {
		t.Fatal(err)
	}
	return v, key
}

func TestRPCNLinkingTicketRejectedByGameEndpointsAndTrackedInMetrics(t *testing.T) {
	verifier, key := testRPCNVerifier(t)
	metrics := observability.New("game", nil)
	server := New(Config{
		Metrics: metrics,
		RPCN:    verifier,
		IssueLogin: func(context.Context, string, string, string, time.Time, bapwire.ClientBuild) ([]byte, error) {
			return []byte("session-blob"), nil
		},
		LoginTokenKeys: func(context.Context, []byte) (bapwire.TokenKeys, error) {
			return bapwire.TokenKeys{}, nil
		},
	})

	linkingTicket := signedTestRPCNTicket(t, key, []byte("ad-astra:link:some-challenge"))
	gameTicket := signedTestRPCNTicket(t, key, nil)

	signOnBody := func(ticket []byte) []byte {
		enc := wire.NewEncoder()
		enc.Bytes(2, ticket)
		return enc.BytesValue()
	}
	demonwareBody := func(ticket []byte) []byte {
		return []byte(`{"extra_data":{"token":"` + base64.StdEncoding.EncodeToString(ticket) + `"}}`)
	}

	for _, tc := range []struct {
		name   string
		url    string
		body   []byte
		status int
	}{
		{"signon-linking-rejected", "https://www1.signon.deadorbit.net/SignOn", signOnBody(linkingTicket), http.StatusUnauthorized},
		{"demonware-linking-rejected", "https://panther-ps3-auth3.dev.demonware.net/auth/", demonwareBody(linkingTicket), http.StatusUnauthorized},
		{"signon-game-accepted", "https://www1.signon.deadorbit.net/SignOn", signOnBody(gameTicket), http.StatusOK},
		{"demonware-game-accepted", "https://panther-ps3-auth3.dev.demonware.net/auth/", demonwareBody(gameTicket), http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, tc.url, bytes.NewReader(tc.body))
			w := httptest.NewRecorder()
			server.ServeHTTP(w, r)
			if w.Code != tc.status {
				t.Fatalf("status = %d, want %d (body=%s)", w.Code, tc.status, w.Body.String())
			}
		})
	}

	scrape := httptest.NewRecorder()
	promhttp.HandlerFor(metrics.Registry, promhttp.HandlerOpts{}).ServeHTTP(scrape, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	body := scrape.Body.String()
	for _, want := range []string{
		`ad_astra_auth_attempts_total{mechanism="rpcn_signon",result="rejected",service="game"} 1`,
		`ad_astra_auth_attempts_total{mechanism="rpcn_signon",result="success",service="game"} 1`,
		`ad_astra_auth_attempts_total{mechanism="rpcn_demonware",result="rejected",service="game"} 1`,
		`ad_astra_auth_attempts_total{mechanism="rpcn_demonware",result="success",service="game"} 1`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("missing expected metric %s", want)
		}
	}
}
