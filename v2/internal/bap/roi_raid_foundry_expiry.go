package bap

const roiRaidFoundryExpiryFlag = uint32(0xe2fbb5ec)

// The installed15-second countdown attaches charge_buff_flag e2fbb5ec.
// Source holder77 selects the actual charge_detonation prefab, whose kind24
// action applies authored damage to its context owner. The original script's
// filter assignment is unavailable: matching that flag in filter88 is explicit
// reconstructed policy, kept separate from the source-backed native assets.
// This publishes native behavior; no server timer kills or reports a player.
func roiRaidFoundryExpiryCommands(enabled bool) []storySensorCommand {
	var predicates []ObjectFilterPredicate
	filter := nullSensorReference()
	if enabled {
		predicates = []ObjectFilterPredicate{PlayerEffectFilterPredicate{
			Operation: ObjectFilterInclude, Identifier: roiRaidFoundryExpiryFlag,
		}}
		filter = SensorReference{roiRaidFoundryRegistry, 33, 88}
	}
	return []storySensorCommand{
		primarySensorCommand(roiRaidFoundryRegistry, "of_charge_detonation", 33, ObjectFilterState{Predicates: predicates}),
		primarySensorCommand(roiRaidFoundryRegistry, "ho_charge_detonation", 24, HolderSensorState{Filter: filter}),
	}
}
