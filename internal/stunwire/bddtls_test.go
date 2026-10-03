package stunwire

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/binary"
	"testing"
)

func TestBDDTLSFramingAndAuthentication(t *testing.T) {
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
	iv := TigerDigest([]byte{4, 0, 0, 0, 0x42, 0xdf}, false)[:16]
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(packet[18:], padded)
	copy(packet[8:16], PacketMAC(macKey, BDDTLSAuthenticationInput(packet), HMACMurmurBEBlocksLETailBEOut))
	got, err := DecodeBDDTLSData(packet, key, macKey)
	if err != nil || !bytes.Equal(got, plain) {
		t.Fatal(got, err)
	}
	encoded, err := EncryptBDDTLSData(key, macKey, []byte{0x42, 0xdf}, 4, plain)
	if err != nil || !bytes.Equal(encoded, packet) {
		t.Fatalf("encoder differs from independent byte-1 CBC construction: %x %v", encoded, err)
	}
	for _, offset := range []int{0, 1, 2, 4, 8, 16, 18, 33} {
		bad := append([]byte(nil), packet...)
		bad[offset] ^= 1
		if _, err := DecodeBDDTLSData(bad, key, macKey); err == nil {
			t.Fatalf("tampered byte %d accepted", offset)
		}
	}
	for _, n := range []int{0, 17, 18, 33} {
		if _, err := DecodeBDDTLSData(packet[:n], key, macKey); err == nil {
			t.Fatal("truncated frame accepted", n)
		}
	}
	if _, err := DecodeBDDTLSData(packet, bytes.Repeat([]byte{0}, 16), macKey); err == nil {
		t.Fatal("wrong cipher key accepted")
	}
	for _, keys := range [][][]byte{{key[:15], macKey}, {key, macKey[:23]}, {key, bytes.Repeat([]byte{0x62}, 24)}} {
		if _, err := DecodeBDDTLSData(packet, keys[0], keys[1]); err == nil {
			t.Fatal("invalid or wrong key accepted")
		}
	}
	// A correct MAC does not excuse an impossible body length or non-native
	// padding. Construct those failures independently of the production encoder.
	for _, size := range []uint16{0, 17} {
		bad := append([]byte(nil), packet...)
		binary.LittleEndian.PutUint16(bad[16:18], size)
		copy(bad[8:16], PacketMAC(macKey, BDDTLSAuthenticationInput(bad), HMACMurmurBEBlocksLETailBEOut))
		if _, err := DecodeBDDTLSData(bad, key, macKey); err == nil {
			t.Fatal("invalid authenticated length accepted")
		}
	}
	bad := append([]byte(nil), packet...)
	clear(padded[len(plain):])
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(bad[18:], padded)
	copy(bad[8:16], PacketMAC(macKey, BDDTLSAuthenticationInput(bad), HMACMurmurBEBlocksLETailBEOut))
	if _, err := DecodeBDDTLSData(bad, key, macKey); err == nil {
		t.Fatal("authenticated zero padding accepted")
	}
}

func TestBDDTLSEncoderRejectsInvalidBounds(t *testing.T) {
	key, mac := make([]byte, 16), make([]byte, 24)
	for _, tc := range []struct {
		name                    string
		cipher, mac, tag, plain []byte
	}{
		{"cipher key", key[:15], mac, []byte{1, 2}, []byte{0}},
		{"MAC key", key, mac[:23], []byte{1, 2}, []byte{0}},
		{"short tag", key, mac, []byte{1}, []byte{0}},
		{"long tag", key, mac, []byte{1, 2, 3}, []byte{0}},
		{"empty plaintext", key, mac, []byte{1, 2}, nil},
		{"overflow plaintext", key, mac, []byte{1, 2}, make([]byte, 65536)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := EncryptBDDTLSData(tc.cipher, tc.mac, tc.tag, 0, tc.plain); err == nil {
				t.Fatal("invalid encoder input accepted")
			}
		})
	}
}
