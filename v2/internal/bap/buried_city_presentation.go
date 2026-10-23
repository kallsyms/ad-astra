package bap

import (
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// These identities and native volume conditions come from scenario80d00031.
// The producer chooses an earned mission boundary; native sequence conditions,
// speech arbitration and Wwise transitions remain client-owned.
var buriedCityAdditionalNarrative = []string{
	"seq_m_intro_s01", "seq_d_plains_lz_s01", "seq_d_downtown_travel_s01",
	"seq_d_downtown_travel_s02", "seq_d_downtown_obj_s01",
	"seq_d_downtown_to_atrium_s01", "seq_d_atrium_to_penthouse_s01",
	"seq_d_atrium_to_penthouse_sfx01", "seq_d_penthouse_travel_s01",
}

func buriedCityPresentationCommands(command game.Command, snapshot map[string]any) ([]storySensorCommand, bool) {
	if command.Type != "encounter.activate" {
		return nil, false
	}
	if command.Objective == "music" || command.Objective == "music-stop" {
		return buriedCityMusicCommands(snapshot, command.Objective == "music-stop"), true
	}
	name, presentation := strings.CutPrefix(command.Objective, "presentation/")
	if !presentation {
		return nil, false
	}
	for _, allowed := range buriedCityAdditionalNarrative {
		if name == allowed {
			return []storySensorCommand{primarySequenceCommand(buriedCityShared, name, 0)}, true
		}
	}
	return nil, false
}

func buriedCityMusicCommands(snapshot map[string]any, stop bool) []storySensorCommand {
	if !stop && (snapshot["scene"] == "" || snapshot["interrupted"] == true) {
		return nil
	}
	var commands []storySensorCommand
	if stop || snapshot["musicIntroRetired"] == true {
		commands = append(commands, stopSequenceCommand(buriedCityShared, "seq_m_intro_s01"))
	}
	if stop || snapshot["scene"] != "atrium" {
		// Bank80d00592 starts a continuous random container. Its secondary
		// owns the 2.5s Stop transition; the reconstructed ascent owner ends
		// on departure rather than bleeding into the penthouse encounter.
		commands = append(commands, stopSequenceCommand(buriedCityShared, "seq_d_atrium_to_penthouse_sfx01"))
	}
	climax := stopSequenceCommand(buriedCityShared, "seq_m_climax_s01")
	waves, _ := snapshot["clearedWaves"].(map[string]any)
	actors, _ := snapshot["clearedActors"].(map[string]any)
	if !stop && snapshot["scene"] == "penthouse" && snapshot["penthouseReached"] == true &&
		!(waves["3"] == true && actors["major"] == true) && snapshot["completed"] != true {
		// Source choices1/2/4/8 are allowed bits, not ordinal entry numbers.
		// Bit1 is an authored silent leaf;2/4/8 require native room2/3
		// eligibility. Bounded wave anchors reconstruct server policy, while
		// native State/transition/playlist timing is not inferred from WAV zero.
		mask := uint32(1)
		if snapshot["reconReached"] == true {
			mask = 2
		}
		if snapshot["room3Entered"] == true {
			mask = 4
		}
		if waves["2"] == true && snapshot["majorEntered"] == true {
			mask = 8
		}
		climax = primarySequenceCommand(buriedCityShared, "seq_m_climax_s01", 0, mask)
	}
	// The secondary event selects its ending Switch and owns Stop20s plus
	// State reset. Release before any next music owner; no server fade timer.
	return append(commands, climax)
}
