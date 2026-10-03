package bap

import "time"

// Sensor ownership has 64 map-bubble slots plus the global slot 64.
// Withdraw/reacquire the SOURCE bubble: retail Plaza (wire24/map3) -> Hangar
// releases slot3; Hangar (wire16/map2) -> Plaza releases slot2. The old
// destination lookup accidentally encoded the inverse of this two-area route.
// Schema 80800cf7 has optional count and 65 x 80800b83 ownership records.
type bubbleSensorOwner struct {
	enabled    bool
	owner      uint64
	generation uint16
	ready      bool
}

func sensorSlotForBubble(index int32) (int, bool) {
	if index < 0 || index >= 64*8 {
		return 0, false
	}
	return int(index >> 3), true
}

func (b *towerBubbleState) observeSensorMap(body []byte) {
	if len(body) < 10 || body[1]&0x80 == 0 {
		return
	}
	r := newBubbleReader(body)
	r.u(8)
	r.u(1)
	owners := b.sensorOwners
	count, countPresent := b.sensorCount, b.sensorCountPresent
	for i := range owners {
		owners[i].enabled = r.bit()
	}
	if r.bit() { // Schema delta present.
		if r.bit() {
			count, countPresent = uint32(r.u(32)), true
		}
		for i := range owners {
			if r.bit() {
				owners[i].owner = r.u(64)
			}
			if r.bit() {
				owners[i].generation = uint16(r.u(16))
			}
			owners[i].ready = r.bit()
		}
	}
	sequence := uint32(r.u(32))
	if r.err != nil {
		return
	}
	b.sensorOwners = owners
	b.sensorCount, b.sensorCountPresent = count, countPresent
	for _, owner := range owners {
		if owner.enabled && owner.owner != 0 {
			b.sensorOwner = owner.owner
			break
		}
	}
	if sequence > b.sensorSequence {
		b.sensorSequence = sequence
	}
}

func (b *towerBubbleState) sensorMapResponse(token [8]byte, slot int, acquire bool) SelectedAccountResponse {
	owner := &b.sensorOwners[slot]
	owner.enabled = acquire
	owner.owner = 0
	if acquire {
		owner.owner = b.sensorOwner
		owner.generation++
	}
	var w SchemaBitWriter
	w.WriteUint(uint64(b.sensorEpoch), 8)
	w.WriteBit(true)
	for _, entry := range b.sensorOwners {
		w.WriteBit(entry.enabled)
	}
	w.WriteBit(true)  // Schema delta present.
	w.WriteBit(false) // Count unchanged.
	for i, entry := range b.sensorOwners {
		w.WriteBit(i == slot)
		if i == slot {
			w.WriteUint(entry.owner, 64)
		}
		w.WriteBit(i == slot && acquire)
		if i == slot && acquire {
			w.WriteUint(uint64(entry.generation), 16)
		}
		w.WriteBit(entry.ready)
	}
	b.reserveSensorSequence(time.Now())
	w.WriteUint(uint64(b.sensorSequence), 32)
	// 0x1df644 reads the stream-start bit, then a record-present bit when
	// an earlier stream is already active. Keep both even at a byte boundary.
	w.WriteBit(false)
	w.WriteBit(false)
	return b.response(token, SASensorAuthUpdate, w.Bytes())
}

func (b *towerBubbleState) sceneResponses(token [8]byte, body []byte) []SelectedAccountResponse {
	var out []SelectedAccountResponse
	for slot, released := range b.sensorReleased {
		if released {
			out = append(out, b.sensorMapResponse(token, slot, true))
			b.sensorReleased[slot] = false
		}
	}
	return append(out, b.sensorResponse(token, body))
}

func (b *towerBubbleState) readySceneResponses(token [8]byte) []SelectedAccountResponse {
	if !b.purgeReceived || b.pendingScene == nil {
		return nil
	}
	out := b.sceneResponses(token, b.pendingScene)
	b.pendingScene = nil
	return out
}
