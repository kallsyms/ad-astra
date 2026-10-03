package bap

import (
	"fmt"
	"math"
	"time"
)

// WorldGlobalsState is 80800d68, wrapped by 80800dc1. The native object is
// eight bytes; the previous 76-byte estimate included unrelated stack space.
// Native002fce04 forwards S02 through event18 to001da7e0, which installs
// TickIntervalMilliseconds at world+14. Unknown00 remains unnamed.
type WorldGlobalsState struct {
	Unknown00                bool
	TickIntervalMilliseconds float32
}

func (s WorldGlobalsState) Marshal() []byte {
	var w SchemaBitWriter
	w.WriteBit(s.Unknown00)
	w.WriteUint(uint64(math.Float32bits(s.TickIntervalMilliseconds)), 32)
	return w.Bytes()
}
func ParseWorldGlobalsState(body []byte) (WorldGlobalsState, error) {
	r := newBubbleReader(body)
	s := WorldGlobalsState{Unknown00: r.bit(), TickIntervalMilliseconds: math.Float32frombits(uint32(r.u(32)))}
	if !r.padding() {
		return WorldGlobalsState{}, fmt.Errorf("invalid world globals state")
	}
	return s, nil
}
func initialWorldGlobalsState() WorldGlobalsState {
	return WorldGlobalsState{Unknown00: true, TickIntervalMilliseconds: float32(sensorClockTick / time.Millisecond)}
}
