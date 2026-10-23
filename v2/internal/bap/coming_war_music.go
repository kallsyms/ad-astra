package bap

import (
	"fmt"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// These are allowed-choice masks, not observed native selections. Non-null
// source F58 predicates and their admission/latching remain client-owned.
// All rows use descriptor812a761b; changing a row retains that playing handle.
var comingWarMusicMasks = map[string]uint32{
	"silent":   0,
	"approach": 1 | 2,
	"interior": 2 | 4 | 8,
	"taken":    16,
	"boss":     32,
	"escape":   64 | 128 | 256,
}

func comingWarMusic(command game.Command) ([]storySensorCommand, bool, error) {
	if command.Type != "encounter.activate" || !strings.HasPrefix(command.Objective, "music/") {
		return nil, false, nil
	}
	stage := strings.TrimPrefix(command.Objective, "music/")
	mask, ok := comingWarMusicMasks[stage]
	if !ok {
		return nil, true, fmt.Errorf("unknown Coming War music stage %q", stage)
	}
	state, err := primaryMusicCommand(comingWarDialogue, "music", mask)
	return []storySensorCommand{state}, true, err
}
