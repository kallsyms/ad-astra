package bap

import (
	"fmt"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Dread Patrol's non-null completion sequences carry the authored response to
// each planted beacon and completed patrol task. Starting an objective alone
// does not earn one. The beacon1/2 incoming resources are null placeholders;
// neither they nor the generic patrol music/event producers are started here.
func dreadPatrolPresentation(command game.Command, state map[string]any) ([]storySensorCommand, bool, error) {
	if command.Type == "encounter.activate" && command.Objective == "scout-survey" {
		// Source8127ccaa owns the entered sound and its sustained layer. Its
		// native F58:76 prerequisite gates start; the accepted F28 observation
		// supplies the reconstructed start/release boundary. Same markers keep
		// playback age, including during a cancellable wipe or observer reset.
		const name = "plant0sight_breach_phase.patrol_sighting0._seq_enter_ping"
		beacons, _ := state["beacons"].([]any)
		if state["scoutSurveyActive"] == true && state["phase"] == "scout" && len(beacons) == 3 && beacons[0] == true &&
			state["scoutComplete"] != true && state["completed"] != true {
			return []storySensorCommand{primarySequenceCommand(dreadPatrolMission, name, 0)}, true, nil
		}
		return []storySensorCommand{stopSequenceCommand(dreadPatrolMission, name)}, true, nil
	}
	if command.Type != "encounter.activate" || !strings.HasPrefix(command.Objective, "presentation/") {
		return nil, false, nil
	}
	name, earned := "", false
	switch command.Objective {
	case "presentation/arrival":
		name = "plant0sight_breach_phase.plant_beacon0._incoming_sequence"
		earned = state["scene"] == "hull" && state["presentationArrivalPending"] == false && state["musicIntroActive"] == true && state["completed"] != true
	case "presentation/beacon-0", "presentation/beacon-1", "presentation/beacon-2":
		beacon := int(command.Objective[len(command.Objective)-1] - '0')
		beacons, _ := state["beacons"].([]any)
		earned = len(beacons) == 3 && beacons[beacon] == true
		switch beacon {
		case 0:
			name = "plant0sight_breach_phase.plant_beacon0._completion_sequence"
		case 1:
			name = "plant1_wall_phase.plant_beacon1._completion_sequence"
		case 2:
			name = "plant2_core_phase.plant_beacon2._completion_sequence"
		}
	case "presentation/scout-complete":
		name, earned = "plant0sight_breach_phase._sequence_sighting_outro", state["scoutComplete"] == true
	case "presentation/race-complete":
		name, earned = "race_wall_phase._sequence_race_outro", state["raceComplete"] == true
	case "presentation/hunt-complete":
		group, _ := state["huntGroup"].(float64)
		name, earned = "_outro", state["completed"] == true && group == 3
	}
	if name == "" || !earned {
		return nil, true, fmt.Errorf("dread patrol presentation %q lacks its earned event", command.Objective)
	}
	return []storySensorCommand{primarySequenceCommand(dreadPatrolMission, name, 0)}, true, nil
}
