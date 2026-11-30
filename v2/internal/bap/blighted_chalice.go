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

func blightedChaliceDefinition(node int16, level uint8) activityDefinition {
	spec := blightedChaliceSpec()
	if node == 335 {
		spec.Definition = game.BlightedChaliceDirectorDefinition
		spec.Initialize = blightedChaliceDirectorInitial
	}
	return activityDefinition{
		Kind: "blighted-chalice", Catalog: "blighted-chalice", Destination: "moon", WorldCatalog: "moon_world",
		RespawnRestriction: blightedChaliceRespawnRestrictionPolicy(),
		MissionLevel:       level, Adapter: blightedChaliceAdapter(spec), StoryProtocol: true, Completes: true,
		PrimaryHostsPrivateAreas: true, PrimaryHostsPrivateGlobals: true,
		Checkpoints: spec.checkpointPolicy(installedStrikeActivities[node].Selection, map[string]checkpointEncounter{
			"pits": {Scene: checkpointScenePolicy{Index: 112, Registry: blightedChalicePits, EntryPhaseIndex: 0},
				Phases: []string{"opening-taken", "hive-wave", "husk-deposit", "hunt"}},
			"wormway": {Scene: checkpointScenePolicy{Index: 40, Registry: blightedChaliceLower, EntryPhaseIndex: 2}, Phases: []string{"hunt"}},
			"wisdom":  {Scene: checkpointScenePolicy{Index: 104, Registry: blightedChaliceWisdom, EntryPhaseIndex: 3}, Phases: []string{"hunt"}},
			"shrine": {Scene: checkpointScenePolicy{Index: 72, Registry: blightedChaliceShrine, EntryPhaseIndex: 5},
				Phases: []string{"outer-blight", "acolytes", "malok"}},
		}, 4*time.Second, blightedChaliceLifetime),
		Global: ActivityGlobalDefinition{BubbleCount: 15, DisabledBubbles: []int{0, 4},
			InitialVariables: missionObjectiveVariables(), InitialInsertion: 112, InitialSpawnHash: 0xa842d7ab,
			PrimaryChecksum: 0x23d0d4ee, WorldChecksum: 0x4776b394},
	}
}

func blightedChaliceDirectorInitial(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	annotations, commands, err := blightedChaliceInitial(scene)
	if err != nil {
		return nil, nil, err
	}
	music, err := stoppedMusicInitialCommands(scene, blightedChaliceMusicRegistry, "music")
	if err != nil {
		return nil, nil, err
	}
	return annotations, append(commands, music...), nil
}

func blightedChaliceLifetime(phase int32) ActivityLifetimeState {
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.PhaseIndex = phase
	phases := []string{"locked_wormway_phase", "scan_wormway_phase", "goto_lowercitadel_phase", "goto_wisdom_phase", "goto_reactor_phase", "outer_reactor_phase", "boss_reactor_phase", "end_reactor_phase"}
	if phase >= 0 && int(phase) < len(phases) {
		life.PhaseHash = authoredNameHash(phases[phase])
	}
	life.MapBubble = 14
	switch phase {
	case 2:
		life.MapBubble = 5
	case 3:
		life.MapBubble = 13
	case 4, 5, 6, 7:
		life.MapBubble = 9
	}
	return life
}

var blightedChaliceGlobals = sync.OnceValues(func() (map[StorySensorKey]SensorInitialDefinition, error) {
	scenes, err := loadPackageSceneCatalog("blighted-chalice")
	if err != nil {
		return nil, err
	}
	return globalSensorDefinitions(scenes)
})

func blightedChaliceSceneGlobals(scene packageSceneDefinition) (packageSceneDefinition, error) {
	globals, err := blightedChaliceGlobals()
	if err != nil {
		return scene, err
	}
	return sceneWithGlobalDefinitions(scene, globals)
}

func blightedChaliceSpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: "blighted-chalice", Definition: game.BlightedChaliceDefinition,
		ResultsPhaseIndex: 7, Initialize: blightedChaliceInitial, Effects: blightedChaliceEffects,
		SceneGlobals: blightedChaliceSceneGlobals,
		CompletionRewards: func(instance, character, class string, level int) ([]uint16, error) {
			return investment.OrdinaryStrikeRewards("blighted-chalice", instance, character, class, level)
		},
	}
	for lock := 0; lock < 3; lock++ {
		prefix := fmt.Sprintf("lock[%d].", lock)
		spec.Carries = append(spec.Carries, authoredStrikeCarryBinding{
			ID: fmt.Sprintf("husk-%d", lock+1), Scene: "pits", Registry: blightedChalicePits,
			Object: prefix + "key_object", HolderFilter: prefix + "key_holder_filter", Interaction: prefix + "interact_object",
			Active: func(state map[string]any) bool {
				return state["phase"] == "husk-deposit" && state["huskReady"] == true && state["locksOpened"] == float64(lock)
			},
		})
	}
	for _, mapBubble := range []int32{1, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14} {
		id := fmt.Sprintf("route-%d", mapBubble)
		switch mapBubble {
		case 14:
			id = "pits"
		case 5:
			id = "wormway"
		case 13:
			id = "wisdom"
		case 9:
			id = "shrine"
		}
		scene := authoredStrikeScene{ID: id, Index: mapBubble * 8,
			Bindings: []authoredStrikeBinding{{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12}}}
		for _, encounterID := range slices.Sorted(maps.Keys(blightedChaliceEncounters)) {
			encounter := blightedChaliceEncounters[encounterID]
			if encounter.MapBubble != mapBubble {
				continue
			}
			for _, group := range encounter.Groups {
				bindingID := blightedChaliceSquadBindings[group.Name]
				if bindingID == "" {
					bindingID = "optional:" + group.Name
				}
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: bindingID,
					Registry: encounter.Registry, Name: group.Name, Family: 1})
			}
		}
		if mapBubble == 14 {
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "malok-introduction", Registry: blightedChalicePits, Name: "pt_boss_intro", Family: 29})
			for lock := 0; lock < 3; lock++ {
				scene.Bindings = append(scene.Bindings,
					authoredStrikeBinding{ID: fmt.Sprintf("husk-%d", lock+1), Registry: blightedChalicePits, Name: fmt.Sprintf("lock[%d].key_object", lock), Family: 4},
					authoredStrikeBinding{ID: fmt.Sprintf("husk-lock-%d", lock+1), Registry: blightedChalicePits, Name: fmt.Sprintf("lock[%d].interact_object", lock), Family: 4})
			}
		} else if mapBubble == 9 {
			for _, encounter := range blightedChaliceMiasmaEncounters(malokFinalPhase) {
				for _, group := range encounter.Groups {
					scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "optional:" + group.Name, Registry: encounter.Registry, Name: group.Name, Family: 1})
				}
			}
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "malok", Registry: blightedChaliceShrine,
				Name: "sq_kingpin_boss__knight", Family: 2, CombatantHash: 0xa428a7c1, RequireDeathWitness: true})
			for _, blight := range blightedChaliceBlights {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: blight.ID, Registry: blightedChaliceShrine, Name: blight.polypName(), Family: 4})
			}
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	return spec
}

type blightedChaliceBlight struct {
	ID, Pattern string
	PolypObject string
}

var blightedChaliceBlights = []blightedChaliceBlight{
	{ID: "entrance-blight", Pattern: "pf_initial_blight"},
	{ID: "blight-left", Pattern: "pf_miasma.pf_blight_left"},
	{ID: "blight-center", Pattern: "pf_miasma.pf_blight_center"},
	{ID: "blight-right", Pattern: "pf_miasma.pf_blight_right"},
	{ID: "blight-door", Pattern: "pf_miasma.pf_blight_entrance"},
	{ID: "blight-reactor", Pattern: "pf_miasma.pf_blight_reactor[1]"},
	{ID: "blight-reactor-tunnel", Pattern: "pf_miasma.pf_blight_reactor[0]"},
	{ID: "blight-outer-tunnel", PolypObject: "pf_miasma.o_polyp_outer_tunnel"},
}

func (blight blightedChaliceBlight) polypName() string {
	if blight.PolypObject != "" {
		return blight.PolypObject
	}
	return blight.Pattern + ".o_polyp"
}

func blightedChaliceObject(registry uint32, name string, enabled, reportEntity bool) storySensorCommand {
	state := ObjectInitialState{Enabled: enabled}
	if reportEntity {
		state.Arguments = []ObjectInitialArgument{{ReportBoundEntity: true}}
	}
	return storySensorCommand{Role: 1, Registry: registry, Name: name, Family: 4, State: state}
}

func blightedChaliceInitial(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{storyCommonRegistry, blightedChaliceMission, blightedChalicePits, blightedChaliceLower, blightedChaliceWisdom, blightedChaliceShrine},
		Lifetime:   blightedChaliceLifetime(0), EnableTriggers: true,
	})
	if err != nil {
		return nil, nil, err
	}
	commands, err = ordinaryStrikePresentationInitial("blighted-chalice", scene, commands)
	if err != nil {
		return nil, nil, err
	}
	device := func(registry uint32, name string, open bool) {
		target := float32(0)
		if open {
			target = 1
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: registry, Name: name, Family: 22,
			State: DeviceControllerState{Channels: [3]DeviceControllerChannel{{Target: target, Revision: 1}, {Target: 1, Revision: 1}, {}}}})
	}
	switch scene.MapBubble {
	case 14:
		device(blightedChalicePits, "d_inner_door", false)
		device(blightedChalicePits, "d_outer_door", false)
		for lock := 0; lock < 3; lock++ {
			prefix := fmt.Sprintf("lock[%d].", lock)
			device(blightedChalicePits, prefix+"lock_device", false)
			commands = append(commands,
				blightedChaliceObject(blightedChalicePits, prefix+"lock_object", true, false),
				blightedChaliceObject(blightedChalicePits, prefix+"receptacle_object", true, false),
				blightedChaliceObject(blightedChalicePits, prefix+"key_object", false, true))
			interaction := initialFilteredInteraction(StorySensorKey{blightedChalicePits, 33, 142 + lock})
			interaction.Enabled = false
			commands = append(commands,
				storySensorCommand{Role: 1, Registry: blightedChalicePits, Name: prefix + "key_holder_filter", Family: 33, State: ObjectFilterState{}},
				storySensorCommand{Role: 1, Registry: blightedChalicePits, Name: prefix + "interact_object", Family: 4, State: interaction})
		}
	case 13:
		device(blightedChaliceWisdom, "d_reactor_door", true)
	case 9:
		commands = append(commands, blightedChaliceMiasmaFilters()...)
		device(blightedChaliceShrine, "d_darkness_door", false)
		device(blightedChaliceShrine, "d_centerpiece", false)
		for _, blight := range blightedChaliceBlights {
			commands = append(commands, blightedChaliceBlightCommands(blight, false)...)
		}
		commands = append(commands, blightedChalicePassageCommands(nil, false)...)
		commands = append(commands, blightedChaliceRegenerationCommand(false))
	}
	return annotations, commands, nil
}

func blightedChaliceBlightCommands(blight blightedChaliceBlight, enabled bool) []storySensorCommand {
	var commands []storySensorCommand
	if blight.Pattern != "" {
		commands = append(commands, blightedChaliceObject(blightedChaliceShrine, blight.Pattern+".o_blight", enabled, false))
	}
	polyp := blightedChaliceObject(blightedChaliceShrine, blight.polypName(), enabled, true)
	// Re-activation requests a fresh native object generation. A retained
	// destruction witness cannot clear a replacement source after refresh.
	polyp.Restart = enabled
	commands = append(commands, polyp)
	return append(commands, blightedChaliceMiasmaCommands(blight.ID, enabled)...)
}
