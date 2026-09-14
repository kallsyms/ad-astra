package rpcnauth

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/binary"
	"encoding/pem"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/deatil/go-cryptobin/elliptic/koblitz"
)

func tlv(k uint16, b []byte) []byte {
	out := make([]byte, 4)
	binary.BigEndian.PutUint16(out, k)
	binary.BigEndian.PutUint16(out[2:], uint16(len(b)))
	return append(out, b...)
}
func number(n uint64, size int) []byte {
	b := make([]byte, 8)
	binary.BigEndian.PutUint64(b, n)
	return b[8-size:]
}
func padded(s string, n int) []byte { b := make([]byte, n); copy(b, s); return b }
func testVerifier(t *testing.T) (*Verifier, *ecdsa.PrivateKey) {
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
	}{pkix.AlgorithmIdentifier{Algorithm: asn1.ObjectIdentifier{1, 2, 840, 10045, 2, 1}, Parameters: asn1.RawValue{FullBytes: oid}}, asn1.BitString{Bytes: point, BitLength: len(point) * 8}})
	if err != nil {
		t.Fatal(err)
	}
	v, err := New(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}), "UP0002-BLUS31181_00")
	if err != nil {
		t.Fatal(err)
	}
	return v, key
}
func testTicket(t *testing.T, key *ecdsa.PrivateKey, now time.Time, service string) []byte {
	t.Helper()
	var body []byte
	fs := []field{{8, padded("1", 20), nil}, {1, number(256, 4), nil}, {7, number(uint64(now.Add(-time.Minute).UnixMilli()), 8), nil}, {7, number(uint64(now.Add(14*time.Minute).UnixMilli()), 8), nil}, {2, number(42, 8), nil}, {4, padded("TestPlayer", 32), nil}, {8, padded("br", 4), nil}, {4, padded("un", 4), nil}, {8, padded(service, 24), nil}, {1, number(0, 4), nil}, {8, []byte("cookie"), nil}, {0, nil, nil}, {0, nil, nil}}
	for _, f := range fs {
		body = append(body, tlv(f.kind, f.body)...)
	}
	body = tlv(0x3000, body)
	hash := sha256.Sum224(body)
	sig, err := ecdsa.SignASN1(rand.Reader, key, hash[:])
	if err != nil {
		t.Fatal(err)
	}
	trailer := tlv(0x3002, append(tlv(8, []byte("RPCN")), tlv(8, sig)...))
	header := append(number(0x21010000, 4), number(uint64(len(body)+len(trailer)), 4)...)
	return append(append(header, body...), trailer...)
}
func TestSignedTicketValidation(t *testing.T) {
	v, key := testVerifier(t)
	now := time.Now()
	ticket := testTicket(t, key, now, v.service)
	id, err := v.Verify(ticket, now)
	if err != nil || id.UserID != "42" || id.OnlineID != "TestPlayer" {
		t.Fatalf("identity %+v: %v", id, err)
	}
	for _, c := range []struct {
		name string
		b    []byte
		now  time.Time
	}{
		{"expired", ticket, now.Add(15 * time.Minute)}, {"future", ticket, now.Add(-2 * time.Minute)},
		{"wrong service", testTicket(t, key, now, "other-game"), now}, {"truncated", ticket[:len(ticket)-1], now},
		{"trailing", append(append([]byte(nil), ticket...), 0), now},
	} {
		t.Run(c.name, func(t *testing.T) {
			if _, err := v.Verify(c.b, c.now); err == nil {
				t.Fatal("accepted invalid ticket")
			}
		})
	}
	// Every signed byte is authenticated, including identities and the service.
	for i := 8; i < len(ticket); i++ {
		bad := append([]byte(nil), ticket...)
		bad[i] ^= 0x80
		if _, err := v.Verify(bad, now); err == nil {
			t.Fatalf("accepted mutation at %d", i)
		}
	}
	other, _ := testVerifier(t)
	if _, err := other.Verify(ticket, now); err == nil {
		t.Fatal("accepted untrusted issuer")
	}
}
func FuzzTicket(f *testing.F) {
	f.Add([]byte{0x21, 1, 0, 0})
	f.Fuzz(func(t *testing.T, b []byte) { v, _ := testVerifier(t); v.Verify(b, time.Now()) })
}

// Independent crypto implementation: RPCN uses OpenSSL, so verify an OpenSSL
// signature too rather than relying only on Go signing/verifying itself.
func TestOpenSSLSignatureCompatibility(t *testing.T) {
	if _, err := exec.LookPath("openssl"); err != nil {
		t.Skip("openssl unavailable")
	}
	dir := t.TempDir()
	private := filepath.Join(dir, "private.pem")
	public := filepath.Join(dir, "public.pem")
	run := func(args ...string) {
		t.Helper()
		if b, err := exec.Command("openssl", args...).CombinedOutput(); err != nil {
			t.Fatalf("openssl: %v %s", err, b)
		}
	}
	run("ecparam", "-name", "secp224k1", "-genkey", "-noout", "-out", private)
	run("pkey", "-in", private, "-pubout", "-out", public)
	pemBytes, err := os.ReadFile(public)
	if err != nil {
		t.Fatal(err)
	}
	v, err := New(pemBytes, "UP0002-BLUS31181_00")
	if err != nil {
		t.Fatal(err)
	}
	_, goKey := testVerifier(t)
	now := time.Now()
	template := testTicket(t, goKey, now, v.service)
	parts, err := fields(template[8:])
	if err != nil {
		t.Fatal(err)
	}
	message := filepath.Join(dir, "message")
	sigPath := filepath.Join(dir, "signature")
	if err = os.WriteFile(message, parts[0].raw, 0600); err != nil {
		t.Fatal(err)
	}
	run("dgst", "-sha224", "-sign", private, "-out", sigPath, message)
	sig, err := os.ReadFile(sigPath)
	if err != nil {
		t.Fatal(err)
	}
	body := append(append([]byte(nil), parts[0].raw...), tlv(0x3002, append(tlv(8, []byte("RPCN")), tlv(8, sig)...))...)
	ticket := append(append(number(0x21010000, 4), number(uint64(len(body)), 4)...), body...)
	if _, err = v.Verify(ticket, now); err != nil {
		t.Fatalf("OpenSSL RPCN signature rejected: %v", err)
	}
}
