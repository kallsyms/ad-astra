package bap

import (
	"fmt"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Only the four choices with source volume predicates are assigned here.
// Null-predicate branch identities remain unresolved. The native client owns
// predicate admission, descriptor continuity, State and the secondary ending.
var lostToLightMusicMasks = map[string]uint32{
	"stopped": 0, "grave": 2, "arena": 4, "third-door": 1024, "surface": 16384,
}

var lostToLightAVSequences = []string{
	"dialog_10_sequence", "dialog_20_sequence", "dialog_33_sequence", "dialog_35_sequence",
	"dialog_100_sequence", "dialog_140_sequence",
}

func lostToLightAVEffect(command game.Command, state map[string]any) ([]storySensorCommand, bool, error) {
	id := command.Objective
	if command.Type != "encounter.activate" {
		return nil, false, nil
	}
	if strings.HasPrefix(id, "music/") {
		mask, found := lostToLightMusicMasks[strings.TrimPrefix(id, "music/")]
		if !found {
			return nil, true, fmt.Errorf("unknown Lost music stage %q", id)
		}
		out, err := primaryMusicCommand(lostLightMission, "music", mask)
		return []storySensorCommand{out}, true, err
	}
	if id == "first-door-scan" {
		return []storySensorCommand{lostToLightScan(state)}, true, nil
	}
	if id == "wave-restore" {
		out, err := lostToLightRestoreInbound(state)
		return out, true, err
	}
	if strings.HasPrefix(id, "wave/") {
		out, err := lostToLightInbound(strings.TrimPrefix(id, "wave/"), state, true)
		return out, true, err
	}
	name, earned := "", false
	switch id {
	case "presentation/journal-arrival":
		name, earned = "dialog_20_sequence", state["scene"] == "circle" && state["avIntroduced"] == true && state["crystalCollected"] != true
	case "presentation/crystal-mission":
		name, earned = "dialog_10_sequence", state["scene"] == "circle" && state["crystalCollected"] != true
	case "presentation/feeding-thrall":
		cleared, _ := state["clearedOptional"].(map[string]any)
		name, earned = "dialog_33_sequence", state["scene"] == "chamber" && state["phase"] == "boss-approach" && cleared["inbound:72133705:ambient_squads[1]"] == true
	case "presentation/baxx-weakened":
		name, earned = "dialog_35_sequence", state["scene"] == "chamber" && state["baxxWeakened"] == true
	case "presentation/toland-journal":
		name, earned = "dialog_100_sequence", state["scene"] == "grave" && state["phase"] == "door-1" && state["firstDoorScanned"] == true
	case "presentation/surface-warning":
		delivered, _ := state["delivered"].(map[string]any)
		earned = state["scene"] == "temple" && state["phase"] == "exit"
		for _, relic := range lostToLightRelics {
			earned = earned && delivered[relic.ID] == true
		}
		name = "dialog_140_sequence"
	default:
		return nil, false, nil
	}
	if !earned {
		return nil, true, fmt.Errorf("lost to light presentation %q lacks its earned event", id)
	}
	return []storySensorCommand{primarySequenceCommand(lostLightLocks, name, 0)}, true, nil
}

func lostToLightScan(state map[string]any) storySensorCommand {
	revision := int32(1)
	if value, ok := state["firstDoorScanRevision"].(float64); ok && value > 0 {
		revision = int32(value)
	}
	doors, _ := state["doorApproached"].(map[string]any)
	return storySensorCommand{Role: 1, Registry: lostLightGrave, Name: "first_door_lock_ghost_link", Family: 63,
		State: GhostLinkState{Enabled: state["scene"] == "grave" && state["phase"] == "door-1" && state["crystalCollected"] == true && doors["1"] == true && state["firstDoorScanned"] != true,
			RestartRevision: revision}}
}

func lostToLightAVBindings(mapBubble int32) []authoredStrikeBinding {
	var out []authoredStrikeBinding
	for _, encounter := range lostToLightInboundWaves {
		if encounter.MapBubble != mapBubble {
			continue
		}
		for _, group := range encounter.Groups {
			out = append(out, authoredStrikeBinding{ID: fmt.Sprintf("inbound:%08x:%s", encounter.Registry, group.Name), Registry: encounter.Registry, Name: group.Name, Family: 1})
		}
	}
	if mapBubble == 11 {
		out = append(out,
			authoredStrikeBinding{ID: "inbound-wizard", Registry: lostLightGrave, Name: "ambient_wizard_squad__wizard", Family: 2},
			authoredStrikeBinding{ID: "first-door-scan", Registry: lostLightGrave, Name: "first_door_lock_ghost_link", Family: 63},
			authoredStrikeBinding{ID: "ambient_first_ambush_trigger", Registry: lostLightGrave, Name: "ambient_first_ambush_trigger", Family: 29},
			authoredStrikeBinding{ID: "ambient_second_ambush_trigger", Registry: lostLightGrave, Name: "ambient_second_ambush_trigger", Family: 29})
	} else if mapBubble == 3 {
		out = append(out, authoredStrikeBinding{ID: "ambush_e_trigger", Registry: lostLightTemple, Name: "ambush_e_trigger", Family: 29})
	}
	return out
}

// Finite ordinary inbound cohorts, with exact source category widths and valid
// selector/attachment rows. Counts and progressive bridge clear edges are
// reconstruction; neither exhaustion nor the optional scan gates traversal.
var lostToLightInboundWaves = map[string]missionEncounter{
	"circle": {5, 0xf9ce1750, "ai_objective", []missionEncounterGroup{
		{"ambient_squads[0]", 1, 0, []int16{2}}, {"ambient_squads[1]", 2, 1, []int16{2}}, {"ambient_squads[2]", 3, 2, []int16{2}},
	}},
	"grave-front": {11, lostLightGrave, "ambient_objective", []missionEncounterGroup{
		{"ambient_hunter_squads[0]", 1, 0, []int16{1}}, {"ambient_skirmisher_squads[0]", 2, 1, []int16{2, 1}},
	}},
	"grave-middle": {11, lostLightGrave, "ambient_objective", []missionEncounterGroup{
		{"ambient_skirmisher_squads[1]", 3, 2, []int16{2, 1}},
	}},
	"grave-rear": {11, lostLightGrave, "ambient_objective", []missionEncounterGroup{
		{"ambient_hunter_squads[1]", 4, 3, []int16{1}}, {"ambient_skirmisher_squads[2]", 5, 4, []int16{2}},
	}},
	"chamber-front": {10, lostLightChamber, "ambient_objective", []missionEncounterGroup{
		{"ambient_squads[0]", 3, 2, []int16{1}}, {"ambient_squads[1]", 4, 3, []int16{1, 1}},
	}},
	"chamber-bridge": {10, lostLightChamber, "ambient_objective", []missionEncounterGroup{
		{"ambient_squads[2]", 5, 4, []int16{1, 1, 1, 1, 1, 1, 1, 1}}, {"ambient_squads[3]", 6, 5, []int16{1, 1, 1, 1, 1, 1, 1, 1}},
	}},
	"chamber-rear": {10, lostLightChamber, "ambient_objective", []missionEncounterGroup{
		{"ambient_squads[4]", 7, 6, []int16{1, 1, 1, 1}}, {"ambient_squads[5]", 8, 7, []int16{1, 1, 1}},
	}},
}

var lostToLightInboundOrder = []string{"circle", "grave-front", "grave-middle", "grave-rear", "chamber-front", "chamber-bridge", "chamber-rear"}

func lostToLightInbound(id string, state map[string]any, restore bool) ([]storySensorCommand, error) {
	encounter, found := lostToLightInboundWaves[id]
	waves, _ := state["populationWaves"].(map[string]any)
	if !found || waves[id] != true || lostToLightSceneMap(state) != encounter.MapBubble {
		return nil, fmt.Errorf("unearned Lost inbound cohort %q", id)
	}
	cleared, _ := state["clearedOptional"].(map[string]any)
	var out []storySensorCommand
	for _, group := range encounter.Groups {
		one := encounter
		one.Groups = []missionEncounterGroup{group}
		batch, err := missionEncounterCommands("lost-to-light", one, state["crystalCollected"] == true || cleared[fmt.Sprintf("inbound:%08x:%s", encounter.Registry, group.Name)] == true)
		if err != nil {
			return nil, err
		}
		if restore {
			lostToLightRetainPopulation(batch, false)
		}
		out = append(out, batch...)
	}
	if id == "grave-front" {
		batch, err := lostToLightInboundWizard(state["crystalCollected"] == true, restore)
		if err != nil {
			return nil, err
		}
		out = append(out, batch...)
	}
	return out, nil
}

// The visible inbound Wizard has an exact source F2/member/zero-demand parent
// join. Its death is optional; it does not own a door or mission quota gate.
func lostToLightInboundWizard(retire, restore bool) ([]storySensorCommand, error) {
	scene, err := destinationPackageScene("lost-to-light", 88)
	if err != nil {
		return nil, err
	}
	members, err := missionSquadMembers("lost-to-light", scene, lostLightGrave, "ambient_wizard_squad")
	if err != nil {
		return nil, err
	}
	commands, err := missionSquadCommands(scene, missionSquadDefinition{
		Registry: lostLightGrave, Name: "ambient_wizard_squad", Objective: "ambient_objective", Members: members,
		Selector: 3, Attachment: 2,
		FixedActors: []missionFixedActorDefinition{{Name: "ambient_wizard_squad__wizard", SquadIndex: 10,
			MemberNameHash: 0xbee2e8f0, State: ActorSensorState{Enabled: !retire}}},
	}, []int16{0}, !restore)
	if err == nil && restore {
		lostToLightRetainPopulation(commands, !retire)
	}
	return commands, err
}

func lostToLightRestoreInbound(state map[string]any) ([]storySensorCommand, error) {
	waves, _ := state["populationWaves"].(map[string]any)
	var out []storySensorCommand
	for _, id := range lostToLightInboundOrder {
		if waves[id] != true || lostToLightInboundWaves[id].MapBubble != lostToLightSceneMap(state) {
			continue
		}
		batch, err := lostToLightInbound(id, state, state["populationRetry"] != true)
		if err != nil {
			return nil, err
		}
		out = append(out, batch...)
	}
	return out, nil
}

func lostToLightRetainPopulation(commands []storySensorCommand, fixedParent bool) {
	for i := range commands {
		command := &commands[i]
		command.Restart = false
		switch state := command.State.(type) {
		case SquadSensorState:
			active := fixedParent
			if state.DesiredMemberCounts != nil {
				for _, count := range *state.DesiredMemberCounts {
					active = active || count > 0
				}
			}
			command.ResumeAllocation = active
		case ActorSensorState:
			command.ResumeAllocation = state.Enabled
		}
	}
}
