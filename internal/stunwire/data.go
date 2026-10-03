package stunwire

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
)

// HMACKind lists the observed and diagnostic bdDTLS MAC interpretations.
type HMACKind int

const (
	HMACSHA1 HMACKind = iota
	HMACSHA256
	HMACMurmurBEBlocksBEOut
	HMACMurmurBEBlocksLEOut
	HMACMurmurBEBlocksLETailBEOut
	HMACMurmurBEBlocksLETailLEOut
	HMACMurmurLEBlocksBEOut
	HMACMurmurLEBlocksLEOut
)

func PacketMAC(key, input []byte, kind HMACKind) []byte {
	switch kind {
	case HMACSHA256:
		mac := hmac.New(sha256.New, key)
		_, _ = mac.Write(input)
		return mac.Sum(nil)[:8]
	case HMACMurmurBEBlocksBEOut:
		return HmacMurmur3x64(key, input, binary.BigEndian, binary.BigEndian, binary.BigEndian)[:8]
	case HMACMurmurBEBlocksLEOut:
		return HmacMurmur3x64(key, input, binary.BigEndian, binary.BigEndian, binary.LittleEndian)[:8]
	case HMACMurmurBEBlocksLETailBEOut:
		return HmacMurmur3x64(key, input, binary.BigEndian, binary.LittleEndian, binary.BigEndian)[:8]
	case HMACMurmurBEBlocksLETailLEOut:
		return HmacMurmur3x64(key, input, binary.BigEndian, binary.LittleEndian, binary.LittleEndian)[:8]
	case HMACMurmurLEBlocksBEOut:
		return HmacMurmur3x64(key, input, binary.LittleEndian, binary.LittleEndian, binary.BigEndian)[:8]
	case HMACMurmurLEBlocksLEOut:
		return HmacMurmur3x64(key, input, binary.LittleEndian, binary.LittleEndian, binary.LittleEndian)[:8]
	default:
		mac := hmac.New(sha1.New, key)
		_, _ = mac.Write(input)
		return mac.Sum(nil)[:8]
	}
}

// EncryptDataPacket supports explicit research algorithm selections. Production
// callers use EncryptBDDTLSData. Native b5a97c fills CBC padding with byte 1.
func EncryptDataPacket(cipherKey, hmacKey []byte, hmacKind HMACKind, ivKind IVKind, tag []byte, sequence uint32, plaintext []byte) ([]byte, error) {
	if len(tag) != 2 || len(plaintext) < 1 || len(plaintext) > 65535 {
		return nil, fmt.Errorf("invalid bdDTLS tag or plaintext length")
	}
	block, err := aes.NewCipher(cipherKey)
	if err != nil {
		return nil, err
	}
	paddedLen := (len(plaintext) + aes.BlockSize - 1) & -aes.BlockSize
	if paddedLen == 0 {
		paddedLen = aes.BlockSize
	}
	plainPadded := make([]byte, paddedLen)
	copy(plainPadded, plaintext)
	for i := len(plaintext); i < len(plainPadded); i++ {
		plainPadded[i] = 1
	}

	packet := make([]byte, 18+paddedLen)
	packet[0] = 0x06
	packet[1] = 0x02
	copy(packet[2:4], tag)
	binary.LittleEndian.PutUint32(packet[4:8], sequence)
	binary.LittleEndian.PutUint16(packet[16:18], uint16(len(plaintext)))
	iv := DemonwareBDDTLSIV(block, packet[2:4], sequence, ivKind)
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(packet[18:], plainPadded)
	copy(packet[8:16], PacketMAC(hmacKey, BDDTLSAuthenticationInput(packet), hmacKind))
	return packet, nil
}

// DecryptDataBlocks handles CBC only; callers enforce frame, MAC, length, and padding policy.
func DecryptDataBlocks(cipherKey, tag []byte, sequence uint32, ivKind IVKind, ciphertext []byte) ([]byte, error) {
	if len(ciphertext)%aes.BlockSize != 0 {
		return nil, fmt.Errorf("bdDTLS ciphertext length %d is not AES-block aligned", len(ciphertext))
	}
	block, err := aes.NewCipher(cipherKey)
	if err != nil {
		return nil, err
	}
	plaintext := append([]byte(nil), ciphertext...)
	iv := DemonwareBDDTLSIV(block, tag, sequence, ivKind)
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(plaintext, plaintext)
	return plaintext, nil
}
