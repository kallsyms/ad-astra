// Package securetoken supplies opaque, cryptographically random browser/OAuth tokens.
package securetoken

import (
	"crypto/rand"
	"encoding/base64"
)

// New returns 256 bits of entropy as unpadded URL-safe base64. Failure remains
// fatal, matching crypto/rand's fail-closed contract; no weak fallback is used.
func New() string {
	var token [32]byte
	if _, err := rand.Read(token[:]); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(token[:])
}
