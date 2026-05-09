package bap

import (
	"crypto/aes"
	"crypto/cipher"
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
