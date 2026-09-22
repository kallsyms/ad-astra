package bapwire

import (
	"bytes"
	"encoding/binary"
)

// LocalActivityState is the diagnostic mode-4/mode-16 record. Unknown fields
// remain explicit; the local keys do not claim captured retail identities.
type LocalActivityState struct {
	Key           [16]byte
	Unknown10     uint64
	PeerKeyLength uint16
	PeerKey       [36]byte
	Unknown3e     [18]byte
	Unknown50     uint64
	Unknown58     uint64
	Unknown60     uint64
	Unknown68     uint16
	Mode          uint16
	Unknown6c     uint16
	Unknown6e     uint16
	Unknown70     uint64
	Unknown78     uint32
	Unknown7c     uint32
}

func (s LocalActivityState) Marshal() []byte {
	var out bytes.Buffer
	_ = binary.Write(&out, binary.BigEndian, s)
	return out.Bytes()
}
func LocalActivityMode4() []byte {
	return (LocalActivityState{PeerKeyLength: 36, Mode: 4}).Marshal()[:0x74]
}
func LocalActivityMode16() []byte {
	s := LocalActivityState{Unknown10: 1, PeerKeyLength: 36, Unknown50: 1, Unknown58: 1, Mode: 16, Unknown6c: 1, Unknown78: 1, Unknown7c: 1}
	copy(s.Key[:], "d1-local-12d-key")
	copy(s.PeerKey[:], "d1-local-selected-activity-key-0001")
	return s.Marshal()
}
