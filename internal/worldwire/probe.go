// Package worldwire models the Bungie bitstreams carried inside peer transport.
package worldwire

import (
	"encoding/binary"
	"math"

	"github.com/kallsyms/ad-astra/internal/bitstream"
)

// ProbeReplySuffix follows the echoed QoS request fields. Native 0x00b47ed4
// reads the data length, two independent u32s, a byte, then the Bungie body.
type ProbeReplySuffix struct {
	Unknown1C, Unknown20 uint32
	Unknown30            uint8
	Data                 ActivityProbeData
}

func (p ProbeReplySuffix) Marshal() []byte {
	var w bitstream.SchemaBitWriter
	p.Data.WriteTo(&w)
	body := w.Bytes()
	out := binary.LittleEndian.AppendUint32(nil, uint32(len(body)))
	out = binary.LittleEndian.AppendUint32(out, p.Unknown1C)
	out = binary.LittleEndian.AppendUint32(out, p.Unknown20)
	out = append(out, p.Unknown30)
	return append(out, body...)
}

// ActivityProbeData is the kind-2 form written by 0x0093eb5c. The other union
// variants are deliberately not reconstructed from these three captures.
// Unknown names identify native object offsets, not guessed packet boundaries.
type ActivityProbeData struct {
	Unknown00            uint64
	Unknown08            uint16
	Unknown0C            uint8
	Unknown10, Unknown14 int32
	State                PeerState
}

func (p ActivityProbeData) WriteTo(w *bitstream.SchemaBitWriter) {
	w.WriteUint(p.Unknown00, 64)
	w.WriteUint(uint64(p.Unknown08), 16)
	bounded(w, uint64(p.Unknown0C), 3)
	bounded(w, uint64(p.Unknown10+1), 16)
	bounded(w, uint64(p.Unknown14+1), 16)
	const peerStateVariant = 2
	w.WriteUint(peerStateVariant, 2)
	p.State.WriteTo(w)
}

// PeerState is native 0x008ab4a8's object. It is shared by the QoS advertisement
// and the peer connection state stream. Optional hashes and player membership
// account for the different profile lengths; there is no fixed tail offset.
type PeerState struct {
	Unknown00                                 uint64
	Unknown08                                 uint32
	Unknown0C                                 *uint32
	Unknown10, Unknown14                      bool
	Unknown18                                 uint32
	Unknown1A4, Unknown1A8                    uint8
	Unknown1B8                                uint32
	Unknown1BC                                bool
	Unknown1BD                                uint8
	Players                                   PlayerSet
	PartySizeCounts, JoinCapacityByPartySize  [20]uint8
	OccupiedPlayerSlots, AvailablePlayerSlots uint8
	Unknown1AC, Unknown1B0, Unknown1B4        float32
}

func (p PeerState) WriteTo(w *bitstream.SchemaBitWriter) {
	w.WriteUint(p.Unknown00, 64)
	w.WriteUint(uint64(p.Unknown08), 32)
	w.WriteBit(p.Unknown0C != nil)
	if p.Unknown0C != nil {
		w.WriteUint(uint64(*p.Unknown0C), 32)
	}
	w.WriteBit(p.Unknown10)
	w.WriteBit(p.Unknown14)
	w.WriteUint(uint64(p.Unknown18), 32)
	bounded(w, uint64(p.Unknown1A4), 2)
	bounded(w, uint64(p.Unknown1A8), 2)
	w.WriteUint(uint64(p.Unknown1B8), 32)
	w.WriteBit(p.Unknown1BC)
	bounded(w, uint64(p.Unknown1BD), 7)
	p.Players.WriteTo(w)
	writePeerCounts(w, p.PartySizeCounts)
	writePeerCounts(w, p.JoinCapacityByPartySize)
	bounded(w, uint64(p.OccupiedPlayerSlots), 5)
	bounded(w, uint64(p.AvailablePlayerSlots), 5)
	for _, value := range []float32{p.Unknown1AC, p.Unknown1B0, p.Unknown1B4} {
		w.WriteUint(uint64(math.Float32bits(value)), 32)
	}
}
func writePeerCounts(w *bitstream.SchemaBitWriter, counts [20]uint8) {
	last := 0
	for i, value := range counts {
		if value != 0 {
			last = i
		}
	}
	w.WriteUint(uint64(last), 5)
	for _, value := range counts[:last+1] {
		bounded(w, uint64(value), 5)
	}
}

// PlayerSet is 0x008a9f08's compact player-set summary. The difficulty value is
// the native 19-bit quantization code, avoiding a lossy float round trip.
type PlayerSet struct {
	Unknown00, Unknown04, Unknown08 int32
	DifficultyDeltaCode             uint32
	Entries                         []PlayerSetEntry
}
type PlayerSetEntry struct {
	Unknown1C, Unknown20 uint8
	Unknown14            int16 // -1 is encoded by the absent bit.
	Unknown18            uint16
}

func (p PlayerSet) WriteTo(w *bitstream.SchemaBitWriter) {
	bounded(w, uint64(p.Unknown00+1000), 11)
	bounded(w, uint64(p.Unknown04+1000), 11)
	bounded(w, uint64(p.Unknown08+1000), 11)
	bounded(w, uint64(p.DifficultyDeltaCode), 19)
	if len(p.Entries) > 20 {
		panic("worldwire: player-set capacity exceeded")
	}
	w.WriteUint(uint64(len(p.Entries)), 5)
	for _, e := range p.Entries {
		bounded(w, uint64(e.Unknown1C), 5)
		bounded(w, uint64(e.Unknown20), 5)
		w.WriteBit(e.Unknown14 == -1)
		if e.Unknown14 != -1 {
			bounded(w, uint64(e.Unknown14), 5)
		}
		bounded(w, uint64(e.Unknown18), 11)
	}
}
func bounded(w *bitstream.SchemaBitWriter, value uint64, width int) {
	if value>>width != 0 {
		panic("worldwire: field exceeds native bit width")
	}
	w.WriteUint(value, width)
}
