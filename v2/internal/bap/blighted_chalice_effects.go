package bap

import (
	"fmt"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const blightedChaliceMusicRegistry uint32 = 0x0234f6c3

func blightedChaliceEffects(command game.Command, snapshot map[string]any) ([]storySensorCommand, error) {
	if command.Type == "encounter.activate" {
		var mask uint32
		music := true
		switch command.Objective {
		case "chalice-music-0":
			mask = 0
		case "chalice-music-2":
			mask = 2
		case "chalice-music-8":
			mask = 8
		case "chalice-music-16":
			mask = 16
		case "chalice-music-32":
			mask = 32
		default:
			music = false
		}
		if music {
			// Earlier unprepared intents may drain against a later snapshot.
			// A pending modern proposal retains the published native handle;
			// cancellation derives the earned selection again in the script.
			if _, pending := snapshot["checkpointTarget"].(map[string]any); snapshot["interrupted"] == true && pending {
				return nil, nil
			}
			command, err := primaryMusicCommand(blightedChaliceMusicRegistry, "music", mask)
			if err != nil {
				return nil, err
			}
			return []storySensorCommand{command}, nil
		}
	}
	if commands, handled, err := ordinaryStrikePresentationCommands("blighted-chalice", command.Type+"/"+command.Objective); handled {
		return commands, err
	}
	if command.Type == "objective.activate" {
		return blightedChaliceObjectiveState(command.Objective, snapshot)
	}
	if command.Type != "encounter.activate" {
		return nil, fmt.Errorf("unsupported Blighted Chalice effect %s/%s", command.Type, command.Objective)
	}
	if encounter, ok := blightedChaliceEncounters[command.Objective]; ok {
		commands, err := missionEncounterCommands("blighted-chalice", encounter, false)
		if err != nil {
			return nil, err
		}
		if command.Objective == "chalice-introduction" && snapshot["introRetreated"] != true {
			// This is the opening scene's summon. A frozen publication retry
			// retains its command; later retreat only disables that lifetime.
			boss, err := blightedChaliceBossPopulation(true, true)
			if err != nil {
				return nil, err
			}
			commands = append(commands, boss...)
		}
		if command.Objective == "chalice-wisdom" {
			commands = append(commands, deviceControllerMotion(blightedChaliceWisdom, "d_reactor_door", true))
		}
		return commands, nil
	}
	switch command.Objective {
	case "chalice-introduction-retreat":
		return []storySensorCommand{{Role: 1, Registry: blightedChalicePits, Name: "sq_boss__knight", Family: 2, State: ActorSensorState{Enabled: false}}}, nil
	case "chalice-husk-1", "chalice-husk-2", "chalice-husk-3":
		lock := int(command.Objective[len(command.Objective)-1] - '1')
		return []storySensorCommand{blightedChaliceObject(blightedChalicePits, fmt.Sprintf("lock[%d].key_object", lock), true, true)}, nil
	case "chalice-unlock-1", "chalice-unlock-2", "chalice-unlock-3":
		lock := int(command.Objective[len(command.Objective)-1] - '1')
		prefix := fmt.Sprintf("lock[%d].", lock)
		retireKey := blightedChaliceObject(blightedChalicePits, prefix+"key_object", false, true)
		retireKey.Restart = true
		return []storySensorCommand{
			retireKey,
			blightedChaliceObject(blightedChalicePits, prefix+"interact_object", false, false),
			deviceControllerMotion(blightedChalicePits, prefix+"lock_device", true),
		}, nil
	case "chalice-pits-open":
		return []storySensorCommand{deviceControllerMotion(blightedChalicePits, "d_inner_door", true), deviceControllerMotion(blightedChalicePits, "d_outer_door", true)}, nil
	case "chalice-shrine-approach":
		commands := blightedChaliceBlightCommands(blightedChaliceBlights[0], true)
		for _, blight := range blightedChaliceBlights[4:] {
			commands = append(commands, blightedChaliceBlightCommands(blight, true)...)
		}
		commands = append(commands, blightedChalicePassageCommands(snapshot, true)...)
		commands = append(commands, blightedChaliceRegenerationCommand(true))
		return append(commands, deviceControllerMotion(blightedChaliceShrine, "d_darkness_door", false)), nil
	case "chalice-shrine-clear":
		commands := blightedChaliceBlightCommands(blightedChaliceBlights[0], false)
		return append(commands, deviceControllerMotion(blightedChaliceShrine, "d_darkness_door", true)), nil
	case "chalice-malok":
		// Only the earned worshipers-clear transition emits this summon.
		// Attack-phase updates below continue the existing actor generation.
		return blightedChaliceBossPopulation(false, true)
	case "chalice-malok-phase-1", "chalice-malok-phase-2":
		phase := malokAttackPhase(command.Objective[len(command.Objective)-1] - '0')
		state, err := blightedChaliceBossPhase(phase)
		if err != nil {
			return nil, err
		}
		return []storySensorCommand{state}, nil
	case "chalice-blights-refresh":
		var commands []storySensorCommand
		phase, _ := snapshot["malokPhase"].(float64)
		for _, encounter := range blightedChaliceMiasmaEncounters(malokAttackPhase(phase)) {
			batch, err := missionEncounterCommands("blighted-chalice", encounter, false)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
		for _, blight := range blightedChaliceBlights[1:] {
			commands = append(commands, blightedChaliceBlightCommands(blight, false)...)
			commands = append(commands, blightedChaliceBlightCommands(blight, true)...)
		}
		commands = append(commands, blightedChalicePassageCommands(snapshot, true)...)
		return commands, nil
	case "chalice-blight-left-clear", "chalice-blight-center-clear", "chalice-blight-right-clear",
		"chalice-blight-door-clear", "chalice-blight-reactor-clear", "chalice-blight-reactor-tunnel-clear", "chalice-blight-outer-tunnel-clear":
		id := strings.TrimSuffix(strings.TrimPrefix(command.Objective, "chalice-"), "-clear")
		for _, blight := range blightedChaliceBlights {
			if blight.ID == id {
				commands := blightedChaliceBlightCommands(blight, false)
				if id == "blight-door" || id == "blight-reactor" || id == "blight-reactor-tunnel" || id == "blight-outer-tunnel" {
					commands = append(commands, blightedChalicePassageCommands(snapshot, true)...)
				}
				return commands, nil
			}
		}
	case "chalice-finished":
		commands := []storySensorCommand{{Role: 1, Registry: blightedChaliceShrine, Name: "sq_kingpin_boss__knight", Family: 2, State: ActorSensorState{Enabled: false}}}
		for _, encounter := range blightedChaliceMiasmaEncounters(malokFinalPhase) {
			retired, err := missionEncounterCommands("blighted-chalice", encounter, true)
			if err != nil {
				return nil, err
			}
			commands = append(commands, retired...)
		}
		for _, blight := range blightedChaliceBlights {
			commands = append(commands, blightedChaliceBlightCommands(blight, false)...)
		}
		commands = append(commands, blightedChalicePassageCommands(nil, false)...)
		commands = append(commands, blightedChaliceRegenerationCommand(false))
		return commands, nil
	}
	return nil, fmt.Errorf("unknown Blighted Chalice encounter %q", command.Objective)
}
