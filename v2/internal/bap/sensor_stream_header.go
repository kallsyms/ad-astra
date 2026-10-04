package bap

// SensorStreamHeader precedes the ordered S19 records. Ownership has a fixed
// 65-slot schema; its optional scalar is not the length of that array.
type SensorStreamHeader struct {
	Epoch       byte
	Ownership   *SensorOwnershipDelta
	Sequence    uint32
	StreamStart bool
}

type SensorOwnershipDelta struct {
	Changed [65]bool
	State   *SensorOwnershipState
}

type SensorOwnershipState struct {
	Unknown00 *int32
	Slots     [65]SensorOwner
}

type SensorOwner struct {
	Peer       *uint64
	Generation *uint16
	Ready      bool
}

func (h SensorStreamHeader) write(w *SchemaBitWriter) {
	w.WriteUint(uint64(h.Epoch), 8)
	w.WriteBit(h.Ownership != nil)
	if d := h.Ownership; d != nil {
		for _, changed := range d.Changed {
			w.WriteBit(changed)
		}
		w.WriteBit(d.State != nil)
		if state := d.State; state != nil {
			w.WriteBit(state.Unknown00 != nil)
			if state.Unknown00 != nil {
				w.WriteUint(uint64(uint32(*state.Unknown00)^0x80000000), 32)
			}
			for _, owner := range state.Slots {
				w.WriteBit(owner.Peer != nil)
				if owner.Peer != nil {
					w.WriteUint(*owner.Peer, 64)
				}
				w.WriteBit(owner.Generation != nil)
				if owner.Generation != nil {
					w.WriteUint(uint64(*owner.Generation), 16)
				}
				w.WriteBit(owner.Ready)
			}
		}
	}
	w.WriteUint(uint64(h.Sequence), 32)
	w.WriteBit(h.StreamStart)
}

func readSensorHeader(r *bubbleReader) SensorStreamHeader {
	h := SensorStreamHeader{Epoch: byte(r.u(8))}
	if r.bit() {
		d := &SensorOwnershipDelta{}
		h.Ownership = d
		for i := range d.Changed {
			d.Changed[i] = r.bit()
		}
		if r.bit() {
			state := &SensorOwnershipState{}
			d.State = state
			if r.bit() {
				state.Unknown00 = resourcePointer(int32(uint32(r.u(32)) ^ 0x80000000))
			}
			for i := range state.Slots {
				owner := &state.Slots[i]
				if r.bit() {
					owner.Peer = resourcePointer(r.u(64))
				}
				if r.bit() {
					owner.Generation = resourcePointer(uint16(r.u(16)))
				}
				owner.Ready = r.bit()
			}
		}
	}
	h.Sequence = uint32(r.u(32))
	h.StreamStart = r.bit()
	return h
}
