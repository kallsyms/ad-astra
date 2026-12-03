package bap

// The normal social Temple exposes Tyra and the mausoleum on arrival. The
// installed pair has no interaction component; the separate Isenfyre gate is
// F22:60 and is deliberately outside this policy. These are reconstructed hub
// defaults, not an extracted server script or a quest-completion permission.
//
// Source identities and native motion initialization are independently retained
// in roi-iron-temple-door-source.json. The motion's endpoint polarity and actual
// passage must be checked in native play, separately from delivering authority.
func roiTempleDoorInitialCommands() []storySensorCommand {
	commands := make([]storySensorCommand, 0, 2)
	for _, name := range []string{"d_tomb_door_l", "d_tomb_door_r"} {
		state := DeviceControllerState{}
		state.Channels[deviceControllerMotionChannel] = DeviceControllerChannel{
			Target: 1, Revision: 1,
		}
		commands = append(commands, storySensorCommand{
			Role: 1, Registry: roiTempleTorchRegistry, Name: name, Family: 22, State: state,
		})
	}
	return commands
}
