package bap

import (
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type wakeningAVRoute struct {
	ID, Name  string
	Registry  uint32
	MapBubble int32
}

// Native F29 resource references reach the retained F58 geometry. They release
// optional troops or presentation, never an extra required clearance gate.
var theWakeningAVRoutes = []wakeningAVRoute{
	{"temple-bowl", "pt_bowl", wakeningTemple, 3},
	{"temple-tube", "pt_door", wakeningTemple, 3},
	{"temple-floor", "pt_floor", wakeningTemple, 3},
	{"temple-inner", "pt_floor_inner", wakeningTemple, 3},
	{"selection-near", "moon_m7_phase_selection.pt_selection_phase_dialog_a", wakeningPhase, 10},
}

func theWakeningAVRouteCommands(scene string) []storySensorCommand {
	var bubble int32
	if scene == "temple" {
		bubble = 3
	} else if scene == "chamber" {
		bubble = 10
	}
	var commands []storySensorCommand
	for _, route := range theWakeningAVRoutes {
		if route.MapBubble == bubble {
			commands = append(commands, theWakeningTrigger(route.Registry, route.Name, true))
		}
	}
	return commands
}

func theWakeningAVPresentation(command game.Command, snapshot map[string]any) ([]storySensorCommand, bool) {
	if command.Type != "encounter.activate" {
		return nil, false
	}
	id := command.Objective
	if strings.HasPrefix(id, "routes-") {
		return theWakeningAVRouteCommands(strings.TrimPrefix(id, "routes-")), true
	}
	if id == "presentation/temple-roar" {
		// Native source14 owns both direct roar choices and its unresolved
		// dispatch26. This nonspoken sequence is not a shared speech mapping.
		return []storySensorCommand{primarySequenceCommand(wakeningNarrative, "seq_dialog_selection_crota_roar_1", 0)}, true
	}
	switch id {
	case "music/intro":
		if snapshot["scene"] != "route-6" || snapshot["introPresentationActive"] != true {
			return nil, true
		}
		return []storySensorCommand{primarySequenceCommand(wakeningNarrative, "seq_music_intro", 0)}, true
	case "music/intro-stop":
		return []storySensorCommand{stopSequenceCommand(wakeningNarrative, "seq_music_intro")}, true
	case "music/launch-1", "music/launch-2":
		if snapshot["scene"] != "temple" || snapshot["completed"] == true || snapshot["interrupted"] == true {
			return nil, true
		}
		mask := uint32(1)
		if id == "music/launch-2" {
			mask = 2
		}
		return []storySensorCommand{primarySequenceCommand(wakeningNarrative, "seq_music_launchtubes", 0, mask)}, true
	case "music/selection-1", "music/selection-2", "music/selection-4":
		if snapshot["scene"] != "chamber" || snapshot["graveCleared"] != true || snapshot["completed"] == true || snapshot["interrupted"] == true {
			return nil, true
		}
		mask := uint32(1)
		if id == "music/selection-2" {
			mask = 2
		} else if id == "music/selection-4" {
			mask = 4
		}
		return []storySensorCommand{primarySequenceCommand(wakeningNarrative, "seq_music_selection", 0, mask)}, true
	case "music/stop":
		// Own native secondaries select the authored ending and release their
		// targets. No external delay, invented mask8 or parallel speech queue.
		return []storySensorCommand{stopSequenceCommand(wakeningNarrative, "seq_music_launchtubes"), stopSequenceCommand(wakeningNarrative, "seq_music_selection")}, true
	}
	return nil, false
}

// Preserve published live cohorts and complete F2 command vectors. Fixed F1
// parents legitimately have zero demand: their enabled F2 children own actors.
func theWakeningResumeCommands(commands []storySensorCommand) {
	for i := range commands {
		command := &commands[i]
		switch state := command.State.(type) {
		case ActorSensorState:
			command.Restart = false
			command.ResumeAllocation = state.Enabled
		case SquadSensorState:
			command.Restart = false
			live := false
			if state.DesiredMemberCounts != nil {
				for _, count := range *state.DesiredMemberCounts {
					live = live || count > 0
				}
			}
			for _, actor := range commands {
				if state, ok := actor.State.(ActorSensorState); ok && state.Enabled && actor.Registry == command.Registry && strings.HasPrefix(actor.Name, command.Name+"__") {
					live = true
				}
			}
			command.ResumeAllocation = live
		}
	}
}

func theWakeningAVPopulation(id string, snapshot map[string]any) ([]storySensorCommand, error) {
	restart, recoverID := strings.HasPrefix(id, "restart/"), ""
	if restart {
		id = strings.TrimPrefix(id, "restart/")
	}
	if strings.HasPrefix(id, "recover/") {
		id = strings.TrimPrefix(id, "recover/")
		recoverID = id
	}
	var commands []storySensorCommand
	var err error
	if strings.HasPrefix(id, "temple-") && id != "temple-open" {
		commands, err = theWakeningCohorts(id, snapshot, false)
	} else {
		commands, err = theWakeningPopulation(id, snapshot)
	}
	if err != nil {
		return nil, err
	}
	if !restart {
		theWakeningResumeCommands(commands)
	}
	if recoverID != "" {
		actors := []string{recoverID}
		if recoverID == "wakers" {
			actors = []string{"waker-a", "waker-b", "waker-c", "waker-d"}
		}
		for i := range commands {
			for _, actor := range theWakeningFixedActors {
				for _, wanted := range actors {
					if actor.ID == wanted && (commands[i].Name == actor.Squad || commands[i].Name == actor.Name) {
						commands[i].Restart, commands[i].ResumeAllocation = true, false
					}
				}
			}
		}
	}
	if id == "finished" {
		// Stop replenishment; allocated surviving adds are not disposed at
		// Results. Required fixed terminals have already been earned.
		kept := commands[:0]
		for _, command := range commands {
			if command.Family == 2 {
				continue
			}
			command.Restart, command.ResumeAllocation = false, false
			kept = append(kept, command)
		}
		commands = kept
	}
	return commands, nil
}
