package bap

import (
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	lastArrayMission       uint32 = 0xead551eb
	lastArrayUpper         uint32 = 0x41d61611
	lastArrayRoom          uint32 = 0x85639457
	lastArrayPresentation  uint32 = 0xf9e600a7
	lastArrayRecoveryWorld uint32 = 0x34e80eed
	// F35 definition+50 becomes the spawned drop's80800cb6 Target.
	lastArrayGhostPickupToken uint32 = 0xda728072
)

var lastArraySelection = DirectorSelection{ActivityHash: 0xb9fccac7, ActivityType: directorActivityTypeStory}

func lastArrayDefinition() activityDefinition {
	spec := lastArraySpec()
	adapter := spec.adapter()
	adapter.Input = lastArrayMonitorInput(adapter.Input)
	adapter.StartupPresentation = &missionStartupPresentationPolicy{AfterPlayingTicks: 25,
		// Original11949 prearms these local-predicate sequences at one Playing
		// tick; landing11999 has its own activation exactly25 ticks later.
		InitialCommands: []storySensorCommand{
			primarySequenceCommand(lastArrayPresentation, "seq_m_intro", 0),
			primarySequenceCommand(lastArrayPresentation, "seq_d_o1_s02", 0),
			primarySequenceCommand(lastArrayPresentation, "seq_d_o1_s04", 0),
		},
		Commands: []storySensorCommand{primarySequenceCommand(lastArrayPresentation, "seq_d_o1_s01", 0)}}
	adapter.Startup = &destinationStartupDefinition{
		ObjectiveRegistry: lastArrayMission, ObjectiveName: "cosmo_m4_phase00_array.obj_m4_o1a._player_objective",
		Playable:           WorldLoadReference{Unknown00: 1, Index: 56, Hash: 0xae62b01b},
		InitialPhaseHash:   authoredNameHash("cosmo_m4_phase00_array"),
		PlayablePhaseIndex: 0, PlayablePhaseHash: authoredNameHash("cosmo_m4_phase00_array"),
	}
	definition := activityDefinition{
		RespawnRestriction: earthMoonRespawnRestriction("last-array"),
		Kind:               "last-array", Catalog: "last-array", WorldCatalog: "patrol_world", Destination: "cosmodrome",
		MissionLevel: 6, StoryProtocol: true, Completes: true,
		PrimaryHostsPrivateGlobals: true, PrimaryHostsPrivateAreas: true, Adapter: adapter,
		Global: ActivityGlobalDefinition{
			ActivityIndex: 169, ActivityIdentifier: "act_cosmo_m4_dome_c", BubbleCount: 22,
			// The ordinary Mothyards insertion/spawn is reconstructed from the
			// neighboring accepted Earth missions, not a scenario-header field.
			InitialInsertion: 56, InitialSpawnHash: 0xae62b01b,
			PrimaryChecksum: 0xef2923b5, WorldChecksum: 0xe354f1ea,
			InitialVariables: missionObjectiveVariables(),
		},
	}
	definition.Checkpoints = spec.checkpointPolicy(lastArraySelection,
		map[string]checkpointEncounter{
			"array": {Scene: checkpointScenePolicy{Index: 72, Registry: storyCommonRegistry, EntryPhaseIndex: 1},
				Phases: []string{"station", "terminal", "defense"}},
		}, 4*time.Second, lastArrayLifetime)
	return definition
}

type lastArrayInteraction struct {
	ID, Name, Filter string
	FilterIndex      int
	Token            uint32
}

var lastArrayInteractions = []lastArrayInteraction{
	{"terminal", "obj_placement_m4_o2._object", "obj_placement_m4_o2._object_filter", 81, 0x4cbca57b},
	{"finish", "obj_placement_m4_finish._object", "obj_placement_m4_finish._object_filter", 82, 0x3c97d375},
}

func lastArraySpec() authoredStrikeSpec {
	player := authoredStrikeBinding{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12}
	array := authoredStrikeScene{ID: "array", Index: 72, Bindings: []authoredStrikeBinding{player}}
	lunar := authoredStrikeScene{ID: "lunar_upper", Index: 64, Bindings: []authoredStrikeBinding{player,
		{ID: "skywatch-route", Registry: lastArrayPresentation, Name: "pt_d_o1_s03_start", Family: 29},
	}}
	for _, encounter := range lastArrayLunarEncounters {
		for _, group := range encounter.Groups {
			lunar.Bindings = append(lunar.Bindings, authoredStrikeBinding{ID: group.Name, Registry: lastArrayUpper,
				Name: group.Name, Family: 1})
		}
	}
	for _, interaction := range lastArrayInteractions {
		array.Bindings = append(array.Bindings, authoredStrikeBinding{ID: interaction.ID, Registry: lastArrayRoom,
			Name: interaction.Name, Family: 4, InteractionToken: interaction.Token})
	}
	array.Bindings = append(array.Bindings, authoredStrikeBinding{ID: "finish_approach", Registry: lastArrayMission,
		Name: "cosmo_m4_phase_end.obj_m4_finish._player_trigger", Family: 29})
	seen := map[string]bool{}
	for _, id := range []string{"station", "wave_1", "wave_2", "wave_3"} {
		for _, group := range lastArrayEncounters[id].Groups {
			if !seen[group.Name] {
				seen[group.Name] = true
				array.Bindings = append(array.Bindings, authoredStrikeBinding{ID: group.Name, Registry: lastArrayRoom,
					Name: group.Name, Family: 1})
			}
		}
	}
	for _, stage := range []string{"corridor", "corridor-ambush", "outdoor"} {
		for _, group := range lastArrayRouteEncounters[stage].Groups {
			array.Bindings = append(array.Bindings, authoredStrikeBinding{ID: group.Name, Registry: lastArrayRoom,
				Name: group.Name, Family: 1})
		}
	}
	for _, actor := range lastArrayFixedActors {
		array.Bindings = append(array.Bindings, authoredStrikeBinding{ID: actor.ID, Registry: lastArrayRoom, Name: actor.Name, Family: 2,
			CombatantHash: actor.Combatant, RequireDeathWitness: true})
	}
	array.Bindings = append(array.Bindings, authoredStrikeBinding{ID: "assault-pressure", Registry: lastArrayRoom,
		Name: "sq_hive_assault_thrall[0]", Family: 1})
	return authoredStrikeSpec{
		Catalog: "last-array", Definition: game.LastArrayDefinition, ResultsPhaseIndex: 4,
		Scenes: []authoredStrikeScene{
			{ID: "mothyards", Index: 56, Bindings: []authoredStrikeBinding{player}},
			{ID: "lunar_entry", Index: 48, Bindings: []authoredStrikeBinding{player}},
			lunar,
			{ID: "skywatch", Index: 0, Bindings: []authoredStrikeBinding{player,
				// The captured owned trigger arrives on the world transport;
				// its group0 controller and enabled authority remain primary.
				{ID: "find_ghosts", Registry: lastArrayMission, ReportRole: 2,
					Name: "cosmo_m4_phase00_array.obj_m4_o1a._player_trigger", Family: 29},
				{ID: "ghost_pickup", Registry: lastArrayMission, Family: 35, ReportRole: 2,
					Name: "cosmo_m4_phase00_array.obj_m4_o1b._loot", PickupToken: lastArrayGhostPickupToken},
				{ID: "recovery_vandals", Registry: lastArrayRecoveryWorld, Role: 2, Catalog: "patrol_world",
					Name: lastArrayRecoverySquad, Family: 1}}},
			array,
		},
		Initialize: lastArrayInitialize, Effects: lastArrayEffects,
	}
}

func lastArrayLifetime(index int32) ActivityLifetimeState {
	lifetime := initialActivityLifetimeState(ActivityLifetimePlaying)
	lifetime.PhaseIndex = index
	phases := []string{"cosmo_m4_phase00_array", "cosmo_m4_phase01_dome_c", "cosmo_m4_phase02_dome_c", "cosmo_m4_phase_end"}
	if index >= 0 && int(index) < len(phases) {
		lifetime.PhaseHash = authoredNameHash(phases[index])
		if index > 0 {
			lifetime.MapBubble = 9
		} else {
			lifetime.MapBubble = 0
		}
	}
	return lifetime
}

func lastArrayInteractionCommands(interaction lastArrayInteraction, enabled bool) []storySensorCommand {
	object := initialFilteredInteraction(StorySensorKey{lastArrayRoom, 33, interaction.FilterIndex})
	object.Enabled = enabled
	return []storySensorCommand{
		{Role: 1, Registry: lastArrayRoom, Name: interaction.Filter, Family: 33, State: interactionTokenFilter(interaction.Token)},
		{Role: 1, Registry: lastArrayRoom, Name: interaction.Name, Family: 4, State: object},
	}
}

func lastArrayLoot(enabled bool) storySensorCommand {
	// This controller declares the on-death Ghost entity/pattern. Its schema
	// has no sense state; Unknown0C is not a recovery count or inventory grant.
	return storySensorCommand{Role: 1, Registry: lastArrayMission,
		Name: "cosmo_m4_phase00_array.obj_m4_o1b._loot", Family: 35,
		State: LootSensorState{Enabled: enabled, Source: nullSensorReference()}}
}

func lastArrayFinishTrigger(enabled bool) storySensorCommand {
	// The installed phase_end controller names the console return volume.
	// Retail completes on approach; this is not another Ghost deployment.
	return storySensorCommand{Role: 1, Registry: lastArrayMission,
		Name: "cosmo_m4_phase_end.obj_m4_finish._player_trigger", Family: 29,
		State: TriggerInitialState{Enabled: enabled}}
}

func lastArrayDoor(registry uint32, name string, target float32) storySensorCommand {
	// Family4 motion uses channel2 of the placed device-group wrapper. Target1 is a
	// reconstructed passage demand; actual opening/passage remains a native check.
	return storySensorCommand{Role: 1, Registry: registry, Name: name, Family: 4,
		DeviceTargets: []DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: target}}}
}

func lastArrayInitialize(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	life := lastArrayLifetime(0)
	life.MapBubble = scene.MapBubble
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{storyCommonRegistry, lastArrayMission, lastArrayUpper, lastArrayRoom, lastArrayPresentation},
		Lifetime:   life, EnableTriggers: true,
	})
	if err != nil {
		return nil, nil, err
	}
	// Constructor commands are first-wins. Replace this exact baseline state
	// before initialization rather than appending a second command for its key.
	finish := lastArrayFinishTrigger(false)
	for i := range commands {
		if commands[i].Registry == finish.Registry && commands[i].Family == finish.Family && commands[i].Name == finish.Name {
			commands[i].State = finish.State
		}
	}
	commands = append(commands, lastArrayLoot(false))
	if scene.MapBubble == 8 && scene.StateIndex == 0 {
		door := lastArrayDoor(lastArrayUpper, "o_door01", 1)
		state, err := (ObjectInitialState{Enabled: true}).withDeviceChannelTargets(door.DeviceTargets)
		if err != nil {
			return nil, nil, err
		}
		// Scene initialization applies State directly, whereas later phase
		// projection merges DeviceTargets into an already enabled authority.
		door.State, door.DeviceTargets = state, nil
		commands = append(commands, door)
	}
	if scene.MapBubble == 9 && scene.StateIndex == 0 {
		for _, binding := range lastArrayMonitors {
			commands = append(commands, storySensorCommand{Role: 1, Registry: binding.Registry,
				Name: binding.Name, Family: 28, State: PlayerMonitorState{Filter: nullSensorReference()}})
		}
		// Allocate the placed wrapper once, without a motion argument. The
		// earned station phase can then request its passage target without
		// replacing arguments or resetting revisions on repeated projection.
		commands = append(commands, storySensorCommand{Role: 1, Registry: lastArrayRoom,
			Name: "o_auto_door02", Family: 4, State: ObjectInitialState{Enabled: true}})
		for _, interaction := range lastArrayInteractions {
			commands = append(commands, lastArrayInteractionCommands(interaction, false)...)
		}
	}
	return annotations, commands, nil
}

func lastArrayEffects(command game.Command, state map[string]any) ([]storySensorCommand, error) {
	if command.Type == "encounter.activate" {
		switch command.Objective {
		case "fixed-actors":
			return lastArrayFixedActorCommands(state)
		case "monitors":
			return lastArrayMonitorCommands(state)
		case "music-state", "music-stop":
			return lastArrayMusicCommands(state, command.Objective == "music-stop"), nil
		case "presentation/station":
			// Original17713 prearms this complete source-owned batch. The
			// native asset predicates retain spatial eligibility; these are
			// not four simultaneous audible starts or a speech queue claim.
			return []storySensorCommand{
				primarySequenceCommand(lastArrayPresentation, "seq_m_cue1", 0, 7),
				primarySequenceCommand(lastArrayPresentation, "seq_d_o2_s01", 0),
				primarySequenceCommand(lastArrayPresentation, "seq_d_o2_s014", 0),
				primarySequenceCommand(lastArrayPresentation, "seq_d_o2_s016", 0),
			}, nil
		case "presentation/assault":
			return []storySensorCommand{primarySequenceCommand(lastArrayPresentation, "seq_m_cue1", 0, 31)}, nil
		case "presentation/skywatch-route":
			return []storySensorCommand{primarySequenceCommand(lastArrayPresentation, "seq_d_o1_s03", 0)}, nil
		case "presentation/defense-clear":
			// Original19920 admits mask63 before19927 requests the native
			// ending. Publish that earned transition before the next outbox
			// command stops it; later finish restoration stays stopped.
			var commands []storySensorCommand
			if state["arrayMusicEarned"] == true {
				commands = append(commands, primarySequenceCommand(lastArrayPresentation, "seq_m_cue1", 0, lastArrayMusicMask(state)))
			}
			return append(commands, primarySequenceCommand(lastArrayPresentation, "seq_d_o3_s04", 0)), nil
		case "presentation/finished":
			commands, _ := earthMoonPresentationCommands("last-array", command)
			// The original localized Rasputin sound uses this source point;
			// unlike the narration, it is a non-speech audio event.
			rasputin := primarySequenceCommand(lastArrayPresentation, "seq_cosmo4_rasputin", 0)
			sequence := rasputin.State.(SequenceSensorState)
			sequence.Source = SensorReference{lastArrayPresentation, 44, 32}
			rasputin.State = sequence
			commands = append(commands, rasputin)
			return append(lastArrayMusicCommands(state, true), commands...), nil
		}
	}
	if command.Type == "encounter.activate" && command.Objective == "presentation/deploy" {
		// July26 original terminal interaction18648 precedes this exact batch
		// at18653. An argument update keeps the live cue's activation clock;
		// the three station speech controllers are explicitly retired.
		return []storySensorCommand{
			primarySequenceCommand(lastArrayPresentation, "seq_m_cue1", 0, 15),
			primarySequenceCommand(lastArrayPresentation, "seq_d_o2_s02", 0),
			stopSequenceCommand(lastArrayPresentation, "seq_d_o2_s01"),
			stopSequenceCommand(lastArrayPresentation, "seq_d_o2_s014"),
			stopSequenceCommand(lastArrayPresentation, "seq_d_o2_s016"),
		}, nil
	}
	if commands, handled := earthMoonPresentationCommands("last-array", command); handled {
		return commands, nil
	}
	switch command.Type {
	case "objective.activate":
		return lastArrayObjective(command.Objective)
	case "encounter.activate":
		return lastArrayPopulationForState(command.Objective, state)
	default:
		return nil, fmt.Errorf("unsupported Last Array projection %s/%s", command.Type, command.Objective)
	}
}
