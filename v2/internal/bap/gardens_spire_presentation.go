package bap

import (
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Installed sequence resources and original retail output identities are pinned
// by gardens-spire-av.json. Event anchors are reconstruction; native sequence
// conditions, audio delays and shared/random media remain client-owned.
var gardensSpireAdditionalNarrative = []string{
	"seq_d_o1_s01", "seq_d_o1_s03", "seq_d_o1_s06", "seq_d_o1_s07",
	"seq_d_o2_s01", "seq_d_o2_s02", "seq_d_o2_s065", "seq_d_o3_s01",
	"seq_d_o3_s03", "seq_d_o3_s04", "seq_d_o3_s06", "seq_d_o3_s07",
	"seq_d_o3_s12", "seq_music_ascent",
}

var gardensSpireWarbaseAnnouncements = []string{
	"seq_wave_announce1", "seq_ogreroar_close", "seq_wave_announce_drop1", "seq_wave_announce_drop2",
}

func gardensSpirePresentationCommands(command game.Command) ([]storySensorCommand, bool) {
	if command.Type != "encounter.activate" || !strings.HasPrefix(command.Objective, "presentation/") {
		return nil, false
	}
	name := strings.TrimPrefix(command.Objective, "presentation/")
	if local, ok := strings.CutPrefix(name, "warbase/"); ok {
		for index, allowed := range gardensSpireWarbaseAnnouncements {
			if local == allowed {
				out := primarySequenceCommand(gardensSpireWarbase, local, 0)
				state := out.State.(SequenceSensorState)
				state.Source = SensorReference{gardensSpireWarbase, 44, int16(112 + index)}
				out.State = state
				return []storySensorCommand{out}, true
			}
		}
		return nil, false
	}
	for _, allowed := range gardensSpireAdditionalNarrative {
		if name == allowed {
			return []storySensorCommand{primarySequenceCommand(gardensSpireNarrative, name, 0)}, true
		}
	}
	point := int16(0)
	switch name {
	case "seq_wave_announce1":
		point = 93
	case "seq_wave_announce2":
		point = 94
	case "seq_wave_announce3":
		point = 95
	default:
		return nil, false
	}
	commandOut := primarySequenceCommand(gardensSpireGatehouse, name, 0)
	state := commandOut.State.(SequenceSensorState)
	// These are witnessed context references, not recovered upstream predicates
	// or claims about the audible spatial source.
	state.Source = SensorReference{gardensSpireGatehouse, 44, point}
	commandOut.State = state
	return []storySensorCommand{commandOut}, true
}

func gardensSpireMusicCommands(snapshot map[string]any) []storySensorCommand {
	if snapshot["interrupted"] == true || gardensSpireSceneMap(snapshot) < 0 {
		// An observation reset temporarily clears scene; it is not departure.
		// Pending wipe proposals also retain audio until cancel or commit.
		return nil
	}
	warbase := stopSequenceCommand(gardensSpireNarrative, "seq_music_warbase")
	alarm := stopSequenceCommand(gardensSpireGatehouse, "seq_alarm")
	if snapshot["scene"] == "warbase" && snapshot["prebossCleared"] == true && snapshot["ascended"] == true {
		if snapshot["primusDefeated"] == true {
			// Retail f60863 stops with the complete retained argument7.
			// Native secondary owns the ending Switch and 30-second Stop;
			// no server delay or new active ending selection is introduced.
			warbase = primarySequenceCommand(gardensSpireNarrative, "seq_music_warbase", 255, 7)
		} else if snapshot["wakeScanned"] == true {
			warbase = primarySequenceCommand(gardensSpireNarrative, "seq_music_warbase", 0, 3)
		} else {
			warbase = primarySequenceCommand(gardensSpireNarrative, "seq_music_warbase", 0, 1)
		}
	}
	ambushes, _ := snapshot["clearedAmbushes"].(map[string]any)
	if snapshot["scene"] == "gatehouse" && snapshot["wallReached"] == true &&
		snapshot["gateScanned"] != true && ambushes["3"] != true {
		alarm = primarySequenceCommand(gardensSpireGatehouse, "seq_alarm", 0)
	}
	// The local alarm does not exist in other scenes. Stop old music before a
	// new primary can set shared Wwise state, including after a committed return.
	var commands []storySensorCommand
	if snapshot["musicIntroRetired"] == true || snapshot["scene"] == "warbase" {
		commands = append(commands, stopSequenceCommand(gardensSpireNarrative, "seq_music_intro"))
	}
	commands = append(commands, warbase)
	if snapshot["scene"] == "gatehouse" {
		commands = append(commands, alarm)
	}
	return commands
}

func gardensSpireStoppedMusicCommands(snapshot map[string]any) []storySensorCommand {
	commands := []storySensorCommand{
		stopSequenceCommand(gardensSpireNarrative, "seq_music_intro"),
		stopSequenceCommand(gardensSpireNarrative, "seq_music_warbase"),
	}
	if snapshot["scene"] == "gatehouse" {
		commands = append(commands, stopSequenceCommand(gardensSpireGatehouse, "seq_alarm"))
	}
	return commands
}
