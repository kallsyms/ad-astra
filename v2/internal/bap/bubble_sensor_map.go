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
	r := newBubbleReader(body)
	header := readSensorHeader(r)
	if r.err != nil || header.Ownership == nil {
		return
	}
	owners := b.sensorOwners
	for i, enabled := range header.Ownership.Changed {
		owners[i].enabled = enabled
	}
	if state := header.Ownership.State; state != nil {
		if state.Unknown00 != nil {
			b.sensorCount = uint32(*state.Unknown00) ^ 0x80000000
			b.sensorCountPresent = true
		}
		for i, owner := range state.Slots {
			if owner.Peer != nil {
				owners[i].owner = *owner.Peer
			}
			if owner.Generation != nil {
				owners[i].generation = *owner.Generation
			}
			owners[i].ready = owner.Ready
		}
	}
	b.sensorOwners = owners
	for _, owner := range owners {
		if owner.enabled && owner.owner != 0 {
			b.sensorOwner = owner.owner
			break
		}
	}
	if header.Sequence > b.sensorSequence {
		b.sensorSequence = header.Sequence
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
	ownership := &SensorOwnershipDelta{State: &SensorOwnershipState{}}
	for i, entry := range b.sensorOwners {
		ownership.Changed[i] = entry.enabled
		ownership.State.Slots[i].Ready = entry.ready
	}
	ownership.State.Slots[slot].Peer = resourcePointer(owner.owner)
	if acquire {
		ownership.State.Slots[slot].Generation = resourcePointer(owner.generation)
	}
	b.reserveSensorSequence(time.Now())
	var w SchemaBitWriter
	(SensorStreamHeader{Epoch: b.sensorEpoch, Ownership: ownership, Sequence: b.sensorSequence}).write(&w)
	// An active stream still carries its terminating record-present bit.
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
	b.setPendingScene(nil)
	return out
}
