package bap

import "github.com/kallsyms/ad-astra/v2/internal/game"

const theArchiveNarrative uint32 = 0xa7fdba00

func theArchivePresentationTriggers(state map[string]any) []storySensorCommand {
	scene, _ := state["scene"].(string)
	phase, _ := state["phase"].(string)
	eligible := phase != "loading" && state["completed"] != true && state["interrupted"] != true
	threshold := scene == "hall" && phase == "reach-vault" || scene == "vault" && phase == "core"
	return []storySensorCommand{
		primarySensorCommand(theArchiveNarrative, "pt_vn05_010_s060", 29, TriggerInitialState{Enabled: eligible && scene == "hall" && phase == "access" && state["presentationArchiveApproachEligible"] == true}),
		primarySensorCommand(theArchiveNarrative, "pt_vn05_020_s010", 29, TriggerInitialState{Enabled: eligible && threshold && state["presentationVaultArrivalEligible"] == true}),
		primarySensorCommand(theArchiveNarrative, "pt_vn05_020_s020", 29, TriggerInitialState{Enabled: eligible && scene == "vault" && phase == "core" && state["presentationGreetingEligible"] == true}),
	}
}

func theArchiveAudioCommands(command game.Command, state map[string]any) ([]storySensorCommand, bool) {
	if command.Type != "encounter.activate" {
		return nil, false
	}
	introStop := stopSequenceCommand(theArchiveNarrative, "seq_act_venus_m5_intro_music")
	hallStop := stopSequenceCommand(theArchiveNarrative, "seq_act_venus_m5_cue1_music")
	vaultStop := stopSequenceCommand(theArchiveNarrative, "seq_act_venus_m5_cue2_music")
	switch command.Objective {
	case "presentation_triggers":
		return theArchivePresentationTriggers(state), true
	case "music/intro":
		return []storySensorCommand{hallStop, vaultStop, primarySequenceCommand(theArchiveNarrative, "seq_act_venus_m5_intro_music", 0)}, true
	case "music/hall":
		return []storySensorCommand{introStop, vaultStop, primarySequenceCommand(theArchiveNarrative, "seq_act_venus_m5_cue1_music", 0, 2)}, true
	case "music/defense":
		return []storySensorCommand{introStop, hallStop, primarySequenceCommand(theArchiveNarrative, "seq_act_venus_m5_cue2_music", 0, 2)}, true
	case "music/final":
		return []storySensorCommand{introStop, hallStop, primarySequenceCommand(theArchiveNarrative, "seq_act_venus_m5_cue2_music", 0, 4)}, true
	case "music/stop":
		// The Hall secondary owns its ending/Stop90s; the Vault secondary owns
		// its ending/Stop20s. Do not replace either native tail with a timer.
		return []storySensorCommand{introStop, hallStop, vaultStop}, true
	default:
		return nil, false
	}
}
