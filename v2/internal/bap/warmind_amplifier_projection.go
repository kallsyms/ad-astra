package bap

import (
	"context"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	warmindAmplifierCoastTarget        = 45
	warmindAmplifierShipTarget         = 46
	warmindAmplifierCoastToken  uint32 = 0xc9a2ca78
	warmindAmplifierShipToken   uint32 = 0x9742d95d
)

func isWarmindAmplifierCommand(c game.Command) bool {
	return c.Type == "objective.activate" && (c.Objective == "warmind_amplifier_ship" || c.Objective == "warmind_amplifier_coast")
}

// Primary objective/controller changes belong to the scan count; world object
// changes belong to the actual terminal. Retail scanned ship then coast, but
// both authored terminals are available together and the script permits either.
// Schema80802a1b fields5/8: native57291 and57910 encode the completed count
// and a fixed ten-entry waypoint list. The remaining target is a typed family61
// reference, not a guessed player position; both native targets share this XYZ.
func (a *activityInstance) projectWarmindAmplifier(ctx context.Context, c game.Command, state map[string]any) error {
	commands, err := warmindAmplifierCommands(c, state)
	if err != nil {
		return err
	}
	return a.projectStoryCommands(ctx, c.Type+"/"+c.Objective+"/"+c.ID, commands)
}
func warmindAmplifierCommands(c game.Command, state map[string]any) ([]storySensorCommand, error) {
	if !isWarmindAmplifierCommand(c) {
		return nil, fmt.Errorf("not an amplifier command")
	}
	amplifiers, ok := state["amplifiers"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("missing owned amplifier progress")
	}
	ship, _ := amplifiers["amplifier_ship"].(bool)
	coast, _ := amplifiers["amplifier_coast"].(bool)
	if c.Objective == "warmind_amplifier_ship" && !ship || c.Objective == "warmind_amplifier_coast" && !coast {
		return nil, fmt.Errorf("amplifier command lacks owned progress")
	}
	phase := "warmind_amplifier_ship"
	count := int32(1)
	if ship && coast {
		phase = "warmind_amplifier_coast"
		count = 2
	}
	primary, err := storyEffectCommands("objective.activate/" + phase)
	if err != nil {
		return nil, err
	}
	endpoint, err := storyEffectCommands("objective.activate/" + c.Objective)
	if err != nil {
		return nil, err
	}
	var commands []storySensorCommand
	for _, command := range primary {
		if command.Role == 1 {
			commands = append(commands, command)
		}
	}
	for _, command := range endpoint {
		if command.Role != 1 {
			commands = append(commands, command)
		}
	}
	var tokens []uint32
	remaining := -1
	if !ship {
		tokens = append(tokens, warmindAmplifierShipToken)
		remaining = warmindAmplifierShipTarget
	}
	if !coast {
		tokens = append(tokens, warmindAmplifierCoastToken)
		remaining = warmindAmplifierCoastTarget
	}
	for i := range commands {
		command := &commands[i]
		if command.PlayerTokens != nil {
			command.PlayerTokens = &tokens
		}
		if command.Family == 32 {
			command.State = warmindAmplifierProgress(count, remaining)
		}
	}
	return commands, nil
}
func warmindAmplifierProgress(count int32, remaining int) PlayerObjectiveState {
	points := emptyObjectiveWaypoints()
	if remaining >= 0 {
		points[0] = ObjectiveWaypoint{Kind: 9, Source: nullSensorReference(), MapBubble: 11, Position: [3]float32{-353.7460021972656, -114.5578384399414, 0.7857575416564941}, Target: SensorReference{0x79d97fdd, 61, int16(remaining)}}
	}
	return PlayerObjectiveState{OmitPhase: true, Completed: &count, Waypoints: &points}
}
