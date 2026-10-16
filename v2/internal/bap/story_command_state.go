package bap

import "fmt"

// An opt-in guard belongs to one immutable source admission/request. The
// writer checks it under Session.mu; rebasing must retain the original guard.
// Ordinary publications have no guard and retain their existing behavior.
type storyPublicationGuard interface {
	validateStoryPublication(*Session, *selectedAccountCore) error
}

// storySensorCommand names an authored controller. Role identifies its current
// mission service binding; it is not a connection arrival ordinal.
type storySensorCommand struct {
	Role                            int
	Registry                        uint32
	Name                            string
	Family                          int
	State                           missionSensorState
	Restart                         bool
	RetainWorld                     bool // Retain explicitly mission-owned world authority after its whole write succeeds.
	PlayerTokens                    *[]uint32
	ActorArguments                  []ActorRouteArgument  // Merge named expression/scalar inputs into an existing actor.
	DeviceTargets                   []DeviceChannelTarget // Merge targets into family4 or family22 device channels.
	ObjectTimerDeadlineUnixMilli    int64
	ObjectiveTimerDeadlineUnixMilli int64 // Bind a family32 timer to the final publication clock.
	SampleObjectTimer               bool  // Bind the explicit object timer to its final publication tick.
	PublicationGuard                storyPublicationGuard
}

func (command storySensorCommand) sensorKey(catalog string) (StorySensorKey, error) {
	scenes, err := loadPackageScenes()
	if err != nil {
		return StorySensorKey{}, err
	}
	registry := fmt.Sprintf("%08x", command.Registry)
	for _, scene := range scenes[catalog] {
		if def, err := scene.sensorNamed(registry, command.Name, command.Family); err == nil {
			return def.sensorKey()
		}
	}
	return StorySensorKey{}, fmt.Errorf("%s policy sensor is not authored: %s/%s", catalog, registry, command.Name)
}

// LootSensorState is the sixteen-byte native80802317 authority, rooted at
// 01159398. It commands an authored loot controller; it contains no inventory
// item, grant receipt, historical account identity or captured item seed.
type LootSensorState struct {
	Enabled   bool
	Source    SensorReference
	Unknown0C int32
}

func (s LootSensorState) record(reset bool) (initialSensorRecord, error) {
	var w SchemaBitWriter
	w.WriteBit(reset)
	w.WriteBit(true)
	w.WriteBit(s.Enabled)
	if err := s.Source.write(&w); err != nil {
		return initialSensorRecord{}, err
	}
	w.WriteUint(uint64(uint32(s.Unknown0C)^0x80000000), 32)
	return initialSensorRecord{w.Bytes(), w.BitLen()}, nil
}

// primarySensorCommand addresses one authored sensor on the primary (role 1)
// activity stream.
func primarySensorCommand(registry uint32, name string, family int, state missionSensorState) storySensorCommand {
	return storySensorCommand{Role: 1, Registry: registry, Name: name, Family: family, State: state}
}

// binaryDeviceMotionTarget selects the numeric motion target: true means 1,
// false means 0. Physical meaning depends on the authored device; for example,
// the S.A.B.E.R. shore hatch retracts at 0, while many doors open at 1.
func binaryDeviceMotionTarget(targetOne bool) float32 {
	if targetOne {
		return 1
	}
	return 0
}

// deviceControllerMotion sets a Family 22 device controller's motion channel
// on the primary stream to 1 (targetOne) or 0. Polarity is device-specific.
func deviceControllerMotion(registry uint32, name string, targetOne bool) storySensorCommand {
	return storySensorCommand{Role: 1, Registry: registry, Name: name, Family: 22,
		DeviceTargets: []DeviceChannelTarget{{Channel: deviceControllerMotionChannel, Target: binaryDeviceMotionTarget(targetOne)}}}
}

// objectDeviceMotion sets a Family 4 object's device channel on the primary
// stream to 1 (targetOne) or 0. Polarity is device-specific.
func objectDeviceMotion(registry uint32, name string, targetOne bool) storySensorCommand {
	return storySensorCommand{Role: 1, Registry: registry, Name: name, Family: 4,
		DeviceTargets: []DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: binaryDeviceMotionTarget(targetOne)}}}
}
