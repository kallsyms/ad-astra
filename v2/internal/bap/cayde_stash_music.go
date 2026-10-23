package bap

import (
	"fmt"
	"strings"
)

const caydeStashDialogue uint32 = 0x1142d37d

// Complete allowed masks from80cc1290. Valid F58 predicates and their latching
// remain client-owned. The finite ending's earned-death anchor is reconstruction;
// its31s segments and the secondary event's45s Stop remain authored audio time.
var caydeStashMusicMasks = map[string]uint32{
	"stopped":  0,
	"approach": 3,
	"travel":   2,
	"lower":    4,
	"top":      8,
	"climb":    16 | 32 | 64,
	"boss":     128,
	"ending":   256,
}

func caydeStashMusicEffect(id string) ([]storySensorCommand, bool, error) {
	if !strings.HasPrefix(id, "music/") {
		return nil, false, nil
	}
	stage := strings.TrimPrefix(id, "music/")
	mask, ok := caydeStashMusicMasks[stage]
	if !ok {
		return nil, true, fmt.Errorf("unknown Cayde music stage %q", stage)
	}
	command, err := primaryMusicCommand(caydeStashDialogue, "music", mask)
	return []storySensorCommand{command}, true, err
}
