package bap

// These are complete allowed-choice masks, not state numbers. The source
// contains six choices; native eligibility still evaluates their local volumes.
// Capture17713/18653/18717/19920 retains one StartTick through7/15/31/63.
func lastArrayMusicMask(state map[string]any) uint32 {
	switch state["phase"] {
	case "station", "terminal":
		return 7
	case "defense":
		if wave, _ := state["wave"].(float64); wave > 0 {
			return 31
		}
		return 15
	case "finish", "mission_complete", "postgame":
		return 63
	default:
		return 0
	}
}

func lastArrayMusicCommands(state map[string]any, stop bool) []storySensorCommand {
	if state["arrayMusicEarned"] != true {
		return nil
	}
	marker := uint8(0)
	if stop || state["defenseComplete"] == true || state["completed"] == true {
		marker = SequenceStoppedMarker
	}
	return []storySensorCommand{primarySequenceCommand(lastArrayPresentation, "seq_m_cue1", marker, lastArrayMusicMask(state))}
}
