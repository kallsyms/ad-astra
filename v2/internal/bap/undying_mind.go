package bap

import (
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

type undyingMindPolicy struct {
	taken, requireMorgath       bool
	catalog                     string
	mission, lower, upper, boss uint32
	primaryChecksum             uint32
}

func ordinaryUndyingMindPolicy() undyingMindPolicy {
	return undyingMindPolicy{catalog: "undying-mind", mission: 0x2762ddea, lower: 0x4cdabefe,
		upper: 0x66dc83e1, boss: 0x8ea7860a, primaryChecksum: 0x75dc3980}
}

func takenUndyingMindPolicy(requireMorgath bool) undyingMindPolicy {
	return undyingMindPolicy{taken: true, requireMorgath: requireMorgath, catalog: "undying-mind-taken",
		mission: 0x0423ef61, lower: 0x0a9e846d, upper: 0xf61961aa, boss: 0xd50aa1c1, primaryChecksum: 0xd5ac956a}
}

func undyingMindDefinition() activityDefinition {
	return ordinaryUndyingMindPolicy().definition(303, 20)
}

func undyingMindTakenDefinition(node int16, level uint8) activityDefinition {
	return takenUndyingMindPolicy(false).definition(node, level)
}

func undyingMindHungerPangsDefinition() activityDefinition {
	return takenUndyingMindPolicy(true).definition(297, 40)
}

func (p undyingMindPolicy) definition(node int16, level uint8) activityDefinition {
	spec := p.spec()
	selection := installedStrikeActivities[node].Selection
	return activityDefinition{
		Kind: p.catalog, Catalog: p.catalog, WorldCatalog: "mars_world", Destination: "mars",
		RespawnRestriction: undyingMindRespawnRestrictionPolicy(p.taken),
		MissionLevel:       level, StoryProtocol: true, Completes: true, Adapter: spec.adapter(),
		PrimaryHostsPrivateAreas: true, PrimaryHostsPrivateGlobals: true,
		Checkpoints: spec.checkpointPolicy(selection, map[string]checkpointEncounter{
			"lower": {Scene: checkpointScenePolicy{Index: 104, Registry: p.lower, EntryPhaseIndex: 0},
				Phases: []string{"lower-initial", "lower-wave-1", "lower-wave-2", "lower-wave-3", "lower-polyps", "lower-taken-boss", "travel"}},
			"upper": {Scene: checkpointScenePolicy{Index: 200, Registry: p.upper, EntryPhaseIndex: 2},
				Phases: []string{"upper-residents", "upper-polyps", "upper-necro", "cyclops"}},
			"boss-room": {Scene: checkpointScenePolicy{Index: 88, Registry: p.boss, EntryPhaseIndex: 4},
				Phases: []string{"boss-entry", "boss"}},
		}, 4*time.Second, p.lifetime),
		Global: ActivityGlobalDefinition{BubbleCount: 29, InitialVariables: missionObjectiveVariables(),
			InitialInsertion: 104, InitialSpawnHash: 0xfb76ecc4,
			PrimaryChecksum: p.primaryChecksum, WorldChecksum: 0x325c4bed},
	}
}

func (p undyingMindPolicy) lifetime(phase int32) ActivityLifetimeState {
	state := initialActivityLifetimeState(ActivityLifetimePlaying)
	state.PhaseIndex = phase
	phaseNames := []string{"phase_lowergarden", "phase_uppergarden", "phase_upper_uppergarden", "phase_hypogeum", "phase_boss", "phase_end"}
	if phase >= 0 && int(phase) < len(phaseNames) {
		state.PhaseHash = authoredNameHash(phaseNames[phase])
	}
	state.MapBubble = 13
	if phase == 1 || phase == 2 {
		state.MapBubble = 25
	} else if phase >= 3 {
		state.MapBubble = 11
	}
	return state
}

var undyingMindGlobals = sync.OnceValues(func() (map[StorySensorKey]SensorInitialDefinition, error) {
	scenes, err := loadPackageSceneCatalog("undying-mind")
	if err != nil {
		return nil, err
	}
	return globalSensorDefinitions(scenes)
})

var undyingMindTakenGlobals = sync.OnceValues(func() (map[StorySensorKey]SensorInitialDefinition, error) {
	scenes, err := loadPackageSceneCatalog("undying-mind-taken")
	if err != nil {
		return nil, err
	}
	return globalSensorDefinitions(scenes)
})

func (p undyingMindPolicy) sceneGlobals(scene packageSceneDefinition) (packageSceneDefinition, error) {
	globals, err := undyingMindGlobals()
	if p.taken {
		globals, err = undyingMindTakenGlobals()
	}
	if err != nil {
		return scene, err
	}
	return sceneWithGlobalDefinitions(scene, globals)
}

func (p undyingMindPolicy) spec() authoredStrikeSpec {
	definition := game.UndyingMindDefinition
	if p.taken {
		definition = func() game.Definition { return game.UndyingMindTakenDefinition(p.requireMorgath) }
	}
	spec := authoredStrikeSpec{Catalog: p.catalog, Definition: definition, ResultsPhaseIndex: 5,
		Initialize: p.initial, Effects: p.effects, SceneGlobals: p.sceneGlobals,
		CompletionRewards: func(instance, character, class string, level int) ([]uint16, error) {
			return investment.OrdinaryStrikeRewards("undying-mind", instance, character, class, level)
		},
	}
	populations := p.populations()
	for mapBubble := int32(0); mapBubble < 29; mapBubble++ {
		id := fmt.Sprintf("route-%d", mapBubble)
		switch mapBubble {
		case 13:
			id = "lower"
		case 25:
			id = "upper"
		case 11:
			id = "boss-room"
		}
		scene := authoredStrikeScene{ID: id, Index: mapBubble * 8,
			Bindings: []authoredStrikeBinding{{ID: "player", Registry: strikeCommonRegistry, Name: "players[0]", Family: 12}}}
		seen := map[string]bool{}
		for _, name := range slices.Sorted(maps.Keys(populations)) {
			for _, encounter := range populations[name] {
				if encounter.MapBubble != mapBubble {
					continue
				}
				for _, group := range encounter.Groups {
					if seen[group.Name] {
						continue
					}
					seen[group.Name] = true
					binding := authoredStrikeBinding{ID: group.Name, Registry: encounter.Registry, Name: group.Name, Family: 1}
					if p.requireMorgath && group.Name == "sq_named_knight" {
						// All three tiers of 80d0abcb bind this AI identity through
						// the placed 80801333 initializer, independently of quota.
						binding.QuestCombatantHash = 0x915f60d2
					}
					scene.Bindings = append(scene.Bindings, binding)
				}
			}
		}
		for _, actor := range p.fixedActors() {
			if actor.Map == mapBubble {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: actor.ID, Registry: actor.Registry,
					Name: actor.Actor, Family: 2, CombatantHash: actor.Combatant, RequireDeathWitness: true})
			}
		}
		for _, object := range p.polyps() {
			if object.Map == mapBubble {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{
					ID: object.ID, Registry: object.Registry, Name: object.Name, Family: 4})
			}
		}
		if mapBubble == 11 {
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{
				ID: "boss-start", Registry: p.boss, Name: "pt_start_boss", Family: 29})
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	return spec
}

type undyingMindPolyp struct {
	ID, Name string
	Registry uint32
	Map      int32
}

func (p undyingMindPolicy) polyps() []undyingMindPolyp {
	if !p.taken {
		return nil
	}
	return []undyingMindPolyp{
		{"lower-polyp-a", "pf_blight_polyp_lowergarden_a_1.o_polyp", p.lower, 13},
		{"lower-polyp-b1", "pf_blight_polyp_lowergarden_b_1.o_polyp", p.lower, 13},
		{"lower-polyp-b2", "pf_blight_polyp_lowergarden_b_2.o_polyp", p.lower, 13},
		{"lower-polyp-b3", "pf_blight_polyp_lowergarden_b_3.o_polyp", p.lower, 13},
		{"upper-polyp-1", "pf_blight_polyp_upper_ext_1.o_polyp", p.upper, 25},
		{"upper-polyp-2", "pf_blight_polyp_upper_ext_2.o_polyp", p.upper, 25},
	}
}

func (p undyingMindPolicy) initial(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{strikeCommonRegistry, p.mission, p.lower, p.upper, p.boss},
		Lifetime:   p.lifetime(0), EnableTriggers: true,
	})
	if err != nil {
		return nil, nil, err
	}
	commands, err = ordinaryStrikePresentationInitial(p.catalog, scene, commands)
	if err != nil {
		return nil, nil, err
	}
	if !p.taken {
		music, err := stoppedSequenceInitialCommands(scene, 0x26b38439, "seq_mars_portal3_cue1", "seq_mars_portal3_cue2")
		if err != nil {
			return nil, nil, err
		}
		commands = append(commands, music...)
	}
	for _, object := range p.polyps() {
		if object.Map == scene.MapBubble {
			commands = append(commands, undyingMindBoundObject(object, false))
		}
	}
	if scene.MapBubble == 13 {
		commands = append(commands,
			undyingMindDoorInitial(p.mission, "o_lowergarden_door", true),
			undyingMindObject(p.lower, "o_lowergarden_door", true))
		if p.taken {
			commands = append(commands, undyingMindObject(p.lower, "o_lowergarden_door_taken", true))
		}
	} else if scene.MapBubble == 25 {
		commands = append(commands,
			undyingMindDoorInitial(p.upper, "o_door_lowergarden", true),
			undyingMindDoorInitial(p.upper, "o_door_hypogeum", false))
		if p.taken {
			commands = append(commands, undyingMindObject(p.upper, "o_door_uppergarden_taken", true))
		}
	}
	return annotations, commands, nil
}

func undyingMindObject(registry uint32, name string, enabled bool) storySensorCommand {
	return storySensorCommand{Role: 1, Registry: registry, Name: name, Family: 4,
		State: ObjectInitialState{Enabled: enabled}}
}

// The placed808028fa name binds the existing dg_* map device. Concrete
// 808028ef initializes channels[1,0,0];005ba408/005bb07c drive physical motion
// only from channel2. Keep the wrapper allocated and advance its motion target.
func undyingMindDoorInitial(registry uint32, name string, open bool) storySensorCommand {
	fields := &ObjectArgumentFields{Channel0Revision: 1, Channel0Target: 1, Channel2Revision: 1}
	if open {
		fields.Channel2Target = 1
	}
	return storySensorCommand{Role: 1, Registry: registry, Name: name, Family: 4,
		State: ObjectInitialState{Enabled: true, Arguments: []ObjectInitialArgument{{Fields: fields}}}}
}

func undyingMindBoundObject(object undyingMindPolyp, enabled bool) storySensorCommand {
	return storySensorCommand{Role: 1, Registry: object.Registry, Name: object.Name, Family: 4,
		State: ObjectInitialState{Enabled: enabled, Arguments: []ObjectInitialArgument{{ReportBoundEntity: true}}}}
}

func (p undyingMindPolicy) effects(command game.Command, state map[string]any) ([]storySensorCommand, error) {
	if commands, handled, err := ordinaryStrikePresentationCommands(p.catalog, command.Type+"/"+command.Objective); handled {
		return commands, err
	}
	if command.Type == "objective.activate" {
		commands, err := p.objectiveState(command.Objective, state)
		return append(commands, p.musicState(state)...), err
	}
	if command.Type != "encounter.activate" {
		return nil, fmt.Errorf("unsupported Undying Mind effect %s/%s", command.Type, command.Objective)
	}
	var commands []storySensorCommand
	switch command.Objective {
	case "music-state":
		return p.musicState(state), nil
	case "music-stop":
		if p.taken {
			return nil, nil
		}
		return undyingMindMusicCommands(SequenceStoppedMarker, SequenceStoppedMarker), nil
	case "lower-finished":
		commands = append(commands,
			undyingMindObject(p.lower, "o_lowergarden_door", false),
			objectDeviceMotion(p.mission, "o_lowergarden_door", true))
		if p.taken {
			commands = append(commands, undyingMindObject(p.lower, "o_lowergarden_door_taken", false))
		}
	case "upper-finished":
		commands = append(commands, objectDeviceMotion(p.upper, "o_door_hypogeum", true))
		if p.taken {
			commands = append(commands, undyingMindObject(p.upper, "o_door_uppergarden_taken", false))
		}
	case "boss-finished":
		commands = append(commands, storySensorCommand{Role: 1, Registry: p.boss, Name: "sq_boss__ultra_hydra", Family: 2,
			State: ActorSensorState{Enabled: false}})
	default:
		batch, err := p.populationCommands(command.Objective)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	}
	if command.Objective == "lower-polyps" || command.Objective == "upper-polyps" {
		mapBubble := int32(13)
		if command.Objective == "upper-polyps" {
			mapBubble = 25
		}
		for _, object := range p.polyps() {
			if object.Map == mapBubble {
				commands = append(commands, undyingMindBoundObject(object, true))
			}
		}
	}
	return append(commands, p.musicState(state)...), nil
}

// Recordings place cue1 on the earned ascent and cue2 in the Hydra fight.
// These are reconstructed gameplay boundaries, not recovered retail callbacks.
// Only cue2's authored playing bit2 is selected; its ending branch has no
// exported argument and is not synthesized here. Music restores as authority.
func (p undyingMindPolicy) musicState(state map[string]any) []storySensorCommand {
	if p.taken {
		return nil
	}
	// A replacement service can temporarily lack Current while the mission
	// retains its owned scene. Missing observation is not an earned departure.
	scene, knownScene := state["scene"].(string)
	if !knownScene || scene == "" {
		return nil
	}
	// A qualified modern target is a cancellable proposal. Preserve the
	// already published authority even if another effect is projected while
	// that proposal is pending; the committed retry has its own stop effect.
	if _, pending := state["checkpointTarget"].(map[string]any); state["interrupted"] == true && pending {
		return nil
	}
	ascent, boss := uint8(SequenceStoppedMarker), uint8(SequenceStoppedMarker)
	if state["completed"] != true && state["interrupted"] != true {
		if scene == "upper" && state["lowerCleared"] == true && state["upperCleared"] != true &&
			(state["phase"] == "upper-residents" || state["phase"] == "cyclops") {
			ascent = 0
		}
		if scene == "boss-room" && state["phase"] == "boss" && state["upperCleared"] == true &&
			state["entryCleared"] == true && state["bossTrigger"] == true {
			boss = 0
		}
	}
	return undyingMindMusicCommands(ascent, boss)
}

func undyingMindMusicCommands(ascent, boss uint8) []storySensorCommand {
	return []storySensorCommand{
		primarySequenceCommand(0x26b38439, "seq_mars_portal3_cue1", ascent),
		primarySequenceCommand(0x26b38439, "seq_mars_portal3_cue2", boss, 2),
	}
}

func (p undyingMindPolicy) objectives() []struct{ ID, Name string } {
	objectives := []struct{ ID, Name string }{
		{"lower", "phase_lowergarden.pf_objective_lower._player_objective"},
		{"upper", "phase_upper_uppergarden.pf_objective_kill._player_objective"},
		{"cyclops", "phase_upper_uppergarden.pf_objective_cyclops._player_objective"},
		{"hypogeum", "phase_hypogeum.pf_objective_gate._player_objective"},
		{"boss", "phase_boss.pf_objective_kill_a._player_objective"},
	}
	if p.taken {
		objectives[0].Name = "phase_lowergarden.pf_objective_lower_taken_kill._player_objective"
		objectives = append(objectives, []struct{ ID, Name string }{
			{"lower-polyps", "phase_lowergarden.pf_objective_lower_taken_polyps._player_objective"},
			{"lower-taken-boss", "phase_lowergarden.pf_objective_lower_taken_boss._player_objective"},
			{"upper-polyps", "phase_upper_uppergarden.pf_objective_taken_int._player_objective"},
			{"upper-necro", "phase_upper_uppergarden.pf_objective_taken_necro._player_objective"},
		}...)
	}
	return objectives
}

func (p undyingMindPolicy) objectiveState(name string, snapshot map[string]any) ([]storySensorCommand, error) {
	phase := int32(0)
	switch name {
	case "upper", "cyclops", "upper-polyps", "upper-necro":
		phase = 2
	case "hypogeum":
		phase = 3
	case "boss":
		phase = 4
	}
	lifetime := p.lifetime(phase)
	if name == "upper" && snapshot["scene"] == "lower" && snapshot["lowerCleared"] == true && snapshot["upperCleared"] != true {
		// The original guide keeps this restriction until the later Oculator
		// terminal. Native00c08078's map getter feeds restriction/last-standing;
		// spawn selection uses the separate SpawnOverrideSlice/SpawnGroupName.
		// Keep the owned lower map while the upper objective is already shown.
		// Actual upper arrival publishes its own map25 lifetime normally.
		lifetime.MapBubble = 13
	}
	commands := []storySensorCommand{{Role: 1, Registry: strikeCommonRegistry, Name: "lifetime", Family: 16, State: lifetime}}
	found := false
	for _, objective := range p.objectives() {
		state := initialPlayerObjectiveState()
		if objective.ID == name {
			found = true
			state.Phase = 3
			state.Waypoints = objectiveWaypoints(p.waypoint(name))
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: p.mission, Name: objective.Name, Family: 32, State: state})
	}
	if !found {
		return nil, fmt.Errorf("unknown Undying Mind objective %q", name)
	}
	return commands, nil
}

// Config80d0c050's scoped references and activity-point transforms provide
// the ordinary route's markers. These are HUD targets, not safe landing poses.
func (p undyingMindPolicy) waypoint(objective string) ObjectiveWaypoint {
	point := ObjectiveWaypoint{Kind: 8, Source: nullSensorReference(), MapBubble: 13,
		Target: SensorReference{p.mission, 44, 31}, Position: [3]float32{-580.04596, -1012.574, -228.55356}}
	switch objective {
	case "upper", "upper-polyps", "upper-necro":
		point.MapBubble, point.Target.Index = 25, 48
		point.Position = [3]float32{-411.60959, -841.16046, -186.98871}
	case "cyclops":
		point.MapBubble, point.Target.Index = 25, 38
		point.Position = [3]float32{-420.8306, -646.0532, -169.2491}
	case "hypogeum":
		point.MapBubble, point.Target.Index = 11, 39
		point.Position = [3]float32{-619.41864, -478.29996, -158.16186}
	case "boss":
		point.MapBubble, point.Target.Index = 11, 41
		point.Position = [3]float32{-617.34668, -480.47464, -155.765}
	}
	if p.taken {
		switch objective {
		case "upper":
			point.Target.Index = 67
		case "upper-polyps":
			point.Target.Index = 51
			point.Position = [3]float32{-411.30002, -842, -186.90001}
		case "upper-necro":
			point.Target.Index = 53
			point.Position = [3]float32{-475.82257, -772.02515, -180.29581}
		case "cyclops":
			point.Target.Index = 56
		case "hypogeum":
			point.Target.Index = 63
		case "boss":
			point.Target.Index = 65
		default:
			point.Target.Index = 72
		}
	}
	return point
}
