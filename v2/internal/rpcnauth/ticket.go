// Package rpcnauth verifies the signed NP tickets minted by RPCN. Ticket
// encoding/signing is defined in RipleyTom/rpcn src/server/client/ticket.rs.
package rpcnauth

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/binary"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"time"

	"github.com/deatil/go-cryptobin/elliptic/koblitz"
)

type Identity struct {
	Issuer, UserID, OnlineID string
	Expires                  time.Time
	Cookie                   []byte
}
type Verifier struct {
	key             *ecdsa.PublicKey
	issuer, service string
}

// New pins an operator-supplied RPCN public key. RPCN's production key uses
// secp224k1 (not Go's NIST P224) and SHA224; unsigned tickets never authenticate.
func New(publicPEM []byte, service string) (*Verifier, error) {
	if service == "" || len(service) > 24 {
		return nil, errors.New("RPCN service ID must contain 1..24 bytes")
	}
	block, rest := pem.Decode(publicPEM)
	if block == nil || block.Type != "PUBLIC KEY" || len(bytes.TrimSpace(rest)) != 0 {
		return nil, errors.New("expected one RPCN PUBLIC KEY PEM")
	}
	var spki struct {
		Algorithm pkix.AlgorithmIdentifier
		Key       asn1.BitString
	}
	rest, err := asn1.Unmarshal(block.Bytes, &spki)
	if err != nil || len(rest) != 0 {
		return nil, errors.New("invalid RPCN public key")
	}
	var curveOID asn1.ObjectIdentifier
	rest, err = asn1.Unmarshal(spki.Algorithm.Parameters.FullBytes, &curveOID)
	if err != nil || len(rest) != 0 || !spki.Algorithm.Algorithm.Equal(asn1.ObjectIdentifier{1, 2, 840, 10045, 2, 1}) || !curveOID.Equal(koblitz.OIDNamedCurveSecp224k1) {
		return nil, errors.New("RPCN key must use secp224k1")
	}
	curve := koblitz.P224k1()
	//lint:ignore SA1019 RPCN requires secp224k1, unsupported by the modern standard-library ECDSA and ECDH key APIs.
	x, y := elliptic.Unmarshal(curve, spki.Key.Bytes)
	if x == nil || spki.Key.BitLength != len(spki.Key.Bytes)*8 {
		return nil, errors.New("invalid RPCN public point")
	}
	fingerprint := sha256.Sum256(block.Bytes)
	//lint:ignore SA1019 RPCN requires secp224k1, unsupported by the modern standard-library ECDSA and ECDH key APIs.
	return &Verifier{&ecdsa.PublicKey{Curve: curve, X: x, Y: y}, hex.EncodeToString(fingerprint[:]), service}, nil
}

type field struct {
	kind      uint16
	body, raw []byte
}

func fields(b []byte) ([]field, error) {
	var out []field
	for len(b) > 0 {
		if len(b) < 4 {
			return nil, errors.New("truncated ticket field")
		}
		n := int(binary.BigEndian.Uint16(b[2:4]))
		if n > len(b)-4 {
			return nil, errors.New("truncated ticket value")
		}
		out = append(out, field{binary.BigEndian.Uint16(b), b[4 : 4+n], b[:4+n]})
		b = b[4+n:]
		if len(out) > 32 {
			return nil, errors.New("too many ticket fields")
		}
	}
	return out, nil
}
func paddedString(b []byte) (string, error) {
	i := bytes.IndexByte(b, 0)
	if i < 0 {
		i = len(b)
	}
	for _, c := range b[i:] {
		if c != 0 {
			return "", errors.New("invalid string padding")
		}
	}
	for _, c := range b[:i] {
		if c < 0x21 || c > 0x7e {
			return "", errors.New("invalid identity string")
		}
	}
	if i == 0 {
		return "", errors.New("empty identity string")
	}
	return string(b[:i]), nil
}
func (v *Verifier) Verify(ticket []byte, now time.Time) (Identity, error) {
	fail := Identity{}
	if len(ticket) < 8 || len(ticket) > 4096 || binary.BigEndian.Uint32(ticket) != 0x21010000 || int(binary.BigEndian.Uint32(ticket[4:])) != len(ticket)-8 {
		return fail, errors.New("invalid NP ticket envelope")
	}
	top, err := fields(ticket[8:])
	if err != nil || len(top) != 2 || top[0].kind != 0x3000 || top[1].kind != 0x3002 {
		return fail, errors.New("invalid NP ticket sections")
	}
	sig, err := fields(top[1].body)
	if err != nil || len(sig) != 2 || sig[0].kind != 8 || string(sig[0].body) != "RPCN" || sig[1].kind != 8 {
		return fail, errors.New("unsigned or non-RPCN ticket")
	}
	digest := sha256.Sum224(top[0].raw)
	if !ecdsa.VerifyASN1(v.key, digest[:], sig[1].body) {
		return fail, errors.New("invalid RPCN ticket signature")
	}
	f, err := fields(top[0].body)
	if err != nil || len(f) < 12 || len(f) > 13 {
		return fail, errors.New("invalid RPCN identity fields")
	}
	kinds := []uint16{8, 1, 7, 7, 2, 4, 8, 4, 8, 1}
	sizes := []int{20, 4, 8, 8, 8, 32, 4, 4, 24, 4}
	for i, k := range kinds {
		if f[i].kind != k || len(f[i].body) != sizes[i] {
			return fail, fmt.Errorf("invalid RPCN field %d", i)
		}
	}
	if len(f) == 13 && f[10].kind != 8 {
		return fail, errors.New("invalid RPCN cookie")
	}
	for _, x := range f[len(f)-2:] {
		if x.kind != 0 || len(x.body) != 0 {
			return fail, errors.New("invalid RPCN trailer")
		}
	}
	issued := binary.BigEndian.Uint64(f[2].body)
	expiry := binary.BigEndian.Uint64(f[3].body)
	ms := now.UnixMilli()
	if ms < 0 || issued > uint64(ms+30000) || expiry <= uint64(ms) || expiry <= issued || expiry-issued > 15*60*1000 {
		return fail, errors.New("expired or invalid RPCN ticket lifetime")
	}
	service, err := paddedString(f[8].body)
	if err != nil || service != v.service {
		return fail, errors.New("wrong RPCN service")
	}
	name, err := paddedString(f[5].body)
	if err != nil {
		return fail, err
	}
	uid := binary.BigEndian.Uint64(f[4].body)
	if uid == 0 {
		return fail, errors.New("invalid RPCN user ID")
	}
	identity := Identity{Issuer: v.issuer, UserID: fmt.Sprint(uid), OnlineID: name, Expires: time.UnixMilli(int64(expiry))}
	if len(f) == 13 {
		identity.Cookie = append([]byte(nil), f[10].body...)
	}
	return identity, nil
}
