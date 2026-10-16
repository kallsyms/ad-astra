package bap

// These are the 29 named arena-control pairs in the authored Tracker catalog.
// Their source bindings are reconstruction policy, not a recovered retail
// writer. The independent fall-pit (284) and transition (285) have no paired
// arena controller and remain under their authored default lifetime.
var echoChamberArenaVolumes = []struct {
	ControllerName string
	VolumeIndex    int16
}{
	{"t_kv_stairs", 286},
	{"t_kv_10", 287},
	{"t_kv_20", 288},
	{"t_kv_30", 289},
	{"t_kv_40", 290},
	{"t_kv_50", 291},
	{"t_kv_60", 292},
	{"t_kv_70", 293},
	{"t_kv_80", 294},
	{"t_kv_90", 295},
	{"t_kv_100", 296},
	{"t_kv_110", 297},
	{"t_kv_120", 298},
	{"t_kv_130", 147},
	{"t_kv_140", 148},
	{"t_kv_150", 149},
	{"t_kv_160", 150},
	{"t_kv_170", 151},
	{"t_kv_180", 152},
	{"t_kv_190", 153},
	{"t_kv_200", 154},
	{"t_kv_210", 155},
	{"t_kv_220", 156},
	{"t_kv_230", 157},
	{"t_kv_240", 158},
	{"t_kv_250", 159},
	{"t_kv_260", 160},
	{"t_kv_270", 161},
	{"t_kv_center", 162},
}

// The opening fight and capacitor must be reachable before the later moving
// walls. Remove the controllable arena primitives through their ordinary typed
// controller path. Reapply the same idempotent removals after scene construction
// and admission; no later phase recreates every sector around a player. A retail
// wall/sector rotation schedule remains a separate, unrecovered policy.
func echoChamberInitialArenaSafety() []storySensorCommand {
	commands := make([]storySensorCommand, 0, len(echoChamberArenaVolumes))
	for _, volume := range echoChamberArenaVolumes {
		commands = append(commands, primarySensorCommand(echoTracker, volume.ControllerName, 30,
			TriggerGroupState{Source: SensorReference{echoTracker, 58, volume.VolumeIndex}, Unknown08: 0}))
	}
	return commands
}
