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
		waves, _ := state["airfieldWaves"].(map[string]any)
		airfield := comingWarEarnedAirfieldEscape(state)
		return []ttkCampaignPresentationCue{
			{ID: "cabal-evacuation", Registry: 0x1702136e, Name: "phm_dks_990_020_dialogue_sequence", Earned: state["scene"] == "impactsite" && state["phase"] == "infiltrate" && state["evacuationReached"] == true},
			{ID: "base-entered", Registry: 0x1702136e, Name: "phm_dks_990_050_dialogue_sequence", Earned: state["baseEntered"] == true},
			{ID: "base-reaction", Registry: 0x1702136e, Name: "phm_dks_990_070_dialogue_sequence", Earned: state["scene"] == "base" && state["baseEntered"] == true && state["baseReactionReached"] == true},
			{ID: "louder-whispers", Registry: 0x1702136e, Name: "phm_dks_990_090_dialogue_sequence", Earned: state["scene"] == "base" && state["baseReactionReached"] == true && state["whispersReached"] == true},
			{ID: "taken-name", Registry: 0x1702136e, Name: "phm_dks_990_100_dialogue_sequence", Earned: state["scene"] == "base" && state["investigated"] == true},
			{ID: "abort", Registry: 0x1702136e, Name: "phm_dks_990_140_dialogue_sequence", Earned: state["syrokDead"] == true && arena["arena-psions-left"] == true && arena["arena-psions-right"] == true},
			{ID: "base-loss", Registry: 0x1702136e, Name: "phm_dks_990_180_dialogue_sequence", Earned: airfield && state["airfieldHallwayReached"] == true},
			{ID: "ship-across-airfield", Registry: 0x1702136e, Name: "phm_dks_010_190_dialogue_sequence", Earned: airfield && state["airfieldReached"] == true},
			{ID: "almost-there", Registry: 0x1702136e, Name: "phm_dks_010_210_dialogue_sequence", Earned: airfield && state["airfieldReached"] == true && waves["bridge"] == true},
		}
	case "cayde-stash":
		return []ttkCampaignPresentationCue{
			{ID: "taken-arrival", Registry: 0x1142d37d, Name: "cdm_ele_010_020_dialogue_sequence", Earned: state["scene"] == "blast" && state["phase"] == "approach" && state["blastEntered"] == true},
			{ID: "taken-spread", Registry: 0x1142d37d, Name: "cdm_ele_010_030_dialogue_sequence", Earned: state["scene"] == "blast" && state["phase"] == "spire" && state["blastDeparted"] == true},
			{ID: "vault-entered", Registry: 0x1142d37d, Name: "cdm_ele_010_052_dialogue_sequence", Earned: state["scene"] == "spire" && state["phase"] == "spire" && state["spireEntered"] == true},
			{ID: "elevator-ready", Registry: 0x1142d37d, Name: "cdm_ele_010_070_dialogue_sequence", Earned: state["scene"] == "spire" && state["phase"] == "elevator" && state["elevatorCleared"] == true},
			{ID: "lift-started", Registry: 0x1142d37d, Name: "cdm_ele_010_080_dialogue_sequence", Earned: state["elevatorCleared"] == true && (state["selectedLift"] == "a" || state["selectedLift"] == "b" || state["selectedLift"] == "c")},
			{ID: "lift-arrived", Registry: 0x1142d37d, Name: "cdm_ele_010_090_dialogue_sequence", Earned: state["scene"] == "spire" && state["phase"] == "bridge" && state["liftArrived"] == true},
			{ID: "bridge-controls", Registry: 0x1142d37d, Name: "cdm_ele_010_110_dialogue_sequence", Earned: state["scene"] == "spire" && state["phase"] == "scan" && state["bridgeReached"] == true},
			{ID: "bridge-powered", Registry: 0x1142d37d, Name: "cdm_ele_010_136_dialogue_sequence", Earned: state["bridgePowered"] == true},
			{ID: "dont-look-down", Registry: 0x1142d37d, Name: "cdm_ele_010_132_dialogue_sequence", Earned: state["scene"] == "spire" && state["phase"] == "climb" && state["bridgePowered"] == true && state["climbCheckpoint"] == true},
			{ID: "which-way", Registry: 0x1142d37d, Name: "cdm_ele_010_134_dialogue_sequence", Earned: state["scene"] == "spire" && state["phase"] == "climb" && state["bridgePowered"] == true && state["bridgeCrossed"] == true},
			{ID: "echo-defeated", Registry: 0x1142d37d, Name: "cdm_ele_010_150_dialogue_sequence", Earned: state["bossDead"] == true},
			{ID: "drive-found", Registry: 0x1142d37d, Name: "cdm_ele_010_170_dialogue_sequence", Earned: state["scene"] == "spire" && state["bossDead"] == true && state["cacheCollected"] == true && state["completed"] == true},
		}
	case "the-dreadnaught":
		dead, _ := state["coreDead"].(map[string]any)
		count := 0
		for _, name := range []string{"breech", "passage", "wall"} {
			if dead[name] == true {
				count++
			}
		}
		inputs, _ := state["cueInputs"].(map[string]any)
		return []ttkCampaignPresentationCue{
			{ID: "landing-briefing", Registry: 0x5476e5b1, Name: "tch0010_ghost_dialogue", Earned: state["scene"] == "landing" && state["phase"] == "infiltrate" && state["landingAdmitted"] == true},
			{ID: "orb", Registry: 0x5476e5b1, Name: "tch0020_ghost_dialogue", Earned: state["scene"] == "landing" && state["phase"] == "infiltrate" && inputs["orb"] == true},
			{ID: "vanished-bridge", Registry: 0x5476e5b1, Name: "tch0023_ghost_dialogue", Earned: state["scene"] == "landing" && state["phase"] == "infiltrate" && inputs["chasm"] == true},
			{ID: "hall-arrival", Registry: 0x5476e5b1, Name: "tch0015_ghost_dialogue", Earned: state["scene"] == "cores" && state["phase"] == "cores" && inputs["hall"] == true},
			{ID: "weapon-shield", Registry: 0x5476e5b1, Name: "tch0060_ghost_dialogue", Earned: state["scene"] == "cores" && state["phase"] == "cores" && inputs["weapon"] == true},
			{ID: "hull-directions", Registry: 0x5476e5b1, Name: "tch0101_ghost_dialogue", Earned: state["scene"] == "cores" && state["phase"] == "beacon" && count == 3 && inputs["coreExit"] == true},
			{ID: "cabal-ship", Registry: 0x5476e5b1, Name: "tch0120_ghost_dialogue", Earned: state["scene"] == "hull" && state["phase"] == "beacon" && count == 3 && inputs["hullView"] == true},
			{ID: "beacon-tank", Registry: 0x5476e5b1, Name: "tch0140_ghost_dialogue", Earned: state["scene"] == "hull" && state["phase"] == "tank" && count == 3 && state["beaconPlaced"] == true},
			{ID: "tank-defeated", Registry: 0x5476e5b1, Name: "tch0170_ghost_dialogue", Earned: state["scene"] == "hull" && state["phase"] == "outro" && state["tankDead"] == true && state["beaconPlaced"] == true && count == 3},
			{ID: "foothold", Registry: 0x5476e5b1, Name: "tch0175_ghost_dialogue", Earned: state["scene"] == "hull" && state["completed"] == true && state["tankDead"] == true && state["beaconPlaced"] == true && count == 3},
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
			{ID: "shore-arrival", Registry: 0x0e629db4, Name: "cdm_tur_010_020_dialogue_sequence", Earned: state["scene"] == "route-11" && state["phase"] == "approach" && state["shoreArrived"] == true},
			{ID: "ras-approach", Registry: 0x0e629db4, Name: "cdm_tur_010_030_dialogue_sequence", Earned: state["scene"] == "route-18" && state["phase"] == "approach" && state["rasApproached"] == true},
			{ID: "vault-arrival", Registry: 0x0e629db4, Name: "cdm_tur_010_060_dialogue_sequence", Earned: state["scene"] == "route-17" && state["phase"] == "approach" && state["vaultEntered"] == true},
			{ID: "bunker-exit", Registry: 0x0e629db4, Name: "cdm_tur_020_030_dialogue_sequence", Earned: state["scene"] == "bunker" && state["bunkerCleared"] == true && state["bunkerExitReached"] == true},
			{ID: "code-analysis", Registry: 0x0e629db4, Name: "cdm_tur_020_060_dialogue_sequence", Earned: state["scene"] == "mine" && state["phase"] == "codes" && state["depthsCleared"] == true && state["codesAnalysisStarted"] == true},
			{ID: "codes-ready", Registry: 0x0e629db4, Name: "cdm_tur_020_050_dialogue_sequence", Earned: state["depthsCleared"] == true},
			{ID: "codes-downloaded", Registry: 0x0e629db4, Name: "cdm_tur_020_065_dialogue_sequence", Earned: state["codesScanned"] == true},
		}
	case "last-rites":
		return []ttkCampaignPresentationCue{
			{ID: "stills-arrival", Registry: 0x2879c98c, Name: "mnm_svr_010_020_sequence", Earned: state["scene"] == "abyss" && state["phase"] == "abyss" && state["stillsIntroduced"] == true},
			{ID: "cloaking", Registry: 0x2879c98c, Name: "mnm_svr_010_050_sequence", Earned: state["scene"] == "lens" && state["lensEntered"] == true && state["cloakIntroduced"] == true},
			{ID: "husk-found", Registry: 0x2879c98c, Name: "mnm_svr_010_090_sequence", Earned: state["scene"] == "lens" && state["huskPickedUp"] == true},
			{ID: "husk-delivered", Registry: 0x2879c98c, Name: "mnm_svr_010_100_sequence", Earned: state["scene"] == "lens" && state["huskDelivered"] == true},
			{ID: "bridge-door", Registry: 0x2879c98c, Name: "mnm_svr_010_120_sequence", Earned: state["scene"] == "lens" && state["huskDelivered"] == true && state["bridgeDoorReached"] == true},
			{ID: "deathsingers", Registry: 0x2879c98c, Name: "mnm_svr_010_130_sequence", Earned: state["scene"] == "lens" && state["huskDelivered"] == true && state["bridgePassed"] == true},
			{ID: "tombs", Registry: 0x2879c98c, Name: "mnm_svr_010_140_sequence", Earned: state["scene"] == "lens" && state["huskDelivered"] == true && state["funeralEntered"] == true},
			{ID: "essence-scanning", Registry: 0x2879c98c, Name: "mnm_svr_010_160_sequence", Earned: state["scene"] == "lens" && state["huskDelivered"] == true && state["coffinAnalysisStarted"] == true},
			{ID: "exposed", Registry: 0x2879c98c, Name: "mnm_svr_010_170_sequence", Earned: state["coffinScanned"] == true},
			{ID: "extracted", Registry: 0x2879c98c, Name: "mnm_svr_010_200_sequence", Earned: state["extracted"] == true},
		}
	case "regicide":
		dead, _ := state["henchmenDead"].(map[string]any)
		inputs, _ := state["cueInputs"].(map[string]any)
		return []ttkCampaignPresentationCue{
			{ID: "landing-briefing", Registry: 0xa8d24bcb, Name: "top0010_dialogue", Earned: inputs["landing-briefing"] == true},
			{ID: "mausoleum-arrival", Registry: 0xa8d24bcb, Name: "top0020_dialogue", Earned: inputs["mausoleum-arrival"] == true},
			{ID: "rupture-entered", Registry: 0xa8d24bcb, Name: "top0030_dialogue", Earned: inputs["rupture-entered"] == true},
			{ID: "founts-arrival", Registry: 0xa8d24bcb, Name: "top0040_dialogue", Earned: inputs["founts-arrival"] == true},
			{ID: "asylum-arrival", Registry: 0xa8d24bcb, Name: "top0060_dialogue", Earned: inputs["asylum-arrival"] == true},
			{ID: "henchmen-introduction", Registry: 0xa8d24bcb, Name: "top0080_dialogue", Earned: inputs["henchmen-introduction"] == true},
			{ID: "henchmen-defeated", Registry: 0xa8d24bcb, Name: "top0110_dialogue", Earned: dead["taaun"] == true && dead["baxx"] == true},
			{ID: "trenchway-arrival", Registry: 0xa8d24bcb, Name: "top0145_dialogue", Earned: inputs["trenchway-arrival"] == true},
			{ID: "oryx-introduction", Registry: 0xa8d24bcb, Name: "top0160_dialogue", Earned: inputs["oryx-introduction"] == true},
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
