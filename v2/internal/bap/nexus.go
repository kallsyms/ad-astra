package bap

import (
	"context"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

const (
	nexusRegistry       uint32 = 0x0a302429
	nexusCommonRegistry uint32 = 0xf29221f5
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
		MissionLevel: level, StoryProtocol: true, PrimaryHostsPrivateGlobals: true,
		PrimaryHostsPrivateAreas: true, Completes: true, Mission: spec.adapter(),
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
			"engineering": {Scene: checkpointScenePolicy{Index: nexusEngineeringScene, Registry: nexusCommonRegistry, EntryPhaseIndex: 1}, Phases: []string{"servitors"}},
			"ruins":       {Scene: checkpointScenePolicy{Index: nexusRuinsScene, Registry: nexusCommonRegistry, EntryPhaseIndex: 3}, Phases: []string{"guards", "boss"}},
		}, 4*time.Second, nexusLifetime)
	return definition
}

func nexusSpec() authoredStrikeSpec {
	// The common player binding accompanies retained, acknowledged scene
	// reconciliation; arrival does not depend on a later player sense change.
	player := authoredStrikeBinding{ID: "player", Registry: nexusCommonRegistry, Name: "players[0]", Family: 12}
	engineering := authoredStrikeScene{ID: "engineering", Index: nexusEngineeringScene, Bindings: []authoredStrikeBinding{player}}
	for i := 1; i <= 3; i++ {
		engineering.Bindings = append(engineering.Bindings, authoredStrikeBinding{
			ID: fmt.Sprintf("servitor_%d", i), Registry: nexusRegistry,
			Name: fmt.Sprintf("engineering_phase.sq_objective%02d", i), Family: 1,
		})
	}
	for _, effect := range []string{"nexus_engineering", "nexus_servitors_2"} {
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
	ruins.Bindings = append(ruins.Bindings, authoredStrikeBinding{ID: "sekrion", Registry: nexusRegistry,
		Name: "ruins_phase.sq_boss__ultra_hydra", Family: 2, CombatantHash: nexusSekrionCombatant})
	ruins.Bindings = append(ruins.Bindings,
		authoredStrikeBinding{ID: "upper_ledge", Registry: nexusRegistry, Name: "ruins_phase.pm_enforcer", Family: 28},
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
		Registries: []uint32{nexusCommonRegistry, nexusRegistry, 0x5de7d8e2},
		Lifetime:   nexusLifetime(0), EnableTriggers: true,
	})
	if err != nil {
		return nil, nil, err
	}
	switch scene.MapBubble {
	case 7:
		commands = append(commands, nexusDoorInitial())
	case 27:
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
	target := float32(0)
	if open {
		target = 1
	}
	return storySensorCommand{Role: 1, Registry: nexusRegistry,
		Name: "engineering_phase.o_portal_end_door", Family: 4,
		DeviceTargets: []DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: target}}}
}

func nexusEffects(command game.Command, snapshot map[string]any) ([]storySensorCommand, error) {
	if command.Type == "objective.activate" {
		return nexusObjective(command.Objective, snapshot)
	}
	if command.Type == "encounter.activate" {
		return nexusPopulation(command.Objective)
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
	commands := []storySensorCommand{
		{Role: 1, Registry: nexusCommonRegistry, Name: "lifetime", Family: 16, State: nexusLifetime(phase)},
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
