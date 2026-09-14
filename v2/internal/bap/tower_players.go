package bap

import (
	"encoding/binary"
	"fmt"
)

// Tower family-12 sensors 4..35 are player slots. In the occupied Sept11
// snapshot, membership slots 0,1,5 bind character keys to sensors 4,5,9.
// The full 520-bit record has its character reference at bit 112. The solo
// scene supplies a portable initial player record; unoccupied slots are empty.
func (a *towerInstance) playerScene(body []byte, onlySlot int) ([]byte, error) {
	a.mu.Lock()
	var characters [20]uint64
	sensed := a.playerSense
	for i, g := range a.state.Slots {
		if len(g.Identity) == 40 && a.state.Counters[0] != nil && *a.state.Counters[0]&(1<<i) != 0 {
			characters[i] = binary.BigEndian.Uint64(g.Identity[24:32])
		}
	}
	a.mu.Unlock()
	return worldPlayerScene(body, onlySlot, characters, sensed, 0x40aebf90, 4)
}

// Player schemas are shared across worlds; their content key and first slot
// are supplied by the activity's own snapshot, never by a Tower scene.
func worldPlayerScene(body []byte, onlySlot int, characters [20]uint64, sensed [20]*towerPlayerSense, key uint32, first int) ([]byte, error) {
	type record struct {
		key            uint32
		variant, index int
		bits           int
		data           []byte
	}
	r := newBubbleReader(body)
	epoch := r.u(8)
	if r.bit() {
		return nil, fmt.Errorf("player scene requires separate ownership map")
	}
	seq := r.u(32)
	full := r.bit()
	var records []record
	var player []byte
	playerBits := 0
	for r.bit() && r.err == nil {
		q := record{key: uint32(r.u(32)), variant: int(r.u(7)) - 1, index: int(r.u(16)) - 32768, bits: int(r.u(32))}
		if q.bits < 0 || q.bits > len(body)*8-r.BitOffset() {
			return nil, fmt.Errorf("invalid player scene record")
		}
		q.data = readOpaqueBits(r, q.bits)
		if q.key == key && q.variant == 12 && q.index == first && (q.bits == 520 || q.bits == 244) {
			player = append([]byte(nil), q.data...)
			playerBits = q.bits
		}
		records = append(records, q)
	}
	if !r.padding() || len(player) == 0 {
		return nil, fmt.Errorf("missing initial world player sensor")
	}
	var w SchemaBitWriter
	w.WriteUint(epoch, 8)
	w.WriteBit(false)
	w.WriteUint(seq, 32)
	w.WriteBit(full && onlySlot < 0)
	for _, q := range records {
		slot := q.index - first
		isPlayer := q.key == key && q.variant == 12 && slot >= 0 && slot < 20
		isCommon := q.key == key && q.variant == 15 && q.index == 0
		if onlySlot >= 0 && !isCommon && (!isPlayer || slot != onlySlot) {
			continue
		}
		if isCommon && q.bits >= 900 {
			var err error
			q.data, q.bits, err = towerCommonPlayers(q.data, q.bits, characters, onlySlot >= 0)
			if err != nil {
				return nil, err
			}
		}
		if isPlayer && (characters[slot] != 0 || onlySlot == slot) {
			q.data = append([]byte(nil), player...)
			q.bits = playerBits
			writeMSBUintBits(q.data, 112, 64, characters[slot])
			if sensed[slot] != nil {
				for bit := 0; bit < 110; bit++ {
					setBit(q.data, bit+2, bitAt(sensed[slot].Core, bit))
				}
			}
		}
		if onlySlot >= 0 && isPlayer {
			q.bits = 244
			q.data = append([]byte(nil), q.data[:31]...)
			setBit(q.data, 243, 0) // auth-only; never overwrite a client's sensed state
		}
		w.WriteBit(true)
		w.WriteUint(uint64(q.key), 32)
		w.WriteUint(uint64(q.variant+1), 7)
		w.WriteUint(uint64(q.index+32768), 16)
		w.WriteUint(uint64(q.bits), 32)
		writeOpaqueBits(&w, q.data, q.bits)
	}
	w.WriteBit(false)
	return w.Bytes(), nil
}

// Common activity auth schema 808008d0. The portable Tower initial snapshot
// has one character entry (808006e0), 837 bits with its empty stats/reference
// fields. Retail's occupied snapshot contains three entries of the same shape.
// Only initialize from this supported template, never reshape a live delta.
func towerCommonPlayers(data []byte, bits int, characters [20]uint64, authOnly bool) ([]byte, int, error) {
	if bits < 900 || len(data)*8 < bits || readMSBUintBits(data, 0, 8) != 0xe1 || bitAt(data, 8) != 1 {
		return nil, 0, fmt.Errorf("unsupported initial common activity player list")
	}
	var keys []uint64
	seen := map[uint64]bool{}
	for _, key := range characters {
		if key != 0 && !seen[key] {
			keys = append(keys, key)
			seen[key] = true
		}
	}
	if len(keys) > 16 {
		return nil, 0, fmt.Errorf("common activity exceeds sixteen players")
	}
	var w SchemaBitWriter
	w.WriteUint(7, 3) // full record/auth present, player vector present
	w.WriteUint(uint64(len(keys)), 5)
	for _, key := range keys {
		w.WriteBit(true)
		w.WriteUint(key, 64)
		for bit := 73; bit < 845; bit++ {
			w.WriteBit(bitAt(data, bit) != 0)
		}
	}
	end := bits
	if authOnly {
		end = 899
	}
	for bit := 845; bit < end; bit++ {
		w.WriteBit(bitAt(data, bit) != 0)
	}
	n := end + 837*(len(keys)-1)
	if authOnly {
		w.WriteBit(false)
		n++
	}
	return w.Bytes(), n, nil
}

// Both family-12 schemas begin with the same 110-bit core when the
// four-element adjustment array is empty. Retail frame1335 mirrors exactly
// this portion of C06 frame1317, retaining server-owned character assignment
// and the remaining auth fields from frame1291.
type towerPlayerSense struct {
	Core     []byte
	Sequence uint32
}

func towerPlayerSenseIndex(data []byte) (int, bool) {
	return worldPlayerSenseIndex(data, 0x40aebf90, 4)
}
func worldPlayerSenseIndex(data []byte, key uint32, first int) (int, bool) {
	if len(data) != 43 {
		return 0, false
	}
	r := newBubbleReader(data)
	prefix := r.u(10)
	if prefix != 0 && prefix != 512 || !r.bit() || r.u(32) != uint64(key) || r.u(7) != 13 {
		return 0, false
	}
	slot := int(r.u(16)) - 32768 - first
	return slot, slot >= 0 && slot < 20
}

func decodeTowerPlayerSense(data []byte, slot int) (*towerPlayerSense, bool) {
	return decodeWorldPlayerSense(data, slot, 0x40aebf90, 4)
}
func decodeWorldPlayerSense(data []byte, slot int, key uint32, first int) (*towerPlayerSense, bool) {
	if len(data) != 43 || slot < 0 || slot >= 20 {
		return nil, false
	}
	r := newBubbleReader(data)
	prefix := r.u(10)
	if prefix != 0 && prefix != 512 || !r.bit() || r.u(32) != uint64(key) || r.u(7) != 13 || int(r.u(16))-32768 != slot+first || !r.bit() {
		return nil, false
	}
	if readMSBUintBits(data, 139, 3) != 0 || readMSBUintBits(data, 255, 4) != 0 {
		return nil, false
	}
	core := readOpaqueBits(r, 110)
	readOpaqueBits(r, 131)
	seq := uint32(r.u(32))
	if r.bit() || !r.padding() {
		return nil, false
	}
	return &towerPlayerSense{Core: core, Sequence: seq}, true
}

// The simulation host sends senses for remote players as well as itself.
// Authorize the reported slot before decoding or changing shared state.
func (a *towerInstance) observePlayerSense(sender *Session, data []byte) (int, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	slot, mapped := a.streams[sender]
	if sender == a.world {
		slot, mapped = a.streams[sender]
		if target, ok := towerPlayerSenseIndex(data); ok && a.state.Counters[0] != nil && *a.state.Counters[0]&(1<<target) != 0 {
			slot = target
		}
	}
	sense, ok := decodeTowerPlayerSense(data, slot)
	if !mapped || !ok {
		return 0, false
	}
	if old := a.playerSense[slot]; old != nil && sense.Sequence <= old.Sequence {
		return slot, false
	}
	a.playerSense[slot] = sense
	return slot, true
}
