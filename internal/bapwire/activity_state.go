package bapwire

import (
	"encoding/binary"
	"fmt"

	"github.com/kallsyms/ad-astra/internal/worldwire"
)

// ActivityStateReport is C12c and the embedded report in S12d. The native
// peer-table lookup compares exactly the 36 address bytes, excluding both shorts.
type ActivityStateReport struct {
	PeerKeyLength uint16
	Address       worldwire.PeerAddress
	Unknown26     uint16 // Outside the 36-byte table key; observed value 2.
}

func ParseActivityStateReport(p []byte) (ActivityStateReport, error) {
	if len(p) != 40 {
		return ActivityStateReport{}, fmt.Errorf("activity report length %d, want 40", len(p))
	}
	address, _ := worldwire.ParsePeerAddress(p[2:38])
	return ActivityStateReport{PeerKeyLength: binary.BigEndian.Uint16(p[:2]), Address: address, Unknown26: binary.BigEndian.Uint16(p[38:])}, nil
}

func (r ActivityStateReport) Marshal() []byte {
	p := binary.BigEndian.AppendUint16(nil, r.PeerKeyLength)
	p = append(p, r.Address.Marshal()...)
	return binary.BigEndian.AppendUint16(p, r.Unknown26)
}

// ActivityStateCommon contains the shared fields of both S12d variants.
// Native decoder 00478b80 copies the unknown blocks at these exact boundaries;
// 005b45a0 installs them in the activity connection table. Their application
// semantics remain unresolved; no captured security/session values are defaults.
type ActivityStateCommon struct {
	Unknown00  [16]byte
	Unknown10  uint64
	Report     ActivityStateReport
	Unknown40  [16]byte
	Unknown50  uint64
	Unknown58  [16]byte
	ModePrefix uint16 // Native decoded offset 0x78, wire offset 0x68.
}

// These discriminate the native address-union encodings; they do not select a
// direct or relayed network path. Mode16's address semantics remain unresolved.
const (
	ActivityStateModeIPv4    = 4
	ActivityStateMode16Value = 16
)

func (s ActivityStateCommon) marshal(mode uint16) []byte {
	p := make([]byte, 108)
	copy(p[:16], s.Unknown00[:])
	binary.BigEndian.PutUint64(p[16:24], s.Unknown10)
	copy(p[24:64], s.Report.Marshal())
	copy(p[64:80], s.Unknown40[:])
	binary.BigEndian.PutUint64(p[80:88], s.Unknown50)
	copy(p[88:104], s.Unknown58[:])
	binary.BigEndian.PutUint16(p[104:106], s.ModePrefix)
	binary.BigEndian.PutUint16(p[106:108], mode)
	return p
}

func parseActivityStateCommon(p []byte, mode uint16, length int) (ActivityStateCommon, error) {
	if len(p) != length {
		return ActivityStateCommon{}, fmt.Errorf("activity state mode %d length %d, want %d", mode, len(p), length)
	}
	if binary.BigEndian.Uint16(p[106:108]) != mode {
		return ActivityStateCommon{}, fmt.Errorf("activity state mode mismatch")
	}
	var s ActivityStateCommon
	copy(s.Unknown00[:], p[:16])
	s.Unknown10 = binary.BigEndian.Uint64(p[16:24])
	s.Report, _ = ParseActivityStateReport(p[24:64])
	if s.Report.PeerKeyLength != 36 {
		return ActivityStateCommon{}, fmt.Errorf("activity state peer key length %d, want 36", s.Report.PeerKeyLength)
	}
	copy(s.Unknown40[:], p[64:80])
	s.Unknown50 = binary.BigEndian.Uint64(p[80:88])
	copy(s.Unknown58[:], p[88:104])
	s.ModePrefix = binary.BigEndian.Uint16(p[104:106])
	return s, nil
}

type ActivityStateIPv4 struct {
	ActivityStateCommon
	WorldIP    [4]byte
	WorldToken uint32
}

func (s ActivityStateIPv4) Marshal() []byte {
	p := s.ActivityStateCommon.marshal(ActivityStateModeIPv4)
	p = append(p, s.WorldIP[:]...)
	p = binary.BigEndian.AppendUint32(p, s.WorldToken)
	return p
}

func ParseActivityStateIPv4(p []byte) (ActivityStateIPv4, error) {
	common, err := parseActivityStateCommon(p, ActivityStateModeIPv4, 116)
	if err != nil {
		return ActivityStateIPv4{}, err
	}
	s := ActivityStateIPv4{ActivityStateCommon: common, WorldToken: binary.BigEndian.Uint32(p[112:116])}
	copy(s.WorldIP[:], p[108:112])
	return s, nil
}

func (s *ActivityStateIPv4) RewriteWorldEndpoint(endpoint worldwire.SockAddr) {
	s.Report.Address.Private = endpoint
	s.Report.Address.Public = endpoint
	s.WorldIP = endpoint.IP
}

// ActivityStateMode16 holds the native mode-16 union. The decoder reads eight
// 16-bit words at native +0x68. This resembles an IPv6 address, but no consumer
// proving that interpretation has been recovered; retain the native offset.
type ActivityStateMode16 struct {
	ActivityStateCommon
	Unknown68  [8]uint16
	WorldToken uint32
}

func (s ActivityStateMode16) Marshal() []byte {
	p := s.ActivityStateCommon.marshal(ActivityStateMode16Value)
	for _, word := range s.Unknown68 {
		p = binary.BigEndian.AppendUint16(p, word)
	}
	return binary.BigEndian.AppendUint32(p, s.WorldToken)
}

func ParseActivityStateMode16(p []byte) (ActivityStateMode16, error) {
	common, err := parseActivityStateCommon(p, ActivityStateMode16Value, 128)
	if err != nil {
		return ActivityStateMode16{}, err
	}
	s := ActivityStateMode16{ActivityStateCommon: common, WorldToken: binary.BigEndian.Uint32(p[124:128])}
	for i := range s.Unknown68 {
		s.Unknown68[i] = binary.BigEndian.Uint16(p[108+2*i:])
	}
	return s, nil
}
