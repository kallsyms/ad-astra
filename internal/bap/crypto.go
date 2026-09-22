package bap

import (
	"github.com/kallsyms/ad-astra/internal/bapwire"
)

const (
	bapGCMTagSize = 0x10
	bapNonceSize  = 0x0c
)

func sessionPlaintext() []byte { return bapwire.SessionPlaintext() }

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
	key, rxNonce, txNonce := bapwire.SessionMaterial(plaintext)
	return sessionCrypto{key: key, rxNonce: rxNonce, txNonce: txNonce}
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

func sessionPlaintextFromLoginPayload(payload, key, macKey []byte) ([]byte, bool, error) {
	return bapwire.SessionPlaintextFromLoginPayload(payload, key, macKey)
}
func (c sessionCrypto) openClientFrame(tag, ciphertext []byte) ([]byte, error) {
	return bapwire.OpenClientFrame(c.key, c.rxNonce, tag, ciphertext)
}
func (c sessionCrypto) sealServerFrame(plaintext []byte) ([]byte, []byte, error) {
	return bapwire.SealServerFrame(c.key, c.txNonce, plaintext)
}
func incrementNonce(nonce []byte) { bapwire.IncrementNonce(nonce) }
