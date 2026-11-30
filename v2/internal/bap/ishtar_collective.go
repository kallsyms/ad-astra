package bap

import (
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	ishtarMission         uint32 = 0x6d4a34f4
	ishtarCliffs          uint32 = 0xb9d50318
	ishtarCampus          uint32 = 0x4e2c28e6
	ishtarAnalyzeToken    uint32 = 0x6f75442b
	ishtarCorePickupToken uint32 = 0x8c52c41d
)

var ishtarCollectiveSelection = DirectorSelection{ActivityHash: 0xcaa57e4b, ActivityType: directorActivityTypeStory}

// The ordinary installed184 mission is separate from the old Venus startup
// survey. Core recovery requires the owned drop-consume report against the
// installed primary loot controller; a Cyclops death or squad quota is separate.
func ishtarCollectiveDefinition() activityDefinition {
	spec := ishtarCollectiveSpec()
	adapter := spec.adapter()
	adapter.Startup = &destinationStartupDefinition{
		ObjectiveRegistry: ishtarMission, ObjectiveName: "phase00.ch2m2_enter_bubble._player_objective",
		Playable:           WorldLoadReference{Unknown00: 1, Index: 80, Hash: 0xbac57d4b},
		InitialPhaseHash:   authoredNameHash("phase00"),
		PlayablePhaseIndex: 0, PlayablePhaseHash: authoredNameHash("phase00"),
	}
	definition := activityDefinition{
		RespawnRestriction: &missionRespawnRestrictionPolicy{Evaluate: ishtarCollectiveRespawnRestriction},
		Kind:               "ishtar-collective", Catalog: "ishtar-collective", WorldCatalog: "venus_world", Destination: "venus",
		MissionLevel: 11, StoryProtocol: true, Completes: true,
		PrimaryHostsPrivateGlobals: true, PrimaryHostsPrivateAreas: true, Adapter: adapter,
		Global: ActivityGlobalDefinition{
			ActivityIndex: 184, ActivityIdentifier: "act_venus_m02_southern_tides", BubbleCount: 29,
			DisabledBubbles: []int{14, 19},
			// This insertion/spawn is supported by the old ordinary184 capture.
			// It is not decoded from the scenario's startup header.
			InitialInsertion: 80, InitialSpawnHash: 0xbac57d4b,
			PrimaryChecksum: 0x31a42294, WorldChecksum: 0xe24950ec,
			InitialVariables: missionObjectiveVariables(),
		},
	}
	definition.Checkpoints = spec.checkpointPolicy(ishtarCollectiveSelection,
		map[string]checkpointEncounter{
			"cliffs": {Scene: checkpointScenePolicy{Index: 80, Registry: storyCommonRegistry, EntryPhaseIndex: 0},
				Phases: []string{"cyclops"}},
			"campus": {Scene: checkpointScenePolicy{Index: 168, Registry: storyCommonRegistry, EntryPhaseIndex: 2},
				Phases: []string{"clear_site", "analyze", "defense", "return_ghost"}},
		}, 4*time.Second, ishtarCollectiveLifetime)
	return definition
}

func ishtarCollectiveSpec() authoredStrikeSpec {
	player := authoredStrikeBinding{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12}
	cliffs := authoredStrikeScene{ID: "cliffs", Index: 80, Bindings: []authoredStrikeBinding{player,
		{ID: "mind-core-approach", ReportRole: 2, Registry: 0x7e8804eb,
			Name: "pt_vn02_010_s022", Family: 29},
		{ID: "core_pickup", Role: 1, ReportRole: 2, Registry: ishtarMission,
			Name: "phase00.ch2m2_collect_loot._loot", Family: 35, PickupToken: ishtarCorePickupToken},
		{ID: "cyclops", Role: 2, Catalog: "venus_world", Registry: ishtarCliffs,
			Name: "vex_dropship_m2_cyclops._squad[0]", Family: 1},
		{ID: "optional:cyclops_support", Role: 2, Catalog: "venus_world", Registry: ishtarCliffs,
			Name: "vex_dropship_m2_second_wave._squad[0]", Family: 1},
	}}
	campus := authoredStrikeScene{ID: "campus", Index: 168, Bindings: []authoredStrikeBinding{player,
		{ID: "analyze", Registry: ishtarMission, Name: "phase02.pf_ia_analyze._object", Family: 4,
			InteractionToken: ishtarAnalyzeToken},
		{ID: "return_ghost", Registry: ishtarMission, Name: "phase02.pf_po_return._player_trigger", Family: 29},
	}}
	seen := map[string]bool{}
	for _, effect := range []string{"clear_site", "wave_1", "wave_2", "wave_3"} {
		for _, group := range ishtarCollectiveEncounters[effect].Groups {
			if seen[group.Name] {
				continue
			}
			seen[group.Name] = true
			campus.Bindings = append(campus.Bindings, authoredStrikeBinding{ID: group.Name,
				Registry: ishtarCampus, Name: group.Name, Family: 1})
		}
	}
	return authoredStrikeSpec{
		Catalog: "ishtar-collective", Definition: game.IshtarCollectiveDefinition, ResultsPhaseIndex: 4,
		Scenes:     []authoredStrikeScene{cliffs, {ID: "ruins", Index: 224, Bindings: []authoredStrikeBinding{player}}, campus},
		Initialize: venusMarsPresentationInitializer(0x7e8804eb, ishtarCollectiveInitialize), Effects: ishtarCollectiveEffects,
	}
}

func ishtarCollectiveLifetime(index int32) ActivityLifetimeState {
	lifetime := initialActivityLifetimeState(ActivityLifetimePlaying)
	lifetime.PhaseIndex = index
	phases := []string{"phase00", "phase_goto_tides", "phase01", "phase02"}
	if index >= 0 && int(index) < len(phases) {
		lifetime.PhaseHash = authoredNameHash(phases[index])
		lifetime.MapBubble = 21
		if index == 0 {
			lifetime.MapBubble = 10
		}
	}
	return lifetime
}

func ishtarCollectiveLoot(enabled bool) storySensorCommand {
	// Auth80802317 has no sense state. Unknown0C remains zero; it is not a
	// collected-core count. Enable before the required death, not afterwards.
	return storySensorCommand{Role: 1, Registry: ishtarMission,
		Name: "phase00.ch2m2_collect_loot._loot", Family: 35,
		State: LootSensorState{Enabled: enabled, Source: nullSensorReference()}}
}

func ishtarCollectiveAnalyze(enabled bool) []storySensorCommand {
	object := initialFilteredInteraction(StorySensorKey{ishtarMission, 33, 30})
	object.Enabled = enabled
	return []storySensorCommand{
		{Role: 1, Registry: ishtarMission, Name: "phase02.pf_ia_analyze._object_filter", Family: 33,
			State: interactionTokenFilter(ishtarAnalyzeToken)},
		{Role: 1, Registry: ishtarMission, Name: "phase02.pf_ia_analyze._object", Family: 4, State: object},
	}
}

func ishtarCollectivePlayerTokens(id string) storySensorCommand {
	tokens := []uint32{}
	if id == "analyze" {
		tokens = append(tokens, ishtarAnalyzeToken)
	}
	return storySensorCommand{Role: 1, Registry: storyCommonRegistry, Name: "players[0]", Family: 12, PlayerTokens: &tokens}
}

func ishtarCollectiveReturnTrigger(enabled bool) storySensorCommand {
	return storySensorCommand{Role: 1, Registry: ishtarMission, Name: "phase02.pf_po_return._player_trigger",
		Family: 29, State: TriggerInitialState{Enabled: enabled}}
}

func ishtarCollectiveInitialize(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	life := ishtarCollectiveLifetime(0)
	life.MapBubble = scene.MapBubble
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{storyCommonRegistry, ishtarMission, ishtarCampus},
		Lifetime:   life,
	})
	if err != nil {
		return nil, nil, err
	}
	// Cold initialization applies State directly. PlayerTokens belongs to
	// serving phase projection after the current player has been admitted.
	commands = append(commands, ishtarCollectiveLoot(false))
	music, err := stoppedSequenceInitialCommands(scene, 0x7e8804eb, "seq_act_venus_m2_cue1_music")
	if err != nil {
		return nil, nil, err
	}
	commands = append(commands, music...)
	if scene.MapBubble == 10 && scene.StateIndex == 0 {
		commands = append(commands, ishtarCollectiveApproachTrigger(false))
	}
	if scene.MapBubble == 21 && scene.StateIndex == 0 {
		commands = append(commands, ishtarCollectiveAnalyze(false)...)
		commands = append(commands, ishtarCollectiveReturnTrigger(false))
		commands = append(commands, storySensorCommand{Role: 1, Registry: ishtarMission,
			Name: "phase02.o_m02_terminal_cage", Family: 4, State: ObjectInitialState{Enabled: true}})
	}
	return annotations, commands, nil
}

func ishtarCollectiveEffects(command game.Command, _ map[string]any) ([]storySensorCommand, error) {
	if commands, handled, err := venusMarsPresentationCommands(0x7e8804eb, command); handled {
		return commands, err
	}
	switch command.Type {
	case "objective.activate":
		return ishtarCollectiveObjective(command.Objective)
	case "encounter.activate":
		switch command.Objective {
		case "music/defense":
			return []storySensorCommand{primarySequenceCommand(0x7e8804eb, "seq_act_venus_m2_cue1_music", 0, 4|8)}, nil
		case "music/stop":
			// Its secondary event selects the ending and owns the 20s tail.
			return []storySensorCommand{stopSequenceCommand(0x7e8804eb, "seq_act_venus_m2_cue1_music")}, nil
		}
		commands, err := ishtarCollectivePopulation(command.Objective)
		if err == nil && (command.Objective == "cyclops" || command.Objective == "collect_core" || command.Objective == "campus") {
			commands = append(commands, ishtarCollectiveApproachTrigger(command.Objective == "cyclops"))
		}
		return commands, err
	default:
		return nil, fmt.Errorf("unsupported Ishtar projection %s/%s", command.Type, command.Objective)
	}
}

func ishtarCollectiveApproachTrigger(enabled bool) storySensorCommand {
	return storySensorCommand{Role: 1, Registry: 0x7e8804eb, Name: "pt_vn02_010_s022",
		Family: 29, State: TriggerInitialState{Enabled: enabled}}
}

func ishtarCollectiveObjective(id string) ([]storySensorCommand, error) {
	type presentation struct {
		ID, Name string
		Phase    int32
		Point    int16
		Bubble   int32
		Position [3]float32
	}
	// These are exact installed HUD points. They do not qualify player landings.
	objectives := []presentation{
		{"cyclops", "phase00.ch2m2_enter_bubble._player_objective", 0, 61, 10, [3]float32{-225.36737, -702.81653, 15.5487175}},
		{"collect_core", "phase00.ch2m2_collect_loot._player_objective", 0, 46, 10, [3]float32{-224.82095, -702.81653, 15.5487175}},
		{"campus", "phase_goto_tides.southern_tides_objective._player_objective", 1, 36, 21, [3]float32{374.95810, -453.70065, 4.0403614}},
		{"clear_site", "phase01.pf_po_secure._player_objective", 2, 40, 21, [3]float32{352.70059, -443.41583, 0.42414045}},
		{"analyze", "phase02.pf_po_analyze._player_objective", 3, 35, 21, [3]float32{366.63855, -419.24078, 4.036797}},
		{"defense", "phase02.pf_po_defend._player_objective", 3, 35, 21, [3]float32{366.63855, -419.24078, 4.036797}},
		{"return_ghost", "phase02.pf_po_return._player_objective", 3, 50, 21, [3]float32{366.63855, -419.24078, 4.0367966}},
	}
	var commands []storySensorCommand
	found := false
	for _, objective := range objectives {
		state := initialPlayerObjectiveState()
		if objective.ID == id {
			found = true
			state.Phase = 3
			state.Waypoints = objectiveWaypoints(ObjectiveWaypoint{Kind: 1, Source: nullSensorReference(),
				Target: SensorReference{ishtarMission, 44, objective.Point}, MapBubble: objective.Bubble, Position: objective.Position})
			commands = append(commands, storySensorCommand{Role: 1, Registry: storyCommonRegistry,
				Name: "lifetime", Family: 16, State: ishtarCollectiveLifetime(objective.Phase)})
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: ishtarMission,
			Name: objective.Name, Family: 32, State: state})
	}
	if !found {
		return nil, fmt.Errorf("unknown Ishtar objective %q", id)
	}
	return append(commands, ishtarCollectivePlayerTokens(id)), nil
}
