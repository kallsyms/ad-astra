package bap

import (
	"fmt"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The source row owns descriptor continuity, State and its secondary45s stop.
// Survival16 has positive clip-qualified audio support. Arrival1, stealth4 and
// rescue32 are event/arrangement reconstructions, not recovered native callbacks.
func lastRitesMusic(command game.Command, state map[string]any) ([]storySensorCommand, bool, error) {
	if command.Type != "encounter.activate" || !strings.HasPrefix(command.Objective, "music/") {
		return nil, false, nil
	}
	var mask uint32
	valid := true
	switch command.Objective {
	case "music/0":
	case "music/1":
		mask = 1
		valid = state["avInitialized"] == true && state["stillsIntroduced"] == true &&
			state["scene"] == "abyss" && state["phase"] == "abyss"
	case "music/4":
		mask = 4
		valid = state["avInitialized"] == true && state["scene"] == "lens" &&
			state["lensEntered"] == true && state["coffinScanned"] != true
	case "music/16":
		mask = 16
		valid = state["avInitialized"] == true && state["scene"] == "lens" && state["coffinScanned"] == true &&
			(state["phase"] == "survive" || state["phase"] == "extract")
	case "music/32":
		mask = 32
		valid = state["avInitialized"] == true && state["scene"] == "lens" && state["extracted"] == true && state["completed"] == true
	default:
		valid = false
	}
	if !valid {
		return nil, true, fmt.Errorf("last rites music %q lacks its earned event", command.Objective)
	}
	out, err := primaryMusicCommand(lastRitesAudio, "souvenir_music", mask)
	return []storySensorCommand{out}, true, err
}
