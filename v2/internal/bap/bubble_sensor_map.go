package bap

// Sensor ownership uses 65 slots, independently of the entity authority masks.
// The Tower capture maps Plaza index 24 to slot 2 and Hangar index 16 to slot 3.
// Schema 0x80800cf7 contains an optional count and 65 x 0x80800b83 records:
// optional owner bytes[8], optional generation u16, and a readiness bit.
type bubbleSensorOwner struct {
	enabled    bool
	owner      uint64
	generation uint16
	ready      bool
}

func towerSensorSlot(index int32) (int, bool) {
	switch index {
	case 24:
		return 2, true
	case 16:
		return 3, true
	}
	return 0, false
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
	b.sensorSequence++
	w.WriteUint(uint64(b.sensorSequence), 32)
	// 0x1df644 reads the stream-start bit, then a record-present bit when
	// an earlier stream is already active. Keep both even at a byte boundary.
	w.WriteBit(false)
	w.WriteBit(false)
	return b.response(token, SASensorAuthUpdate, w.Bytes())
}

func (b *towerBubbleState) sceneResponses(token [8]byte, body []byte) []SelectedAccountResponse {
	var out []SelectedAccountResponse
	if b.sensorReleased != 0 {
		out = append(out, b.sensorMapResponse(token, b.sensorReleased-1, true))
		b.sensorReleased = 0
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
