package bap

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

const (
	dustPalaceMission   uint32 = 0xb1750ab0
	dustPalaceAtrium    uint32 = 0xaa6b799a
	dustPalaceOverwatch uint32 = 0xb9bf56f5
	dustPalaceCortex    uint32 = 0x156b66c9
)

type dustPalaceConsole struct {
	MapBubble      int32
	Registry       uint32
	Object, Filter string
	FilterIndex    int
	Token          uint32
}

var dustPalaceConsoles = []dustPalaceConsole{
	{0, dustPalaceAtrium, "pf_io_door1._object", "pf_io_door1._object_filter", 48, 0x80296306},
	{0, dustPalaceAtrium, "pf_io_door2._object", "pf_io_door2._object_filter", 49, 0x80296305},
	{17, dustPalaceOverwatch, "pf_io_door3._object", "pf_io_door3._object_filter", 17, 0x80296304},
	{5, dustPalaceCortex, "pf_io_door4._object", "pf_io_door4._object_filter", 44, 0x80296303},
}

func dustPalaceDefinition() activityDefinition {
	return dustPalaceDefinitionFor(301, 20)
}

type dustPalacePolicy struct {
	Music                              bool
	Catalog                            string
	GameDefinition                     func() game.Definition
	Mission, Atrium, Overwatch, Cortex uint32
	Checksum                           uint32
	Consoles                           []dustPalaceConsole
	Encounters                         map[string]missionEncounter
	Flayers                            []dustPalaceFlayer
	Objectives                         map[string]dustPalacePresentation
	Objects                            map[string][]dustPalaceBranchObject
}

type dustPalaceBranchObject struct {
	ID, Portal, Polyp string
	MapBubble         int32
	Registry          uint32
}

func ordinaryDustPalacePolicy() dustPalacePolicy {
	return dustPalacePolicy{
		Catalog: "dust-palace", GameDefinition: game.DustPalaceDefinition,
		Mission: dustPalaceMission, Atrium: dustPalaceAtrium,
		Overwatch: dustPalaceOverwatch, Cortex: dustPalaceCortex, Checksum: 0x4abb0741,
		Consoles: dustPalaceConsoles, Encounters: dustPalaceEncounters,
		Flayers: dustPalaceFlayers, Objectives: dustPalaceObjectives,
	}
}

func dustPalaceDefinitionFor(node int16, level uint8) activityDefinition {
	policy := ordinaryDustPalacePolicy()
	if node == 301 {
		policy.Music, policy.GameDefinition = true, game.DustPalaceDirectorMusicDefinition
	}
	return policy.definition(node, level)
}

func (policy dustPalacePolicy) definition(node int16, level uint8) activityDefinition {
	spec := policy.spec()
	adapter := spec.adapter()
	if policy.Catalog == "dust-palace" {
		adapter = dustPalaceRequiredFlayerAdapter(adapter)
	}
	return activityDefinition{
		Kind: policy.Catalog, Catalog: policy.Catalog, Destination: "mars", WorldCatalog: "mars_world",
		RespawnRestriction: dustPalaceRespawnRestrictionPolicy(),
		MissionLevel:       level, Mission: adapter, StoryProtocol: true, Completes: true,
		PrimaryHostsPrivateAreas: true, PrimaryHostsPrivateGlobals: true,
		Checkpoints: spec.checkpointPolicy(installedStrikeActivities[node].Selection, map[string]checkpointEncounter{
			"palace":    {Scene: checkpointScenePolicy{Index: 0, Registry: policy.Atrium, EntryPhaseIndex: 1}, Phases: []string{"deploy-ghost", "defend-gate", "clear-approach", "travel"}},
			"overwatch": {Scene: checkpointScenePolicy{Index: 136, Registry: policy.Overwatch, EntryPhaseIndex: 4}, Phases: []string{"deploy-ghost", "defend-gate", "clear-approach", "travel"}},
			"cortex":    {Scene: checkpointScenePolicy{Index: 40, Registry: policy.Cortex, EntryPhaseIndex: 6}, Phases: []string{"deploy-ghost", "clear-approach", "flayers"}},
		}, 4*time.Second, dustPalaceLifetime),
		Global: ActivityGlobalDefinition{BubbleCount: 29, InitialVariables: missionObjectiveVariables(),
			InitialInsertion: 48, InitialSpawnHash: EmptyDefinitionHash,
			PrimaryChecksum: policy.Checksum, WorldChecksum: 0x325c4bed},
	}
}

const dustPalaceMusicRegistry uint32 = 0xedfb1e57

var dustPalaceMusicNames = []string{"cue_intro", "cue1", "cue2", "mss01_cue1_trigger._dialog_sequence", "seq_music_ascent"}

var dustPalaceMusicGlobals = sync.OnceValues(func() (map[StorySensorKey]SensorInitialDefinition, error) {
	scenes, err := loadPackageSceneCatalog("dust-palace")
	if err != nil {
		return nil, err
	}
	return globalSensorDefinitions(scenes)
})

func dustPalaceMusicSceneGlobals(scene packageSceneDefinition) (packageSceneDefinition, error) {
	globals, err := dustPalaceMusicGlobals()
	if err != nil {
		return scene, err
	}
	return sceneWithGlobalDefinitions(scene, globals)
}

func dustPalaceMusicCommands(stage string) ([]storySensorCommand, error) {
	restore := strings.HasPrefix(stage, "restore-")
	widen := stage == "flayers"
	stage = strings.TrimPrefix(strings.TrimPrefix(stage, "restore-"), "restart-")
	var active string
	var arguments []uint32
	switch stage {
	case "intro":
		active = "cue_intro" // Direct fixed playlist; no fabricated choice mask.
	case "palace":
		active, arguments = "cue1", []uint32{3}
	case "cortex":
		active, arguments = "cue2", []uint32{1}
	case "flayers":
		active, arguments = "cue2", []uint32{7}
	case "silent":
	default:
		return nil, fmt.Errorf("unsupported Dust Palace music stage %s", stage)
	}
	commands := make([]storySensorCommand, 0, len(dustPalaceMusicNames)+1)
	for _, name := range dustPalaceMusicNames {
		// Same-marker restoration and the cue2 mask widening retain activation
		// age. New cues/retries repeat the target after its stop, giving the
		// selected writer a separate application boundary before the start.
		if name == active && (restore || widen) {
			continue
		}
		commands = append(commands, stopSequenceCommand(dustPalaceMusicRegistry, name))
	}
	if active != "" {
		commands = append(commands, primarySequenceCommand(dustPalaceMusicRegistry, active, 0, arguments...))
	}
	return commands, nil
}

func dustPalaceLifetime(phase int32) ActivityLifetimeState {
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.PhaseIndex, life.PhaseHash = phase, authoredNameHash(fmt.Sprintf("phase%02d", phase))
	life.MapBubble = 0
	if phase == 0 {
		life.MapBubble = 6
	} else if phase >= 6 {
		life.MapBubble = 5
	} else if phase >= 4 {
		life.MapBubble = 17
	}
	return life
}

func (policy dustPalacePolicy) spec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: policy.Catalog, Definition: policy.GameDefinition,
		ResultsPhaseIndex: 8, Initialize: policy.initial, Effects: policy.effects,
		CompletionRewards: func(instance, character, class string, level int) ([]uint16, error) {
			return investment.OrdinaryStrikeRewards(policy.Catalog, instance, character, class, level)
		},
	}
	if policy.Music {
		spec.SceneGlobals = dustPalaceMusicSceneGlobals
	}
	for index := int32(0); index < 29; index++ {
		name := fmt.Sprintf("route-%d", index)
		switch index {
		case 0:
			name = "palace"
		case 17:
			name = "overwatch"
		case 5:
			name = "cortex"
		}
		scene := authoredStrikeScene{ID: name, Index: index * 8,
			Bindings: []authoredStrikeBinding{{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12}}}
		for number, console := range policy.Consoles {
			if console.MapBubble == index {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{
					ID: fmt.Sprintf("console-%d", number+1), Registry: console.Registry, Name: console.Object, Family: 4, InteractionToken: console.Token})
			}
		}
		seen := map[string]bool{}
		for _, effect := range slices.Sorted(maps.Keys(policy.Encounters)) {
			encounter := policy.Encounters[effect]
			if encounter.MapBubble != index {
				continue
			}
			for _, group := range encounter.Groups {
				if seen[group.Name] {
					continue
				}
				seen[group.Name] = true
				id := group.Name
				if effect == "palace-entrance" || effect == "flayers" || strings.HasPrefix(effect, "flayer-reinforcements-") {
					id = "optional:" + id
				}
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: id, Registry: encounter.Registry, Name: group.Name, Family: 1})
			}
		}
		if index == 5 {
			for _, boss := range policy.Flayers {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: boss.ID, Registry: policy.Cortex, Name: boss.Actor,
					Family: 2, CombatantHash: boss.Combatant, TrackActorAvailability: policy.Catalog == "dust-palace"})
			}
		}
		for _, effect := range slices.Sorted(maps.Keys(policy.Objects)) {
			for _, object := range policy.Objects[effect] {
				if object.MapBubble == index && object.Polyp != "" {
					scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: object.ID,
						Registry: object.Registry, Name: object.Polyp, Family: 4})
				}
			}
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	return spec
}

func (policy dustPalacePolicy) initial(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{storyCommonRegistry, policy.Mission, policy.Atrium, policy.Overwatch, policy.Cortex},
		Lifetime:   dustPalaceLifetime(0), EnableTriggers: true,
	})
	if err != nil {
		return nil, nil, err
	}
	commands, err = ordinaryStrikePresentationInitial(policy.Catalog, scene, commands)
	if err != nil {
		return nil, nil, err
	}
	if policy.Music {
		music, musicErr := stoppedSequenceInitialCommands(scene, dustPalaceMusicRegistry, dustPalaceMusicNames...)
		if musicErr != nil {
			return nil, nil, musicErr
		}
		commands = append(commands, music...)
	}
	for _, console := range policy.Consoles {
		if console.MapBubble != scene.MapBubble {
			continue
		}
		commands = append(commands,
			storySensorCommand{Role: 1, Registry: console.Registry, Name: console.Filter, Family: 33, State: interactionTokenFilter(console.Token)},
			dustPalaceObject(console.Registry, console.Object, ObjectInitialState{Enabled: false}))
	}
	for number, console := range policy.Consoles[:3] {
		if console.MapBubble == scene.MapBubble {
			commands = append(commands, dustPalaceObject(console.Registry, fmt.Sprintf("o_dummy_door%d", number+1), ObjectInitialState{Enabled: true,
				Arguments: []ObjectInitialArgument{{Fields: &ObjectArgumentFields{Channel0Revision: 1, Channel0Target: 1, Channel2Revision: 1}}}}))
		}
	}
	return annotations, commands, nil
}

func dustPalaceObject(registry uint32, name string, state ObjectInitialState) storySensorCommand {
	return storySensorCommand{Role: 1, Registry: registry, Name: name, Family: 4, State: state}
}

func (policy dustPalacePolicy) consoleCommands(number int, enabled bool) []storySensorCommand {
	console := policy.Consoles[number-1]
	state := ObjectInitialState{Enabled: false}
	if enabled {
		state = initialFilteredInteraction(StorySensorKey{console.Registry, 33, console.FilterIndex})
	}
	tokens := []uint32{}
	if enabled {
		tokens = append(tokens, console.Token)
	}
	return []storySensorCommand{dustPalaceObject(console.Registry, console.Object, state),
		{Role: 1, Registry: storyCommonRegistry, Name: "players[0]", Family: 12, PlayerTokens: &tokens}}
}

func (policy dustPalacePolicy) effects(command game.Command, snapshot map[string]any) ([]storySensorCommand, error) {
	if policy.Catalog == "dust-palace" && command.Type == "encounter.activate" && strings.HasPrefix(command.Objective, "flayer-recover/") {
		return dustPalaceFlayerRecoveryCommands(command, snapshot)
	}
	if policy.Music && command.Type == "encounter.activate" && strings.HasPrefix(command.Objective, "music/") {
		return dustPalaceMusicCommands(strings.TrimPrefix(command.Objective, "music/"))
	}
	if commands, handled, err := ordinaryStrikePresentationCommands(policy.Catalog, command.Type+"/"+command.Objective); handled {
		return commands, err
	}
	if command.Type == "objective.activate" {
		return policy.objective(command.Objective)
	}
	if command.Type != "encounter.activate" {
		return nil, fmt.Errorf("unsupported Dust Palace command %s", command.Type)
	}
	name := command.Objective
	if strings.HasPrefix(name, "blight-cleared-") {
		for _, objects := range policy.Objects {
			for _, object := range objects {
				if name == "blight-cleared-"+object.ID {
					return policy.objectCommands(object, false), nil
				}
			}
		}
		return nil, fmt.Errorf("unknown Dust Palace blight %q", name)
	}
	if strings.HasPrefix(name, "console-") {
		return policy.consoleCommands(int(name[len(name)-1]-'0'), true), nil
	}
	if strings.HasPrefix(name, "door-open-") {
		number := int(name[len(name)-1] - '0')
		console := policy.Consoles[number-1]
		commands := policy.consoleCommands(number, false)
		return append(commands, storySensorCommand{Role: 1, Registry: console.Registry, Name: fmt.Sprintf("o_dummy_door%d", number), Family: 4,
			DeviceTargets: []DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: 1}}}), nil
	}
	if name == "flayers-finished" {
		return policy.retire(5)
	}
	commands, err := policy.population(name)
	if err != nil {
		return nil, err
	}
	for _, object := range policy.Objects[name] {
		commands = append(commands, policy.objectCommands(object, true)...)
	}
	if strings.HasPrefix(strings.TrimPrefix(name, "vex-"), "defense-") {
		commands = append(commands, policy.consoleCommands(int(name[len(name)-1]-'0'), false)...)
	}
	if name == "flayers" {
		batch, err := policy.bosses()
		if err != nil {
			return nil, err
		}
		commands = append(commands, policy.consoleCommands(4, false)...)
		commands = append(commands, batch...)
	}
	return commands, nil
}

func (policy dustPalacePolicy) objectCommands(object dustPalaceBranchObject, enabled bool) []storySensorCommand {
	commands := []storySensorCommand{dustPalaceObject(object.Registry, object.Portal, ObjectInitialState{Enabled: enabled})}
	if object.Polyp != "" {
		state := ObjectInitialState{Enabled: enabled}
		if enabled {
			// Native0021546c reports80800478 only for the retained bound entity.
			// A missing or removed entity alone cannot count as polyp destruction.
			state.Arguments = []ObjectInitialArgument{{ReportBoundEntity: true}}
		}
		commands = append(commands, dustPalaceObject(object.Registry, object.Polyp, state))
	}
	return commands
}

type dustPalacePresentation struct {
	Phase    int32
	Name     string
	Map      int32
	Point    int16
	Position [3]float32
}

// Waypoints are authored family44 positions in80d01d86, not safe landings.
var dustPalaceObjectives = map[string]dustPalacePresentation{
	"reach-palace":    {0, "phase00.pf_tv_entrance._player_objective", 0, 74, [3]float32{669.4767, -1039.196, -105.0294}},
	"console-1":       {1, "phase01.pf_io_door1._player_objective", 0, 102, [3]float32{610.0279, -1059.1982, -107.1408}},
	"defense-1":       {1, "phase01.pf_killsquads_atrium1._player_objective", 0, 84, [3]float32{611.8173, -1059.5975, -105.5}},
	"clear-atrium":    {2, "phase03.pf_killsquads_atrium2._player_objective", 0, 70, [3]float32{603.2754, -1094.6375, -102.125}},
	"console-2":       {3, "phase03.pf_io_door2._player_objective", 0, 81, [3]float32{603.6500, -1080.7189, -97.1998}},
	"defense-2":       {3, "phase03.pf_killsquads_atrium2._player_objective", 0, 70, [3]float32{603.2754, -1094.6375, -102.125}},
	"reach-overwatch": {4, "phase04.pf_io_door3._player_objective", 17, 94, [3]float32{658.8685, -1039.6757, -65.6121}},
	"clear-overwatch": {4, "phase05.pf_killsquads_penthouse1._player_objective", 17, 94, [3]float32{658.8685, -1039.6757, -65.6121}},
	"console-3":       {4, "phase04.pf_io_door3._player_objective", 17, 96, [3]float32{658.8586, -1047.8738, -67.0985}},
	"defense-3":       {5, "phase05.pf_killsquads_penthouse1._player_objective", 17, 94, [3]float32{658.8685, -1039.6757, -65.6121}},
	"reach-cortex":    {6, "phase06.pf_killsquads_preboss._player_objective", 5, 61, [3]float32{745.8034, -1045.2866, -60.9}},
	"clear-cortex":    {6, "phase06.pf_killsquads_preboss._player_objective", 5, 61, [3]float32{745.8034, -1045.2866, -60.9}},
	"console-4":       {6, "phase06.pf_io_door4._player_objective", 5, 63, [3]float32{747.3985, -1055.3275, -62.4560}},
	"flayers":         {7, "phase07.pf_killsquads_courtyard1._player_objective", 5, 61, [3]float32{745.8034, -1045.2866, -60.9}},
}

func (policy dustPalacePolicy) objective(id string) ([]storySensorCommand, error) {
	active, ok := policy.Objectives[id]
	if !ok {
		return nil, fmt.Errorf("unknown Dust Palace objective %q", id)
	}
	commands := []storySensorCommand{{Role: 1, Registry: storyCommonRegistry, Name: "lifetime", Family: 16, State: dustPalaceLifetime(active.Phase)}}
	seen := map[string]bool{}
	for _, name := range slices.Sorted(maps.Keys(policy.Objectives)) {
		candidate := policy.Objectives[name]
		if seen[candidate.Name] {
			continue
		}
		seen[candidate.Name] = true
		state := initialPlayerObjectiveState()
		if candidate.Name == active.Name {
			state.Phase = 3
			state.Waypoints = objectiveWaypoints(ObjectiveWaypoint{Kind: 8, Source: nullSensorReference(),
				MapBubble: active.Map, Target: SensorReference{policy.Mission, 44, active.Point}, Position: active.Position})
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: policy.Mission, Name: candidate.Name, Family: 32, State: state})
	}
	return commands, nil
}

// Ordinary factories remain convenience entry points for existing callers.
func dustPalaceSpec() authoredStrikeSpec { return ordinaryDustPalacePolicy().spec() }
func dustPalaceEffects(command game.Command, snapshot map[string]any) ([]storySensorCommand, error) {
	return ordinaryDustPalacePolicy().effects(command, snapshot)
}
