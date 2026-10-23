package bap

import (
	"fmt"
	"strconv"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	lostLightLocks   uint32 = 0x28edd4dd
	lostLightMission uint32 = 0xff0bf112
	lostLightChamber uint32 = 0x72133705
	lostLightGrave   uint32 = 0x63e75cfa
	lostLightTemple  uint32 = 0xf3b33635
	lostLightSpawn   uint32 = 0x048a1dad
)

var lostToLightSelection = DirectorSelection{ActivityHash: 0x4f2ca5ee, ActivityType: directorActivityTypeStory}

var lostToLightPhases = [...]uint32{
	0xcadeef03, 0xb88a4496, 0xb3496cd7, 0x90e46872, 0xcdad543d,
	0xa8ca6e6c, 0x28ce884f, 0xd98b14cb, 0x93d33639, 0xb89565a2, 0x5ef0855e,
}

func lostToLightLifetime(phase int32) ActivityLifetimeState {
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.PhaseIndex = phase
	if phase >= 0 && int(phase) < len(lostToLightPhases) {
		life.PhaseHash = lostToLightPhases[phase]
	}
	// The phase array supplies hashes, not these reconstructed route maps.
	life.MapBubble = 5
	if phase >= 1 && phase <= 4 {
		life.MapBubble = 10
	} else if phase == 5 || phase == 6 {
		life.MapBubble = 11
	} else if phase >= 7 {
		life.MapBubble = 3
	}
	return life
}

func lostToLightDefinition() activityDefinition {
	spec := lostToLightSpec()
	adapter := spec.adapter()
	adapter.Startup = &destinationStartupDefinition{
		ObjectiveRegistry: lostLightMission, ObjectiveName: "goto_selection_objective._player_objective",
		Playable:         WorldLoadReference{Unknown00: 1, Index: 40, Hash: lostLightSpawn},
		InitialPhaseHash: lostToLightPhases[0], PlayablePhaseIndex: 0, PlayablePhaseHash: lostToLightPhases[0],
	}
	definition := activityDefinition{
		Kind: "lost-to-light", Catalog: "lost-to-light", WorldCatalog: "moon_world", Destination: "moon",
		MissionLevel: 31, StoryProtocol: true, Completes: true, Mission: adapter,
		PrimaryHostsPrivateGlobals: true, PrimaryHostsPrivateAreas: true, RewardItems: []uint16{},
		RespawnRestriction: lostToLightRespawnRestriction(),
		Global: ActivityGlobalDefinition{
			ActivityIndex: 235, ActivityIdentifier: "mission_deja", BubbleCount: 15, DisabledBubbles: []int{0, 4},
			PrimaryChecksum: 0x350e092c, WorldChecksum: 0x4776b394,
			// Own map5 resident row992 grounds the reconstructed Circle opening.
			// This is not an original235 insertion or native startup capture.
			InitialInsertion: 40, InitialSpawnHash: lostLightSpawn, InitialVariables: missionObjectiveVariables(),
		},
	}
	definition.Checkpoints = spec.checkpointPolicy(lostToLightSelection, map[string]checkpointEncounter{
		"chamber": {Scene: checkpointScenePolicy{Index: 80, Registry: storyCommonRegistry, EntryPhaseIndex: 1},
			Phases: []string{"boss-approach", "weaken", "crystal", "escape-chamber"}},
		"grave": {Scene: checkpointScenePolicy{Index: 88, Registry: storyCommonRegistry, EntryPhaseIndex: 5},
			Phases: []string{"travel", "approach-1", "door-1", "approach-2", "door-2", "escape-grave"}},
		"temple": {Scene: checkpointScenePolicy{Index: 24, Registry: storyCommonRegistry, EntryPhaseIndex: 8},
			Phases: []string{"return-grave", "approach-3", "door-3", "exit"}},
	}, 4*time.Second, lostToLightLifetime)
	return definition
}

// Normal retail _l0lPB5vtXk shows restriction entering World's Grave at60s,
// a plain shieldbar after Baxx at430s, then an explicit new Darkness Zone
// at467s after the crystal. Escape stays restricted through Temple860s.
// The fake Mission Complete is presentation, not this activity's terminal flag.
func lostToLightRespawnRestriction() *missionRespawnRestrictionPolicy {
	return &missionRespawnRestrictionPolicy{Evaluate: func(view missionRespawnRestrictionContext) (int32, bool) {
		state := view.State
		if state["completed"] == true || state["ready"] != true {
			return -1, false
		}
		phase, _ := state["phase"].(string)
		switch view.SceneIndex {
		case 80:
			if phase == "boss-approach" || phase == "weaken" || phase == "escape-chamber" && state["crystalCollected"] == true {
				return 80, true
			}
		case 88:
			if phase == "travel" && state["crystalCollected"] != true {
				return 88, true
			}
			if state["crystalCollected"] == true {
				switch phase {
				case "approach-1", "door-1", "approach-2", "door-2", "escape-grave":
					return 88, true
				}
			}
		case 24:
			if state["crystalCollected"] == true {
				switch phase {
				case "return-grave", "approach-3", "door-3", "exit":
					return 24, true
				}
			}
		}
		return -1, false
	}}
}

type lostLightApproach struct {
	ID, Name string
	Map      int32
	Registry uint32
}

var lostToLightApproaches = []lostLightApproach{
	{"boss-approach", "boss_trigger", 10, lostLightChamber},
	{"door-1", "first_door_trigger", 11, lostLightLocks},
	{"door-2", "second_door_trigger", 11, lostLightLocks},
	{"door-3", "third_door_trigger", 3, lostLightLocks},
	{"exterior", "launchtubes_escape_b_phase.destination_trigger", 3, lostLightMission},
}

type lostLightRelic struct {
	ID, Prefix  string
	Door        int
	Map         int32
	Registry    uint32
	FilterIndex int
}

var lostToLightRelics = []lostLightRelic{
	{"husk-1-0", "first_door_locks[0]", 1, 11, lostLightGrave, 58},
	{"husk-2-0", "second_door_locks[0]", 2, 11, lostLightGrave, 59},
	{"husk-2-1", "second_door_locks[1]", 2, 11, lostLightGrave, 60},
	{"husk-3-0", "third_door_locks[0]", 3, 3, lostLightTemple, 61},
	{"husk-3-1", "third_door_locks[1]", 3, 3, lostLightTemple, 62},
	{"husk-3-2", "third_door_locks[2]", 3, 3, lostLightTemple, 63},
}

func lostToLightSpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: "lost-to-light", Definition: game.LostToLightDefinition,
		ResultsPhaseIndex: 9, Initialize: lostToLightInitialize, Effects: lostToLightEffects}
	for _, mapBubble := range []int32{1, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14} {
		id := fmt.Sprintf("route-%d", mapBubble)
		switch mapBubble {
		case 5:
			id = "circle"
		case 10:
			id = "chamber"
		case 11:
			id = "grave"
		case 3:
			id = "temple"
		}
		scene := authoredStrikeScene{ID: id, Index: mapBubble * 8,
			Bindings: []authoredStrikeBinding{{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12}}}
		for _, approach := range lostToLightApproaches {
			if approach.Map == mapBubble {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: approach.ID, Registry: approach.Registry,
					Name: approach.Name, Family: 29})
			}
		}
		if mapBubble == 10 {
			scene.Bindings = append(scene.Bindings,
				authoredStrikeBinding{ID: "baxx", Registry: lostLightChamber, Name: "boss_squad__boss", Family: 2, CombatantHash: 0x0f4da0cf},
				authoredStrikeBinding{ID: "crystal", Registry: lostLightChamber, Name: "crystal_object", Family: 4})
		}
		for _, relic := range lostToLightRelics {
			if relic.Map != mapBubble {
				continue
			}
			scene.Bindings = append(scene.Bindings,
				authoredStrikeBinding{ID: relic.ID, Registry: relic.Registry, Name: relic.Prefix + ".key_object", Family: 4},
				authoredStrikeBinding{ID: relic.ID + "-deposit", Registry: relic.Registry, Name: relic.Prefix + ".interact_object", Family: 4})
			spec.Carries = append(spec.Carries, authoredStrikeCarryBinding{
				ID: relic.ID, Scene: id, Registry: relic.Registry, Object: relic.Prefix + ".key_object",
				HolderFilter: relic.Prefix + ".key_holder_filter", Interaction: relic.Prefix + ".interact_object",
				Active: func(state map[string]any) bool {
					delivered, _ := state["delivered"].(map[string]any)
					return state["phase"] == fmt.Sprintf("door-%d", relic.Door) && delivered[relic.ID] != true
				},
			})
		}
		seen := map[string]bool{}
		for _, encounter := range lostToLightEncounters {
			if encounter.MapBubble != mapBubble {
				continue
			}
			for _, group := range encounter.Groups {
				if seen[group.Name] {
					continue
				}
				seen[group.Name] = true
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "optional:" + group.Name,
					Registry: encounter.Registry, Name: group.Name, Family: 1})
			}
		}
		scene.Bindings = append(scene.Bindings, lostToLightAVBindings(mapBubble)...)
		spec.Scenes = append(spec.Scenes, scene)
	}
	return spec
}

func lostToLightObject(registry uint32, name string, enabled bool) storySensorCommand {
	return storySensorCommand{Role: 1, Registry: registry, Name: name, Family: 4, State: ObjectInitialState{Enabled: enabled}}
}

func lostToLightRelicCommands(relic lostLightRelic, active, delivered bool) []storySensorCommand {
	key := lostToLightObject(relic.Registry, relic.Prefix+".key_object", active && !delivered)
	key.State = ObjectInitialState{Enabled: active && !delivered, Arguments: []ObjectInitialArgument{{ReportBoundEntity: true}}}
	// Disabling a managed pickup alone leaves its attached native entity alive.
	// Only a genuinely delivered relic may retire that pickup's generation.
	key.Restart = delivered
	deposit := initialFilteredInteraction(StorySensorKey{relic.Registry, 33, relic.FilterIndex})
	deposit.Enabled = false
	deposit.Arguments[0].Filter.Field2 = 1
	return []storySensorCommand{
		key, lostToLightObject(relic.Registry, relic.Prefix+".lock_object", true),
		lostToLightObject(relic.Registry, relic.Prefix+".receptacle_object", active || delivered),
		{Role: 1, Registry: relic.Registry, Name: relic.Prefix + ".interact_object", Family: 4, State: deposit},
		{Role: 1, Registry: relic.Registry, Name: relic.Prefix + ".key_holder_filter", Family: 33, State: ObjectFilterState{}},
	}
}

func lostToLightDeviceInitial(registry uint32, name string) storySensorCommand {
	return storySensorCommand{Role: 1, Registry: registry, Name: name, Family: 22,
		State: DeviceControllerState{Channels: [3]DeviceControllerChannel{{Revision: 1}, {}, {}}}}
}

func lostToLightDevice(registry uint32, name string, open bool) storySensorCommand {
	var target float32
	if open {
		target = 1
	}
	// Channel0 is source-class motion. Endpoint0/1 open polarity is a
	// reconstruction pending each actual native door, not a universal rule.
	return storySensorCommand{Role: 1, Registry: registry, Name: name, Family: 22,
		DeviceTargets: []DeviceChannelTarget{{Channel: deviceControllerMotionChannel, Target: target}}}
}

func lostToLightInitialize(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	life := lostToLightLifetime(0)
	life.MapBubble = scene.MapBubble
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{storyCommonRegistry, lostLightLocks, lostLightMission, lostLightChamber, lostLightGrave, lostLightTemple, 0xf9ce1750}, Lifetime: life,
	})
	if err != nil {
		return nil, nil, err
	}
	for _, approach := range lostToLightApproaches {
		if approach.Map == scene.MapBubble {
			commands = append(commands, storySensorCommand{Role: 1, Registry: approach.Registry, Name: approach.Name,
				Family: 29, State: TriggerInitialState{}})
		}
	}
	for _, relic := range lostToLightRelics {
		if relic.Map == scene.MapBubble {
			commands = append(commands, lostToLightRelicCommands(relic, false, false)...)
			commands = append(commands, lostToLightDeviceInitial(relic.Registry, relic.Prefix+".lock_device"))
		}
	}
	for _, controller := range scene.Sensors {
		if controller.Variant == 22 && (controller.Key == fmt.Sprintf("%08x", lostLightMission) ||
			controller.Key == fmt.Sprintf("%08x", lostLightGrave) || controller.Key == fmt.Sprintf("%08x", lostLightTemple)) {
			registry, err := strconv.ParseUint(controller.Key, 16, 32)
			if err != nil {
				return nil, nil, err
			}
			commands = append(commands, lostToLightDeviceInitial(uint32(registry), controller.Name))
		}
	}
	if scene.MapBubble == 10 {
		commands = append(commands,
			storySensorCommand{Role: 1, Registry: lostLightChamber, Name: "boss_squad__boss", Family: 2, State: ActorSensorState{}},
			storySensorCommand{Role: 1, Registry: lostLightChamber, Name: "boss_door_object", Family: 4,
				State: ObjectInitialState{Enabled: true, Arguments: []ObjectInitialArgument{{Fields: &ObjectArgumentFields{
					Channel0Target: 1, Channel2Revision: 1, Channel2Target: 1,
				}}}}},
			lostToLightCrystal(false),
			storySensorCommand{Role: 1, Registry: lostLightChamber, Name: "invulnerable_hop_on", Family: 24,
				State: HolderSensorState{Filter: nullSensorReference()}})
	}
	presentation, err := ttkCampaignPresentationInitial("lost-to-light", scene)
	if err != nil {
		return nil, nil, err
	}
	commands = append(commands, presentation...)
	voice, err := stoppedSequenceInitialCommands(scene, lostLightLocks, lostToLightAVSequences...)
	if err != nil {
		return nil, nil, err
	}
	commands = append(commands, voice...)
	music, err := stoppedMusicInitialCommands(scene, lostLightMission, "music")
	if err != nil {
		return nil, nil, err
	}
	commands = append(commands, music...)
	if scene.MapBubble == 11 {
		commands = append(commands,
			storySensorCommand{Role: 1, Registry: lostLightGrave, Name: "ambient_wizard_squad__wizard", Family: 2, State: ActorSensorState{}},
			storySensorCommand{Role: 1, Registry: lostLightGrave, Name: "first_door_lock_ghost_link", Family: 63, State: GhostLinkState{}},
			storySensorCommand{Role: 1, Registry: lostLightGrave, Name: "ambient_first_ambush_trigger", Family: 29, State: TriggerInitialState{}},
			storySensorCommand{Role: 1, Registry: lostLightGrave, Name: "ambient_second_ambush_trigger", Family: 29, State: TriggerInitialState{}})
	} else if scene.MapBubble == 3 {
		commands = append(commands, storySensorCommand{Role: 1, Registry: lostLightTemple, Name: "ambush_e_trigger", Family: 29, State: TriggerInitialState{}})
	}
	return annotations, commands, nil
}

func lostToLightCrystal(enabled bool) storySensorCommand {
	// This source interaction has mode0 and no authored holder-filter sibling.
	// Native005755e0 leaves the constructor's external-filter requirement intact
	// for Field0=0. Field0=2 explicitly clears that requirement, retaining the
	// source's intrinsic, distance and view checks. Revision1 is armed inactive
	// and requires the client's acknowledgement of that exact revision.
	return storySensorCommand{Role: 1, Registry: lostLightChamber, Name: "crystal_object", Family: 4,
		State: initialIntrinsicInteraction(enabled)}
}

func lostToLightEffects(command game.Command, state map[string]any) ([]storySensorCommand, error) {
	if commands, handled, err := lostToLightAVEffect(command, state); handled {
		return commands, err
	}
	if commands, handled, err := ttkCampaignPresentation("lost-to-light", command, state); handled {
		return commands, err
	}
	switch command.Type {
	case "objective.activate":
		return lostToLightObjective(command.Objective, state)
	case "encounter.activate":
		if command.Objective != "restore" && command.Objective != "finished" {
			return nil, fmt.Errorf("unsupported Lost to Light encounter %q", command.Objective)
		}
		return lostToLightPopulation(state, command.Objective == "finished")
	default:
		return nil, fmt.Errorf("unsupported Lost to Light projection %s/%s", command.Type, command.Objective)
	}
}
