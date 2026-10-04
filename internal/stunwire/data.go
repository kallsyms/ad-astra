package stunwire

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/binary"
	"fmt"
)

// PacketMAC is the native truncated HMAC-Murmur digest. PPC block reads are
// big endian, tail assembly is little endian, and the digest lanes are big endian.
func PacketMAC(key, input []byte) []byte {
	return HmacMurmur3x64(key, input, binary.BigEndian, binary.LittleEndian, binary.BigEndian)[:8]
}

// encryptDataPacket uses native b5a97c CBC padding with byte 1.
func encryptDataPacket(cipherKey, hmacKey, tag []byte, sequence uint32, plaintext []byte) ([]byte, error) {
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
	iv := bddtlsIV(packet[2:4], sequence)
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(packet[18:], plainPadded)
	copy(packet[8:16], PacketMAC(hmacKey, BDDTLSAuthenticationInput(packet)))
	return packet, nil
}

// decryptDataBlocks handles CBC only; callers enforce frame, MAC, length, and padding policy.
func decryptDataBlocks(cipherKey, tag []byte, sequence uint32, ciphertext []byte) ([]byte, error) {
	if len(ciphertext)%aes.BlockSize != 0 {
		return nil, fmt.Errorf("bdDTLS ciphertext length %d is not AES-block aligned", len(ciphertext))
	}
	block, err := aes.NewCipher(cipherKey)
	if err != nil {
		return nil, err
	}
	plaintext := append([]byte(nil), ciphertext...)
	iv := bddtlsIV(tag, sequence)
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(plaintext, plaintext)
	return plaintext, nil
}
