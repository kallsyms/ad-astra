package bap

import (
	"fmt"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var aKellRisingMusicNames = [...]string{"music_cue1", "music_cue2", "music_cue3"}

// Source-owned volume predicates choose between these allowed rows. Cue2's
// exact null leaf remains meaningful State policy; masks are not wave ordinals.
// Cue3's unmapped bit8 and the separate unresolved outro are not synthesized.
func aKellRisingMusicCommands(command game.Command, state map[string]any) ([]storySensorCommand, bool, error) {
	if command.Type != "encounter.activate" || !strings.HasPrefix(command.Objective, "music/") {
		return nil, false, nil
	}
	mode := strings.TrimPrefix(command.Objective, "music/")
	for index, owner := range []string{"coves", "deck", "den"} {
		if mode == owner+"-stop" {
			// This invokes the authored secondary Switch/45s Stop, not a
			// server timer or an invented ending bit.
			return []storySensorCommand{stopSequenceCommand(aKellRisingMission, aKellRisingMusicNames[index])}, true, nil
		}
	}
	index, mask, earned := -1, uint32(0), false
	switch mode {
	case "coves":
		index, mask, earned = 0, 3, state["musicCovesEarned"] == true && state["walkerDestroyed"] != true
	case "deck":
		index, mask, earned = 1, 1, state["walkerDestroyed"] == true
	case "den", "den-defense":
		index, mask, earned = 2, 3, state["summitCleared"] == true
		if mode == "den-defense" {
			mask, earned = 7, earned && state["captainsCleared"] == true
		}
	}
	if !earned || index < 0 || state["musicMode"] != mode || state["completed"] == true || state["interrupted"] == true {
		return nil, true, fmt.Errorf("unearned A Kell Rising music %q", mode)
	}
	return []storySensorCommand{primarySequenceCommand(aKellRisingMission, aKellRisingMusicNames[index], 0, mask)}, true, nil
}
