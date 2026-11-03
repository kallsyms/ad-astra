package bap

import (
	"fmt"
	"sort"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	comingWarMission    uint32 = 0xc07cc82c
	comingWarImpactsite uint32 = 0xb38f4748
	comingWarBase       uint32 = 0x0e747941
	comingWarAirfield   uint32 = 0x15823806
	comingWarDialogue   uint32 = 0x1702136e
	comingWarSyrok      uint32 = 0xe5fc1e9e
	// Resident0's upper doorway group, independently used in the accepted
	// native panel-passage capture. This is not a recovered plaintext name.
	comingWarAirfieldEntranceSpawn uint32 = 0xad82cd01
)

var comingWarSelection = DirectorSelection{ActivityHash: 0x8c78c021, ActivityType: directorActivityTypeStory}

func comingWarDefinition() activityDefinition {
	spec := comingWarSpec()
	adapter := spec.adapter()
	// The two authored movie/playable states are independently identified.
	// Selecting the intro as initial insertion and using the default spawn is
	// explicit mission reconstruction, pending the first native startup check.
	adapter.Startup = &destinationStartupDefinition{
		CinematicRegistry: comingWarMission,
		CinematicName:     "intro_cine_stronghold_phase.bookend_154_cop_cinematic._cinematic",
		ObjectiveRegistry: comingWarMission,
		ObjectiveName:     "kill_cabal_stronghold_phase.enter_base_trigger_volume_objective._player_objective",
		Playable:          WorldLoadReference{Unknown00: 1, Index: 24, Hash: EmptyDefinitionHash},
		InitialPhaseHash:  0xe1ec7f08, PlayablePhaseIndex: 1, PlayablePhaseHash: 0x2e7b8bfe,
	}
	adapter.Cinematics = []missionCinematicDefinition{{
		Name: "outro", Registry: comingWarMission,
		SensorName:   "outro_cine_airfield_phase.bookend_159_sep_exit_cinematic._cinematic",
		Scene:        WorldLoadReference{Unknown00: 1, Index: 1, Hash: EmptyDefinitionHash},
		RetiredEvent: "coming-war.outro.retired", PhaseIndex: 6, PhaseHash: 0x5e747dd9,
	}}
	return activityDefinition{
		Kind: "coming-war", Catalog: "coming-war", Destination: "impactsite",
		MissionLevel: 25, Mission: adapter, StoryProtocol: true, Completes: true,
		PrimaryHostsPrivateAreas: true, PrimaryHostsPrivateGlobals: true,
		Global: ActivityGlobalDefinition{
			ActivityIndex: 232, ActivityIdentifier: "mission_darksnow", BubbleCount: 4,
			InitialLoad: InitialActivityLoadCinematic, InitialInsertion: 25, InitialSpawnHash: EmptyDefinitionHash,
			PrimaryChecksum: 0xb187e0cc, WorldChecksum: 0xd56dca6e,
			// Installed node232 merges80a5ea2d's int32 timer0, then the
			// declared80a5ea2b real-4 overlay. The second key's role is unknown.
			InitialVariables: append(missionObjectiveVariables(),
				ActivityVariable{Key: 0x2d5bb36e, Value: &ActivityVariableValue{Schema: activityVariableInteger, Integer: 0}},
				ActivityVariable{Key: 0x0dfed454, Value: &ActivityVariableValue{Schema: activityVariableReal, Real: -4}}),
		},
		RespawnRestriction: comingWarRespawnRestriction(),
		Checkpoints: spec.checkpointPolicy(comingWarSelection, map[string]checkpointEncounter{
			"base": {Scene: checkpointScenePolicy{Index: 8, Registry: storyCommonRegistry, EntryPhaseIndex: 2}, Phases: []string{"investigate", "survive"}},
			// Authored resident0 group ad82cd01 is the upper entrance already
			// qualified by the native panel passage trial, before the descent.
			"airfield": {Scene: checkpointScenePolicy{Index: 0, Registry: storyCommonRegistry, EntryPhaseIndex: 5, SpawnGroupName: comingWarAirfieldEntranceSpawn}, Phases: []string{"ship"}},
		}, 4*time.Second, comingWarLifetime),
	}
}

// Normal level25 retail tonza33IBEU enters Skyburner Keep / Darkness Zone
// at176s, before investigation and the reveal. After Syrok,370s shows the
// ordinary Keep location subtitle and the escape HUD loses its skull marker.
func comingWarRespawnRestriction() *missionRespawnRestrictionPolicy {
	return &missionRespawnRestrictionPolicy{Evaluate: func(view missionRespawnRestrictionContext) (int32, bool) {
		state := view.State
		if state["completed"] == true {
			return -1, false
		}
		if view.SceneIndex == 8 && (state["phase"] == "investigate" || state["phase"] == "survive" && state["investigated"] == true) {
			return 8, true
		}
		if view.SceneIndex == 0 && state["phase"] == "ship" && comingWarEarnedAirfieldEscape(state) {
			return 0, true
		}
		return -1, false
	}}
}

func comingWarSpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{
		Catalog: "coming-war", Definition: game.ComingWarDefinition,
		ResultsPhaseIndex: 7, Initialize: comingWarInitial, Effects: comingWarEffects,
	}
	for _, route := range []struct {
		id    string
		index int32
	}{
		{"airfield", 0}, {"outro", 1}, {"base", 8}, {"route-2", 16}, {"impactsite", 24}, {"intro", 25},
	} {
		scene := authoredStrikeScene{ID: route.id, Index: route.index,
			Bindings: []authoredStrikeBinding{{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12}}}
		for _, trigger := range comingWarTriggers {
			if trigger.scene == route.index {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{
					ID: trigger.id, Registry: trigger.registry, Name: trigger.name, Family: 29,
				})
			}
		}
		var names []string
		for name := range comingWarEncounters {
			names = append(names, name)
		}
		sort.Strings(names)
		seen := map[string]bool{}
		for _, name := range names {
			encounter := comingWarEncounters[name]
			if encounter.MapBubble*8 != route.index {
				continue
			}
			for _, group := range encounter.Groups {
				if seen[group.Name] {
					continue
				}
				seen[group.Name] = true
				id := "optional:" + group.Name
				if group.Name == "psion_ambush_squad01" {
					id = "arena-psions-left"
				} else if group.Name == "psion_ambush_squad02" {
					id = "arena-psions-right"
				}
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{
					ID: id, Registry: encounter.Registry, Name: group.Name, Family: 1,
				})
			}
		}
		if route.index == 8 {
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{
				ID: "syrok", Registry: comingWarBase, Name: "taken_knight_squad__knight", Family: 2,
				CombatantHash: comingWarSyrok, RequireDeathWitness: true,
			})
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	return spec
}

var comingWarTriggers = []struct {
	id, name string
	scene    int32
	registry uint32
}{
	{"enter-base", "kill_cabal_stronghold_phase.enter_base_trigger_volume_objective._player_trigger", 24, comingWarMission},
	{"investigate", "enter_base_phase.investigate_base_trigger_volume_objective._player_trigger", 8, comingWarMission},
	{"reveal", "taken_reveal_base_phase.reveal_trigger", 8, comingWarMission},
	{"airfield", "goto_airfield_phase.goto_airfield_trigger_volume_objective._player_trigger", 0, comingWarMission},
	{"exfil", "exfil_airfield_phase.exfil_trigger_volume_objective._player_trigger", 0, comingWarMission},
	{"evacuation-bridge", "bridge_trigger", 24, comingWarImpactsite},
	{"base-elevator", "cabal_elevator_trigger", 8, comingWarBase},
	{"base-ceiling", "scare_tactics_ceiling_dead_body_trigger", 8, comingWarBase},
	{"airfield-hallway", "hallway_trigger", 0, comingWarAirfield},
	{"airfield-upper", "upper_blight_trigger", 0, comingWarAirfield},
	{"airfield-elevator", "elevator_blight_trigger", 0, comingWarAirfield},
	{"airfield-bridge", "bridge_blight_trigger", 0, comingWarAirfield},
	{"airfield-exfil", "phalanx_exfil_spawn_trigger", 0, comingWarAirfield},
}

func comingWarLifetime(phase int32) ActivityLifetimeState {
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.PhaseIndex = phase
	phases := []struct {
		hash   uint32
		bubble int32
	}{
		{0xe1ec7f08, 3}, {0x2e7b8bfe, 3}, {0x31516713, 1}, {0x5f12dc6a, 1},
		{0x4c534297, 0}, {0x8d0aaed6, 0}, {0x5e747dd9, 0}, {0x5e747dd9, 0},
	}
	if phase >= 0 && int(phase) < len(phases) {
		life.PhaseHash, life.MapBubble = phases[phase].hash, phases[phase].bubble
	}
	if phase == 5 {
		// The normal Playing objective and post-reset reconstruction retain
		// the same authored entrance group as the checkpoint Initial lifetime.
		checkpointScenePolicy{Index: 0, SpawnGroupName: comingWarAirfieldEntranceSpawn}.applySpawnOverride(&life)
	}
	return life
}

func comingWarInitial(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	life := comingWarLifetime(0)
	life.MapBubble = scene.MapBubble
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{storyCommonRegistry, comingWarMission, comingWarImpactsite, comingWarBase, comingWarAirfield, comingWarDialogue},
		Lifetime:   life, EnableTriggers: true,
	})
	if err != nil {
		return nil, nil, err
	}
	// Optional placed actors are not enabled en masse. Syrok has explicit
	// authority only when the actual reveal trigger starts the arena attempt.
	if scene.MapBubble == 1 {
		commands = append(commands, storySensorCommand{Role: 1, Registry: comingWarBase,
			Name: "taken_knight_squad__knight", Family: 2, State: ActorSensorState{}})
	}
	presentation, err := ttkCampaignPresentationInitial("coming-war", scene)
	if err != nil {
		return nil, nil, err
	}
	commands = append(commands, presentation...)
	if scene.StateIndex == 0 {
		music, err := stoppedMusicInitialCommands(scene, comingWarDialogue, "music")
		if err != nil {
			return nil, nil, err
		}
		commands = append(commands, music...)
	}
	return annotations, commands, nil
}

func comingWarEffects(command game.Command, state map[string]any) ([]storySensorCommand, error) {
	if commands, handled, err := comingWarMusic(command); handled {
		return commands, err
	}
	if commands, handled, err := ttkCampaignPresentation("coming-war", command, state); handled {
		return commands, err
	}
	switch command.Type {
	case "objective.activate":
		return comingWarObjective(command.Objective)
	case "encounter.activate":
		if command.Objective == "airfield-restore" || command.Objective == "airfield-reset" {
			return comingWarAirfieldRecovery(state, command.Objective == "airfield-reset")
		}
		commands, err := comingWarPopulation(command.Objective)
		if err != nil {
			return nil, err
		}
		if command.Objective == "airfield" && comingWarEarnedAirfieldEscape(state) {
			// Installed config812a6078 binds the encountered panel's physical
			// motion channel. Endpoint1 is the reconstructed escape setting;
			// opening and ordinary passage still require native qualification.
			// See captures/ps3/analysis/20261011-coming-war-airfield-door/.
			commands = append(commands, storySensorCommand{
				Role: 1, Registry: comingWarAirfield, Name: "airfield_door_device", Family: 22,
				DeviceTargets: []DeviceChannelTarget{{Channel: deviceControllerMotionChannel, Target: 1}},
			})
		}
		return commands, nil
	default:
		return nil, fmt.Errorf("unsupported Coming War projection %s/%s", command.Type, command.Objective)
	}
}

func comingWarEarnedAirfieldEscape(state map[string]any) bool {
	if state["scene"] != "airfield" || state["syrokDead"] != true {
		return false
	}
	clears, ok := state["arenaClears"].(map[string]any)
	if !ok || clears["arena-psions-left"] != true || clears["arena-psions-right"] != true {
		return false
	}
	// Later earned phases retain the setting if an earlier outbox command is
	// retried. A replacement connection emits airfield only after scene.ready.
	switch state["phase"] {
	case "escape", "ship", "outro", "mission_complete", "postgame":
		return true
	default:
		return false
	}
}

func comingWarObjective(id string) ([]storySensorCommand, error) {
	objectives := []struct {
		id, name string
		phase    int32
	}{
		{"infiltrate", "kill_cabal_stronghold_phase.enter_base_trigger_volume_objective._player_objective", 1},
		{"investigate", "enter_base_phase.investigate_base_trigger_volume_objective._player_objective", 2},
		{"survive", "taken_reveal_base_phase.kill_taken_objective._player_objective", 3},
		{"escape", "goto_airfield_phase.goto_airfield_trigger_volume_objective._player_objective", 4},
		{"ship", "exfil_airfield_phase.exfil_trigger_volume_objective._player_objective", 5},
	}
	var commands []storySensorCommand
	found := false
	for _, objective := range objectives {
		state := initialPlayerObjectiveState()
		if objective.id == id {
			found = true
			state.Phase = 3
			commands = append(commands, storySensorCommand{Role: 1, Registry: storyCommonRegistry,
				Name: "lifetime", Family: 16, State: comingWarLifetime(objective.phase)})
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: comingWarMission,
			Name: objective.name, Family: 32, State: state})
	}
	if !found {
		return nil, fmt.Errorf("unknown Coming War objective %q", id)
	}
	return commands, nil
}
