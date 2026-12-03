package bap

import (
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// This is the installed initial engine allocation. Motion retains its authored
// default; the unrecovered turret/core and route consumers are not replaced by
// a numeric motion target or a whole-object death observation.
func roiRaidSiegeOpeningCommands(state map[string]any) ([]storySensorCommand, error) {
	siege, _ := state["siege"].(map[string]any)
	if state["phase"] != "horizon" || siege["stage"] != "turrets" ||
		state["interrupted"] == true || state["completed"] == true {
		return nil, fmt.Errorf("siege opening requires its current initial combat stage")
	}
	command := primarySensorCommand(roiRaidSiegeRegistry, "o_war_rig", 4,
		ObjectInitialState{Enabled: true, Arguments: []ObjectInitialArgument{{ReportBoundEntity: true}}})
	command.Restart = true
	return []storySensorCommand{command}, nil
}

// The repaired rig still requires the actual authored exit crossing. Arming
// this trigger after objective.complete would be circular: that objective is
// completed only by the corresponding genuine native departed observation.
// This projection supplies neither the crossing nor engine motion.
func roiRaidSiegeOperationalCommands(command game.Command, state map[string]any) ([]storySensorCommand, bool, error) {
	if command.Type != "encounter.activate" || command.Objective != "siege-operational" {
		return nil, false, nil
	}
	siege, _ := state["siege"].(map[string]any)
	installed, valid := siege["installed"].([]any)
	if state["phase"] != "horizon" || state["interrupted"] == true || state["completed"] == true ||
		siege["stage"] != "operational" || siege["meksisDead"] != true || !valid || len(installed) != 3 ||
		installed[0] != true || installed[1] != true || installed[2] != true {
		return nil, true, fmt.Errorf("siege exit requires its earned repaired rig")
	}
	key, _ := roiRaidPhaseExitTrigger("horizon")
	return []storySensorCommand{primarySensorCommand(key.Key, roiRaidTriggerNames[key], key.Variant,
		TriggerInitialState{Enabled: true})}, true, nil
}
