package manifest

import (
	"bytes"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/binary"
	"testing"
)

func TestOrbisCatalogAuthenticatesExactBytes(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	doc := Document{Content: Content{GUID: "orbis-build-test", Packages: []Package{{Namespace: BasePackageNamespace, ID: 101, Name: "ps4_region_0065_0.pkg", HeaderID64: 12345}}}}
	body, err := doc.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(body)
	sig, err := rsa.SignPSS(rand.Reader, key, crypto.SHA256, digest[:], &rsa.PSSOptions{SaltLength: 16})
	if err != nil {
		t.Fatal(err)
	}
	signed := append(binary.LittleEndian.AppendUint64(nil, 1), sig...)
	signed = append(signed, body...)
	verified, err := ReadOrbisCatalog(bytes.NewReader(signed), &key.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	if verified.GUID != doc.Content.GUID || !bytes.Equal(verified.Payload(), body) {
		t.Fatal("signed catalog changed on delivery")
	}
	for _, pos := range []int{0, 111, len(signed) - 1} {
		changed := bytes.Clone(signed)
		changed[pos] ^= 1
		if _, err := ReadOrbisCatalog(bytes.NewReader(changed), &key.PublicKey); err == nil {
			t.Fatalf("accepted modified catalog at byte %d", pos)
		}
	}
}
