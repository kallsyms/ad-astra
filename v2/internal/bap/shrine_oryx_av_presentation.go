package bap

import "fmt"

const shrineOryxHelper uint32 = 0x917e8c7e

type shrineOryxRoute struct {
	ID, Name  string
	Registry  uint32
	MapBubble int32
}

var shrineOryxRoutes = []shrineOryxRoute{
	{"gate-entry", "pt_entry", shrineOryxGatehouse, 12},
	{"gate-ledge", "pt_ledge", shrineOryxGatehouse, 12},
	{"gate-temple", "pt_temple", shrineOryxGatehouse, 12},
	{"gate-hall", "pt_hall", shrineOryxGatehouse, 12},
	{"wisdom-fallen", "pt_wisdom_fallen", shrineOryxMission, 13},
	{"wisdom-neck", "pt_neck", shrineOryxWisdom, 13},
	{"wisdom-reactor", "pt_reactor", shrineOryxWisdom, 13},
	{"reactor-entry", "pt_entry", shrineOryxReactor, 9},
	{"reactor-storage", "pt_storage", shrineOryxReactor, 9},
	{"reactor-foyer", "pt_foyer", shrineOryxReactor, 9},
}

func shrineOryxRouteCommands(scene string) []storySensorCommand {
	bubble := int32(0)
	switch scene {
	case "gatehouse":
		bubble = 12
	case "wisdom":
		bubble = 13
	case "shrine":
		bubble = 9
	}
	var commands []storySensorCommand
	for _, route := range shrineOryxRoutes {
		if route.MapBubble == bubble {
			commands = append(commands, storySensorCommand{Role: 1, Registry: route.Registry, Name: route.Name, Family: 29, State: TriggerInitialState{Enabled: true}})
		}
	}
	return commands
}

func shrineOryxMusicCommands(id string, snapshot map[string]any) ([]storySensorCommand, bool) {
	switch id {
	case "music/intro":
		if snapshot["scene"] != "route-1" || snapshot["introPresentationActive"] != true {
			return nil, true
		}
		return []storySensorCommand{primarySequenceCommand(shrineOryxHelper, "seq_music_intro", 0)}, true
	case "music/intro-stop":
		return []storySensorCommand{stopSequenceCommand(shrineOryxHelper, "seq_music_intro")}, true
	case "music/2", "music/4":
		if snapshot["scene"] != "shrine" || snapshot["completed"] == true || snapshot["interrupted"] == true || snapshot["shrineReached"] != true || snapshot["sardokDefeated"] == true || id == "music/4" && snapshot["chamberCleared"] != true {
			return nil, true
		}
		mask := uint32(2)
		if id == "music/4" {
			mask = 4
		}
		return []storySensorCommand{primarySequenceCommand(shrineOryxHelper, "seq_music_reactor", 0, mask)}, true
	case "music/stop":
		// Descriptor80d4d41a secondary6b2b4ac0 selects a26a34dd=2f056c5d,
		// releases its target after the authored20s and resets its own State.
		return []storySensorCommand{stopSequenceCommand(shrineOryxHelper, "seq_music_reactor")}, true
	}
	return nil, false
}

func shrineOryxRetirePopulations(snapshot map[string]any, restart bool) ([]storySensorCommand, error) {
	var commands []storySensorCommand
	for _, id := range shrineOryxApproachOrder {
		batch, err := shrineOryxApproachCommands(id, snapshot, true)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	}
	for _, id := range []string{"wisdom", "chamber", "minions-initial", "reinforcements-1", "reinforcements-2"} {
		batch, err := shrineOryxCohortState(id, snapshot, true)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	}
	if restart {
		for _, id := range []string{"frigoris", "sardok"} {
			batch, err := shrineOryxFixed(id, true)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
	} else {
		// Completion stops replenishment without disposing allocated fixed actors.
		retained := commands[:0]
		for _, command := range commands {
			if command.Family == 2 {
				continue
			}
			command.Restart = false
			retained = append(retained, command)
		}
		commands = retained
	}
	return commands, nil
}

func shrineOryxApproachScene(id string) (string, error) {
	encounter, ok := shrineOryxApproaches[id]
	if !ok {
		return "", fmt.Errorf("unknown Shrine approach %q", id)
	}
	switch encounter.MapBubble {
	case 12:
		return "gatehouse", nil
	case 13:
		return "wisdom", nil
	case 9:
		return "shrine", nil
	}
	return "", fmt.Errorf("unknown Shrine approach map %d", encounter.MapBubble)
}
