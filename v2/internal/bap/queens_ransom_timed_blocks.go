package bap

import "fmt"

const queensRansomTimedBlocks uint32 = 0x4c527387

func queensRansomTimedBlockNames() []string {
	var names []string
	for group := 1; group <= 2; group++ {
		for index := 0; index < 5; index++ {
			names = append(names, fmt.Sprintf("timed_blocks_%d[%d].o_block", group, index))
		}
	}
	return names
}

func queensRansomTimedBlockInitial(scene packageSceneDefinition) []namedSensorInitialState {
	if scene.MapBubble != 24 {
		return nil
	}
	var annotations []namedSensorInitialState
	for _, name := range queensRansomTimedBlockNames() {
		annotations = append(annotations, namedSensorInitialState{
			Registry: fmt.Sprintf("%08x", queensRansomTimedBlocks), Name: name, Family: 4,
			State: SensorInitialState{Object: &ObjectInitialState{}},
		})
	}
	return annotations
}

func queensRansomTimedBlockCommands(snapshot map[string]any) []storySensorCommand {
	if snapshot["scene"] != "terminus" || snapshot["completed"] == true ||
		snapshot["lowerCleared"] != true || snapshot["liftActivated"] != true ||
		snapshot["ascended"] != true {
		return nil
	}
	switch snapshot["phase"] {
	case "chasm", "upper-clear", "boss-approach", "servitors", "damage-skolas", "capture":
	default:
		return nil
	}
	var commands []storySensorCommand
	for _, name := range queensRansomTimedBlockNames() {
		// These source placements have no external initialization arguments.
		// Construct their native templates, preserving the authored component
		// relationships. Do not force motion, power, or a server timer cycle.
		// They remain earned after crossing, so a fresh later checkpoint must
		// retain the path instead of reverting these controllers to disabled.
		commands = append(commands, storySensorCommand{
			Role: 1, Registry: queensRansomTimedBlocks, Name: name, Family: 4,
			State: ObjectInitialState{Enabled: true},
		})
	}
	return commands
}
