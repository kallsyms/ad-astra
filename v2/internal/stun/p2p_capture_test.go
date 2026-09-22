package stun

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/binary"
	"github.com/kallsyms/ad-astra/internal/stunwire"
	"testing"
)

func TestCapturedP2PFramingAndAuthentication(t *testing.T) {
	key := bytes.Repeat([]byte{0x29}, 16)
	macKey := bytes.Repeat([]byte{0x61}, 24)
	plain := []byte{0x02, 0xda, 0x05, 0xb8, 0xff, 0xc0} // retail-shaped compact control data
	packet := make([]byte, 34)
	copy(packet, []byte{6, 2, 0x42, 0xdf, 4, 0, 0, 0})
	binary.LittleEndian.PutUint16(packet[16:18], uint16(len(plain)))
	padded := bytes.Repeat([]byte{1}, 16)
	copy(padded, plain)
	block, _ := aes.NewCipher(key)
	// Direct construction follows b5a7a0: Tiger(sequenceLE || wireTag), first16.
	iv := stunwire.TigerDigest([]byte{4, 0, 0, 0, 0x42, 0xdf}, false)[:16]
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(packet[18:], padded)
	candidate := demonwareBDDTLSKeyCandidate{HMACKey: macKey, HMACKind: stunwire.HMACMurmurBEBlocksLETailBEOut}
	copy(packet[8:16], candidate.PacketHMAC(stunwire.DemonwareBDDTLSHMACInputWithoutTag(packet)))
	got, err := DecodeCapturedP2P(packet, key, macKey)
	if err != nil || !bytes.Equal(got, plain) {
		t.Fatal(got, err)
	}
	for _, offset := range []int{2, 4, 8, 16, 18, 33} {
		bad := append([]byte(nil), packet...)
		bad[offset] ^= 1
		if _, err := DecodeCapturedP2P(bad, key, macKey); err == nil {
			t.Fatalf("tampered byte %d accepted", offset)
		}
	}
	for _, n := range []int{0, 17, 18, 33} {
		if _, err := DecodeCapturedP2P(packet[:n], key, macKey); err == nil {
			t.Fatal("truncated frame accepted", n)
		}
	}
	if _, err := DecodeCapturedP2P(packet, bytes.Repeat([]byte{0}, 16), macKey); err == nil {
		t.Fatal("wrong cipher key accepted")
	}
}
