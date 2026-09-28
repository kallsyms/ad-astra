package bap

import (
	"crypto/rand"
	"encoding/binary"
)

// The native handshake builder (1.24, 008c75bc) fills these sixty words
// with PRNG samples. They are padding, not keys or an authentication ticket.
// The response consumer (008c7c94) checks status/length and discards the words.
func parsePrefacePadding(data []byte) (padding [60]uint16) {
	for i := range padding {
		if 2*i+2 <= len(data) {
			padding[i] = binary.BigEndian.Uint16(data[2*i:])
		}
	}
	return padding
}

func putPrefacePadding(data []byte, padding [60]uint16) {
	for i, value := range padding {
		binary.BigEndian.PutUint16(data[2*i:], value)
	}
}

func generateRetailPrefaceResponse(request []byte) ([]byte, error) {
	if _, err := ParseRetailPrefaceRequest(request); err != nil {
		return nil, err
	}
	var padding [120]byte
	if _, err := rand.Read(padding[:]); err != nil {
		return nil, err
	}
	return NewRetailPrefaceResponse(padding[:]).Marshal(), nil
}
