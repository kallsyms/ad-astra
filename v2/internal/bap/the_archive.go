package bap

import (
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	theArchiveMission uint32 = 0xfca39099
	theArchiveHall    uint32 = 0x419dfb5d
	theArchiveVault   uint32 = 0xc627cf0b
	// Installed resident208 player group; actual floor/prompt qualified in normal2.
	theArchiveVaultSpawn uint32 = 0x1f90ea43
)

var theArchiveSelection = DirectorSelection{ActivityHash: 0xcaa57e4c, ActivityType: directorActivityTypeStory}

var theArchivePhases = [...]string{"phase_goto_archive", "phase_archive_objective01", "phase_goto_vault", "phase_vault_objective02"}

func theArchiveLifetime(index int32) ActivityLifetimeState {
	lifetime := initialActivityLifetimeState(ActivityLifetimePlaying)
	lifetime.PhaseIndex = index
	lifetime.MapBubble = 0
	if index >= 0 && int(index) < len(theArchivePhases) {
		lifetime.PhaseHash = authoredNameHash(theArchivePhases[index])
	}
	if index == 4 {
		lifetime.PhaseHash = 0xb91269a3 // Exact final8080073f row; its name remains unresolved.
	}
	if index >= 2 {
		lifetime.MapBubble = 26
	}
	return lifetime
}

func theArchiveDefinition() activityDefinition {
	spec := theArchiveSpec()
	adapter := spec.adapter()
	adapter.Startup = &destinationStartupDefinition{
		ObjectiveRegistry: theArchiveMission, ObjectiveName: "phase_goto_archive.pf_po_enter_bubble._player_objective",
		Playable:         WorldLoadReference{Unknown00: 1, Index: 24, Hash: 0x2ea8fb98},
		InitialPhaseHash: authoredNameHash(theArchivePhases[0]), PlayablePhaseIndex: 0, PlayablePhaseHash: authoredNameHash(theArchivePhases[0]),
	}
	definition := activityDefinition{
		RespawnRestriction: &missionRespawnRestrictionPolicy{Evaluate: theArchiveRespawnRestriction},
		Kind:               "the-archive", Catalog: "the-archive", WorldCatalog: "venus_world", Destination: "venus",
		MissionLevel: 12, StoryProtocol: true, Completes: true, Mission: adapter,
		PrimaryHostsPrivateGlobals: true, PrimaryHostsPrivateAreas: true,
		Global: ActivityGlobalDefinition{
			ActivityIndex: 186, ActivityIdentifier: "act_venus_m05_vault", BubbleCount: 29,
			DisabledBubbles: []int{14, 19}, PrimaryChecksum: 0x0ca8570d, WorldChecksum: 0xe24950ec,
			// Resident24 has a literal default and the declared Coast connection.
			// This entry choice remains reconstructed; the header does not decode it.
			InitialInsertion: 24, InitialSpawnHash: 0x2ea8fb98, InitialVariables: missionObjectiveVariables(),
		},
	}
	definition.Checkpoints = spec.checkpointPolicy(theArchiveSelection, map[string]checkpointEncounter{
		"hall":  {Scene: checkpointScenePolicy{Index: 0, Registry: storyCommonRegistry, EntryPhaseIndex: 1}, Phases: []string{"clear-hall", "access", "reach-vault"}},
		"vault": {Scene: checkpointScenePolicy{Index: 208, Registry: storyCommonRegistry, EntryPhaseIndex: 3, SpawnPointName: theArchiveVaultSpawn}, Phases: []string{"core", "defend", "repair-1", "repair-2", "extract"}},
	}, 4*time.Second, theArchiveLifetime)
	return definition
}

func theArchiveSpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: "the-archive", Definition: game.TheArchiveDefinition,
		ResultsPhaseIndex: 4, Initialize: venusMarsPresentationInitializer(0xa7fdba00, theArchiveInitialize), Effects: theArchiveEffects}
	for _, mapBubble := range []int32{3, 20, 8, 15, 0, 26} {
		id := fmt.Sprintf("route-%d", mapBubble)
		if mapBubble == 0 {
			id = "hall"
		} else if mapBubble == 26 {
			id = "vault"
		}
		scene := authoredStrikeScene{ID: id, Index: mapBubble * 8, Bindings: []authoredStrikeBinding{
			{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12},
		}}
		for _, interaction := range theArchiveInteractions {
			if interaction.Map == mapBubble {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: interaction.ID, Registry: theArchiveMission,
					Name: interaction.Name, Family: 4, InteractionToken: interaction.Token})
			}
		}
		seen := map[string]bool{}
		for _, cohort := range theArchiveCohorts {
			if cohort.MapBubble != mapBubble {
				continue
			}
			for _, group := range cohort.Groups {
				if !seen[group.Name] {
					seen[group.Name] = true
					scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: group.Name, Registry: cohort.Registry, Name: group.Name, Family: 1})
				}
			}
		}
		for _, actor := range theArchiveFixedActors {
			if actor.Map == mapBubble {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: actor.ID, Registry: actor.Registry,
					Name: actor.Name, Family: 2, CombatantHash: actor.Combatant})
			}
		}
		if mapBubble == 0 {
			scene.Bindings = append(scene.Bindings,
				authoredStrikeBinding{ID: "archive-approach", Registry: theArchiveNarrative, Name: "pt_vn05_010_s060", Family: 29},
				authoredStrikeBinding{ID: "vault-threshold", Registry: theArchiveNarrative, Name: "pt_vn05_020_s010", Family: 29})
		} else if mapBubble == 26 {
			scene.Bindings = append(scene.Bindings,
				authoredStrikeBinding{ID: "vault-threshold", Registry: theArchiveNarrative, Name: "pt_vn05_020_s010", Family: 29},
				authoredStrikeBinding{ID: "vault-greeting", Registry: theArchiveNarrative, Name: "pt_vn05_020_s020", Family: 29})
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	return spec
}

type theArchiveInteraction struct {
	ID, Name, Filter string
	Map              int32
	FilterIndex      int16
	Token            uint32
}

var theArchiveInteractions = []theArchiveInteraction{
	{"access", "phase_archive_objective01.pf_ia_open_door._object", "phase_archive_objective01.pf_ia_open_door._object_filter", 0, 36, 0xbc579ba7},
	{"core", "phase_goto_vault.pf_ia_vault_core._object", "phase_goto_vault.pf_ia_vault_core._object_filter", 26, 37, 0x54b8d9f7},
	{"repair-1", "phase_vault_objective02.pf_ia_vault_repair1._object", "phase_vault_objective02.pf_ia_vault_repair1._object_filter", 26, 39, 0x2a17e6ce},
	{"repair-2", "phase_vault_objective02.pf_ia_vault_repair2._object", "phase_vault_objective02.pf_ia_vault_repair2._object_filter", 26, 40, 0x2a17e6cd},
	{"extract", "phase_vault_objective02.pf_ia_vault_terminal._object", "phase_vault_objective02.pf_ia_vault_terminal._object_filter", 26, 38, 0x8d15fbde},
}

func theArchiveInteractionCommands(mapBubble int32, id string) []storySensorCommand {
	var commands []storySensorCommand
	for _, interaction := range theArchiveInteractions {
		if interaction.Map != mapBubble {
			continue
		}
		object := initialFilteredInteraction(StorySensorKey{theArchiveMission, 33, int(interaction.FilterIndex)})
		object.Enabled = interaction.ID == id
		commands = append(commands,
			storySensorCommand{Role: 1, Registry: theArchiveMission, Name: interaction.Filter, Family: 33, State: interactionTokenFilter(interaction.Token)},
			storySensorCommand{Role: 1, Registry: theArchiveMission, Name: interaction.Name, Family: 4, State: object})
	}
	return commands
}

func theArchivePlayerTokens(id string) storySensorCommand {
	tokens := []uint32{}
	for _, interaction := range theArchiveInteractions {
		if interaction.ID == id {
			tokens = append(tokens, interaction.Token)
		}
	}
	return storySensorCommand{Role: 1, Registry: storyCommonRegistry, Name: "players[0]", Family: 12, PlayerTokens: &tokens}
}

func theArchiveDoor(target float32) storySensorCommand {
	// The exact placed808028ef wrapper belongs to Family4 motion channel2.
	// Target1 is reconstructed passage demand; opening/passage is a native test.
	return storySensorCommand{Role: 1, Registry: theArchiveMission, Name: "phase_archive_objective01.o_vault_door", Family: 4,
		DeviceTargets: []DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: target}}}
}

func theArchiveInitialize(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	life := theArchiveLifetime(0)
	life.MapBubble = scene.MapBubble
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{storyCommonRegistry, theArchiveMission, theArchiveHall, theArchiveVault}, Lifetime: life,
	})
	if err != nil {
		return nil, nil, err
	}
	if scene.StateIndex == 0 {
		stopped, err := stoppedSequenceInitialCommands(scene, theArchiveNarrative,
			"seq_act_venus_m5_intro_music", "seq_act_venus_m5_outro_music",
			"seq_act_venus_m5_cue1_music", "seq_act_venus_m5_cue2_music")
		if err != nil {
			return nil, nil, err
		}
		commands = append(commands, stopped...)
	}
	commands = append(commands, theArchiveInteractionCommands(scene.MapBubble, "")...)
	for _, actor := range theArchiveFixedActors {
		if actor.Map == scene.MapBubble {
			commands = append(commands, storySensorCommand{Role: 1, Registry: actor.Registry, Name: actor.Name, Family: 2, State: ActorSensorState{}})
		}
	}
	if scene.MapBubble == 0 {
		door := theArchiveDoor(0)
		state, err := (ObjectInitialState{Enabled: true}).withDeviceChannelTargets(door.DeviceTargets)
		if err != nil {
			return nil, nil, err
		}
		door.State, door.DeviceTargets = state, nil
		commands = append(commands, door)
	}
	return annotations, commands, nil
}

type theArchiveObjective struct {
	ID, Name string
	Phase    int32
	Point    int16
	Map      int32
	Position [3]float32
}

var theArchiveObjectives = []theArchiveObjective{
	{"hall", "phase_goto_archive.pf_po_enter_bubble._player_objective", 0, 50, 0, [3]float32{-303.335632, -207.211731, 20.414656}},
	{"clear-hall", "phase_archive_objective01.pf_po_kill_fallen._player_objective", 1, 71, 0, [3]float32{-303.335632, -207.211731, 20.414656}},
	{"access", "phase_archive_objective01.pf_po_open_door._player_objective", 1, 63, 0, [3]float32{-275.537109, -210.867157, 21.436363}},
	{"vault", "phase_goto_vault.pf_po_vault_core._player_objective", 2, 48, 26, [3]float32{-299.740387, -354.734192, -2.625616}},
	{"defend", "phase_vault_objective02.pf_defend_terminal._player_objective", 3, 48, 26, [3]float32{-299.740387, -354.734192, -2.625616}},
	{"repair-1", "phase_vault_objective02.pf_po_vault_repair1._player_objective", 3, 77, 26, [3]float32{-242.358582, -310.940277, -3.341863}},
	{"repair-2", "phase_vault_objective02.pf_po_vault_repair2._player_objective", 3, 47, 26, [3]float32{-331.938446, -311.100616, 3.142412}},
	{"clear-final", "phase_vault_objective02.pf_po_kill._player_objective", 3, 48, 26, [3]float32{-299.740387, -354.734192, -2.625616}},
	{"extract", "phase_vault_objective02.pf_po_vault_terminal._player_objective", 3, 58, 26, [3]float32{-299.740387, -354.734192, -2.625616}},
}

func theArchiveObjectiveCommands(id string) ([]storySensorCommand, error) {
	presentationID := id
	if id == "core" {
		presentationID = "vault"
	}
	var selected *theArchiveObjective
	for index := range theArchiveObjectives {
		if theArchiveObjectives[index].ID == presentationID {
			selected = &theArchiveObjectives[index]
		}
	}
	if selected == nil {
		return nil, fmt.Errorf("unknown Archive objective %q", id)
	}
	commands := []storySensorCommand{{Role: 1, Registry: storyCommonRegistry, Name: "lifetime", Family: 16, State: theArchiveLifetime(selected.Phase)}, theArchivePlayerTokens(id)}
	for _, objective := range theArchiveObjectives {
		state := initialPlayerObjectiveState()
		if objective.ID == presentationID {
			state.Phase = 3
			state.Waypoints = objectiveWaypoints(ObjectiveWaypoint{Kind: 1, Source: nullSensorReference(),
				Target: SensorReference{theArchiveMission, 44, objective.Point}, MapBubble: objective.Map, Position: objective.Position})
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: theArchiveMission, Name: objective.Name, Family: 32, State: state})
	}
	return commands, nil
}

func theArchiveEffects(command game.Command, snapshot map[string]any) ([]storySensorCommand, error) {
	if commands, handled := theArchiveAudioCommands(command, snapshot); handled {
		return commands, nil
	}
	if commands, handled, err := venusMarsPresentationCommands(0xa7fdba00, command); handled {
		return commands, err
	}
	if command.Type == "objective.activate" {
		commands, err := theArchiveObjectiveCommands(command.Objective)
		if err != nil {
			return nil, err
		}
		// A requested Vault waypoint does not establish residency. Apply the
		// earned defense recovery group only after the ordinary scene input
		// has admitted Vault and the real Deploy interaction is preserved.
		if snapshot["scene"] == "vault" && snapshot["ghostDeployed"] == true {
			for index := range commands {
				life, ok := commands[index].State.(ActivityLifetimeState)
				if !ok || life.PhaseIndex != 3 {
					continue
				}
				checkpointScenePolicy{Index: 208, SpawnPointName: theArchiveVaultSpawn}.applySpawnOverride(&life)
				commands[index].State = life
			}
		}
		return commands, nil
	}
	if command.Type != "encounter.activate" {
		return nil, fmt.Errorf("unsupported Archive projection %s", command.Type)
	}
	return theArchivePopulation(command.Objective, snapshot)
}
