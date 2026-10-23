package bap

import (
	"context"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	regicideMission uint32 = 0x0e42addb
	regicideWall    uint32 = 0x71a2d9c5
	regicideTower   uint32 = 0x9caeadd0
	regicideGateway uint32 = 0xe57d6be6
	regicideBridge  uint32 = 0xefe9269e
	regicideOuter   uint32 = 0xe617722b
	regicideAltar   uint32 = 0xd07a6888
	regicideSpawn   uint32 = 0xa8d24bcb
)

var regicideSelection = DirectorSelection{ActivityHash: 0xc280b997, ActivityType: directorActivityTypeStory}

// Exact 8080073f phase ordinals from scenario8127003a. Their serialized flags
// are not interpreted as gates. The final state is an outro, not a mist arena.
var regicidePhases = [...]uint32{0x3fb6995d, 0x40a13313, 0x234a9c88, 0x6d7aec12, 0xa7e00dcd,
	0x6f3ab0b6, 0x74080c20, 0xa7549763, 0x625082ce, 0x51c13461}

func regicideLifetime(phase int32) ActivityLifetimeState {
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.PhaseIndex = phase
	if phase >= 0 && int(phase) < len(regicidePhases) {
		life.PhaseHash = regicidePhases[phase]
	}
	switch {
	case phase == 0:
		life.MapBubble = 1
	case phase == 1:
		life.MapBubble = 19
	case phase <= 4:
		life.MapBubble = 17
	case phase <= 6:
		life.MapBubble = 16
	default:
		life.MapBubble = 13
	}
	return life
}

func regicideDefinition() activityDefinition {
	spec := regicideSpec()
	adapter := spec.adapter()
	adapter.Startup = &destinationStartupDefinition{
		ObjectiveRegistry: regicideMission,
		ObjectiveName:     "phase_topknot_goto_wall.goto_volume_wall._player_objective",
		Playable:          WorldLoadReference{Unknown00: 1, Index: 8, Hash: EmptyDefinitionHash},
		InitialPhaseHash:  regicidePhases[0], PlayablePhaseIndex: 0, PlayablePhaseHash: regicidePhases[0],
	}
	adapter.Cinematics = []missionCinematicDefinition{{
		Name: "outro", Registry: regicideMission,
		SensorName:   "phase_topknot_cri_outro.pf_190_swd._cinematic",
		Scene:        WorldLoadReference{Unknown00: 1, Index: 105, Hash: EmptyDefinitionHash},
		RetiredEvent: "regicide.outro.retired", PhaseIndex: 9, PhaseHash: regicidePhases[9],
	}}
	project := adapter.Project
	adapter.Project = func(ctx context.Context, activity *activityInstance, command game.Command, state map[string]any) error {
		if err := project(ctx, activity, command, state); err != nil {
			return err
		}
		if command.Type != "encounter.activate" || command.Objective != "restore" ||
			state["interrupted"] == true || state["completed"] == true {
			return nil
		}
		switch {
		case state["scene"] == "mausoleum" && state["phase"] == "tower-approach" && state["wallPortalEntered"] == true:
			// The retail guide identifies the first Rupture's Founts corridor.
			// Source8128e008/8128e009 names map0, not Transept map18.
			// The default insertion is a reconstruction, not a
			// captured portal destination. Native admission remains required.
			return activity.projectMissionLoad(ctx, command.ID, WorldLoadReference{Unknown00: 2, Index: 0, Hash: EmptyDefinitionHash})
		case state["scene"] == "asylum" && state["phase"] == "shroud" && state["towerPortalEntered"] == true:
			// Source812718c9's typed F55 shroud reference names map16.
			return activity.projectMissionLoad(ctx, command.ID, WorldLoadReference{Unknown00: 2, Index: 128, Hash: EmptyDefinitionHash})
		}
		return nil
	}
	return activityDefinition{
		Kind: "regicide", Catalog: "regicide", WorldCatalog: "dreadnaught_world", Destination: "dreadnaught",
		MissionLevel: 34, Mission: adapter, StoryProtocol: true, Completes: true,
		PrimaryHostsPrivateAreas: true, PrimaryHostsPrivateGlobals: true,
		Global: ActivityGlobalDefinition{
			ActivityIndex: 270, ActivityIdentifier: "mission_topknot", BubbleCount: 20, DisabledBubbles: []int{7},
			PrimaryChecksum: 0x56d44fd2, WorldChecksum: 0x3608a83b,
			// Source-owned Hull/map1 row32 grounds this initial candidate.
			// It is reconstructed startup; no retained native270 startup exists.
			InitialInsertion: 8, InitialSpawnHash: EmptyDefinitionHash,
			InitialVariables: append(missionObjectiveVariables(), ActivityVariable{
				Key: 0x0dfed454, Value: &ActivityVariableValue{Schema: activityVariableReal, Real: -4},
			}),
		},
		RespawnRestriction: regicideRespawnRestriction(),
		Checkpoints: spec.checkpointPolicy(regicideSelection, map[string]checkpointEncounter{
			"asylum": {Scene: checkpointScenePolicy{Index: 136, Registry: storyCommonRegistry, EntryPhaseIndex: 3},
				Phases: []string{"asylum", "henchmen-approach", "henchmen"}},
			"trenchway": {Scene: checkpointScenePolicy{Index: 128, Registry: storyCommonRegistry, EntryPhaseIndex: 5},
				Phases: []string{"orb-approach", "oryx-approach"}},
			"altar": {Scene: checkpointScenePolicy{Index: 104, Registry: storyCommonRegistry, EntryPhaseIndex: 7}, Phases: []string{"oryx-approach", "oryx"}},
		}, 4*time.Second, regicideLifetime),
	}
}

// QyE357W2SGE shows the Asylum fight restricted at170–300s, an ordinary
// post-boss portal interval, then Trenchway / Darkness Zone at365s across
// the bridge into Altar417s. Combat-cleared travel is not automatically off.
func regicideRespawnRestriction() *missionRespawnRestrictionPolicy {
	return &missionRespawnRestrictionPolicy{Evaluate: func(view missionRespawnRestrictionContext) (int32, bool) {
		state := view.State
		if state["completed"] == true || state["ready"] != true {
			return -1, false
		}
		phase, _ := state["phase"].(string)
		switch view.SceneIndex {
		case 136:
			if state["wallPortalEntered"] != true {
				break
			}
			if phase == "asylum" || (phase == "henchmen-approach" || phase == "henchmen") && state["asylumCleared"] == true {
				return 136, true
			}
		case 128:
			if state["towerPortalEntered"] == true && (phase == "orb-approach" || phase == "oryx-approach") {
				return 128, true
			}
		case 104:
			if state["orbReached"] == true && (phase == "oryx-approach" || phase == "oryx") {
				return 104, true
			}
		}
		return -1, false
	}}
}

type regicideTriggerDefinition struct {
	ID, Name, Phase string
	Registry        uint32
	Current         int32
}

var regicideTriggers = []regicideTriggerDefinition{
	{"wall-arrival", "phase_topknot_goto_wall.goto_volume_wall._player_trigger", "wall-approach", regicideMission, 152},
	{"wall-enter", "phase_topknot_assault_wall.enter_gateway._player_trigger", "wall-portal", regicideMission, 152},
	{"tower-arrival", "phase_topknot_goto_tower.goto_volume_tower._player_trigger", "tower-approach", regicideMission, 136},
	{"henchmen", "henchmen_trigger", "henchmen-approach", regicideTower, 136},
	{"tower-enter", "phase_topknot_goto_shroud.teleport_trigger", "tower-portal", regicideMission, 136},
	{"bridge", "phase_topknot_goto_orb.bridge_kickoff_trigger", "shroud", regicideMission, 128},
	{"orb-arrival", "phase_topknot_goto_orb.goto_volume_orb._player_trigger", "orb-approach", regicideMission, 128},
	{"oryx-line", "oryx_spawn_line_trigger", "oryx-approach", regicideSpawn, 104},
}

type regicideActorDefinition struct {
	ID, Squad, Actor, Objective string
	Registry, Member, Combatant uint32
	Current                     int32
	SquadIndex                  int
	Selector, Attachment        int32
}

var regicideActors = []regicideActorDefinition{
	{"taaun", "gladiator_squad", "gladiator_squad__gladiator", "henchmen_objective", regicideTower, 0xbf95e58c, 0x418cb113, 136, 14, 2, 0},
	{"baxx", "ogre_squad", "ogre_squad__ogre", "henchmen_objective", regicideTower, 0xce573cc0, 0x418cb112, 136, 16, 2, 0},
	{"oryx", "deadking_squad", "deadking_squad__deadking", "deadking_objective", regicideAltar, 0x89934c0e, 0xb5b65fa8, 104, 9, 3, 0},
}

func regicideSpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: "regicide", Definition: game.RegicideDefinition,
		ResultsPhaseIndex: 10, Initialize: regicideInitial, Effects: regicideEffects}
	for _, row := range []struct {
		id    string
		index int32
	}{{"founts", 0}, {"hull", 8}, {"route-2", 16}, {"route-3", 24}, {"route-4", 32},
		{"route-5", 40}, {"route-6", 48}, {"route-8", 64}, {"route-9", 72}, {"route-10", 80},
		{"route-11", 88}, {"route-12", 96}, {"altar", 104}, {"outro", 105}, {"route-14", 112},
		{"route-15", 120}, {"trenchway", 128}, {"asylum", 136}, {"transept", 144}, {"mausoleum", 152}} {
		scene := authoredStrikeScene{ID: row.id, Index: row.index, Bindings: []authoredStrikeBinding{
			{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12},
		}}
		for _, trigger := range regicideTriggers {
			if trigger.Current == row.index {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: trigger.ID,
					Registry: trigger.Registry, Name: trigger.Name, Family: 29})
			}
		}
		for _, actor := range regicideActors {
			if actor.Current == row.index {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: actor.ID, Registry: actor.Registry,
					Name: actor.Actor, Family: 2, CombatantHash: actor.Combatant, RequireDeathWitness: true})
			}
		}
		for _, encounter := range regicideEncounters {
			if encounter.MapBubble*8 != row.index {
				continue
			}
			for _, group := range encounter.Groups {
				prefix := "optional:"
				if encounter.Objective == "door_objective" {
					prefix = "asylum:"
				}
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: prefix + group.Name,
					Registry: encounter.Registry, Name: group.Name, Family: 1})
			}
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	return spec
}

func regicideInitial(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	life := regicideLifetime(0)
	life.MapBubble = scene.MapBubble
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{storyCommonRegistry, regicideMission, regicideWall, regicideTower, regicideGateway,
			regicideBridge, regicideOuter, regicideAltar, regicideSpawn}, Lifetime: life,
	})
	if err != nil {
		return nil, nil, err
	}
	for _, trigger := range regicideTriggers {
		if trigger.Current == scene.MapBubble*8+scene.StateIndex {
			commands = append(commands, regicideTrigger(trigger, false))
		}
	}
	for _, actor := range regicideActors {
		if actor.Current == scene.MapBubble*8+scene.StateIndex {
			batch, err := regicideFixedActor(actor, false, false)
			if err != nil {
				return nil, nil, err
			}
			commands = append(commands, batch...)
		}
	}
	for _, encounter := range regicideEncounters {
		if encounter.MapBubble != scene.MapBubble || scene.StateIndex != 0 {
			continue
		}
		batch, err := missionEncounterCommands("regicide", encounter.missionEncounter, true)
		if err != nil {
			return nil, nil, err
		}
		for i := range batch {
			batch[i].Restart = false
		}
		commands = append(commands, batch...)
	}
	for _, door := range regicideDevices {
		if door.Current == scene.MapBubble*8+scene.StateIndex {
			commands = append(commands, storySensorCommand{Role: 1, Registry: door.Registry, Name: door.Name, Family: 22,
				State: DeviceControllerState{Channels: [3]DeviceControllerChannel{{Revision: 1}, {}, {}}}})
		}
	}
	presentation, err := ttkCampaignPresentationInitial("regicide", scene)
	if err != nil {
		return nil, nil, err
	}
	commands = append(commands, presentation...)
	if scene.StateIndex == 0 {
		music, err := stoppedMusicInitialCommands(scene, regicideSpawn, "music")
		if err != nil {
			return nil, nil, err
		}
		commands = append(commands, music...)
	}
	return annotations, commands, nil
}

func regicideTrigger(trigger regicideTriggerDefinition, enabled bool) storySensorCommand {
	return storySensorCommand{Role: 1, Registry: trigger.Registry, Name: trigger.Name, Family: 29,
		State: TriggerInitialState{Enabled: enabled}}
}

func regicideEffects(command game.Command, state map[string]any) ([]storySensorCommand, error) {
	if command.Type == "encounter.activate" {
		mask, music := regicideMusicMask(command.Objective)
		if music {
			selection, err := primaryMusicCommand(regicideSpawn, "music", mask)
			if err != nil {
				return nil, err
			}
			return []storySensorCommand{selection}, nil
		}
	}
	if commands, handled, err := ttkCampaignPresentation("regicide", command, state); handled {
		return commands, err
	}
	switch command.Type {
	case "objective.activate":
		return regicideObjective(command.Objective, state)
	case "encounter.activate":
		if command.Objective == "restore" || command.Objective == "strike.retire-cleared" {
			return regicidePopulation(state, false)
		}
		if command.Objective == "finished" {
			return regicidePopulation(state, true)
		}
	}
	return nil, nil
}

func regicideMusicMask(id string) (uint32, bool) {
	// Source81271ca2 owns one complete word. These event anchors are a bounded
	// reconstruction from bank-qualified arrangement/context, not row ordinals
	// interpreted as a retail phase machine. Every choice shares81271d04.
	switch id {
	case "music/0":
		return 0, true
	case "music/1":
		return 1, true
	case "music/4":
		return 4, true
	case "music/64":
		return 64, true
	case "music/256":
		return 256, true
	case "music/512":
		return 512, true
	case "music/8192":
		return 8192, true
	case "music/65536":
		return 65536, true
	default:
		return 0, false
	}
}

func regicideObjective(id string, state map[string]any) ([]storySensorCommand, error) {
	objectives := []struct {
		id, name string
		phase    int32
	}{
		{"wall", "phase_topknot_goto_wall.goto_volume_wall._player_objective", 0},
		{"wall-portal", "phase_topknot_assault_wall.enter_gateway._player_objective", 1},
		{"tower", "phase_topknot_goto_tower.goto_volume_tower._player_objective", 2},
		{"asylum", "phase_topknot_assault_tower.kill_ai._player_objective", 3},
		{"henchmen", "phase_topknot_henchmen_tower.kill_henchmen._player_objective", 4},
		{"tower-portal", "phase_topknot_henchmen_tower.pursue_oryx_tower._player_objective", 4},
		{"shroud", "phase_topknot_goto_shroud.goto_volume_shroud._player_objective", 5},
		{"orb", "phase_topknot_goto_orb.goto_volume_orb._player_objective", 6},
		{"oryx", "phase_topknot_deadking_opening_orb.opening_stage._player_objective", 7},
	}
	var commands []storySensorCommand
	found := false
	for _, objective := range objectives {
		value := initialPlayerObjectiveState()
		if objective.id == id {
			found = true
			value.Phase = 3
			life := regicideLifetime(objective.phase)
			if current := regicideCurrent(state); current >= 0 {
				life.MapBubble = current >> 3
			}
			commands = append(commands, storySensorCommand{Role: 1, Registry: storyCommonRegistry,
				Name: "lifetime", Family: 16, State: life})
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: regicideMission,
			Name: objective.name, Family: 32, State: value})
	}
	if !found {
		return nil, fmt.Errorf("unknown Regicide objective %q", id)
	}
	return commands, nil
}
