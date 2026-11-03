package bap

import (
	"fmt"
	"math"
)

// Both routes drive the native device's +0x3f0 motion channel, but their wire
// argument order differs. Object8080279a applies channel2 through005ba408;
// controller80803217 applies channel0 through005bca7c (called by00c8ad34).
// These select physical motion, not its authored open/closed polarity.
const (
	objectDeviceMotionChannel     = 2
	deviceControllerMotionChannel = 0
)

// DeviceControllerState is family22 authority80803217. Unlike a family4
// object's8080279a argument, this controller binds an existing authored device
// and uses16-bit revisions. Native00c8ad34 applies a positive revision only
// when it exceeds the device's corresponding applied counter.
type DeviceControllerState struct {
	Channels [3]DeviceControllerChannel
}

type DeviceControllerChannel struct {
	// On motion channel 0, Target is a normalized position, not an open flag.
	// The SABER hatch visibly supports 0, 0.5 and 1; endpoint polarity is authored.
	// A strictly newer positive Revision applies it. Immediate snaps to that
	// position; false interpolates. See notes/device-motion.md for trial scope.
	Target    float32
	Revision  int16
	Immediate bool
}

// DeviceChannelTarget changes one channel while retaining the others. The
// target polarity belongs to its authored template. Physical motion uses the
// family-specific constants above; other channels retain their native numbering.
type DeviceChannelTarget struct {
	Channel   int
	Target    float32
	Immediate bool
}

func (core *selectedAccountCore) deviceTargetState(key StorySensorKey, targets []DeviceChannelTarget) (missionSensorState, error) {
	if key.Variant == 22 {
		return core.deviceControllerTargetState(key, targets)
	}
	if key.Variant == 4 {
		state, exists := core.MissionAuthority[key].(ObjectInitialState)
		if !exists || !state.Enabled {
			return nil, fmt.Errorf("object device target requires enabled authority")
		}
		return state.withDeviceChannelTargets(targets)
	}
	return nil, fmt.Errorf("target update requires a device or object controller")
}

func (s DeviceControllerState) record(reset bool) (initialSensorRecord, error) {
	var w SchemaBitWriter
	w.WriteBit(reset)
	w.WriteBit(true)
	for index, channel := range s.Channels {
		if math.IsNaN(float64(channel.Target)) || channel.Target < 0 || channel.Target > 1 || channel.Revision < 0 {
			return initialSensorRecord{}, fmt.Errorf("invalid device channel%d target or revision", index)
		}
		w.WriteUint(uint64(math.Float32bits(channel.Target)), 32)
		w.WriteUint(uint64(uint16(channel.Revision)^0x8000), 16)
		w.WriteBit(channel.Immediate)
	}
	w.WriteBit(false) // Native sensed state is owned by the client.
	return initialSensorRecord{w.Bytes(), w.BitLen()}, nil
}

func (core *selectedAccountCore) deviceControllerTargetState(key StorySensorKey, targets []DeviceChannelTarget) (DeviceControllerState, error) {
	if key.Variant != 22 || len(targets) == 0 || len(targets) > 3 {
		return DeviceControllerState{}, fmt.Errorf("invalid device target update")
	}
	state, exists := core.MissionAuthority[key].(DeviceControllerState)
	if core.MissionAuthority[key] != nil && !exists {
		return DeviceControllerState{}, fmt.Errorf("device target update has incompatible authority")
	}
	var seen [3]bool
	for _, target := range targets {
		if target.Channel < 0 || target.Channel >= len(state.Channels) || seen[target.Channel] ||
			math.IsNaN(float64(target.Target)) || target.Target < 0 || target.Target > 1 {
			return DeviceControllerState{}, fmt.Errorf("invalid or duplicate device channel target")
		}
		seen[target.Channel] = true
		channel := &state.Channels[target.Channel]
		if channel.Revision > 0 && channel.Target == target.Target && channel.Immediate == target.Immediate {
			continue // Retries must not restart the device's interpolation.
		}
		if channel.Revision == math.MaxInt16 {
			return DeviceControllerState{}, fmt.Errorf("device channel revision exhausted")
		}
		channel.Target, channel.Immediate = target.Target, target.Immediate
		channel.Revision++
	}
	return state, nil
}
