package bapwire

import "crypto/rand"

// TokenKeys seal one SignOn login's BAP transport handshakes. They are sent
// only in the TLS-protected SignOn response, never in the clear BAP request.
type TokenKeys struct{ Key, MACKey [16]byte }

func NewTokenKeys() (TokenKeys, error) {
	var keys TokenKeys
	if _, err := rand.Read(keys.Key[:]); err != nil {
		return keys, err
	}
	_, err := rand.Read(keys.MACKey[:])
	return keys, err
}

// DefaultTokenKeys returns independent copies of the fixed envelope material
// used only by offline fixtures and explicitly insecure protocol harnesses.
// Authenticated SignOn must supply fresh per-login TokenKeys.
func DefaultTokenKeys() (key, macKey []byte) {
	return []byte{
			0xb2, 0x31, 0x75, 0xda, 0xf4, 0x0b, 0x0f, 0x80,
			0x13, 0xb8, 0xaf, 0x86, 0x79, 0xb5, 0xb1, 0x2b,
		}, []byte{
			0x56, 0xf2, 0x12, 0x7a, 0xe7, 0x91, 0x60, 0xb1,
			0xf7, 0xb0, 0xa9, 0x39, 0xb0, 0xdd, 0xb0, 0x43,
		}
}

// ClientBuild selects the schema dialect negotiated by SignOn for this lease.
// The empty value identifies the shared historical capture format. Live leases use Orbis.
type ClientBuild string

const (
	ClientBuildPS3        ClientBuild = ""
	ClientBuildOrbis56578 ClientBuild = "orbis-56578"
)
