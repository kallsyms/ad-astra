package bap

import (
	"context"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

const (
	nexusRegistry         uint32 = 0x0a302429
	nexusUpperRegistry    uint32 = 0x97438d09
	nexusEntranceRegistry uint32 = 0x9cf47ad5
	nexusDialogueRegistry uint32 = 0xa8608b10
	// Native C12 takes initializer80801333+10 through actor runtime+38.
	nexusSekrionCombatant uint32 = 0x04d9ce0e
	nexusEngineeringScene int32  = 7 * 8
	nexusRuinsScene       int32  = 27 * 8
)

func nexusDefinition() activityDefinition {
	return nexusActivityDefinition(306, 14)
}

func nexusActivityDefinition(node int16, level uint8) activityDefinition {
	spec := nexusSpec()
	definition := activityDefinition{
		Kind: "nexus", Catalog: "nexus", WorldCatalog: "venus_world", Destination: "venus",
		RespawnRestriction: nexusRespawnRestrictionPolicy(),
		MissionLevel:       level, StoryProtocol: true, PrimaryHostsPrivateGlobals: true,
		PrimaryHostsPrivateAreas: true, Completes: true, Mission: nexusRecoveryAdapter(spec.adapter()),
		Global: ActivityGlobalDefinition{
			ActivityIdentifier: "venus_portal_1", BubbleCount: 29, DisabledBubbles: []int{14, 19},
			// The guide establishes Ishtar Commons; a named spawn group remains
			// unresolved, so native selection uses its authored default.
			InitialInsertion: 15 * 8, InitialSpawnHash: EmptyDefinitionHash,
			PrimaryChecksum: 0x6fffdf97, WorldChecksum: 0xe24950ec,
			InitialVariables: missionObjectiveVariables(),
		},
	}
	definition.Checkpoints = spec.checkpointPolicy(installedStrikeActivities[node].Selection,
		map[string]checkpointEncounter{
			"engineering": {Scene: checkpointScenePolicy{Index: nexusEngineeringScene, Registry: strikeCommonRegistry, EntryPhaseIndex: 1}, Phases: []string{"servitors", "travel"}},
			"dig_site":    {Scene: checkpointScenePolicy{Index: 40, Registry: strikeCommonRegistry, EntryPhaseIndex: 2}, Phases: []string{"travel"}},
			"ruins":       {Scene: checkpointScenePolicy{Index: nexusRuinsScene, Registry: strikeCommonRegistry, EntryPhaseIndex: 3}, Phases: []string{"guards", "boss"}},
		}, 4*time.Second, nexusLifetime)
	return definition
}

func nexusSpec() authoredStrikeSpec {
	// The common player binding accompanies retained, acknowledged scene
	// reconciliation; arrival does not depend on a later player sense change.
	player := authoredStrikeBinding{ID: "player", Registry: strikeCommonRegistry, Name: "players[0]", Family: 12}
	engineering := authoredStrikeScene{ID: "engineering", Index: nexusEngineeringScene, Bindings: []authoredStrikeBinding{player}}
	for i := 1; i <= 3; i++ {
		engineering.Bindings = append(engineering.Bindings, authoredStrikeBinding{
			ID: fmt.Sprintf("servitor_%d", i), Registry: nexusRegistry,
			Name: fmt.Sprintf("engineering_phase.sq_objective%02d", i), Family: 1,
		})
	}
	for _, effect := range []string{"nexus_engineering", "nexus_servitors_2", "nexus_engineering_clear"} {
		for _, group := range nexusApproachGroups[effect] {
			engineering.Bindings = append(engineering.Bindings, authoredStrikeBinding{
				ID: "optional:" + group.Name, Registry: group.Registry, Name: group.Name, Family: 1})
		}
	}
	digSite := authoredStrikeScene{ID: "dig_site", Index: 40, Bindings: []authoredStrikeBinding{player}}
	for _, group := range nexusApproachGroups["nexus_dig_site"] {
		digSite.Bindings = append(digSite.Bindings, authoredStrikeBinding{
			ID: "optional:" + group.Name, Registry: group.Registry, Name: group.Name, Family: 1})
	}
	ruins := authoredStrikeScene{ID: "ruins", Index: nexusRuinsScene, Bindings: []authoredStrikeBinding{player}}
	for i := 1; i <= 6; i++ {
		ruins.Bindings = append(ruins.Bindings, authoredStrikeBinding{
			ID: fmt.Sprintf("guard_%d", i), Registry: nexusRegistry,
			Name: fmt.Sprintf("ruins_phase.sq_boss_guard%02d", i), Family: 1,
		})
	}
	for _, group := range nexusApproachGroups["nexus_guards"] {
		ruins.Bindings = append(ruins.Bindings, authoredStrikeBinding{
			ID: "optional:" + group.Name, Registry: group.Registry, Name: group.Name, Family: 1})
	}
	ruins.Bindings = append(ruins.Bindings, authoredStrikeBinding{ID: "sekrion", Registry: nexusRegistry,
		Name: "ruins_phase.sq_boss__ultra_hydra", Family: 2, CombatantHash: nexusSekrionCombatant, TrackActorAvailability: true})
	ruins.Bindings = append(ruins.Bindings,
		authoredStrikeBinding{ID: "upper_ledge", Registry: nexusRegistry, Name: "ruins_phase.pm_enforcer", Family: 28},
		authoredStrikeBinding{ID: "overlook", Registry: nexusDialogueRegistry,
			Name: "md_s1_m3_d010_trigger._player_trigger", Family: 29},
		authoredStrikeBinding{ID: "enforcer", Registry: nexusRegistry, Name: "ruins_phase.sq_boss_enforcer", Family: 1})
	return authoredStrikeSpec{
		Catalog: "nexus", Definition: game.NexusDefinition, ResultsPhaseIndex: 4,
		Scenes: []authoredStrikeScene{
			{ID: "commons", Index: 120, Bindings: []authoredStrikeBinding{player}}, engineering,
			digSite, ruins,
		},
		Initialize: nexusInitialize, Effects: nexusEffects,
		Schedule: func(ctx context.Context, activity *activityInstance) { activity.scheduleNexusDeadline(ctx) },
		CompletionRewards: func(instance, character, class string, level int) ([]uint16, error) {
			return investment.OrdinaryStrikeRewards("nexus", instance, character, class, level)
		},
	}
}

func nexusLifetime(phase int32) ActivityLifetimeState {
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.PhaseIndex = phase
	switch phase {
	case 0, 1:
		life.PhaseHash, life.MapBubble = authoredPhaseHash("engineering_phase"), 7
	case 2:
		life.PhaseHash, life.MapBubble = authoredPhaseHash("dig_site_phase"), 5
	case 3:
		life.PhaseHash, life.MapBubble = authoredPhaseHash("ruins_phase"), 27
	}
	return life
}

func nexusInitialize(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{strikeCommonRegistry, nexusRegistry, nexusUpperRegistry, nexusEntranceRegistry, 0x5de7d8e2},
		Lifetime:   nexusLifetime(0), EnableTriggers: true,
	})
	if err != nil {
		return nil, nil, err
	}
	commands, err = ordinaryStrikePresentationInitial("nexus", scene, commands)
	if err != nil {
		return nil, nil, err
	}
	music, err := stoppedSequenceInitialCommands(scene, nexusDialogueRegistry, "music01")
	if err != nil {
		return nil, nil, err
	}
	commands = append(commands, music...)
	switch scene.MapBubble {
	case 7:
		commands = append(commands, nexusDoorInitial())
	case 27:
		commands = append(commands, storySensorCommand{Role: 1, Registry: nexusDialogueRegistry,
			Name: "md_s1_m3_d010_trigger._player_trigger", Family: 29, State: TriggerInitialState{Enabled: true}})
		commands = append(commands, nexusCommand("ruins_phase.sq_boss__ultra_hydra", 2, ActorSensorState{}),
			nexusCommand("ruins_phase.ho_invincible", 24, HolderSensorState{Filter: nullSensorReference()}),
			nexusCommand("ruins_phase.pm_enforcer", 28, PlayerMonitorState{Filter: nullSensorReference()}))
	}
	return annotations, commands, nil
}

func nexusCommand(name string, family int, state missionSensorState) storySensorCommand {
	return storySensorCommand{Role: 1, Registry: nexusRegistry, Name: name, Family: family, State: state}
}

func nexusDoorInitial() storySensorCommand {
	// The authored engineering door uses the ordinary object device component.
	// Constructor state is distinct from later revision-preserving reversals.
	return nexusCommand("engineering_phase.o_portal_end_door", 4, ObjectInitialState{
		Enabled: true, Arguments: []ObjectInitialArgument{{Fields: &ObjectArgumentFields{
			Channel0Revision: 1, Channel0Target: 1, Channel2Revision: 1,
		}}},
	})
}

func nexusDoor(open bool) storySensorCommand {
	return objectDeviceMotion(nexusRegistry, "engineering_phase.o_portal_end_door", open)
}

func nexusEffects(command game.Command, snapshot map[string]any) ([]storySensorCommand, error) {
	if commands, handled, err := ordinaryStrikePresentationCommands("nexus", command.Type+"/"+command.Objective); handled {
		return commands, err
	}
	if command.Type == "objective.activate" {
		return nexusObjective(command.Objective, snapshot)
	}
	if command.Type == "encounter.activate" {
		switch command.Objective {
		case "nexus_recover_sekrion":
			if snapshot["scene"] != "ruins" || snapshot["phase"] != "boss" || snapshot["completed"] == true {
				return nil, nil
			}
			// F2 owns this allocation lifetime independently of its zero-demand
			// parent. Recovery must not replace surviving support generations.
			actor := nexusCommand("ruins_phase.sq_boss__ultra_hydra", 2, ActorSensorState{Enabled: true})
			actor.Restart = true
			return []storySensorCommand{actor}, nil
		case "nexus_music_2":
			return []storySensorCommand{primarySequenceCommand(nexusDialogueRegistry, "music01", 0, 2)}, nil
		case "nexus_music_4":
			return []storySensorCommand{primarySequenceCommand(nexusDialogueRegistry, "music01", 0, 4)}, nil
		case "nexus_music_stop":
			// The authored secondary bank event selects its ending branch and
			// owns the delayed stop. Do not reproduce that delay on the server.
			return []storySensorCommand{stopSequenceCommand(nexusDialogueRegistry, "music01")}, nil
		}
		return nexusPopulationForSnapshot(command.Objective, snapshot)
	}
	return nil, fmt.Errorf("unsupported Nexus projection %s/%s", command.Type, command.Objective)
}

func nexusObjective(name string, snapshot map[string]any) ([]storySensorCommand, error) {
	var objective string
	phase := int32(0)
	state := initialPlayerObjectiveState()
	state.Phase = 3
	state.Waypoints = objectiveWaypoints(nexusWaypoint(name))
	switch name {
	case "nexus_engineering":
		objective = "engineering_phase.engineering_bubble_objective._player_objective"
	case "nexus_servitors":
		objective, phase = "engineering_phase.kill_squad_engineering._player_objective", 1
		completed := int32(0)
		if squads, ok := snapshot["squads"].(map[string]any); ok {
			for i := 1; i <= 3; i++ {
				if squad, ok := squads[fmt.Sprintf("servitor_%d", i)].(map[string]any); ok && squad["cleared"] == true {
					completed++
				}
			}
		}
		state.Completed, state.Required = &completed, resourcePointer(int32(3))
	case "nexus_travel":
		objective, phase = "dig_site_phase.trigger_volume_dig_site._player_objective", 2
	case "nexus_guards", "nexus_boss":
		objective, phase = "ruins_phase.kill_squad_ruins._player_objective", 3
	default:
		return nil, fmt.Errorf("unknown Nexus objective %q", name)
	}
	life := nexusLifetime(phase)
	if name == "nexus_travel" && snapshot["scene"] == "engineering" && snapshot["engineeringComplete"] == true {
		// Retail Find the Nexus keeps the skull inside N/GEN after the
		// Servitors. The Dig Site waypoint is not the current restriction map.
		life.MapBubble = 7
	}
	commands := []storySensorCommand{
		{Role: 1, Registry: strikeCommonRegistry, Name: "lifetime", Family: 16, State: life},
	}
	for _, candidate := range []string{
		"engineering_phase.engineering_bubble_objective._player_objective",
		"engineering_phase.kill_squad_engineering._player_objective",
		"dig_site_phase.trigger_volume_dig_site._player_objective",
		"ruins_phase.kill_squad_ruins._player_objective",
	} {
		presentation := initialPlayerObjectiveState()
		if candidate == objective {
			presentation = state
		}
		commands = append(commands, nexusCommand(candidate, 32, presentation))
	}
	return commands, nil
}

// Scoped activity points and transforms are authored in config 80fec456.
// Their heights describe navigation markers, not safe player landing floors.
func nexusWaypoint(objective string) ObjectiveWaypoint {
	point := ObjectiveWaypoint{Kind: 1, Source: nullSensorReference(), MapBubble: 7,
		Target: SensorReference{nexusRegistry, 44, 201}, Position: [3]float32{-261.67422, -342.1113, 21.673735}}
	switch objective {
	case "nexus_servitors":
		point.Kind, point.Target.Index = 8, 203
		point.Position = [3]float32{-227.14842, -306.1459, 41.495827}
	case "nexus_travel":
		point.MapBubble, point.Target.Index = 5, 90
		point.Position = [3]float32{-130.35327, -169.66066, 21.330093}
	case "nexus_guards", "nexus_boss":
		point.Kind, point.MapBubble, point.Target.Index = 8, 27, 167
		point.Position = [3]float32{-36.87986, -241.44145, -20.733541}
	}
	return point
}
