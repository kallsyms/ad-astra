package bap

import (
	"encoding/binary"
	"time"
)

// The native summary tail has an absolute Unix-seconds clock. In the May 29
// capture, frames364/446 carry1780038046/1780038064, exactly floor(frame_ts).
// ProfileGate embeds that same tail after160 additional identity bits.
// Leave its opaque protocol parameters intact, but never install replay time.
func projectGeneratedClock(payload []byte, now time.Time) []byte {
	if len(payload) < 4 || binary.BigEndian.Uint16(payload[:2]) != StatusOK {
		return payload
	}
	bit := 0
	switch binary.BigEndian.Uint16(payload[2:4]) {
	case GeneratedTokenSummary:
		if len(payload) != 36 {
			return payload
		}
		bit = 32 + 70
	case GeneratedTokenProfileGate:
		if len(payload) != 56 {
			return payload
		}
		bit = 32 + 230
	default:
		return payload
	}
	out := append([]byte(nil), payload...)
	writeMSBUintBits(out, bit, 64, uint64(now.Unix()))
	return out
}
