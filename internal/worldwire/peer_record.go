package worldwire

import (
	"encoding/binary"
	"fmt"
)

// PeerRecord is the 60-byte WorldJoinDataBase60 / Demonware connection object:
// bdSecurityID, the native 36-byte address, then bdSecurityKey. The same layout
// appears in Director reservations and selected-account membership records.
type PeerRecord struct {
	SecurityID  [8]byte
	Address     PeerAddress
	SecurityKey [16]byte
}

// JoinDescriptor is the client-generated 78-byte connection envelope carried
// by 808018fe. Its leading bdSecurityID/address/key use PeerRecord. The native
// participation copier preserves the remaining bytes without interpretation;
// their internal layout is unresolved. They must come from the current client.
type JoinDescriptor struct {
	Peer      PeerRecord
	Unknown3C [18]byte
}

func (d JoinDescriptor) Marshal() []byte {
	return append(d.Peer.Marshal(), d.Unknown3C[:]...)
}

func ParseJoinDescriptor(body []byte) (JoinDescriptor, error) {
	if len(body) != 78 {
		return JoinDescriptor{}, fmt.Errorf("join descriptor length %d, want 78", len(body))
	}
	peer, err := ParsePeerRecord(body[:60])
	if err != nil {
		return JoinDescriptor{}, err
	}
	d := JoinDescriptor{Peer: peer}
	copy(d.Unknown3C[:], body[60:])
	return d, nil
}

func (r PeerRecord) Marshal() []byte {
	p := make([]byte, 0, 60)
	p = append(p, r.SecurityID[:]...)
	p = append(p, r.Address.Marshal()...)
	return append(p, r.SecurityKey[:]...)
}

func ParsePeerRecord(p []byte) (PeerRecord, error) {
	if len(p) != 60 {
		return PeerRecord{}, fmt.Errorf("peer record length %d, want 60", len(p))
	}
	var r PeerRecord
	copy(r.SecurityID[:], p[:8])
	r.Address, _ = ParsePeerAddress(p[8:44])
	copy(r.SecurityKey[:], p[44:60])
	return r, nil
}

func ParsePeerAddress(p []byte) (PeerAddress, error) {
	if len(p) != 36 {
		return PeerAddress{}, fmt.Errorf("peer address length %d, want 36", len(p))
	}
	var a PeerAddress
	copy(a.Private.IP[:], p[:4])
	a.Private.PortLE = binary.LittleEndian.Uint16(p[4:6])
	copy(a.PrivateMetadata[:], p[6:18])
	copy(a.Public.IP[:], p[18:22])
	a.Public.PortLE = binary.LittleEndian.Uint16(p[22:24])
	copy(a.PublicMetadata[:], p[24:36])
	return a, nil
}
