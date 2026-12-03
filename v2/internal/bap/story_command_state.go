package bap

import (
	"fmt"
	"reflect"
)

// An opt-in guard belongs to one immutable source admission/request. The
// writer checks it under Session.mu; rebasing must retain the original guard.
// Ordinary publications have no guard and retain their existing behavior.
type storyPublicationGuard interface {
	validateStoryPublication(*Session, *selectedAccountCore) error
}

// storySensorCommand names an authored controller. Role identifies its current
// mission service binding; it is not a connection arrival ordinal.
type storySensorCommand struct {
	Role      int
	Registry  uint32
	Name      string
	Family    int
	State     missionSensorState
	Restart   bool
	Cinematic cinematicCommandIntent // Explicit F6 start/stop/clear policy; zero preserves raw wire values.
	// ResumeAllocation retains an existing owned F1/F2 allocation, or creates
	// a generation when absent (or a new enabled actor after disable). Explicit
	// resets use Restart instead.
	ResumeAllocation                bool
	RetainWorld                     bool // Retain explicitly mission-owned world authority after its whole write succeeds.
	PlayerTokens                    *[]uint32
	ActorArguments                  []ActorRouteArgument  // Merge named expression/scalar inputs into an existing actor.
	DeviceTargets                   []DeviceChannelTarget // Merge targets into family4 or family22 device channels.
	ObjectTimerDeadlineUnixMilli    int64
	ObjectiveTimerDeadlineUnixMilli int64 // Bind a family32 timer to the final publication clock.
	SampleObjectTimer               bool  // Bind the explicit object timer to its final publication tick.
	PublicationGuard                storyPublicationGuard
	// PreservePlayerReference publishes a specifically named roster member
	// instead of translating players[0] to this facade's local player slot.
	// Only a guarded ordinary typed F12 write may opt in.
	PreservePlayerReference bool
}

func (command storySensorCommand) validatePlayerReferencePreservation() error {
	if !command.PreservePlayerReference {
		return nil
	}
	player, typed := command.State.(missionPlayerState)
	if command.Role != 1 || command.Family != 12 || !typed || player.CharacterKey == 0 ||
		command.PublicationGuard == nil || command.Restart || command.ResumeAllocation || command.RetainWorld ||
		command.PlayerTokens != nil || command.ActorArguments != nil || command.DeviceTargets != nil ||
		command.Cinematic != cinematicUnchanged || command.SampleObjectTimer ||
		command.ObjectTimerDeadlineUnixMilli != 0 || command.ObjectiveTimerDeadlineUnixMilli != 0 {
		return fmt.Errorf("explicit player reference requires an exclusive guarded primary F12 state")
	}
	return nil
}

func (command storySensorCommand) resumeAllocationRestart(published missionSensorState) (bool, error) {
	if command.Role != 1 || command.Restart || command.RetainWorld || command.PlayerTokens != nil ||
		command.ActorArguments != nil || command.DeviceTargets != nil || command.SampleObjectTimer ||
		command.ObjectTimerDeadlineUnixMilli != 0 || command.ObjectiveTimerDeadlineUnixMilli != 0 ||
		command.Cinematic != cinematicUnchanged || command.PreservePlayerReference {
		return false, fmt.Errorf("allocation resume requires exclusive primary F1/F2 state")
	}
	switch next := command.State.(type) {
	case SquadSensorState:
		if command.Family != 1 {
			return false, fmt.Errorf("squad allocation resume requires family1")
		}
		if next.Generation != nil || next.SpawnSeed != nil {
			return false, fmt.Errorf("allocation resume cannot override squad generation or seed")
		}
		// A zero-demand parent can still own a separately enabled fixed actor.
		// The mission excludes cleared/retirement commands from this policy.
		previous, exists := published.(SquadSensorState)
		return !exists || previous.Generation == nil || *previous.Generation == 0, nil
	case ActorSensorState:
		if command.Family != 2 || !next.Enabled {
			return false, fmt.Errorf("actor allocation resume requires enabled family2")
		}
		if next.Generation != nil {
			return false, fmt.Errorf("allocation resume cannot override actor generation")
		}
		previous, exists := published.(ActorSensorState)
		return !exists || !previous.Enabled || previous.Generation == nil || *previous.Generation == 0, nil
	default:
		return false, fmt.Errorf("allocation resume requires squad or actor authority")
	}
}

// A restored, published actor must not replay its initial command vector just
// because another effect reconstructs the allocation. Ordinary explicit command
// updates still advance their revision. Sparse vectors remain updates: absent
// slots are not proof that a complete retained vector is identical.
func (command storySensorCommand) retainResumedActorCommands(published missionSensorState) storySensorCommand {
	if !command.ResumeAllocation || command.Restart {
		return command
	}
	next, ok := command.State.(ActorSensorState)
	previous, exists := published.(ActorSensorState)
	if !ok || !exists || !previous.Enabled || previous.Generation == nil || *previous.Generation == 0 ||
		next.Commands == nil || previous.Commands == nil || next.Commands.StartingCursor != previous.Commands.StartingCursor ||
		len(next.Commands.Entries) != len(previous.Commands.Entries) {
		return command
	}
	for index, entry := range next.Commands.Entries {
		if entry == nil || previous.Commands.Entries[index] == nil {
			return command
		}
	}
	if reflect.DeepEqual(next.Commands.Entries, previous.Commands.Entries) {
		next.Commands = nil
		command.State = next
	}
	return command
}

func (command storySensorCommand) sensorKey(catalog string) (StorySensorKey, error) {
	if err := command.validatePlayerReferencePreservation(); err != nil {
		return StorySensorKey{}, err
	}
	if command.Cinematic != cinematicUnchanged && command.Family != 6 {
		return StorySensorKey{}, fmt.Errorf("cinematic intent requires family6")
	}
	scenes, err := loadPackageSceneCatalog(catalog)
	if err != nil {
		return StorySensorKey{}, err
	}
	registry := fmt.Sprintf("%08x", command.Registry)
	for _, scene := range scenes {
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
	Enabled bool
	// Source optionally supplies the recipient filter evaluated by native
	// 00c8c340 against the current player guardian. The separate authored
	// victim/map filter governs eligible hits. Current producers and examined
	// retail F35 records use null; nonnull bindings and effects are unqualified.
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
