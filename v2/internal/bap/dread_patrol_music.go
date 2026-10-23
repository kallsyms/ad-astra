package bap

import (
	"fmt"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var dreadPatrolMusicNames = [...]string{
	"music",
	"race_wall_phase.quest_deadflower_race.music",
	"takenhunt_shroud_phase.patrol_taken_hunt_shroud.music",
}

// These are three distinct source descriptors. The script publishes an explicit
// release effect before changing owners, giving the next start a later native
// apply boundary. A same-owner mask refresh retains the existing native handle.
func dreadPatrolMusicCommands(command game.Command, state map[string]any) ([]storySensorCommand, bool, error) {
	if command.Type != "encounter.activate" || !strings.HasPrefix(command.Objective, "music/") {
		return nil, false, nil
	}
	if command.Objective == "music/stop" {
		var commands []storySensorCommand
		for _, name := range dreadPatrolMusicNames {
			stop, err := primaryMusicCommand(dreadPatrolMission, name, 0)
			if err != nil {
				return nil, true, err
			}
			commands = append(commands, stop)
		}
		return commands, true, nil
	}
	owner := strings.TrimPrefix(command.Objective, "music/")
	mask, ok := state["musicMask"].(float64)
	beacons, _ := state["beacons"].([]any)
	index, earned := -1, false
	switch owner {
	case "intro":
		index, earned = 0, mask == 1 && state["musicIntroActive"] == true && state["completed"] != true
	case "race":
		index = 1
		earned = len(beacons) == 3 && beacons[1] == true && state["completed"] != true &&
			(mask == 1 && state["raceComplete"] != true || mask == 2 && state["raceComplete"] == true && state["musicRaceEndingEarned"] == true)
	case "hunt":
		index = 2
		earned = len(beacons) == 3 && beacons[2] == true && (state["completed"] != true &&
			(mask == 1 || mask == 2 && state["scene"] == "trench" && state["phase"] == "hunt" && state["musicHuntCombatEarned"] == true) ||
			mask == 4 && state["completed"] == true && state["musicHuntEndingEarned"] == true && state["phase"] != "postgame")
	}
	if !ok || !earned || index < 0 || state["musicOwner"] != owner || state["interrupted"] == true {
		return nil, true, fmt.Errorf("unearned Dread Patrol music %q mask %v", command.Objective, mask)
	}
	start, err := primaryMusicCommand(dreadPatrolMission, dreadPatrolMusicNames[index], uint32(mask))
	return []storySensorCommand{start}, true, err
}
