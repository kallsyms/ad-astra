package bap

import (
	"fmt"
	"math"
	"slices"
)

// withDeviceTargets preserves the object and unrelated arguments while issuing
// new interpolated targets. Native005bbea4 ignores a target whose revision is
// not strictly newer, including a repeated open after a close.
func (s ObjectInitialState) withDeviceTargets(targets [3]*float32) (ObjectInitialState, error) {
	s.Arguments = slices.Clone(s.Arguments)
	index := -1
	var fields ObjectArgumentFields
	for i, argument := range s.Arguments {
		if argument.Fields == nil {
			continue
		}
		if index >= 0 {
			return ObjectInitialState{}, fmt.Errorf("object has multiple device arguments")
		}
		index, fields = i, *argument.Fields
	}
	revisions := [3]*int32{&fields.Channel0Revision, &fields.Channel1Revision, &fields.Channel2Revision}
	values := [3]*float32{&fields.Channel0Target, &fields.Channel1Target, &fields.Channel2Target}
	for channel, target := range targets {
		if target == nil {
			continue
		}
		if math.IsNaN(float64(*target)) || *target < 0 || *target > 1 || *revisions[channel] == math.MaxInt32 {
			return ObjectInitialState{}, fmt.Errorf("invalid device channel %d target or exhausted revision", channel)
		}
		*revisions[channel] = *revisions[channel] + 1
		*values[channel] = *target
	}
	if index < 0 {
		s.Arguments = append(s.Arguments, ObjectInitialArgument{Fields: &fields})
	} else {
		s.Arguments[index].Fields = &fields
	}
	return s, nil
}
