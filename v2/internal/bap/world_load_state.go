package bap

import "fmt"

// WorldAuthorityExtra is 80800c21. Unknown01 is an operation-owned byte, not
// an array count or sequence: repeated checkpoint operations use 0..255.
// Counter is the native signed field at +04; its clock/id intent is unresolved.
type WorldAuthorityExtra struct {
	Phase     int8
	Unknown01 byte
	Counter   int32
}

func (s WorldAuthorityExtra) write(w *SchemaBitWriter) {
	w.WriteUint(uint64(s.Phase+1), 3)
	w.WriteUint(uint64(s.Unknown01), 8)
	w.WriteUint(uint64(uint32(s.Counter)^0x80000000), 32)
}
func (s WorldAuthorityExtra) Marshal() []byte {
	var w SchemaBitWriter
	s.write(&w)
	return w.Bytes()
}

// WorldLoadReference is 80800e0a. Index is a ten-bit biased slice ordinal.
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

// WorldAuthorityGoal is 80800d9e. Its counter must follow the current client
// operation; replaying another run's value leaves the goal unacknowledged.
type WorldAuthorityGoal struct {
	Phase     int8
	Reference WorldLoadReference
	Counter   int32
}

func (s WorldAuthorityGoal) write(w *SchemaBitWriter) {
	w.WriteUint(uint64(s.Phase+1), 3)
	s.Reference.write(w)
	w.WriteUint(uint64(uint32(s.Counter)^0x80000000), 32)
}
func (s WorldAuthorityGoal) Marshal() []byte {
	var w SchemaBitWriter
	s.write(&w)
	return w.Bytes()
}

func ParseWorldAuthorityGoal(body []byte) (WorldAuthorityGoal, error) {
	r := newBubbleReader(body)
	s := WorldAuthorityGoal{Phase: int8(r.u(3)) - 1}
	s.Reference = WorldLoadReference{Unknown00: byte(r.u(8)), Index: int32(r.u(10)) - 1, Hash: uint32(r.u(32))}
	s.Counter = int32(uint32(r.u(32)) ^ 0x80000000)
	if !r.padding() {
		return WorldAuthorityGoal{}, fmt.Errorf("invalid world load goal")
	}
	return s, nil
}

func ParseMembershipLoadState(body []byte) (MembershipLoadState, error) {
	r := newBubbleReader(body)
	s := MembershipLoadState{Epoch: byte(r.u(8)), Phase: int8(r.u(3)) - 1, Counter: int32(uint32(r.u(32)) ^ 0x80000000), GoalPhase: int8(r.u(3)) - 1}
	s.Goal = WorldLoadReference{Unknown00: byte(r.u(8)), Index: int32(r.u(10)) - 1, Hash: uint32(r.u(32))}
	if !r.padding() {
		return MembershipLoadState{}, fmt.Errorf("invalid membership load state")
	}
	return s, nil
}

// MembershipLoadState contains 80800c93 followed by 80800bf9. The second tuple
// produces the activity load event consumed by the world controller.
type MembershipLoadState struct {
	Epoch     byte
	Phase     int8
	Counter   int32
	GoalPhase int8
	Goal      WorldLoadReference
}

func (s MembershipLoadState) write(w *SchemaBitWriter) {
	w.WriteUint(uint64(s.Epoch), 8)
	w.WriteUint(uint64(s.Phase+1), 3)
	w.WriteUint(uint64(uint32(s.Counter)^0x80000000), 32)
	w.WriteUint(uint64(s.GoalPhase+1), 3)
	s.Goal.write(w)
}
func (s MembershipLoadState) Marshal() []byte {
	var w SchemaBitWriter
	s.write(&w)
	return w.Bytes()
}
