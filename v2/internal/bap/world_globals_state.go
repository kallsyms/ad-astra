package bap

import (
	"fmt"
	"math"
)

// WorldGlobalsState is 80800d68, wrapped by 80800dc1. The native object is
// eight bytes; the previous 76-byte estimate included unrelated stack space.
// Field intent remains unresolved. The retail authored defaults are true/100.
type WorldGlobalsState struct {
	Unknown00 bool
	Unknown04 float32
}

func (s WorldGlobalsState) Marshal() []byte {
	var w SchemaBitWriter
	w.WriteBit(s.Unknown00)
	w.WriteUint(uint64(math.Float32bits(s.Unknown04)), 32)
	return w.Bytes()
}
func ParseWorldGlobalsState(body []byte) (WorldGlobalsState, error) {
	r := newBubbleReader(body)
	s := WorldGlobalsState{Unknown00: r.bit(), Unknown04: math.Float32frombits(uint32(r.u(32)))}
	if !r.padding() {
		return WorldGlobalsState{}, fmt.Errorf("invalid world globals state")
	}
	return s, nil
}
func initialWorldGlobalsState() WorldGlobalsState {
	return WorldGlobalsState{Unknown00: true, Unknown04: 100}
}
