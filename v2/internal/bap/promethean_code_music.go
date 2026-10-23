package bap

import "fmt"

// Source predicates remain client owned. The normal274 policy uses the nearby
// lair/pre-fight choices, one fight arrangement, and the finite defeated branch.
// The named hashes are candidate interpretations, not recovered trigger names.
func prometheanCodeMusic(state map[string]any) ([]storySensorCommand, error) {
	mask, ok := state["musicMask"].(float64)
	if !ok {
		return nil, fmt.Errorf("promethean music lacks a complete allowed word")
	}
	valid := mask == 0
	if state["avInitialized"] == true {
		switch mask {
		case 6:
			valid = state["scene"] == "route-18" && state["rasApproached"] == true
		case 8:
			valid = state["scene"] == "route-17" && state["vaultEntered"] == true ||
				state["scene"] == "bunker" || state["scene"] == "mine" && state["bunkerCleared"] == true
		case 256:
			valid = state["scene"] == "mine" && state["depthsCleared"] == true
		}
	}
	if !valid {
		return nil, fmt.Errorf("promethean music word %v lacks its earned stage", mask)
	}
	command, err := primaryMusicCommand(prometheanCodeAudio, "turing_music", uint32(mask))
	return []storySensorCommand{command}, err
}
