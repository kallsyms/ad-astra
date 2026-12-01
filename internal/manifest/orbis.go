package manifest

import (
	"bytes"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/binary"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// OrbisCatalog keeps the signed bytes and the GUID advertised during SignOn
// together. The client adapter independently checks the same signed envelope.
type OrbisCatalog struct {
	Body []byte
	GUID string
}

func OrbisPublicKey(publicKeyPath string) (*rsa.PublicKey, error) {
	if publicKeyPath == "" {
		return loadManifestPublicKey()
	}
	keyPEM, err := os.ReadFile(publicKeyPath)
	if err != nil {
		return nil, err
	}
	block, rest := pem.Decode(keyPEM)
	if block == nil || block.Type != "PUBLIC KEY" || len(bytes.TrimSpace(rest)) != 0 {
		return nil, errors.New("expected one Orbis CDN public key")
	}
	key, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	pub, ok := key.(*rsa.PublicKey)
	if !ok || pub.N.BitLen() != 2048 || pub.E != 65537 {
		return nil, errors.New("the Orbis CDN requires RSA-2048 with exponent 65537")
	}
	return pub, nil
}

func LoadOrbisCatalog(path, publicKeyPath string) (*OrbisCatalog, error) {
	pub, err := OrbisPublicKey(publicKeyPath)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return ReadOrbisCatalog(f, pub)
}

func (c *OrbisCatalog) Payload() []byte { return c.Body[signedEnvelopeSize:] }

func ReadOrbisCatalog(r io.Reader, pub *rsa.PublicKey) (*OrbisCatalog, error) {
	body, err := io.ReadAll(io.LimitReader(r, maxManifestSize+1))
	if err != nil {
		return nil, err
	}
	if len(body) <= signedEnvelopeSize || len(body) > maxManifestSize || binary.LittleEndian.Uint64(body[:8]) != 1 {
		return nil, errors.New("invalid signed Orbis manifest envelope")
	}
	payload := body[signedEnvelopeSize:]
	hash := sha256.Sum256(payload)
	if err = rsa.VerifyPSS(pub, crypto.SHA256, hash[:], body[8:signedEnvelopeSize], &rsa.PSSOptions{SaltLength: 16, Hash: crypto.SHA256}); err != nil {
		return nil, fmt.Errorf("invalid Orbis CDN signature: %w", err)
	}
	doc, err := Parse(payload)
	if err != nil {
		return nil, err
	}
	if len(doc.Content.Packages) == 0 {
		return nil, errors.New("empty Orbis package catalog")
	}
	for _, p := range doc.Content.Packages {
		if !strings.HasPrefix(p.Name, "ps4_") {
			return nil, fmt.Errorf("unexpected Orbis package %q", p.Name)
		}
	}
	return &OrbisCatalog{Body: body, GUID: doc.Content.GUID}, nil
}
