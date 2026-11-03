package bap

import (
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	caydeStashMission    uint32 = 0x5bf0aa06
	caydeStashBall       uint32 = 0x9d6d5f70
	caydeStashCacheToken uint32 = 0xff5d1914
)

var caydeStashSelection = DirectorSelection{ActivityHash: 0xf3a68342, ActivityType: directorActivityTypeStory}

func caydeStashDefinition() activityDefinition {
	spec := caydeStashSpec()
	adapter := spec.adapter()
	ordinaryInput := adapter.Input
	adapter.Input = caydeStashLiftInput(ordinaryInput)
	adapter.Startup = &destinationStartupDefinition{
		ObjectiveRegistry: caydeStashMission,
		ObjectiveName:     "goto_ship_phase.goto_ship_trigger_volume_objective._player_objective",
		Playable:          WorldLoadReference{Unknown00: 1, Index: 16, Hash: EmptyDefinitionHash},
		InitialPhaseHash:  0x149b8fd1, PlayablePhaseIndex: 0, PlayablePhaseHash: 0x149b8fd1,
	}
	return activityDefinition{
		Kind: "cayde-stash", Catalog: "cayde-stash", WorldCatalog: "patrol_world", Destination: "cosmodrome",
		MissionLevel: 26, Mission: adapter, StoryProtocol: true, Completes: true,
		PrimaryHostsPrivateAreas: true, PrimaryHostsPrivateGlobals: true,
		Global: ActivityGlobalDefinition{
			ActivityIndex: 238, ActivityIdentifier: "mission_elevator", BubbleCount: 22,
			// The first player trigger and retail route identify The Blast.
			// Default spawn/insertion16 is reconstruction, qualified natively.
			InitialInsertion: 16, InitialSpawnHash: EmptyDefinitionHash,
			PrimaryChecksum: 0x34fbf203, WorldChecksum: 0xe354f1ea,
			InitialVariables: append(missionObjectiveVariables(),
				ActivityVariable{Key: 0x2d5bb36e, Value: &ActivityVariableValue{Schema: activityVariableInteger, Integer: 0}},
				ActivityVariable{Key: 0x0dfed454, Value: &ActivityVariableValue{Schema: activityVariableReal, Real: -4}}),
		},
		RespawnRestriction: caydeStashRespawnRestriction(),
		// The climb's named respawn groups remain ordinary travel recovery.
		// The Echo encounter has a distinct same-scene reset at its installed
		// boss spawn, after the bridge and ascent have already been earned.
		Checkpoints: spec.checkpointPolicy(caydeStashSelection, map[string]checkpointEncounter{
			"spire": {Scene: checkpointScenePolicy{Index: 8, Registry: storyCommonRegistry, EntryPhaseIndex: 3,
				SpawnGroupName: 0xf2714b62}, Phases: []string{"boss"}},
		}, 4*time.Second, caydeStashLifetime),
	}
}

// Upper climb deaths use ordinary respawn. At the Echo trigger, both original
// retail perspectives show the restriction skull with Kill the Echo:
// L3oovu93SGA1110s and nOA2N1neMR8740s. The cache follows the boss clear.
func caydeStashRespawnRestriction() *missionRespawnRestrictionPolicy {
	return &missionRespawnRestrictionPolicy{Evaluate: func(view missionRespawnRestrictionContext) (int32, bool) {
		state := view.State
		if state["completed"] != true && view.SceneIndex == 8 && state["phase"] == "boss" &&
			state["bridgePowered"] == true && state["bossDead"] != true {
			return 8, true
		}
		return -1, false
	}}
}

var caydeStashTriggers = []struct {
	id, name string
	scene    int32
}{
	{"goto-ship", "goto_ship_phase.goto_ship_trigger_volume_objective._player_trigger", 16},
	{"goto-ball", "gantry_ball_phase.goto_ball._player_trigger", 8},
	{"goto-bridge", "gantry_ball_phase.goto_bridge._player_trigger", 8},
	{"checkpoint", "climb_ball_phase.checkpoint_trigger_volume_objective._player_trigger", 8},
	{"goto-boss", "climb_ball_phase.goto_boss_trigger_volume_objective._player_trigger", 8},
}

var caydeStashAVTriggers = []struct {
	id, name string
	scene    int32
	registry uint32
}{
	{"lair-psions", "psion_spawn_trigger", 168, 0x73410941},
	{"climb-ambush", "ambush_trigger", 8, caydeStashBall},
	{"climb-midsection", "midsecton_spawn_trigger", 8, caydeStashBall},
	{"climb-ring", "spawn_ring_trigger", 8, caydeStashBall},
	{"climb-taken-ring", "taken_ring_spawn_trigger", 8, caydeStashBall},
	{"climb-lift", "lift_spawn_trigger", 8, caydeStashBall},
}

func caydeStashSpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: "cayde-stash", Definition: game.CaydeStashDefinition,
		ResultsPhaseIndex: 5, Initialize: caydeStashInitial, Effects: caydeStashEffects}
	routes := []struct {
		id    string
		index int32
	}{{"blast", 16}, {"lair", 168}, {"spire", 8}}
	// All state0 residents are declared by the source catalogue. Observing an
	// actual departure also lets the global music owner release its selection;
	// these additional scenes earn no objectives or populations.
	for index := int32(0); index < 22; index++ {
		if index != 1 && index != 2 && index != 21 {
			routes = append(routes, struct {
				id    string
				index int32
			}{fmt.Sprintf("route-%d", index), index * 8})
		}
	}
	for _, route := range routes {
		scene := authoredStrikeScene{ID: route.id, Index: route.index, Bindings: []authoredStrikeBinding{
			{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12},
		}}
		for _, trigger := range caydeStashTriggers {
			if trigger.scene == route.index {
				scene.Bindings = append(scene.Bindings,
					authoredStrikeBinding{ID: trigger.id, Registry: caydeStashMission, Name: trigger.name, Family: 29})
			}
		}
		for _, trigger := range caydeStashAVTriggers {
			if trigger.scene == route.index {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: trigger.id, Registry: trigger.registry, Name: trigger.name, Family: 29})
			}
		}
		bound := map[string]bool{}
		for _, id := range append([]string{"elevator", "boss"}, caydeStashWaveOrder...) {
			encounter := caydeStashEncounters[id]
			if encounter.MapBubble*8 != route.index {
				continue
			}
			for _, group := range encounter.Groups {
				if bound[group.Name] {
					continue
				}
				bound[group.Name] = true
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "optional:" + group.Name, Registry: encounter.Registry, Name: group.Name, Family: 1})
			}
		}
		if route.index == 8 {
			for _, lift := range caydeStashLifts {
				for _, level := range []string{"bottom", "top"} {
					scene.Bindings = append(scene.Bindings, authoredStrikeBinding{
						ID: "lift:" + lift + ":" + level, Registry: caydeStashBall,
						Name: caydeStashLiftName(lift, "pm_"+level), Family: 28})
				}
			}
			scene.Bindings = append(scene.Bindings,
				authoredStrikeBinding{ID: "gantry-ghost", Registry: caydeStashMission, Name: "gantry_ball_phase.gantry_ghost_link", Family: 63},
				authoredStrikeBinding{ID: "echo", Registry: caydeStashBall, Name: "boss_squad__boss", Family: 2,
					CombatantHash: 0xfdbd7070, RequireDeathWitness: true, TrackActorAvailability: true},
				authoredStrikeBinding{ID: "cache", Registry: caydeStashMission, Name: "get_item_ball_phase.pf_placement_button_loot._object", Family: 4,
					InteractionToken: caydeStashCacheToken})
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	return spec
}

func caydeStashLifetime(phase int32) ActivityLifetimeState {
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.PhaseIndex = phase
	hashes := []uint32{0x149b8fd1, 0x80aefcb4, 0x12e7bbcc, 0x8b3c8d8a, 0x23b7d239, 0x23b7d239}
	if phase >= 0 && int(phase) < len(hashes) {
		life.PhaseHash = hashes[phase]
		life.MapBubble = 1
		if phase == 0 {
			life.MapBubble = 2
		}
	}
	return life
}

func caydeStashCache(enabled bool) []storySensorCommand {
	object := initialFilteredInteraction(StorySensorKey{caydeStashMission, 33, 44})
	object.Enabled = enabled
	tokens := []uint32{}
	if enabled {
		tokens = append(tokens, caydeStashCacheToken)
	}
	return []storySensorCommand{
		{Role: 1, Registry: caydeStashMission, Name: "get_item_ball_phase.pf_placement_button_loot._object_filter", Family: 33,
			State: interactionTokenFilter(caydeStashCacheToken)},
		{Role: 1, Registry: caydeStashMission, Name: "get_item_ball_phase.pf_placement_button_loot._object", Family: 4, State: object},
		{Role: 1, Registry: storyCommonRegistry, Name: "players[0]", Family: 12, PlayerTokens: &tokens},
	}
}

func caydeStashMotion(registry uint32, name string, family int) storySensorCommand {
	channel := deviceControllerMotionChannel
	if family == 4 {
		channel = objectDeviceMotionChannel
	}
	// Target1 is a phase-derived candidate. Native motion and passage must
	// qualify endpoint polarity; a declared GUID is not a safe player floor.
	return storySensorCommand{Role: 1, Registry: registry, Name: name, Family: family,
		DeviceTargets: []DeviceChannelTarget{{Channel: channel, Target: 1}}}
}

func caydeStashInitial(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	life := caydeStashLifetime(0)
	life.MapBubble = scene.MapBubble
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{storyCommonRegistry, caydeStashMission, caydeStashBall, 0x4a0f2dd9, 0x73410941},
		Lifetime:   life, EnableTriggers: true})
	if err != nil {
		return nil, nil, err
	}
	if scene.MapBubble == 1 {
		commands = append(commands, caydeStashLiftInitial()...)
		for _, name := range []string{"gantry_ball_phase.o_pipes", "climb_ball_phase.o_gantry_arm", "climb_ball_phase.o_elevator"} {
			commands = append(commands, storySensorCommand{Role: 1, Registry: caydeStashMission, Name: name, Family: 4, State: ObjectInitialState{Enabled: true}})
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: caydeStashMission,
			Name: "gantry_ball_phase.gantry_ghost_link", Family: 63, State: GhostLinkState{}},
			storySensorCommand{Role: 1, Registry: caydeStashBall, Name: "boss_squad__boss", Family: 2, State: ActorSensorState{}})
		for _, command := range caydeStashCache(false) {
			// Fresh player construction supplies the default empty token vector.
			// initializeMissionScene accepts explicit state, while PlayerTokens
			// updates belong to the normal phase-derived command projector.
			if command.PlayerTokens == nil {
				commands = append(commands, command)
			}
		}
	} else if scene.MapBubble == 2 {
		// The normal retail approach has this vault already open. Allocate its
		// wrapper with motion channel2 rather than an unrelated F22 command.
		door := caydeStashMotion(caydeStashMission, "goto_ship_phase.door_controller_object", 4)
		state, err := (ObjectInitialState{Enabled: true}).withDeviceChannelTargets(door.DeviceTargets)
		if err != nil {
			return nil, nil, err
		}
		door.State, door.DeviceTargets = state, nil
		commands = append(commands, door)
	}
	presentation, err := ttkCampaignPresentationInitial("cayde-stash", scene)
	if err != nil {
		return nil, nil, err
	}
	commands = append(commands, presentation...)
	music, err := stoppedMusicInitialCommands(scene, caydeStashDialogue, "music")
	if err != nil {
		return nil, nil, err
	}
	commands = append(commands, music...)
	return annotations, commands, nil
}

func caydeStashEffects(command game.Command, state map[string]any) ([]storySensorCommand, error) {
	if command.Type == "encounter.activate" {
		if commands, handled, err := caydeStashMusicEffect(command.Objective); handled {
			return commands, err
		}
	}
	if commands, handled, err := ttkCampaignPresentation("cayde-stash", command, state); handled {
		return commands, err
	}
	switch command.Type {
	case "objective.activate":
		return caydeStashObjective(command.Objective, state)
	case "encounter.activate":
		return caydeStashPopulation(command.Objective, state)
	default:
		return nil, fmt.Errorf("unsupported Cayde's Stash projection %s/%s", command.Type, command.Objective)
	}
}

// Spire's first default spawn is near the boss, almost490m above its entry.
// Named groups come from the identity-placed80cda349 player-spawn table.
// Advance the climb group only after its actual checkpoint trigger; powering
// the bridge alone must still recover on the earned gantry side.
func caydeStashSpawnPoint(id string, state map[string]any) uint32 {
	// goto-ship advances the objective while the player is still in Blast.
	// Spire's named groups apply only after actual Spire scene admission.
	if state["scene"] != "spire" {
		return 0
	}
	switch id {
	case "spire", "elevator":
		return 0xbc803900
	case "bridge", "scan":
		return 0x4fbe0667
	case "climb":
		if state["climbCheckpoint"] == true {
			return 0xc591b3d6
		}
		return 0x4fbe0667
	case "boss", "cache":
		return 0xf2714b62
	default:
		return 0
	}
}

func caydeStashObjective(id string, state map[string]any) ([]storySensorCommand, error) {
	objectives := []struct {
		id, name string
		phase    int32
	}{
		{"approach", "goto_ship_phase.goto_ship_trigger_volume_objective._player_objective", 0},
		{"spire", "gantry_ball_phase.goto_ball._player_objective", 1},
		{"elevator", "gantry_ball_phase.elevator_objective._player_objective", 1},
		{"bridge", "gantry_ball_phase.goto_bridge._player_objective", 1},
		{"scan", "gantry_ball_phase.gantry_objective._player_objective", 1},
		{"climb", "climb_ball_phase.goto_boss_trigger_volume_objective._player_objective", 2},
		{"boss", "boss_ball_phase.pf_gen_obj_boss._player_objective", 3},
		{"cache", "get_item_ball_phase.pf_objective_button_loot._player_objective", 4},
	}
	var commands []storySensorCommand
	known := false
	for _, objective := range objectives {
		objectiveState := initialPlayerObjectiveState()
		if objective.id == id {
			known = true
			objectiveState.Phase = 3
			life := caydeStashLifetime(objective.phase)
			checkpointScenePolicy{Index: 8, SpawnGroupName: caydeStashSpawnPoint(id, state)}.applySpawnOverride(&life)
			commands = append(commands, storySensorCommand{Role: 1, Registry: storyCommonRegistry, Name: "lifetime", Family: 16, State: life})
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: caydeStashMission, Name: objective.name, Family: 32, State: objectiveState})
	}
	if !known {
		return nil, fmt.Errorf("unknown Cayde's Stash objective %q", id)
	}
	if state["scene"] == "spire" {
		// The installed checkpoint has a separate F32:21 presentation from
		// goto-boss. Its phase does not establish entry to the F29 volume.
		checkpoint := initialPlayerObjectiveState()
		if id == "climb" && state["phase"] == "climb" && state["bridgePowered"] == true && state["climbCheckpoint"] != true {
			checkpoint.Phase = 3
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: caydeStashMission,
			Name: "climb_ball_phase.checkpoint_trigger_volume_objective._player_objective", Family: 32, State: checkpoint})
	}
	return commands, nil
}
