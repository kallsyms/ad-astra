package stunwire

import (
	"bytes"
	"encoding/binary"

	"github.com/kallsyms/ad-astra/internal/worldwire"
)

// PeerProbe is the 18-byte request seen in July 28 hardware frames
// 21081/21086/21089/21091/21094. The flag selects the long response profile.
type PeerProbe struct {
	Nonce            uint32
	Unknown05        uint32
	Sequence         uint32
	SecurityIDPrefix [4]byte
	LongResponse     bool
}

func (p PeerProbe) Marshal() []byte {
	out := make([]byte, 18)
	out[0] = 0x28
	binary.LittleEndian.PutUint32(out[1:5], p.Nonce)
	binary.LittleEndian.PutUint32(out[5:9], p.Unknown05)
	binary.LittleEndian.PutUint32(out[9:13], p.Sequence)
	copy(out[13:17], p.SecurityIDPrefix[:])
	if p.LongResponse {
		out[17] = 1
	}
	return out
}

// InitAck retains the unknown words explicitly. The observed endpoint at
// offset 38 is the requesting peer's IPv4 address and little-endian UDP port
// (July 28 hardware frames 1196 and 3904 have different recipient endpoints).
type InitAck struct {
	ReplyTag          [2]byte
	Unknown04         uint32
	Unknown08         uint32
	Cookie            [16]byte
	ServerTag         [2]byte
	RepeatedServerTag [2]byte
	ClientTag         [2]byte
	Unknown22         uint32
	ObservedIP        [4]byte
	ObservedPort      uint16
	SecurityID        [8]byte
}

func (p InitAck) Marshal() []byte {
	var out bytes.Buffer
	out.Write([]byte{bdDTLSInitAck, bdDTLSVersion})
	_ = binary.Write(&out, binary.LittleEndian, p)
	return out.Bytes()
}

// PeerIntroduction carries a reflected correlation block and the sender's two
// current socket addresses. The 14-byte block's internal meaning is unresolved;
// the introduction response echoes it unchanged. It is fresh per introduction,
// never a historical peer's token.
type PeerIntroduction struct {
	Unknown03       [14]byte
	Private, Public worldwire.SockAddr
}

func (p PeerIntroduction) Marshal() []byte {
	out := []byte{peerIntroRequest, bdDTLSVersion, 0}
	out = append(out, p.Unknown03[:]...)
	out = append(out, p.Private.Marshal()...)
	return append(out, p.Public.Marshal()...)
}
