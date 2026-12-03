package bap

import (
	"maps"
	"time"
)

// Sensor updates and activity timers use the same native 10 Hz clock.
const sensorClockTick = 100 * time.Millisecond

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

// Sensor snapshots carry a typed stream header, with optional ownership state.
func (b *towerBubbleState) sensorResponse(token [8]byte, body []byte) SelectedAccountResponse {
	if parsed, err := parseSensorInitializationRecords(body); err == nil && parsed.Header.Ownership == nil {
		b.reserveSensorSequence(time.Now())
	}
	return b.sensorResponseAtCurrentSequence(token, body)
}

// Ownership-only and record-bearing S05 rows share the same simulation clock.
// A quiet ownership map must not publish an old packet-count sequence after
// the world's clock has advanced. Reservation still precedes write receipt.
func (b *towerBubbleState) reserveSensorSequence(now time.Time) {
	b.advanceSensorClock(now)
	b.sensorSequence++
}

// Staged effects reserve logical command ticks before allocating a response;
// ordinary callers reserve one tick in sensorResponse. Both share wire framing.
func (b *towerBubbleState) sensorResponseAtCurrentSequence(token [8]byte, body []byte) SelectedAccountResponse {
	if parsed, err := parseSensorInitializationRecords(body); err == nil && parsed.Header.Ownership == nil {
		parsed.Header.Epoch, parsed.Header.Sequence = b.sensorEpoch, b.sensorSequence
		// Parsed records already satisfy marshalSensorStream's bounds.
		if encoded, err := marshalSensorStream(parsed.Header, parsed.Records); err == nil {
			body = encoded
		}
	}
	row := b.response(token, SASensorAuthUpdate, body)
	row.orbisPlayerAssignments = maps.Clone(b.orbisPlayerAssignments)
	return row
}

// Native Dark Within S05 frame429 ->1796 spans136.409seconds: the
// authoritative sequence is also a10Hz simulation clock. Sparse transport
// updates must not slow it to one tick per outgoing packet.
// sensorClockState snapshots the existing wire clock for shared-room ownership
// and stream replacement. It does not introduce a second gameplay timer.
type sensorClockState struct {
	Sequence uint32
	At       time.Time
	Frame    uint32
}

func (b *towerBubbleState) sensorClock() sensorClockState {
	return sensorClockState{b.sensorSequence, b.sensorClockAt, b.sensorClockFrame}
}

func (b *towerBubbleState) restoreSensorClock(c sensorClockState) {
	b.sensorSequence, b.sensorClockAt, b.sensorClockFrame = c.Sequence, c.At, c.Frame
}

func (c *sensorClockState) retain(newer sensorClockState) {
	if !newer.At.IsZero() && (c.At.IsZero() || newer.Sequence > c.Sequence) {
		c.At, c.Frame = newer.At, newer.Frame
	}
	c.Sequence = max(c.Sequence, newer.Sequence)
}

func (b *towerBubbleState) advanceSensorClock(now time.Time) {
	c := b.sensorClock()
	c.advance(now)
	b.sensorSequence = c.Sequence
}

func (c *sensorClockState) advance(now time.Time) {
	if c.At.IsZero() || now.Before(c.At) {
		return
	}
	ticks := uint64(now.Sub(c.At) / sensorClockTick)
	frame := uint64(c.Frame) + ticks
	if frame < 0xffffffff && frame > uint64(c.Sequence) {
		c.Sequence = uint32(frame)
	}
}
