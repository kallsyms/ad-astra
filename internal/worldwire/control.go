package worldwire

import (
	"encoding/binary"
	"fmt"
	"math"

	"github.com/kallsyms/ad-astra/internal/bitstream"
)

// Native connection message registration: 008c8ab4. These are application
// messages inside bdDTLS, not Demonware handshake packet types.
const (
	PeerConnectResponse  PeerMessageKind = 5
	PeerConnectRefuse    PeerMessageKind = 6
	PeerConnectEstablish PeerMessageKind = 7
	PeerJoinComplete     PeerMessageKind = 11
	PeerJoinRefuse       PeerMessageKind = 13
)

// ConnectRefuse is the native 12-byte object at 008c8f08. The first two
// values identify the connection attempt; the final enum is three bits.
type ConnectRefuse struct {
	Unknown00, Unknown04 uint32
	Reason               uint8
}

func (ConnectRefuse) peerKind() PeerMessageKind { return PeerConnectRefuse }
func (ConnectRefuse) nativeSize() uint16        { return 12 }
func (m ConnectRefuse) WriteTo(w *bitstream.SchemaBitWriter) {
	w.WriteUint(uint64(m.Unknown00), 32)
	w.WriteUint(uint64(m.Unknown04), 32)
	bounded(w, uint64(m.Reason), 3)
}

// ConnectResponse is the native 52-byte object encoded by 008c8d18.
type ConnectResponse struct {
	Unknown00, Unknown04, Unknown08, Unknown0C uint32
	Address                                    PeerAddress
}

func (ConnectResponse) peerKind() PeerMessageKind { return PeerConnectResponse }
func (ConnectResponse) nativeSize() uint16        { return 52 }
func (m ConnectResponse) WriteTo(w *bitstream.SchemaBitWriter) {
	for _, value := range []uint32{m.Unknown00, m.Unknown04, m.Unknown08, m.Unknown0C} {
		w.WriteUint(uint64(value), 32)
	}
	m.Address.WriteTo(w)
}

// JoinRefuse identifies both the destination session and the join transaction.
// Native 008ccd50 writes these two IDs followed by a six-bit refusal enum.
type JoinRefuse struct {
	SessionID, JoinID uint64
	Reason            uint8
}

func (JoinRefuse) peerKind() PeerMessageKind { return PeerJoinRefuse }
func (JoinRefuse) nativeSize() uint16        { return 24 }
func (m JoinRefuse) WriteTo(w *bitstream.SchemaBitWriter) {
	w.WriteUint(m.SessionID, 64)
	w.WriteUint(m.JoinID, 64)
	bounded(w, uint64(m.Reason), 6)
}

// JoinComplete uses the same pair, followed by the native completion word.
// 008ccb60 encodes the word as 32 bits, unlike the refusal enum.
type JoinComplete struct {
	SessionID, JoinID uint64
	Unknown10         uint32
}

func (JoinComplete) peerKind() PeerMessageKind { return PeerJoinComplete }
func (JoinComplete) nativeSize() uint16        { return 24 }
func (m JoinComplete) WriteTo(w *bitstream.SchemaBitWriter) {
	w.WriteUint(m.SessionID, 64)
	w.WriteUint(m.JoinID, 64)
	w.WriteUint(uint64(m.Unknown10), 32)
}

// ParsePeerControlPacket validates an entire linked control packet before any
// caller changes session state. Unsupported message kinds fail closed; a native
// object size cannot be used to skip an unknown variable-length wire object.
func ParsePeerControlPacket(body []byte) ([]PeerMessage, error) {
	r := &peerControlReader{SchemaBitReader: bitstream.NewSchemaBitReader(body)}
	r.uint(1) // Packet flag; both values occur on native transports.
	var messages []PeerMessage
	for r.uint(1) != 0 && r.err == nil {
		kind, size := PeerMessageKind(r.uint(6)), uint16(r.uint(16))
		var message PeerMessage
		switch kind {
		case PeerConnectRequest:
			message = ConnectRequest{Unknown00: uint32(r.uint(32)), Unknown04: uint32(r.uint(32)), Address: r.address()}
		case PeerJoinRequest:
			message = r.joinRequest()
		case PeerConnectResponse:
			message = ConnectResponse{Unknown00: uint32(r.uint(32)), Unknown04: uint32(r.uint(32)), Unknown08: uint32(r.uint(32)), Unknown0C: uint32(r.uint(32)), Address: r.address()}
		case PeerConnectRefuse:
			message = ConnectRefuse{Unknown00: uint32(r.uint(32)), Unknown04: uint32(r.uint(32)), Reason: uint8(r.uint(3))}
		case PeerJoinRefuse:
			message = JoinRefuse{SessionID: r.uint(64), JoinID: r.uint(64), Reason: uint8(r.uint(6))}
		case PeerJoinComplete:
			message = JoinComplete{SessionID: r.uint(64), JoinID: r.uint(64), Unknown10: uint32(r.uint(32))}
		default:
			return nil, fmt.Errorf("unsupported native peer message kind %d", kind)
		}
		if size != message.nativeSize() {
			return nil, fmt.Errorf("peer kind %d native size %d, want %d", kind, size, message.nativeSize())
		}
		messages = append(messages, message)
	}
	if r.err != nil {
		return nil, r.err
	}
	if len(messages) == 0 || len(body)*8-r.Position >= 8 {
		return nil, fmt.Errorf("invalid peer control packet framing")
	}
	for r.Position < len(body)*8 {
		if r.uint(1) != 0 {
			return nil, fmt.Errorf("nonzero peer packet padding")
		}
	}
	return messages, r.err
}

type peerControlReader struct {
	*bitstream.SchemaBitReader
	err error
}

func (r *peerControlReader) uint(width int) uint64 {
	if r.err != nil {
		return 0
	}
	value, err := r.ReadUint(width)
	r.err = err
	return value
}
func (r *peerControlReader) address() PeerAddress {
	var data [36]byte
	for i := range data {
		data[i] = byte(r.uint(8))
	}
	value, _ := ParsePeerAddress(data[:])
	return value
}

func (r *peerControlReader) peerState() PeerState {
	s := PeerState{Unknown00: r.uint(64), Unknown08: uint32(r.uint(32))}
	if r.uint(1) != 0 {
		value := uint32(r.uint(32))
		s.Unknown0C = &value
	}
	s.Unknown10 = r.uint(1) != 0
	s.Unknown14 = r.uint(1) != 0
	s.Unknown18 = uint32(r.uint(32))
	s.Unknown1A4 = uint8(r.uint(2))
	s.Unknown1A8 = uint8(r.uint(2))
	s.Unknown1B8 = uint32(r.uint(32))
	s.Unknown1BC = r.uint(1) != 0
	s.Unknown1BD = uint8(r.uint(7))
	s.Players = PlayerSet{Unknown00: int32(r.uint(11)) - 1000, Unknown04: int32(r.uint(11)) - 1000, Unknown08: int32(r.uint(11)) - 1000, DifficultyDeltaCode: uint32(r.uint(19))}
	count := r.uint(5)
	if count > 20 {
		r.err = fmt.Errorf("player set exceeds native capacity")
		return s
	}
	for range count {
		entry := PlayerSetEntry{Unknown1C: uint8(r.uint(5)), Unknown20: uint8(r.uint(5))}
		if r.uint(1) != 0 {
			entry.Unknown14 = -1
		} else {
			entry.Unknown14 = int16(r.uint(5))
		}
		entry.Unknown18 = uint16(r.uint(11))
		s.Players.Entries = append(s.Players.Entries, entry)
	}
	s.PartySizeCounts = r.peerCounts()
	s.JoinCapacityByPartySize = r.peerCounts()
	s.OccupiedPlayerSlots = uint8(r.uint(5))
	s.AvailablePlayerSlots = uint8(r.uint(5))
	s.Unknown1AC = math.Float32frombits(uint32(r.uint(32)))
	s.Unknown1B0 = math.Float32frombits(uint32(r.uint(32)))
	s.Unknown1B4 = math.Float32frombits(uint32(r.uint(32)))
	return s
}

func (r *peerControlReader) peerCounts() [20]uint8 {
	var values [20]uint8
	last := r.uint(5)
	if last >= 20 {
		r.err = fmt.Errorf("peer count vector exceeds native capacity")
		return values
	}
	for i := uint64(0); i <= last; i++ {
		values[i] = uint8(r.uint(5))
	}
	return values
}

func (r *peerControlReader) joinRequest() JoinRequest {
	s := JoinRequest{Unknown00: uint16(r.uint(16)), Unknown04: uint32(r.uint(32)), Unknown08: uint32(r.uint(32)), Unknown0C: uint8(r.uint(3)), SessionID: r.uint(64), JoinID: r.uint(64)}
	count := r.uint(5)
	if count > 20 {
		r.err = fmt.Errorf("joining peers exceed native capacity")
		return s
	}
	for range count {
		peer := JoiningPeer{Address: r.address(), Unknown48: r.uint(64), Unknown50: uint16(r.uint(16))}
		if r.uint(1) != 0 {
			value := uint8(r.uint(5))
			peer.Unknown54 = &value
		}
		s.JoiningPeers = append(s.JoiningPeers, peer)
	}
	count = r.uint(5)
	if count > 20 {
		r.err = fmt.Errorf("joining players exceed native capacity")
		return s
	}
	for range count {
		player := JoiningPlayer{ID: r.uint(64)}
		for i := range player.Name {
			player.Name[i] = byte(r.uint(8))
		}
		for i := range player.Unknown470 {
			player.Unknown470[i] = r.uint(1) != 0
		}
		s.Players = append(s.Players, player)
	}
	s.Unknown938 = uint8(r.uint(2))
	if r.uint(2) != 1 {
		r.err = fmt.Errorf("unsupported join state variant")
		return s
	}
	s.Unknown940 = r.uint(64)
	s.Unknown948 = uint32(r.uint(32))
	if r.uint(1) != 0 {
		value := uint16(r.uint(13))
		s.State.Unknown1C0 = &value
	}
	if r.uint(1) != 0 {
		value := uint32(r.uint(20))
		s.State.ScoreCode = &value
	}
	s.State.State = r.peerState()
	return s
}

// ParseProbeReplySuffix accepts the QoS data envelope and native kind-2 body.
func ParseProbeReplySuffix(body []byte) (ProbeReplySuffix, error) {
	var suffix ProbeReplySuffix
	if len(body) < 13 || binary.LittleEndian.Uint32(body) != uint32(len(body)-13) {
		return suffix, fmt.Errorf("invalid QoS data length")
	}
	suffix.Unknown1C = binary.LittleEndian.Uint32(body[4:8])
	suffix.Unknown20 = binary.LittleEndian.Uint32(body[8:12])
	suffix.Unknown30 = body[12]
	r := &peerControlReader{SchemaBitReader: bitstream.NewSchemaBitReader(body[13:])}
	suffix.Data = ActivityProbeData{Unknown00: r.uint(64), Unknown08: uint16(r.uint(16)), Unknown0C: uint8(r.uint(3)), Unknown10: int32(r.uint(16)) - 1, Unknown14: int32(r.uint(16)) - 1}
	if r.uint(2) != 2 {
		return suffix, fmt.Errorf("unsupported QoS activity variant")
	}
	suffix.Data.State = r.peerState()
	if r.err != nil {
		return suffix, r.err
	}
	if len(r.Data)*8-r.Position >= 8 {
		return suffix, fmt.Errorf("trailing QoS data")
	}
	for r.Position < len(r.Data)*8 {
		if r.uint(1) != 0 {
			return suffix, fmt.Errorf("nonzero QoS padding")
		}
	}
	return suffix, r.err
}
