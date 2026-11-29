package accountservice

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/base64"
	"encoding/binary"
	"encoding/pem"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"testing"
	"time"

	"github.com/deatil/go-cryptobin/elliptic/koblitz"
	"github.com/kallsyms/ad-astra/v2/internal/rpcnauth"
)

// Same NP ticket wire contract as rpcnauth's verifier tests, signed afresh for
// each HTTP linking test. No live RPCN credential is included in the repository.
func linkingTicket(t *testing.T, challenge string) (*rpcnauth.Verifier, []byte) {
	t.Helper()
	key, e := ecdsa.GenerateKey(koblitz.P224k1(), rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	oid, _ := asn1.Marshal(koblitz.OIDNamedCurveSecp224k1)
	//lint:ignore SA1019 RPCN requires secp224k1, unsupported by the modern standard-library ECDSA and ECDH key APIs.
	point := elliptic.Marshal(key.Curve, key.X, key.Y)
	der, e := asn1.Marshal(struct {
		Algorithm pkix.AlgorithmIdentifier
		Key       asn1.BitString
	}{pkix.AlgorithmIdentifier{Algorithm: asn1.ObjectIdentifier{1, 2, 840, 10045, 2, 1}, Parameters: asn1.RawValue{FullBytes: oid}}, asn1.BitString{Bytes: point, BitLength: len(point) * 8}})
	if e != nil {
		t.Fatal(e)
	}
	v, e := rpcnauth.New(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}), "UP0002-BLUS31181_00")
	if e != nil {
		t.Fatal(e)
	}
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
	}{{8, pad("1", 20)}, {1, number(256, 4)}, {7, number(uint64(now.Add(-time.Minute).UnixMilli()), 8)}, {7, number(uint64(now.Add(14*time.Minute).UnixMilli()), 8)}, {2, number(42, 8)}, {4, pad("AliceRPCN", 32)}, {8, pad("us", 4)}, {4, pad("un", 4)}, {8, pad("UP0002-BLUS31181_00", 24)}, {1, number(0, 4)}, {8, []byte("ad-astra:link:" + challenge)}, {0, nil}, {0, nil}}
	var body []byte
	for _, f := range fields {
		body = append(body, tlv(f.k, f.b)...)
	}
	body = tlv(0x3000, body)
	sum := sha256.Sum224(body)
	sig, e := ecdsa.SignASN1(rand.Reader, key, sum[:])
	if e != nil {
		t.Fatal(e)
	}
	trailer := tlv(0x3002, append(tlv(8, []byte("RPCN")), tlv(8, sig)...))
	header := append(number(0x21010000, 4), number(uint64(len(body)+len(trailer)), 4)...)
	return v, append(append(header, body...), trailer...)
}

var rpcnChallengePattern = regexp.MustCompile(`--challenge "([^"]+)"`)

func accountChallenge(t *testing.T, client *http.Client, ts *httptest.Server) (string, string) {
	t.Helper()
	resp, err := client.Get(ts.URL + "/account")
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	cm := rpcnChallengePattern.FindSubmatch(raw)
	if len(cm) != 2 {
		t.Fatalf("missing RPCN challenge in /account: %s", raw)
	}
	csrfM := csrfPattern.FindSubmatch(raw)
	if len(csrfM) != 2 {
		t.Fatalf("missing CSRF token in /account")
	}
	return string(cm[1]), string(csrfM[1])
}

func TestSignedRPCNTicketLinkHTTP(t *testing.T) {
	s, ts := testService(t)
	alice, csrf := registerBrowser(t, ts, "alice")
	challenge, pageCSRF := accountChallenge(t, alice, ts)
	if challenge == "" || challenge == csrf || challenge == pageCSRF {
		t.Fatalf("RPCN linking challenge must be distinct from session CSRF token: challenge=%q csrf=%q", challenge, csrf)
	}
	// A ticket signed with the CSRF token instead of the dedicated RPCN challenge must be rejected.
	csrfVerifier, csrfTicket := linkingTicket(t, csrf)
	s.Config.RPCN = csrfVerifier
	resp, e := alice.PostForm(ts.URL+"/links/rpcn", url.Values{"csrf": {csrf}, "ticket": {base64.StdEncoding.EncodeToString(csrfTicket)}})
	if e != nil {
		t.Fatal(e)
	}
	resp.Body.Close()
	if resp.StatusCode != 401 {
		t.Fatalf("accepted RPCN ticket bound to CSRF token instead of dedicated challenge: %d", resp.StatusCode)
	}

	v, ticket := linkingTicket(t, challenge)
	s.Config.RPCN = v
	// An intercepted linking proof must fail even before its RPCN identity is
	// linked anywhere. The account uniqueness constraint is not the defense.
	attacker, attackerCSRF := registerBrowser(t, ts, "attacker")
	rejected, err := attacker.PostForm(ts.URL+"/links/rpcn", url.Values{"csrf": {attackerCSRF}, "ticket": {base64.StdEncoding.EncodeToString(ticket)}})
	if err != nil {
		t.Fatal(err)
	}
	rejected.Body.Close()
	if rejected.StatusCode != 401 {
		t.Fatal("claimed unlinked RPCN identity", rejected.StatusCode)
	}
	// The owner's own session and challenge, with one signed identity byte
	// changed: only the signature check can reject it.
	tampered := append([]byte(nil), ticket...)
	nameOffset := bytes.Index(tampered, []byte("AliceRPCN"))
	if nameOffset < 0 {
		t.Fatal("fixture lacks its signed online name")
	}
	tampered[nameOffset] ^= 1
	resp, e = alice.PostForm(ts.URL+"/links/rpcn", url.Values{"csrf": {csrf}, "ticket": {base64.StdEncoding.EncodeToString(tampered)}})
	if e != nil {
		t.Fatal(e)
	}
	resp.Body.Close()
	if resp.StatusCode != 401 {
		t.Fatal("accepted a ticket whose signed identity was changed", resp.StatusCode)
	}
	resp, e = alice.PostForm(ts.URL+"/links/rpcn", url.Values{"csrf": {csrf}, "ticket": {base64.StdEncoding.EncodeToString(ticket)}})
	if e != nil {
		t.Fatal(e)
	}
	resp.Body.Close()
	if resp.StatusCode != 303 {
		t.Fatal(resp.StatusCode)
	}
	// Linking rotates the RPCN challenge without invalidating the session CSRF token.
	nextChallenge, nextCSRF := accountChallenge(t, alice, ts)
	if nextChallenge == challenge {
		t.Fatal("RPCN linking challenge was not rotated after link")
	}
	if nextCSRF != csrf {
		t.Fatal("RPCN linking unexpectedly rotated session CSRF token")
	}
	replay, e := alice.PostForm(ts.URL+"/links/rpcn", url.Values{"csrf": {csrf}, "ticket": {base64.StdEncoding.EncodeToString(ticket)}})
	if e != nil {
		t.Fatal(e)
	}
	replay.Body.Close()
	if replay.StatusCode != 401 {
		t.Fatalf("replayed old linking ticket after rotation: %d", replay.StatusCode)
	}
	bob, bobCSRF := registerBrowser(t, ts, "bobby")
	resp, e = bob.PostForm(ts.URL+"/links/rpcn", url.Values{"csrf": {bobCSRF}, "ticket": {base64.StdEncoding.EncodeToString(ticket)}})
	if e != nil {
		t.Fatal(e)
	}
	resp.Body.Close()
	if resp.StatusCode != 401 {
		t.Fatal("linked another user's RPCN account", resp.StatusCode)
	}
}
