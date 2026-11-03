package bap

import "fmt"

// WorldResetState is 80800c21, historically called Extra at 80800c56+200.
// Native00391100 advances phases0..4 through reset, transition-channel wait,
// deadline wait and server/client readiness, then returns to0. The deadline
// includes parameter1965982f; it is separate from our solo-wipe countdown.
// See notes/combat-checkpoint-protocol.md for the phase conditions.
type WorldResetState struct {
	Phase     int8
	Unknown01 byte  // Copied from server control byte0; meaning and rollover unresolved.
	StartTick int32 // Native+04: simulation tick sampled on entry to phase1, not S05 time.
}

func (s WorldResetState) write(w *SchemaBitWriter) {
	w.WriteUint(uint64(s.Phase+1), 3)
	w.WriteUint(uint64(s.Unknown01), 8)
	w.WriteUint(uint64(uint32(s.StartTick)^0x80000000), 32)
}
func (s WorldResetState) Marshal() []byte {
	var w SchemaBitWriter
	s.write(&w)
	return w.Bytes()
}

// WorldLoadReference is 80800e0a. Index is a ten-bit biased slice ordinal.
// Native003adf8c copies all three fields from the server's requested reference.
// Unknown00 varies across resets and ordinary travel (retail1/2/3); its precise
// meaning is unresolved. It is neither a constant nor the reset's Unknown01.
type WorldLoadReference struct {
	Unknown00 byte
	Index     int32
	Hash      uint32
}

func (s WorldLoadReference) write(w *SchemaBitWriter) {
	w.WriteUint(uint64(s.Unknown00), 8)
	w.WriteUint(uint64(s.Index+1), 10)
	w.WriteUint(uint64(s.Hash), 32)
}

// WorldSliceTransitionState is 80800d9e, historically Goal at 80800c56+208.
// Native003adf8c uses phase0 idle,1 waiting to submit the slice request,
// 2 waiting for the current slice index, and3 waiting for server completion.
// This machine runs during ordinary travel as well as checkpoint resets.
// Completion requests a missing local avatar through0072932c unless the
// reset machine is active;00391100 performs that request on reset completion.
// Its start tick is sampled independently of WorldResetState.StartTick through
// 0012fc8c -> 002b9de8; equality between the two is not a protocol invariant.
type WorldSliceTransitionState struct {
	Phase     int8
	Reference WorldLoadReference
	StartTick int32 // Native+10: simulation tick on entry to phase1; retain when acknowledging.
}

func (s WorldSliceTransitionState) write(w *SchemaBitWriter) {
	w.WriteUint(uint64(s.Phase+1), 3)
	s.Reference.write(w)
	w.WriteUint(uint64(uint32(s.StartTick)^0x80000000), 32)
}
func (s WorldSliceTransitionState) Marshal() []byte {
	var w SchemaBitWriter
	s.write(&w)
	return w.Bytes()
}

func ParseWorldSliceTransitionState(body []byte) (WorldSliceTransitionState, error) {
	r := newBubbleReader(body)
	s := WorldSliceTransitionState{Phase: int8(r.u(3)) - 1}
	s.Reference = WorldLoadReference{Unknown00: byte(r.u(8)), Index: int32(r.u(10)) - 1, Hash: uint32(r.u(32))}
	s.StartTick = int32(uint32(r.u(32)) ^ 0x80000000)
	if !r.padding() {
		return WorldSliceTransitionState{}, fmt.Errorf("invalid world load goal")
	}
	return s, nil
}

func ParseMembershipLoadState(body []byte) (MembershipLoadState, error) {
	r := newBubbleReader(body)
	s := MembershipLoadState{Epoch: byte(r.u(8)), Phase: int8(r.u(3)) - 1, Unknown04: int32(uint32(r.u(32)) ^ 0x80000000), GoalPhase: int8(r.u(3)) - 1}
	s.Goal = WorldLoadReference{Unknown00: byte(r.u(8)), Index: int32(r.u(10)) - 1, Hash: uint32(r.u(32))}
	if !r.padding() {
		return MembershipLoadState{}, fmt.Errorf("invalid membership load state")
	}
	return s, nil
}

// MembershipLoadState contains 80800c93 followed by 80800bf9. The second tuple
// produces the activity load event consumed by the world controller.
type MembershipLoadState struct {
	Epoch byte
	Phase int8
	// The server copies publicationClock into this required 80800c93+04 word.
	// Its native recipient and units remain unresolved; it is distinct from
	// the separately sampled native feedback StartTick.
	Unknown04 int32 `json:"Counter"`
	GoalPhase int8
	Goal      WorldLoadReference
}

func (s MembershipLoadState) write(w *SchemaBitWriter) {
	w.WriteUint(uint64(s.Epoch), 8)
	w.WriteUint(uint64(s.Phase+1), 3)
	w.WriteUint(uint64(uint32(s.Unknown04)^0x80000000), 32)
	w.WriteUint(uint64(s.GoalPhase+1), 3)
	s.Goal.write(w)
}
func (s MembershipLoadState) Marshal() []byte {
	var w SchemaBitWriter
	s.write(&w)
	return w.Bytes()
}

func ParseWorldResetState(body []byte) (WorldResetState, error) {
	r := newBubbleReader(body)
	s := WorldResetState{Phase: int8(r.u(3)) - 1, Unknown01: byte(r.u(8)), StartTick: int32(uint32(r.u(32)) ^ 0x80000000)}
	if !r.padding() {
		return WorldResetState{}, fmt.Errorf("invalid world reset state")
	}
	return s, nil
}
