package bap

import (
	"fmt"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type ttkCampaignPresentationCue struct {
	ID       string
	Registry uint32
	Name     string
	Earned   bool
}

// These are installed PS3 campaign sequence identities joined through their
// event hashes to English string banks, then to actual mission events. The
// asset owns alternate lines and internal delays. Cinematic/actor speech,
// proximity-only chatter, random elevator monologues and timed reminders are
// intentionally outside this finite event contract. See the ttk-special source
// receipt in progress_logs/2026-10-17-presentation-pass/ for the joins and limits.
func ttkCampaignPresentationCues(catalog string, state map[string]any) []ttkCampaignPresentationCue {
	switch catalog {
	case "coming-war":
		arena, _ := state["arenaClears"].(map[string]any)
		return []ttkCampaignPresentationCue{
			{ID: "base-entered", Registry: 0x1702136e, Name: "phm_dks_990_050_dialogue_sequence", Earned: state["baseEntered"] == true},
			{ID: "abort", Registry: 0x1702136e, Name: "phm_dks_990_140_dialogue_sequence", Earned: state["syrokDead"] == true && arena["arena-psions-left"] == true && arena["arena-psions-right"] == true},
		}
	case "cayde-stash":
		return []ttkCampaignPresentationCue{
			{ID: "lift-started", Registry: 0x1142d37d, Name: "cdm_ele_010_080_dialogue_sequence", Earned: state["elevatorCleared"] == true && (state["selectedLift"] == "a" || state["selectedLift"] == "b" || state["selectedLift"] == "c")},
			{ID: "bridge-powered", Registry: 0x1142d37d, Name: "cdm_ele_010_136_dialogue_sequence", Earned: state["bridgePowered"] == true},
			{ID: "echo-defeated", Registry: 0x1142d37d, Name: "cdm_ele_010_150_dialogue_sequence", Earned: state["bossDead"] == true},
		}
	case "the-dreadnaught":
		dead, _ := state["coreDead"].(map[string]any)
		count := 0
		for _, name := range []string{"breech", "passage", "wall"} {
			if dead[name] == true {
				count++
			}
		}
		return []ttkCampaignPresentationCue{
			{ID: "core-1", Registry: 0x5476e5b1, Name: "tch0070_ghost_dialogue", Earned: count >= 1},
			{ID: "core-2", Registry: 0x5476e5b1, Name: "tch0080_ghost_dialogue", Earned: count >= 2},
			{ID: "core-3", Registry: 0x5476e5b1, Name: "tch0100_ghost_dialogue", Earned: count == 3},
		}
	case "lost-to-light":
		doors, _ := state["doorApproached"].(map[string]any)
		return []ttkCampaignPresentationCue{
			{ID: "crystal", Registry: 0x28edd4dd, Name: "dialog_40_sequence", Earned: state["crystalCollected"] == true},
			{ID: "door-1", Registry: 0x28edd4dd, Name: "dialog_90_sequence", Earned: state["crystalCollected"] == true && doors["1"] == true},
			{ID: "door-2", Registry: 0x28edd4dd, Name: "dialog_120_sequence", Earned: state["crystalCollected"] == true && doors["2"] == true},
			{ID: "door-3", Registry: 0x28edd4dd, Name: "dialog_130_sequence", Earned: state["crystalCollected"] == true && doors["3"] == true},
			{ID: "exit", Registry: 0x28edd4dd, Name: "dialog_150_sequence", Earned: state["crystalCollected"] == true && state["completed"] == true},
		}
	case "promethean-code":
		return []ttkCampaignPresentationCue{
			{ID: "codes-ready", Registry: 0x0e629db4, Name: "cdm_tur_020_050_dialogue_sequence", Earned: state["depthsCleared"] == true},
			{ID: "codes-downloaded", Registry: 0x0e629db4, Name: "cdm_tur_020_065_dialogue_sequence", Earned: state["codesScanned"] == true},
		}
	case "last-rites":
		return []ttkCampaignPresentationCue{
			{ID: "exposed", Registry: 0x2879c98c, Name: "mnm_svr_010_170_sequence", Earned: state["coffinScanned"] == true},
			{ID: "extracted", Registry: 0x2879c98c, Name: "mnm_svr_010_200_sequence", Earned: state["extracted"] == true},
		}
	case "regicide":
		dead, _ := state["henchmenDead"].(map[string]any)
		return []ttkCampaignPresentationCue{
			{ID: "henchmen-defeated", Registry: 0xa8d24bcb, Name: "top0110_dialogue", Earned: dead["taaun"] == true && dead["baxx"] == true},
		}
	}
	return nil
}

func ttkCampaignPresentation(catalog string, command game.Command, state map[string]any) ([]storySensorCommand, bool, error) {
	if command.Type != "encounter.activate" || !strings.HasPrefix(command.Objective, "presentation/") {
		return nil, false, nil
	}
	for _, cue := range ttkCampaignPresentationCues(catalog, state) {
		if command.Objective == "presentation/"+cue.ID && cue.Earned {
			return []storySensorCommand{primarySequenceCommand(cue.Registry, cue.Name, 0)}, true, nil
		}
	}
	return nil, true, fmt.Errorf("%s presentation %q lacks its earned event", catalog, command.Objective)
}

func ttkCampaignPresentationInitial(catalog string, scene packageSceneDefinition) ([]storySensorCommand, error) {
	// The joined dedicated narrative registries are declared in playable
	// state0. Separate cinematic states (including Dreadnaught129 and
	// Regicide105) own their F6 asset and have no such F5 declarations.
	if scene.StateIndex != 0 {
		return nil, nil
	}
	var commands []storySensorCommand
	for _, cue := range ttkCampaignPresentationCues(catalog, nil) {
		stopped, err := stoppedSequenceInitialCommands(scene, cue.Registry, cue.Name)
		if err != nil {
			return nil, err
		}
		commands = append(commands, stopped...)
	}
	return commands, nil
}
