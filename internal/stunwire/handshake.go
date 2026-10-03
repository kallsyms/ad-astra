package stunwire

import (
	"bytes"
	"encoding/binary"
	"fmt"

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

// InitAck is native bdDTLSInitAck (constructor 00b59bcc, parser 00b5a040).
// TimestampSeconds is the issuing peer's clock; clients echo it opaquely.
// Tie tags preserve the previous association during a restart/crossed Init.
type InitAck struct {
	ReplyTag         [2]byte
	HeaderSequence   uint32
	TimestampSeconds uint32
	Cookie           [16]byte
	InitTag          [2]byte
	LocalTag         [2]byte
	PeerTag          [2]byte
	LocalTieTag      [2]byte
	PeerTieTag       [2]byte
	ObservedIP       [4]byte
	ObservedPort     uint16
	SecurityID       [8]byte
}

func (p InitAck) Marshal() []byte {
	var out bytes.Buffer
	out.Write([]byte{bdDTLSInitAck, bdDTLSVersion})
	_ = binary.Write(&out, binary.LittleEndian, p)
	return out.Bytes()
}

func ParseInitAck(packet []byte) (InitAck, error) {
	var p InitAck
	if len(packet) != 52 || packet[0] != bdDTLSInitAck || packet[1] != bdDTLSVersion {
		return p, fmt.Errorf("invalid bdDTLS InitAck")
	}
	err := binary.Read(bytes.NewReader(packet[2:]), binary.LittleEndian, &p)
	return p, err
}

// CommonAddress is the distinct 31-byte bdCommonAddr transport form, serialized
// by 00b27948 and parsed by 00b28214. It reuses the shared socket-address codec;
// it is not the 36-byte peer-address object carried by the game protocol.
type CommonAddress struct {
	Local     [3]worldwire.SockAddr
	Public    worldwire.SockAddr
	Unknown18 [6]byte
	Unknown1E uint8
}

func (p CommonAddress) Marshal() []byte {
	out := make([]byte, 0, 31)
	for _, a := range p.Local {
		out = append(out, a.Marshal()...)
	}
	out = append(out, p.Public.Marshal()...)
	out = append(out, p.Unknown18[:]...)
	return append(out, p.Unknown1E)
}

func ParseCommonAddress(data []byte) (CommonAddress, error) {
	var p CommonAddress
	if len(data) != 31 {
		return p, fmt.Errorf("invalid bdCommonAddr length")
	}
	for i := range p.Local {
		copy(p.Local[i].IP[:], data[i*6:i*6+4])
		p.Local[i].PortLE = binary.LittleEndian.Uint16(data[i*6+4 : i*6+6])
	}
	copy(p.Public.IP[:], data[18:22])
	p.Public.PortLE = binary.LittleEndian.Uint16(data[22:24])
	copy(p.Unknown18[:], data[24:30])
	p.Unknown1E = data[30]
	return p, nil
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

// CommonAddressFromPeerAddress preserves the shared first31-byte portion.
// Three independent CookieEcho/control pairs in the September11 hardware corpus
// match exactly. The remaining five PeerAddress bytes are not transport fields.
func CommonAddressFromPeerAddress(address worldwire.PeerAddress) CommonAddress {
	p, _ := ParseCommonAddress(address.Marshal()[:31])
	return p
}

type Init struct {
	ReplyTag       [2]byte
	HeaderSequence uint32
	InitTag        [2]byte
	SecurityID     [8]byte
}

func (p Init) Marshal() []byte {
	var out bytes.Buffer
	out.Write([]byte{bdDTLSInit, bdDTLSVersion})
	_ = binary.Write(&out, binary.LittleEndian, p)
	return out.Bytes()
}
func ParseInit(packet []byte) (Init, error) {
	var p Init
	if len(packet) != 18 || packet[0] != bdDTLSInit || packet[1] != bdDTLSVersion {
		return p, fmt.Errorf("invalid bdDTLS Init")
	}
	err := binary.Read(bytes.NewReader(packet[2:]), binary.LittleEndian, &p)
	return p, err
}

type CookieAckFields struct {
	ReplyTag       [2]byte
	HeaderSequence uint32
	PublicKey      [bdDTLSPublicKeyLength]byte
	SecurityID     [8]byte
}

func (p CookieAckFields) Marshal() []byte {
	var out bytes.Buffer
	out.Write([]byte{bdDTLSCookieAck, bdDTLSVersion})
	_ = binary.Write(&out, binary.LittleEndian, p)
	return out.Bytes()
}
func ParseCookieAck(packet []byte) (CookieAckFields, error) {
	var p CookieAckFields
	if len(packet) != 116 || packet[0] != bdDTLSCookieAck || packet[1] != bdDTLSVersion {
		return p, fmt.Errorf("invalid bdDTLS CookieAck")
	}
	err := binary.Read(bytes.NewReader(packet[2:]), binary.LittleEndian, &p)
	return p, err
}
