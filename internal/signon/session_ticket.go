package signon

import (
	_ "embed"
	"encoding/binary"
)

// SessionTicket preserves the observed length-prefixed authentication value.
// The client does not decode the sealed value: 0x0028d9ec copies SignOn's blob
// for later C19 submission. Its server-side format/keys are not recovered.
// Unlike the reconstructed plaintext messages, these opaque authentication
// bytes cannot honestly be replaced by guessed scalar fields.
type SessionTicket struct{ Opaque []byte }

func (ticket SessionTicket) Marshal() []byte {
	out := binary.BigEndian.AppendUint32(nil, uint32(len(ticket.Opaque)))
	return append(out, ticket.Opaque...)
}

// Existing retail authentication material, extracted from the former base64
// literal without modification. This is a value fixture, not a wire template.
// See notes/embedded-payload-layouts.md for the unresolved boundary.
//
//go:embed retail_auth_ticket.bin
var retailAuthTicket []byte

func retailSessionTicket() SessionTicket {
	return SessionTicket{Opaque: retailAuthTicket}
}
