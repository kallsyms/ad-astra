package bapwire

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
)

const (
	bapGCMTagSize = 16
	bapNonceSize  = 12
)

// DecodeCapturedSessionLogin decodes historical session envelopes for offline
// capture fixtures. MAC compatibility accepts either captured key length; live
// serving does not use this decoder to authenticate login credentials.
func DecodeCapturedSessionLogin(payload []byte, key []byte, macKey []byte) ([]byte, bool, error) {
	if len(key) < aes.BlockSize || len(macKey) < aes.BlockSize {
		return nil, false, nil
	}
	if len(payload) < 2+4+16+32 {
		return nil, false, nil
	}
	if binary.BigEndian.Uint16(payload[:2]) != 200 {
		return nil, false, nil
	}
	record := payload[2:]
	recordLen := int(binary.BigEndian.Uint32(record[:4]))
	if recordLen < 0x30 || 4+recordLen > len(record) {
		return nil, false, nil
	}
	ciphertextLen := recordLen - 0x30
	if ciphertextLen <= 0 || ciphertextLen%aes.BlockSize != 0 {
		return nil, false, nil
	}

	material := record[:4+recordLen]
	ciphertextEnd := 20 + ciphertextLen
	if ciphertextEnd+sha256.Size > len(material) {
		return nil, false, nil
	}
	mac := material[ciphertextEnd : ciphertextEnd+sha256.Size]
	if !validSessionRecordMAC(material[:ciphertextEnd], mac, macKey) {
		return nil, false, nil
	}

	block, err := aes.NewCipher(key[:aes.BlockSize])
	if err != nil {
		return nil, false, err
	}
	plaintext := make([]byte, ciphertextLen)
	cipher.NewCBCDecrypter(block, material[4:20]).CryptBlocks(plaintext, material[20:ciphertextEnd])
	if len(plaintext) < 0x1c {
		return nil, false, nil
	}
	return plaintext, true, nil
}

func validSessionRecordMAC(message []byte, want []byte, macKey []byte) bool {
	for _, candidate := range [][]byte{macKey, macKey[:aes.BlockSize]} {
		mac := hmac.New(sha256.New, candidate)
		_, _ = mac.Write(message)
		if bytes.Equal(mac.Sum(nil), want) {
			return true
		}
	}
	return false
}

func OpenClientFrame(key, nonce, tag, ciphertext []byte) ([]byte, error) {
	if len(tag) != bapGCMTagSize {
		return nil, fmt.Errorf("bap tag length = %d, want %d", len(tag), bapGCMTagSize)
	}
	if len(key) != aes.BlockSize {
		return nil, fmt.Errorf("bap key length = %d, want %d", len(key), aes.BlockSize)
	}
	if len(nonce) != bapNonceSize {
		return nil, fmt.Errorf("bap nonce length = %d, want %d", len(nonce), bapNonceSize)
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCMWithTagSize(block, bapGCMTagSize)
	if err != nil {
		return nil, err
	}
	sealed := make([]byte, 0, len(ciphertext)+len(tag))
	sealed = append(sealed, ciphertext...)
	sealed = append(sealed, tag...)
	plaintext, err := gcm.Open(nil, nonce, sealed, nil)
	if err != nil {
		return nil, err
	}
	IncrementNonce(nonce)
	return plaintext, nil
}

func SealServerFrame(key, nonce, plaintext []byte) (tag []byte, ciphertext []byte, err error) {
	if len(key) != aes.BlockSize {
		return nil, nil, fmt.Errorf("bap key length = %d, want %d", len(key), aes.BlockSize)
	}
	if len(nonce) != bapNonceSize {
		return nil, nil, fmt.Errorf("bap nonce length = %d, want %d", len(nonce), bapNonceSize)
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, nil, err
	}
	gcm, err := cipher.NewGCMWithTagSize(block, bapGCMTagSize)
	if err != nil {
		return nil, nil, err
	}
	sealed := gcm.Seal(nil, nonce, plaintext, nil)
	IncrementNonce(nonce)
	return sealed[len(plaintext):], sealed[:len(plaintext)], nil
}

func IncrementNonce(nonce []byte) {
	for i := range nonce {
		nonce[i]++
		if nonce[i] != 0 {
			return
		}
	}
}

// SealPKCS7CBCRecord pads a structured plaintext before sealing the BAP record.
func SealPKCS7CBCRecord(plaintext, iv, key, macKey []byte) ([]byte, error) {
	padding := aes.BlockSize - len(plaintext)%aes.BlockSize
	padded := make([]byte, len(plaintext)+padding)
	copy(padded, plaintext)
	for i := len(plaintext); i < len(padded); i++ {
		padded[i] = byte(padding)
	}
	return SealCBCRecord(padded, iv, key, macKey)
}

func SealCBCRecord(plaintext, iv, key, macKey []byte) ([]byte, error) {
	if len(iv) != aes.BlockSize || len(key) < aes.BlockSize || len(macKey) < aes.BlockSize {
		return nil, fmt.Errorf("invalid CBC record IV or key length")
	}
	if len(plaintext) == 0 || len(plaintext)%aes.BlockSize != 0 {
		return nil, fmt.Errorf("CBC record plaintext must be block aligned")
	}
	// The client verifier uses the same envelope as the clear 0x1a login
	// record: u32be record length, 16-byte CBC IV, ciphertext, then a 32-byte
	// HMAC-SHA256. RecordLen excludes its own four-byte prefix.
	recordLen := len(plaintext) + 0x30
	payload := make([]byte, 4+recordLen)
	binary.BigEndian.PutUint32(payload[:4], uint32(recordLen))
	copy(payload[4:20], iv)

	block, err := aes.NewCipher(key[:aes.BlockSize])
	if err != nil {
		return nil, fmt.Errorf("create record cipher: %w", err)
	}
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(payload[20:20+len(plaintext)], plaintext)

	macStart := 20 + len(plaintext)
	mac := hmac.New(sha256.New, macKey[:aes.BlockSize])
	_, _ = mac.Write(payload[:macStart])
	copy(payload[macStart:], mac.Sum(nil))
	return payload, nil
}

func SessionPlaintext() []byte {
	const marker = "d1-local-bap-session"
	const ciphertextLen = 0x20

	plaintext := make([]byte, ciphertextLen)
	copy(plaintext, []byte(marker))
	pad := aes.BlockSize - (len(marker) % aes.BlockSize)
	for i := len(plaintext) - pad; i < len(plaintext); i++ {
		plaintext[i] = byte(pad)
	}
	return plaintext
}

func SessionMaterial(plaintext []byte) (key, rxNonce, txNonce []byte) {
	key = append([]byte(nil), plaintext[0x0c:0x1c]...)
	nonce := append([]byte(nil), plaintext[:bapNonceSize]...)
	rxNonce = append([]byte(nil), nonce...)
	txNonce = append([]byte(nil), nonce...)

	// The client setup toggles the last byte of the first nonce when the final
	// setup flag is zero. The peer's transmit nonce is therefore our receive
	// nonce.
	rxNonce[len(rxNonce)-1] ^= 1

	return key, rxNonce, txNonce
}
