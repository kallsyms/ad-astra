package worldwire

import (
	"encoding/binary"

	"github.com/kallsyms/ad-astra/internal/bitstream"
)

// PeerMessageKind values and native sizes are registered at 0x008c8ab4 and
// 0x008cbc04. The 196-byte payload formerly called "state" is a join-request.
type PeerMessageKind uint8

const (
	PeerConnectRequest PeerMessageKind = 4
	PeerJoinRequest    PeerMessageKind = 9
)

type PeerMessage interface {
	peerKind() PeerMessageKind
	nativeSize() uint16
	WriteTo(*bitstream.SchemaBitWriter)
}

// MarshalPeerControlPacket writes the control discriminator, linked messages, and end
// marker. Message headers carry native object size, not encoded body length.
func MarshalPeerControlPacket(messages ...PeerMessage) []byte {
	var w bitstream.SchemaBitWriter
	w.WriteBit(true)
	for _, message := range messages {
		w.WriteBit(true)
		bounded(&w, uint64(message.peerKind()), 6)
		w.WriteUint(uint64(message.nativeSize()), 16)
		message.WriteTo(&w)
	}
	w.WriteBit(false)
	return w.Bytes()
}

type SockAddr struct {
	IP     [4]byte
	PortLE uint16
}

func (a SockAddr) Marshal() []byte {
	out := make([]byte, 6)
	copy(out, a.IP[:])
	binary.LittleEndian.PutUint16(out[4:], a.PortLE)
	return out
}
func (a SockAddr) writeTo(w *bitstream.SchemaBitWriter) {
	for _, b := range a.Marshal() {
		w.WriteUint(uint64(b), 8)
	}
}

// PeerAddress is the native 36-byte Demonware address, also embedded in BAP
// WorldJoinDataBase60. Metadata meanings remain unknown.
type PeerAddress struct {
	Private         SockAddr
	PrivateMetadata [12]byte
	Public          SockAddr
	PublicMetadata  [12]byte
}

func (a PeerAddress) Marshal() []byte {
	var w bitstream.SchemaBitWriter
	a.WriteTo(&w)
	return w.Bytes()
}
func (a PeerAddress) WriteTo(w *bitstream.SchemaBitWriter) {
	a.Private.writeTo(w)
	for _, b := range a.PrivateMetadata {
		w.WriteUint(uint64(b), 8)
	}
	a.Public.writeTo(w)
	for _, b := range a.PublicMetadata {
		w.WriteUint(uint64(b), 8)
	}
}

// ConnectRequest is native 0x008c8be8's 44-byte object. Generation is
// allocated by 008a0924; InitialSequence seeds the receive window at sequence-1
// (008a0548). Neither field is the enclosing bdDTLS packet sequence.
type ConnectRequest struct {
	Generation, InitialSequence uint32
	Address                     PeerAddress
}

func (ConnectRequest) peerKind() PeerMessageKind { return PeerConnectRequest }
func (ConnectRequest) nativeSize() uint16        { return 0x2c }
func (c ConnectRequest) WriteTo(w *bitstream.SchemaBitWriter) {
	w.WriteUint(uint64(c.Generation), 32)
	w.WriteUint(uint64(c.InitialSequence), 32)
	c.Address.WriteTo(w)
}

type JoiningPeer struct {
	Address   PeerAddress
	Unknown48 uint64
	Unknown50 uint16
	Unknown54 *uint8
}
type JoiningPlayer struct {
	ID uint64
	// NPID is the native NP identity, not a rendered display name.
	NPID       [36]byte `json:"Name"`
	Unknown470 [4]bool
}

// JoinRequest is the 0xb28-byte native object encoded by 0x008cc100. This
// bounded model covers the peer-state (kind 1) form used by the local capture.
type JoinRequest struct {
	Unknown00            uint16
	Unknown04, Unknown08 uint32
	Unknown0C            uint8
	SessionID, JoinID    uint64
	JoiningPeers         []JoiningPeer
	Players              []JoiningPlayer
	Unknown938           uint8
	Unknown940           uint64
	Unknown948           uint32
	State                ExtendedPeerState
}

func (JoinRequest) peerKind() PeerMessageKind { return PeerJoinRequest }
func (JoinRequest) nativeSize() uint16        { return 0xb28 }
func (j JoinRequest) WriteTo(w *bitstream.SchemaBitWriter) {
	w.WriteUint(uint64(j.Unknown00), 16)
	w.WriteUint(uint64(j.Unknown04), 32)
	w.WriteUint(uint64(j.Unknown08), 32)
	bounded(w, uint64(j.Unknown0C), 3)
	w.WriteUint(j.SessionID, 64)
	w.WriteUint(j.JoinID, 64)
	if len(j.JoiningPeers) > 20 || len(j.Players) > 20 {
		panic("worldwire: join array capacity exceeded")
	}
	w.WriteUint(uint64(len(j.JoiningPeers)), 5)
	for _, p := range j.JoiningPeers {
		p.Address.WriteTo(w)
		w.WriteUint(p.Unknown48, 64)
		w.WriteUint(uint64(p.Unknown50), 16)
		w.WriteBit(p.Unknown54 != nil)
		if p.Unknown54 != nil {
			bounded(w, uint64(*p.Unknown54), 5)
		}
	}
	w.WriteUint(uint64(len(j.Players)), 5)
	for _, p := range j.Players {
		w.WriteUint(p.ID, 64)
		for _, b := range p.NPID {
			w.WriteUint(uint64(b), 8)
		}
		for _, flag := range p.Unknown470 {
			w.WriteBit(flag)
		}
	}
	bounded(w, uint64(j.Unknown938), 2)
	const peerStateVariant = 1
	w.WriteUint(peerStateVariant, 2)
	w.WriteUint(j.Unknown940, 64)
	w.WriteUint(uint64(j.Unknown948), 32)
	j.State.WriteTo(w)
}

// ExtendedPeerState adds the two optional fields in native 0x009446a0 before
// the same PeerState used in QoS. ScoreCode is the 20-bit mm-session-score code.
type ExtendedPeerState struct {
	Unknown1C0 *uint16
	ScoreCode  *uint32
	State      PeerState
}

func (s ExtendedPeerState) WriteTo(w *bitstream.SchemaBitWriter) {
	w.WriteBit(s.Unknown1C0 != nil)
	if s.Unknown1C0 != nil {
		bounded(w, uint64(*s.Unknown1C0), 13)
	}
	w.WriteBit(s.ScoreCode != nil)
	if s.ScoreCode != nil {
		bounded(w, uint64(*s.ScoreCode), 20)
	}
	s.State.WriteTo(w)
}
