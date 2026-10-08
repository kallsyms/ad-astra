package bap

// SquadSenseState describes the understood portions of family 1 (80800357).
// Scalar pointers and a nil counter slice distinguish omitted delta fields
// from explicit zero. AlertState is the native enum, after removing wire bias.
type SquadSenseState struct {
	Generation                  *uint32
	ReferenceMatchedMemberCount *uint32
	AlertState                  int8
	ConsumedByTemplate          []int32
}

// SquadState exposes native squad feedback. ConsumedByTemplate counts depleted
// spawn quota, including retired actors and unsuccessful spawn results; it is
// not a kill/reward counter. Native 0020c218 subtracts it and attached actors
// from each demanded template count before requesting additional spawns.
// ReferenceMatchedMemberCount applies the native actor/reference predicate
// 0021c20c; it is not the total living population.
// AlertState comes from aggregated actor alert levels, not population lifecycle.
func (r StorySenseRecord) SquadState() (SquadSenseState, bool) {
	state := SquadSenseState{AlertState: -1}
	if r.Sensor.Variant != 1 {
		return state, false
	}
	if value, present := r.NativeFields[0]; present {
		generation := uint32(value)
		state.Generation = &generation
	}
	if value, present := r.NativeFields[3]; present {
		count := uint32(value)
		state.ReferenceMatchedMemberCount = &count
	}
	if value, present := r.NativeFields[7]; present {
		if value > 4 {
			return SquadSenseState{}, false
		}
		state.AlertState = int8(value) - 1
	}
	if field, present := r.SchemaFields[10]; present {
		count, present := field.Children[0]
		if !present || count.Value > 8 {
			return SquadSenseState{}, false
		}
		state.ConsumedByTemplate = make([]int32, int(count.Value))
		for i := range state.ConsumedByTemplate {
			value, present := field.Children[1].Children[i]
			if !present || value.Value > 0xffffffff {
				return SquadSenseState{}, false
			}
			state.ConsumedByTemplate[i] = int32(uint32(value.Value) ^ 0x80000000)
			if state.ConsumedByTemplate[i] < 0 {
				return SquadSenseState{}, false
			}
		}
	}
	return state, true
}
