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
	var changes []DeviceChannelTarget
	for channel, target := range targets {
		if target != nil {
			changes = append(changes, DeviceChannelTarget{Channel: channel, Target: *target})
		}
	}
	return s.withDeviceChannelTargets(changes)
}

func (s ObjectInitialState) withDeviceChannelTargets(targets []DeviceChannelTarget) (ObjectInitialState, error) {
	if len(targets) == 0 || len(targets) > 3 {
		return ObjectInitialState{}, fmt.Errorf("invalid object device target count")
	}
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
	immediateRevisions := [3]*int32{&fields.Channel0ImmediateRevision, &fields.Channel1ImmediateRevision, &fields.Channel2ImmediateRevision}
	values := [3]*float32{&fields.Channel0Target, &fields.Channel1Target, &fields.Channel2Target}
	var seen [3]bool
	for _, target := range targets {
		channel := target.Channel
		if channel < 0 || channel >= 3 || seen[channel] || math.IsNaN(float64(target.Target)) || target.Target < 0 || target.Target > 1 {
			return ObjectInitialState{}, fmt.Errorf("invalid or duplicate object device channel")
		}
		seen[channel] = true
		immediate := *immediateRevisions[channel] == *revisions[channel]
		if *revisions[channel] > 0 && *values[channel] == target.Target && immediate == target.Immediate {
			continue
		}
		if *revisions[channel] == math.MaxInt32 {
			return ObjectInitialState{}, fmt.Errorf("invalid device channel %d target or exhausted revision", channel)
		}
		*revisions[channel] = *revisions[channel] + 1
		*values[channel] = target.Target
		if target.Immediate {
			*immediateRevisions[channel] = *revisions[channel]
		}
	}
	if index < 0 {
		s.Arguments = append(s.Arguments, ObjectInitialArgument{Fields: &fields})
	} else {
		s.Arguments[index].Fields = &fields
	}
	return s, nil
}
