package bap

import "time"

func towerBubbleSensorSnapshot(index int32, members ...[20]uint64) ([]byte, error) {
	scene, err := towerPackageScene(index)
	if err != nil {
		return nil, err
	}
	defaults, err := loadTowerSensorDefaults()
	if err != nil {
		return nil, err
	}
	var characters [20]uint64
	if len(members) > 0 {
		characters = members[0]
	}
	admission, err := towerAdmissionRecords(characters)
	if err != nil {
		return nil, err
	}
	return buildPackageSceneInitial(scene, defaults, admission)
}

// 0x1d9440 reads an 8-bit replication epoch, an optional authority-map bit,
// then a 32-bit sensor sequence. These snapshots omit the optional map, so
// the sequence starts at bit 9. The entity stream following it stays opaque.
func (b *towerBubbleState) sensorResponse(token [8]byte, body []byte) SelectedAccountResponse {
	if len(body) >= 6 && body[1]&0x80 == 0 {
		b.advanceSensorClock(time.Now())
		b.sensorSequence++
	}
	return b.sensorResponseAtCurrentSequence(token, body)
}

// Staged effects reserve logical command ticks before allocating a response;
// ordinary callers reserve one tick in sensorResponse. Both share wire framing.
func (b *towerBubbleState) sensorResponseAtCurrentSequence(token [8]byte, body []byte) SelectedAccountResponse {
	body = append([]byte(nil), body...)
	if len(body) >= 6 && body[1]&0x80 == 0 {
		body[0] = b.sensorEpoch
		writeMSBUintBits(body, 9, 32, uint64(b.sensorSequence))
	}
	return b.response(token, SASensorAuthUpdate, body)
}

// Native Dark Within S05 frame429 ->1796 spans136.409seconds: the
// authoritative sequence is also a10Hz simulation clock. Sparse transport
// updates must not slow it to one tick per outgoing packet.
func (b *towerBubbleState) advanceSensorClock(now time.Time) {
	if b.sensorClockAt.IsZero() || now.Before(b.sensorClockAt) {
		return
	}
	ticks := uint64(now.Sub(b.sensorClockAt) / (100 * time.Millisecond))
	frame := uint64(b.sensorClockFrame) + ticks
	if frame < 0xffffffff && frame > uint64(b.sensorSequence) {
		b.sensorSequence = uint32(frame)
	}
}
