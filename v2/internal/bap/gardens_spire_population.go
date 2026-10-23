package bap

import "fmt"

// Counts are original ordinary197 demand where retained in the AV fixture.
// Candidate tiers are alternatives, never quotas. Unobserved authored variants
// stay in the catalog; they are not all mandatory ordinary combat.
var gardensSpireCohorts = map[string]missionEncounter{
	"ambush-1": {9, gardensSpireGatehouse, "obj_gatehouse_m05", []missionEncounterGroup{
		{"sq_wave_1_a", 2, 0, []int16{0, 0, 0, 0}},
		{"sq_wave_1_b", 3, 1, []int16{1, 1, 1, 1}},
	}},
	"ambush-2": {9, gardensSpireGatehouse, "obj_gatehouse_m05", []missionEncounterGroup{
		{"sq_wave_2_a", 5, 2, []int16{2, 2}},
		{"sq_wave_2_b", 6, 3, []int16{1, 3}},
	}},
	"ambush-3": {9, gardensSpireGatehouse, "obj_gatehouse_m05", []missionEncounterGroup{
		{"sq_wave_3_a", 8, 4, []int16{2, 2}},
		{"sq_wave_3_b", 9, 5, []int16{1, 1, 2}},
	}},
	// The original owned gate action precedes these requests. They cannot be
	// prerequisites for enabling that action, and do not gate later travel.
	"post-gate": {9, gardensSpireGatehouse, "obj_gatehouse_m05", []missionEncounterGroup{
		{"sq_miniboss", 11, 6, []int16{1}},
		{"sq_miniboss_backup", 10, 7, []int16{1, 1}},
	}},
	"exit": {9, gardensSpireGatehouse, "obj_gatehouse_m05", []missionEncounterGroup{
		{"sq_exit_a", 12, 8, []int16{2, 1}},
		{"sq_exit_b", 13, 9, []int16{2}},
	}},
	"bridge": {28, gardensSpireWarbase, "obj_warbase_ch3", []missionEncounterGroup{
		// Retail enables A then B later. The intervening cause is unresolved;
		// retain both non-gating fixed cohorts at the close volume rather than
		// inventing a timer or assigning ambiguous same-name kill terminals.
		{"sq_bridge_a_a", 2, 1, []int16{0, 0, 0, 0}},
		{"sq_bridge_a_b", 2, 1, []int16{0, 0, 0, 0}},
		{"sq_bridge_b_a", 3, 2, []int16{3}},
		{"sq_lastline", 4, 3, []int16{2, 2}},
	}},
	"bridge-top": {28, gardensSpireWarbase, "obj_warbase_ch3", []missionEncounterGroup{
		{"sq_lastline_top_a", 5, 4, []int16{1}},
	}},
	"bridge-second": {28, gardensSpireWarbase, "obj_warbase_ch3", []missionEncounterGroup{
		{"sq_bridge_b_b", 3, 2, []int16{3}},
	}},
	"preboss": {28, gardensSpireWarbase, "obj_warbase_ch3", []missionEncounterGroup{
		{"sq_preboss1", 6, 5, []int16{3}},
		{"sq_preboss2", 7, 6, []int16{1, 1, 2}},
		{"sq_bridge_b_c", 3, 2, []int16{1, 1, 1, 1}},
	}},
	"primus": {28, gardensSpireWarbase, "obj_warbase_ch3", []missionEncounterGroup{
		{"sq_boss", 10, 8, []int16{0}},
		{"sq_boss_intro", 11, 9, []int16{2, 2}},
	}},
	"boss-wave-a": {28, gardensSpireWarbase, "obj_warbase_ch3", []missionEncounterGroup{
		{"sq_boss_wave_a", 12, 10, []int16{3, 1}},
	}},
	"boss-wave-b": {28, gardensSpireWarbase, "obj_warbase_ch3", []missionEncounterGroup{
		{"sq_boss_wave_b", 12, 10, []int16{3, 1}},
	}},
	"boss-reinforce": {28, gardensSpireWarbase, "obj_warbase_ch3", []missionEncounterGroup{
		{"sq_boss_reinforce", 11, 9, []int16{2}},
	}},
}

var gardensSpireCohortOrder = []string{"ambush-1", "ambush-2", "ambush-3", "post-gate", "exit", "bridge", "bridge-top", "bridge-second", "preboss", "primus", "boss-wave-a", "boss-wave-b", "boss-reinforce"}

type gardensSpireFixedActor struct {
	ID, Name, Squad  string
	Registry, Member uint32
	Combatant        uint32
	Map              int32
	SquadIndex       int
}

// Named fixed members have zero duplicate dynamic demand. Pilots and their
// passenger lifecycle remain inactive; they are not invented combat gates.
var gardensSpireFixedActors = []gardensSpireFixedActor{
	{"wave1-psion1", "sq_wave_1_a__psion1", "sq_wave_1_a", gardensSpireGatehouse, 0x0a6f29f5, 0xf7dc0d3c, 9, 7},
	{"wave1-psion2", "sq_wave_1_a__psion2", "sq_wave_1_a", gardensSpireGatehouse, 0x0a6f29f6, 0xf7dc0d3c, 9, 7},
	{"wave1-leg1", "sq_wave_1_a__leg1", "sq_wave_1_a", gardensSpireGatehouse, 0x013eb5e8, 0x06508b47, 9, 7},
	{"wave1-leg2", "sq_wave_1_a__leg2", "sq_wave_1_a", gardensSpireGatehouse, 0x013eb5eb, 0x06508b47, 9, 7},
	{"bridge-a-leg1", "sq_bridge_a_a__leg1", "sq_bridge_a_a", gardensSpireWarbase, 0x013eb5e8, 0x06508b47, 28, 2},
	{"bridge-a-leg2", "sq_bridge_a_a__leg2", "sq_bridge_a_a", gardensSpireWarbase, 0x013eb5eb, 0x06508b47, 28, 2},
	{"bridge-a-leg3", "sq_bridge_a_a__leg3", "sq_bridge_a_a", gardensSpireWarbase, 0x013eb5ea, 0x06508b47, 28, 2},
	{"bridge-a-leg4", "sq_bridge_a_a__leg4", "sq_bridge_a_a", gardensSpireWarbase, 0x013eb5ed, 0x06508b47, 28, 2},
	{"bridge-b-leg1", "sq_bridge_a_b__leg1", "sq_bridge_a_b", gardensSpireWarbase, 0x013eb5e8, 0x06508b47, 28, 7},
	{"bridge-b-leg2", "sq_bridge_a_b__leg2", "sq_bridge_a_b", gardensSpireWarbase, 0x013eb5eb, 0x06508b47, 28, 7},
	{"bridge-b-leg3", "sq_bridge_a_b__leg3", "sq_bridge_a_b", gardensSpireWarbase, 0x013eb5ea, 0x06508b47, 28, 7},
	{"bridge-b-leg4", "sq_bridge_a_b__leg4", "sq_bridge_a_b", gardensSpireWarbase, 0x013eb5ed, 0x06508b47, 28, 7},
	{"primus", "sq_boss__boss", "sq_boss", gardensSpireWarbase, 0x5cfe4c22, 0x3b95390b, 28, 25},
}

func gardensSpireCohortCommands(id string, snapshot map[string]any) ([]storySensorCommand, error) {
	cohort, ok := gardensSpireCohorts[id]
	if !ok {
		return nil, fmt.Errorf("unknown Garden's Spire cohort %q", id)
	}
	scene, err := destinationPackageScene("gardens-spire", cohort.MapBubble*8)
	if err != nil {
		return nil, err
	}
	cleared, _ := snapshot["clearedGroups"].(map[string]any)
	actors, _ := snapshot["clearedActors"].(map[string]any)
	var commands []storySensorCommand
	for _, group := range cohort.Groups {
		members, err := missionSquadMembers("gardens-spire", scene, cohort.Registry, group.Name)
		if err != nil {
			return nil, err
		}
		counts := append([]int16(nil), group.Counts...)
		if cleared[group.Name] == true {
			counts = make([]int16, len(counts))
		}
		definition := missionSquadDefinition{Registry: cohort.Registry, Name: group.Name,
			Objective: cohort.Objective, Selector: group.Selector, Attachment: group.Attachment, Members: members}
		for _, actor := range gardensSpireFixedActors {
			if actor.Registry == cohort.Registry && actor.Squad == group.Name {
				definition.FixedActors = append(definition.FixedActors, missionFixedActorDefinition{Name: actor.Name, SquadIndex: actor.SquadIndex,
					MemberNameHash: actor.Member, State: ActorSensorState{Enabled: actors[actor.ID] != true}})
			}
		}
		batch, err := missionSquadCommands(scene, definition, counts, true)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}

func gardensSpireSceneMap(snapshot map[string]any) int32 {
	switch snapshot["scene"] {
	case "barrens":
		return 18
	case "rubicon":
		return 20
	case "mesa":
		return 14
	case "gatehouse":
		return 9
	case "warbase":
		return 28
	default:
		return -1
	}
}

func gardensSpireTriggerEnabled(id string, snapshot map[string]any) bool {
	switch id {
	case "rubicon":
		return snapshot["rubiconReached"] != true && snapshot["towerScanned"] != true
	case "mesa":
		return snapshot["rubiconReached"] == true && snapshot["mesaReached"] != true && snapshot["towerScanned"] != true
	case "gatehouse":
		return snapshot["towerScanned"] == true && snapshot["gatehouseReached"] != true
	case "wall":
		return snapshot["gatehouseReached"] == true && snapshot["wallReached"] != true
	case "warbase":
		return snapshot["gateScanned"] == true && snapshot["warbaseReached"] != true
	case "ascend":
		return snapshot["warbaseReached"] == true && snapshot["ascended"] != true
	case "bridge-close", "bridge-spawn", "bridge-second", "preboss":
		flag := map[string]string{"bridge-close": "bridgeCloseReached", "bridge-spawn": "bridgeSpawnReached", "bridge-second": "bridgeSecondReached", "preboss": "prebossReached"}[id]
		return snapshot["warbaseReached"] == true && snapshot["wakeScanned"] != true && snapshot[flag] != true
	default:
		return false
	}
}

func gardensSpireTriggerCommands(mapBubble int32, snapshot map[string]any) []storySensorCommand {
	var commands []storySensorCommand
	for _, trigger := range gardensSpireTriggers {
		if trigger.Map == mapBubble {
			commands = append(commands, storySensorCommand{Role: 1, Registry: trigger.Registry, Name: trigger.Name,
				Family: 29, State: TriggerInitialState{Enabled: snapshot["completed"] != true && gardensSpireTriggerEnabled(trigger.ID, snapshot)}})
		}
	}
	return commands
}

func gardensSpirePhysicalCommands(mapBubble int32, snapshot map[string]any, cold bool) ([]storySensorCommand, error) {
	var commands []storySensorCommand
	appendDoor := func(registry uint32, name string, open bool) error {
		target := float32(0)
		if open {
			target = 1
		}
		targets := []DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: target}}
		command := storySensorCommand{Role: 1, Registry: registry, Name: name, Family: 4}
		if cold {
			state, err := (ObjectInitialState{Enabled: true}).withDeviceChannelTargets(targets)
			if err != nil {
				return err
			}
			command.State = state
		} else {
			command.DeviceTargets = targets
		}
		commands = append(commands, command)
		return nil
	}
	if mapBubble == 9 {
		if err := appendDoor(gardensSpireGatehouse, "ambush_door", snapshot["gateScanned"] == true); err != nil {
			return nil, err
		}
		if err := appendDoor(gardensSpireGatehouse, "o_device_invis_ambush", snapshot["gateScanned"] == true); err != nil {
			return nil, err
		}
		for _, name := range []string{"mc_door_a", "mc_door_b", "mc_door_left", "mc_door_right"} {
			if err := appendDoor(gardensSpireGatehouse, name, snapshot["wallReached"] == true); err != nil {
				return nil, err
			}
		}
	} else if mapBubble == 28 {
		if err := appendDoor(gardensSpireMission, "phase_8_warbase.o_minoeye_cage", snapshot["wakeScanned"] == true); err != nil {
			return nil, err
		}
		// These declared props stay separate from interaction authority. Their
		// presentation demand is reconstruction, not an interaction receipt.
		for _, name := range []string{"specops_warbase_key.vex_pillar", "specops_warbase_key.o_cable"} {
			commands = append(commands, storySensorCommand{Role: 1, Registry: gardensSpireWarbase, Name: name,
				Family: 4, State: ObjectInitialState{Enabled: true}})
		}
		for _, name := range []string{"specops_warbase_key.o_laser", "specops_warbase_key.garden_key"} {
			commands = append(commands, storySensorCommand{Role: 1, Registry: gardensSpireWarbase, Name: name,
				Family: 4, State: ObjectInitialState{Enabled: snapshot["wakeScanned"] == true && snapshot["claimScanned"] != true}})
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: gardensSpireWarbase, Name: "specops_warbase_key.o_minotaur_eye",
			Family: 4, State: ObjectInitialState{Enabled: snapshot["claimScanned"] != true}})
	}
	return commands, nil
}

func gardensSpirePopulation(id string, snapshot map[string]any) ([]storySensorCommand, error) {
	mapBubble := gardensSpireSceneMap(snapshot)
	interactionID := ""
	for _, interaction := range gardensSpireInteractions {
		if interaction.ID == id && interaction.Map == mapBubble {
			interactionID = id
		}
	}
	commands, err := gardensSpireInteractionCommands(mapBubble, interactionID, snapshot)
	if err != nil {
		return nil, err
	}
	commands = append(commands, gardensSpirePlayerTokens(interactionID))
	commands = append(commands, gardensSpireTriggerCommands(mapBubble, snapshot)...)
	physical, err := gardensSpirePhysicalCommands(mapBubble, snapshot, false)
	if err != nil {
		return nil, err
	}
	commands = append(commands, physical...)
	for _, interaction := range gardensSpireInteractions {
		if interaction.Map == mapBubble && snapshot[interaction.ID+"Scanned"] == true {
			commands = append(commands, storySensorCommand{Role: interaction.Role, Registry: interaction.Registry,
				Name: interaction.Name, Family: 4, DeviceTargets: []DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: 1}}})
		}
	}
	if mapBubble == 28 {
		// A true replacement core needs all earned cohorts, while common squad
		// projection preserves generations and observed consumption on refresh.
		for _, issued := range []struct{ ID, Flag string }{
			{"bridge", "bridgeCloseReached"}, {"bridge-top", "bridgeSpawnReached"},
			{"bridge-second", "bridgeSecondReached"}, {"preboss", "prebossReached"},
			{"primus", "wakeScanned"}, {"boss-wave-a", "bossWaveA"},
			{"boss-wave-b", "bossWaveB"}, {"boss-reinforce", "bossReinforced"},
		} {
			if snapshot[issued.Flag] != true {
				continue
			}
			batch, err := gardensSpireCohortCommands(issued.ID, snapshot)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
		if _, ok := gardensSpireCohorts[id]; ok {
			return commands, nil
		}
	} else if _, ok := gardensSpireCohorts[id]; ok {
		batch, err := gardensSpireCohortCommands(id, snapshot)
		if err != nil {
			return nil, err
		}
		return append(commands, batch...), nil
	}
	if mapBubble == 9 && snapshot["gateScanned"] == true {
		// Restore the issued optional cohort independently of travel. Existing
		// authority retains its generation/consumption; complete observed groups
		// project zero demand, including on replacement cores.
		batch, err := gardensSpireCohortCommands("post-gate", snapshot)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	}
	switch id {
	case "travel", "refresh", "rubicon", "mesa", "tower", "gatehouse", "wall", "gate", "warbase", "ascend", "wake", "claim", "finished":
		return commands, nil
	default:
		return nil, fmt.Errorf("unknown Garden's Spire encounter %q", id)
	}
}
