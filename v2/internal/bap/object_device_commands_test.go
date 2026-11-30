package bap

import (
	"math"
	"testing"
)

func TestDeviceReversalPreservesOtherArgumentsAndNativeRevisions(t *testing.T) {
	t.Parallel()
	original := ObjectInitialState{Generation: 4, Enabled: true, Arguments: []ObjectInitialArgument{
		{Filter: &ObjectFilterArgument{Field0: 1}},
		{Fields: &ObjectArgumentFields{Channel0Revision: 3, Channel0Target: 1, Channel2Revision: 8, Channel2Target: 1}},
	}}
	closed, err := original.withDeviceTargets([3]*float32{nil, nil, resourcePointer(float32(0))})
	if err != nil {
		t.Fatal(err)
	}
	reopened, err := closed.withDeviceTargets([3]*float32{nil, nil, resourcePointer(float32(1))})
	if err != nil {
		t.Fatal(err)
	}
	if original.Arguments[1].Fields.Channel2Revision != 8 || closed.Arguments[1].Fields.Channel2Target != 0 {
		t.Fatal("preparing a command mutated an earlier publication")
	}
	fields := reopened.Arguments[1].Fields
	if fields.Channel2Revision != 10 || fields.Channel2Target != 1 || fields.Channel2ImmediateRevision != 0 ||
		fields.Channel0Revision != 3 || fields.Channel0Target != 1 || reopened.Generation != 4 || reopened.Arguments[0].Filter.Field0 != 1 {
		t.Fatalf("reversal lost authority or bypassed native interpolation: %+v", reopened)
	}
	if _, err := reopened.record(false); err != nil {
		t.Fatal(err)
	}
	repeated, err := reopened.withDeviceTargets([3]*float32{nil, nil, resourcePointer(float32(1))})
	if err != nil || *repeated.Arguments[1].Fields != *reopened.Arguments[1].Fields {
		t.Fatal("retry restarted an already requested device target", err)
	}
	fields.Channel2Revision = math.MaxInt32
	if _, err := reopened.withDeviceTargets([3]*float32{nil, nil, resourcePointer(float32(0))}); err == nil {
		t.Fatal("revision wrap would make the native consumer ignore the command")
	}
}

func TestObjectDeviceTargetCannotAllocateOrResurrectObject(t *testing.T) {
	t.Parallel()
	core := selectedAccountCore{}
	key := StorySensorKey{1, 4, 2}
	changes := []DeviceChannelTarget{{Channel: 2, Target: 1}}
	if _, err := core.deviceTargetState(key, changes); err == nil {
		t.Fatal("device target implicitly allocated an object")
	}
	if _, _, err := core.applyMissionSensorCommand(key, ObjectInitialState{Enabled: false}, false, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := core.deviceTargetState(key, changes); err == nil {
		t.Fatal("device target resurrected disabled object")
	}
}
