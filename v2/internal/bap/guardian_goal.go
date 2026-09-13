package bap

// The load goal is the final optional field in client authority (80800c56).
// Its 32-bit value varies with the run. Membership must echo that value, rather
// than retaining the hardware capture's value of 984. Its time/id semantics
// remain unresolved; no wall-clock conversion is applied.
type guardianLoadGoal struct {
	State int8
	Kind  uint8
	Index int32
	Hash  uint32
	Value uint32
}

func decodeGuardianLoadGoal(data []byte) (guardianLoadGoal, bool) {
	r := newBubbleReader(data)
	if !r.bit() {
		return guardianLoadGoal{}, false
	}
	r.absent() // Identity is not part of a load-goal update.
	if r.bit() {
		for range 2 {
			if !r.bit() {
				continue
			}
			r.u(10)
			r.u(32)
			r.u(32)
			r.u(2)
			r.u(2)
			r.absent() // Extended reference field 5 remains unsupported.
			if r.bit() {
				r.u(8)
				r.u(2)
				count := r.u(8)
				if count > 128 {
					return guardianLoadGoal{}, false
				}
				for range count {
					r.u(8)
				}
				r.u(64)
			}
		}
		for _, width := range []int{8, 8, 3} {
			if r.bit() {
				r.u(width)
			}
		}
	}
	r.absent() // Optional field 2.
	if !r.bit() {
		return guardianLoadGoal{}, false
	}
	g := guardianLoadGoal{State: int8(r.u(3)) - 1, Kind: uint8(r.u(8)), Index: int32(r.u(10)) - 1, Hash: uint32(r.u(32)), Value: uint32(r.u(32))}
	return g, r.padding() && g.State >= -1 && g.State <= 4 && g.Kind == 2 && g.Index == 112 && g.Hash == 0xeaec2335
}

func rewriteGuardianGoalValue(body []byte, value uint32) []byte {
	out := append([]byte(nil), body...)
	for bit := 0; bit+82 <= len(out)*8; bit++ {
		if readMSBUintBits(out, bit, 8) != 2 || readMSBUintBits(out, bit+8, 10) != 113 || readMSBUintBits(out, bit+18, 32) != 0xeaec2335 || readMSBUintBits(out, bit+50, 32) != 0x800003d8 {
			continue
		}
		writeMSBUintBits(out, bit+50, 32, uint64(value))
		bit += 81
	}
	return out
}

func (s *Session) rewriteGuardianGoals(responses []SelectedAccountResponse) []SelectedAccountResponse {
	s.mu.Lock()
	goal := s.guardianLoadGoal
	s.mu.Unlock()
	if goal == nil {
		return responses
	}
	out := append([]SelectedAccountResponse(nil), responses...)
	for i := range out {
		if out[i].RowKind == SAReplicateMembership {
			out[i].Body = rewriteGuardianGoalValue(out[i].Body, goal.Value)
		}
	}
	return out
}
