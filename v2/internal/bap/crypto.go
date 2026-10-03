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

func newSessionCryptoFromPlaintext(plaintext []byte) sessionCrypto {
	key, rxNonce, txNonce := bapwire.SessionMaterial(plaintext)
	return sessionCrypto{key: key, rxNonce: rxNonce, txNonce: txNonce}
}

var retailBAPTokenKey, retailBAPTokenMACKey = bapwire.DefaultTokenKeys()

func (c sessionCrypto) openClientFrame(tag, ciphertext []byte) ([]byte, error) {
	return bapwire.OpenClientFrame(c.key, c.rxNonce, tag, ciphertext)
}
func (c sessionCrypto) sealServerFrame(plaintext []byte) ([]byte, []byte, error) {
	return bapwire.SealServerFrame(c.key, c.txNonce, plaintext)
}
