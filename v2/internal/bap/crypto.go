package bap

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
	bapGCMTagSize = 0x10
	bapNonceSize  = 0x0c
)

func sessionPlaintext() []byte {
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

type sessionCrypto struct {
	key     []byte
	rxNonce []byte
	txNonce []byte
}

func newSessionCrypto() sessionCrypto {
	plaintext := sessionPlaintext()
	return newSessionCryptoFromPlaintext(plaintext)
}

func newSessionCryptoFromPlaintext(plaintext []byte) sessionCrypto {
	key := append([]byte(nil), plaintext[0x0c:0x1c]...)
	nonce := append([]byte(nil), plaintext[:bapNonceSize]...)
	rxNonce := append([]byte(nil), nonce...)
	txNonce := append([]byte(nil), nonce...)

	// The client setup toggles the last byte of the first nonce when the final
	// setup flag is zero. The peer's transmit nonce is therefore our receive
	// nonce.
	rxNonce[len(rxNonce)-1] ^= 1

	return sessionCrypto{
		key:     key,
		rxNonce: rxNonce,
		txNonce: txNonce,
	}
}

var retailBAPTokenKey = []byte{
	0xb2, 0x31, 0x75, 0xda, 0xf4, 0x0b, 0x0f, 0x80,
	0x13, 0xb8, 0xaf, 0x86, 0x79, 0xb5, 0xb1, 0x2b,
}

var retailBAPTokenMACKey = []byte{
	0x56, 0xf2, 0x12, 0x7a, 0xe7, 0x91, 0x60, 0xb1,
	0xf7, 0xb0, 0xa9, 0x39, 0xb0, 0xdd, 0xb0, 0x43,
}

func sessionCryptoFromLoginPayload(payload []byte, key []byte, macKey []byte) (sessionCrypto, bool, error) {
	plaintext, ok, err := sessionPlaintextFromLoginPayload(payload, key, macKey)
	if err != nil || !ok {
		return sessionCrypto{}, ok, err
	}
	return newSessionCryptoFromPlaintext(plaintext), true, nil
}

func sessionPlaintextFromLoginPayload(payload []byte, key []byte, macKey []byte) ([]byte, bool, error) {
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

func (c sessionCrypto) openClientFrame(tag []byte, ciphertext []byte) ([]byte, error) {
	if len(tag) != bapGCMTagSize {
		return nil, fmt.Errorf("bap tag length = %d, want %d", len(tag), bapGCMTagSize)
	}
	if len(c.key) != aes.BlockSize {
		return nil, fmt.Errorf("bap key length = %d, want %d", len(c.key), aes.BlockSize)
	}
	if len(c.rxNonce) != bapNonceSize {
		return nil, fmt.Errorf("bap nonce length = %d, want %d", len(c.rxNonce), bapNonceSize)
	}

	block, err := aes.NewCipher(c.key)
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
	plaintext, err := gcm.Open(nil, c.rxNonce, sealed, nil)
	if err != nil {
		return nil, err
	}
	incrementNonce(c.rxNonce)
	return plaintext, nil
}

func (c sessionCrypto) sealServerFrame(plaintext []byte) (tag []byte, ciphertext []byte, err error) {
	if len(c.key) != aes.BlockSize {
		return nil, nil, fmt.Errorf("bap key length = %d, want %d", len(c.key), aes.BlockSize)
	}
	if len(c.txNonce) != bapNonceSize {
		return nil, nil, fmt.Errorf("bap nonce length = %d, want %d", len(c.txNonce), bapNonceSize)
	}

	block, err := aes.NewCipher(c.key)
	if err != nil {
		return nil, nil, err
	}
	gcm, err := cipher.NewGCMWithTagSize(block, bapGCMTagSize)
	if err != nil {
		return nil, nil, err
	}
	sealed := gcm.Seal(nil, c.txNonce, plaintext, nil)
	incrementNonce(c.txNonce)
	return sealed[len(plaintext):], sealed[:len(plaintext)], nil
}

func incrementNonce(nonce []byte) {
	for i := range nonce {
		nonce[i]++
		if nonce[i] != 0 {
			return
		}
	}
}
