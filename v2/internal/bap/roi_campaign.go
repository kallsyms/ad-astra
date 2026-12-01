package bap

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type roiCampaignWitness struct {
	ID, Type, Name string
	Registry       uint32
	Family         int
	Combatant      uint32
	Optional       bool
}

type roiCampaignPopulation struct {
	Registry             uint32
	Squad, Objective     string
	Selector, Attachment int32
	Actors               []missionFixedActorDefinition
}

type roiCampaignStage struct {
	ID, Objective  string
	Map            int32
	Phase          int32
	Witnesses      []roiCampaignWitness
	Population     []roiCampaignPopulation
	Cinematic      string
	CinematicSlice int32
}

type roiCampaignChapter struct {
	Kind, Symbol, Catalog, Destination string
	Selection                          DirectorSelection
	Index                              int16
	Primary, Public                    uint32
	Bubbles                            int32
	Initial, Playable                  int32
	Opening                            string
	Registry                           uint32
	Phases                             []uint32
	Stages                             []roiCampaignStage
	Cohorts                            []authoredStrikeActorCohort
	Carries                            []authoredStrikeCarryBinding
	InitialObjects                     func(packageSceneDefinition) ([]storySensorCommand, error)
	Mechanics                          func(*roiCampaignStage, map[string]any, int32) ([]storySensorCommand, error)
}

func (chapter roiCampaignChapter) gameDefinition() game.Definition {
	stages := make([]game.ROICampaignStage, 0, len(chapter.Stages))
	for _, stage := range chapter.Stages {
		definition := game.ROICampaignStage{ID: stage.ID, Scene: roiCampaignSceneID(stage.Map * 8), Cinematic: stage.Cinematic}
		for _, witness := range stage.Witnesses {
			if witness.Type != "" && witness.Type != "carry" && !witness.Optional {
				definition.Conditions = append(definition.Conditions, game.ROICampaignCondition{Type: witness.Type, Name: witness.ID})
			}
			if witness.Family == 2 {
				definition.Actors = append(definition.Actors, witness.ID)
			}
			if witness.Type == "carry" {
				definition.Carries = append(definition.Carries, witness.ID)
			}
		}
		stages = append(stages, definition)
	}
	return game.ROICampaignDefinition(chapter.Kind, stages)
}

func roiCampaignSceneID(index int32) string { return fmt.Sprintf("slice-%d", index) }

func roiCampaignSceneIndex(state map[string]any) (int32, bool) {
	name, _ := state["scene"].(string)
	value, err := strconv.ParseInt(strings.TrimPrefix(name, "slice-"), 10, 32)
	return int32(value), err == nil && name == roiCampaignSceneID(int32(value)) && value >= 0
}

func (chapter roiCampaignChapter) lifetime(phase int32, mapBubble int32) ActivityLifetimeState {
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.PhaseIndex, life.MapBubble = phase, mapBubble
	if phase >= 0 && int(phase) < len(chapter.Phases) {
		life.PhaseHash = chapter.Phases[phase]
	}
	return life
}

func (chapter roiCampaignChapter) stage(state map[string]any) (*roiCampaignStage, error) {
	index, ok := state["stageIndex"].(float64)
	if !ok || index < 0 || index >= float64(len(chapter.Stages)) || index != float64(int(index)) {
		return nil, fmt.Errorf("%s has invalid retained stage", chapter.Kind)
	}
	return &chapter.Stages[int(index)], nil
}

func (chapter roiCampaignChapter) definition() activityDefinition {
	spec := chapter.spec()
	adapter := spec.adapter()
	adapter.Input = chapter.monitorInput(adapter.Input)
	adapter.Startup = &destinationStartupDefinition{
		ObjectiveRegistry: chapter.Registry, ObjectiveName: chapter.Stages[0].Objective,
		Playable:         WorldLoadReference{Unknown00: 1, Index: chapter.Playable, Hash: EmptyDefinitionHash},
		InitialPhaseHash: chapter.Phases[0], PlayablePhaseIndex: chapter.Stages[0].Phase,
		PlayablePhaseHash: chapter.Phases[chapter.Stages[0].Phase],
	}
	if chapter.Opening != "" {
		adapter.Startup.CinematicRegistry, adapter.Startup.CinematicName = chapter.Registry, chapter.Opening
	}
	for _, stage := range chapter.Stages {
		if stage.Cinematic == "" {
			continue
		}
		adapter.Cinematics = append(adapter.Cinematics, missionCinematicDefinition{
			Name: stage.Cinematic, Registry: chapter.Registry, SensorName: stage.Objective,
			Scene:        WorldLoadReference{Unknown00: 1, Index: stage.CinematicSlice, Hash: EmptyDefinitionHash},
			RetiredEvent: "roi.cinematic.retired", PhaseIndex: stage.Phase, PhaseHash: chapter.Phases[stage.Phase],
		})
	}
	definition := activityDefinition{
		Build: bapwire.ClientBuildOrbis56578, Scenario: chapter.Symbol,
		Kind: chapter.Kind, Catalog: chapter.Catalog, Destination: chapter.Destination,
		MissionLevel: 42, StoryProtocol: true, Completes: true, Adapter: adapter, RewardItems: []uint16{},
		PrimaryHostsPrivateAreas: true, PrimaryHostsPrivateGlobals: true,
		Global: ActivityGlobalDefinition{
			ActivityIndex: chapter.Index, ActivityIdentifier: chapter.Symbol, BubbleCount: chapter.Bubbles,
			InitialInsertion: chapter.Initial, InitialSpawnHash: EmptyDefinitionHash,
			PrimaryChecksum: chapter.Primary, WorldChecksum: chapter.Public,
			InitialVariables: missionObjectiveVariables(),
		},
	}
	if chapter.Opening != "" {
		definition.Global.InitialLoad = InitialActivityLoadCinematic
	}
	checkpoints := map[string]checkpointEncounter{}
	var playablePhases []string
	for _, stage := range chapter.Stages {
		if stage.Cinematic == "" {
			playablePhases = append(playablePhases, stage.ID)
		}
	}
	// Travel can leave the player in the previous map after earning the next
	// stage. Preserve that actual admitted map on a wipe, including transit
	// maps without a required combat stage. The retained script restores its
	// current objective only after the fresh scene is ready.
	for _, source := range spec.Scenes {
		if source.Index%8 != 0 {
			continue
		}
		phase := int32(0)
		for _, stage := range chapter.Stages {
			if stage.Cinematic == "" && stage.Map*8 == source.Index {
				phase = stage.Phase
				break
			}
		}
		checkpoints[source.ID] = checkpointEncounter{Scene: checkpointScenePolicy{Index: source.Index,
			Registry: storyCommonRegistry, EntryPhaseIndex: phase}, Phases: slices.Clone(playablePhases)}
	}
	definition.Checkpoints = spec.checkpointPolicy(chapter.Selection, checkpoints, 4*time.Second,
		func(phase int32) ActivityLifetimeState {
			for _, stage := range chapter.Stages {
				if stage.Phase == phase {
					return chapter.lifetime(phase, stage.Map)
				}
			}
			return chapter.lifetime(phase, chapter.Playable>>3)
		})
	// No DirectorScenes are advertised: earned Director checkpoint ordinals and
	// named stage-specific player spawn groups have not been reconstructed.
	// A controlled same-scene retry constructs that scene's first source phase;
	// the retained script then restores its exact current stage and objectives.
	return definition
}

func (chapter roiCampaignChapter) spec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: chapter.Catalog, Definition: chapter.gameDefinition,
		ResultsPhaseIndex: int32(len(chapter.Phases) - 1), Initialize: chapter.initial, Effects: chapter.effects,
		ActorCohorts: chapter.Cohorts, Carries: chapter.Carries}
	scenes, err := loadPackageSceneCatalog(chapter.Catalog)
	if err != nil {
		panic(err)
	}
	for _, source := range scenes {
		index := source.MapBubble*8 + source.StateIndex
		scene := authoredStrikeScene{ID: roiCampaignSceneID(index), Index: index,
			Bindings: []authoredStrikeBinding{{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12}}}
		seen := map[string]bool{}
		for _, stage := range chapter.Stages {
			if stage.Map != source.MapBubble || source.StateIndex != 0 {
				continue
			}
			for _, witness := range stage.Witnesses {
				if witness.Family == 0 || seen[witness.ID] {
					continue
				}
				seen[witness.ID] = true
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: witness.ID, Registry: witness.Registry,
					Name: witness.Name, Family: witness.Family, CombatantHash: witness.Combatant,
					ObjectDestructionReport: witness.Type == "object-destroyed", ObjectSourceIdentity: witness.Type == "bound-object-dead"})
			}
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	return spec
}

func (chapter roiCampaignChapter) initial(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	var registries []uint32
	for _, sensor := range scene.Sensors {
		if !roiCampaignOwnsSceneResource(scene, sensor) {
			continue
		}
		key, err := sensor.sensorKey()
		if err != nil {
			return nil, nil, err
		}
		if !slices.Contains(registries, key.Key) {
			registries = append(registries, key.Key)
		}
	}
	states, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: registries, Lifetime: chapter.lifetime(0, scene.MapBubble), EnableTriggers: false,
	})
	if err != nil {
		return nil, nil, err
	}
	for _, sensor := range scene.Sensors {
		if !roiCampaignOwnsSceneResource(scene, sensor) {
			continue
		}
		key, err := sensor.sensorKey()
		if err != nil {
			return nil, nil, err
		}
		var state missionSensorState
		switch sensor.Variant {
		case 22:
			state = DeviceControllerState{}
		case 63:
			state = GhostLinkState{}
		}
		if state != nil {
			commands = append(commands, storySensorCommand{Role: 1, Registry: key.Key, Name: sensor.Name, Family: sensor.Variant, State: state})
		}
	}
	if chapter.InitialObjects != nil {
		objects, err := chapter.InitialObjects(scene)
		if err != nil {
			return nil, nil, err
		}
		commands = append(commands, objects...)
	}
	return states, commands, nil
}

func roiCampaignOwnsSceneResource(scene packageSceneDefinition, sensor SensorInitialDefinition) bool {
	return sensorResourceScopeAllows(sensor, SelectedAccountPrimaryStream) || scene.Public != nil && !*scene.Public
}

func (chapter roiCampaignChapter) effects(command game.Command, state map[string]any) ([]storySensorCommand, error) {
	if command.Type == "encounter.activate" && command.Objective == "finished" {
		return nil, nil
	}
	stage, err := chapter.stage(state)
	if err != nil {
		return nil, err
	}
	index, admitted := roiCampaignSceneIndex(state)
	if command.Type == "objective.activate" {
		if command.Objective != stage.ID || stage.Cinematic != "" {
			return nil, fmt.Errorf("%s objective lacks its current stage", chapter.Kind)
		}
		mapBubble := chapter.Playable >> 3
		if admitted {
			mapBubble = index >> 3
		}
		commands := []storySensorCommand{{Role: 1, Registry: storyCommonRegistry, Name: "lifetime", Family: 16,
			State: chapter.lifetime(stage.Phase, mapBubble)}}
		var target *SensorReference
		for _, witness := range stage.Witnesses {
			if witness.Family == 0 {
				continue
			}
			source, err := destinationPackageScene(chapter.Catalog, stage.Map*8)
			if err != nil {
				return nil, err
			}
			definition, err := source.sensorNamed(fmt.Sprintf("%08x", witness.Registry), witness.Name, witness.Family)
			if err != nil {
				return nil, err
			}
			target = &SensorReference{Registry: witness.Registry, Family: int8(witness.Family), Index: int16(definition.Index)}
			break
		}
		seen := map[string]bool{}
		for _, other := range chapter.Stages {
			if other.Cinematic != "" || seen[other.Objective] {
				continue
			}
			seen[other.Objective] = true
			objective := initialPlayerObjectiveState()
			if other.Objective == stage.Objective {
				objective.Phase = 3
				if target != nil {
					objective.Waypoints = objectiveWaypoints(ObjectiveWaypoint{Kind: 8, Source: nullSensorReference(), MapBubble: stage.Map, Target: *target})
				}
			}
			commands = append(commands, storySensorCommand{Role: 1, Registry: chapter.Registry, Name: other.Objective, Family: 32, State: objective})
		}
		return commands, nil
	}
	if command.Type != "encounter.activate" || command.Objective != "current" && command.Objective != "retry" || !admitted {
		return nil, fmt.Errorf("unsupported %s effect %s/%s", chapter.Kind, command.Type, command.Objective)
	}
	return chapter.current(stage, state, index, command.Objective == "retry")
}

func (chapter roiCampaignChapter) current(stage *roiCampaignStage, state map[string]any, index int32, retry bool) ([]storySensorCommand, error) {
	scene, err := destinationPackageScene(chapter.Catalog, index)
	if err != nil {
		return nil, err
	}
	revision, ok := state["interactionRevision"].(float64)
	if !ok || revision < 1 || revision > 2147483647 || revision != float64(int32(revision)) {
		return nil, fmt.Errorf("%s interaction revision invalid", chapter.Kind)
	}
	var commands []storySensorCommand
	var tokens []uint32
	for _, sensor := range scene.Sensors {
		if !roiCampaignOwnsSceneResource(scene, sensor) {
			continue
		}
		key, err := sensor.sensorKey()
		if err != nil {
			return nil, err
		}
		active := false
		for _, witness := range stage.Witnesses {
			active = active || stage.Map*8 == index && witness.Registry == key.Key && witness.Family == sensor.Variant && witness.Name == sensor.Name
		}
		switch sensor.Variant {
		case 29:
			commands = append(commands, storySensorCommand{Role: 1, Registry: key.Key, Name: sensor.Name, Family: 29,
				State: TriggerInitialState{Enabled: active}})
		case 28:
			if active {
				commands = append(commands, storySensorCommand{Role: 1, Registry: key.Key, Name: sensor.Name, Family: 28,
					State: PlayerMonitorState{Filter: nullSensorReference(), Unknown08: int32(revision)}})
			}
		case 63:
			commands = append(commands, storySensorCommand{Role: 1, Registry: key.Key, Name: sensor.Name, Family: 63,
				State: GhostLinkState{Enabled: active, RestartRevision: int32(revision)}})
		case 4:
			var owned *roiCampaignWitness
			for _, declaredStage := range chapter.Stages {
				for _, witness := range declaredStage.Witnesses {
					if witness.Registry == key.Key && witness.Family == 4 && witness.Name == sensor.Name &&
						(witness.Type == "interaction" || witness.Type == "object-destroyed" || witness.Type == "bound-object-dead" || witness.Type == "carried") {
						copy := witness
						owned = &copy
					}
				}
			}
			if owned == nil {
				continue
			}
			if owned.Type == "carried" {
				earned, _ := state["earnedStages"].(map[string]any)
				for _, declaredStage := range chapter.Stages {
					for _, witness := range declaredStage.Witnesses {
						if witness.ID == owned.ID && earned[declaredStage.ID] == true {
							active = true
						}
					}
				}
			}
			object := ObjectInitialState{Enabled: active}
			if owned.Type == "interaction" {
				filter, err := scene.sensorNamed(sensor.Key, strings.TrimSuffix(sensor.Name, "_object")+"_object_filter", 33)
				if err != nil || sensor.ObjectToken == nil {
					return nil, fmt.Errorf("%s interaction lacks its authored filter/token: %s", chapter.Kind, sensor.Name)
				}
				token, err := strconv.ParseUint(*sensor.ObjectToken, 16, 32)
				if err != nil || token == 0 || token == uint64(EmptyDefinitionHash) {
					return nil, fmt.Errorf("%s interaction token invalid", chapter.Kind)
				}
				object = initialFilteredInteraction(StorySensorKey{key.Key, 33, filter.Index})
				object.Enabled = active
				object.Arguments[0].Filter.Field2 = int32(revision)
				commands = append(commands, storySensorCommand{Role: 1, Registry: key.Key, Name: filter.Name, Family: 33,
					State: interactionTokenFilter(uint32(token))})
				if active {
					tokens = append(tokens, uint32(token))
				}
			} else {
				object.Arguments = []ObjectInitialArgument{{ReportBoundEntity: true}}
			}
			commands = append(commands, storySensorCommand{Role: 1, Registry: key.Key, Name: sensor.Name, Family: 4,
				State: object, Restart: retry, ResumeAllocation: !retry && active})
		}
	}
	commands = append(commands, storySensorCommand{Role: 1, Registry: storyCommonRegistry, Name: "players[0]", Family: 12, PlayerTokens: &tokens})
	if chapter.Mechanics != nil {
		mechanics, err := chapter.Mechanics(stage, state, index)
		if err != nil {
			return nil, err
		}
		commands = append(commands, mechanics...)
	}
	if stage.Map*8 != index {
		return commands, nil
	}
	for _, population := range stage.Population {
		members, err := missionSquadMembers(chapter.Catalog, scene, population.Registry, population.Squad)
		if err != nil {
			return nil, err
		}
		counts := make([]int16, len(members))
		// One member per authored category is a finite normal-mode policy.
		// Alternative templates do not increase this requested quantity.
		for member := range counts {
			counts[member] = 1
		}
		proofs, _ := state["stageProofs"].(map[string]any)
		for _, witness := range stage.Witnesses {
			if witness.Type == "squad" && witness.Registry == population.Registry && witness.Name == population.Squad && proofs["squad/"+witness.ID] == true {
				clear(counts)
			}
		}
		actors := slices.Clone(population.Actors)
		for actorIndex, actor := range actors {
			for member, definition := range members {
				if definition.NameHash == fmt.Sprintf("%08x", actor.MemberNameHash) {
					counts[member] = 0
				}
			}
			for _, witness := range stage.Witnesses {
				if witness.Type == "actor" && witness.Registry == population.Registry && witness.Name == actor.Name && proofs["actor/"+witness.ID] == true {
					actors[actorIndex].State.Enabled = false
				}
			}
		}
		batch, err := missionSquadCommands(scene, missionSquadDefinition{
			Registry: population.Registry, Name: population.Squad, Objective: population.Objective,
			Selector: population.Selector, Attachment: population.Attachment, Members: members, FixedActors: actors,
		}, counts, retry)
		if err != nil {
			return nil, err
		}
		for i := range batch {
			batch[i].ResumeAllocation = !retry
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}
