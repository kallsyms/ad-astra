package bap

import "fmt"

// Scene policy supplies authored bindings and first-entry encounter demand.
// Once a controller has owned state, neither refresh nor re-entry restores an
// earlier demand, activation generation, interaction, or objective.
func (core *selectedAccountCore) initializeStoryScene(scene packageSceneDefinition) error {
	if core.Role != SelectedAccountPrimaryStream {
		return nil // Shared world lifetime owns entry state across all mission labels.
	}
	if adapter := core.activityAdapter(); adapter != nil && adapter.InitializeScene != nil {
		return adapter.InitializeScene(core, scene)
	}
	return core.initializeLegacyStoryScene(scene)
}

// Legacy activity adapters extend these existing encounter defaults with their
// own named presentation constructors without copying the shared scene policy.
func (core *selectedAccountCore) initializeLegacyStoryScene(scene packageSceneDefinition) error {
	if core.Story == nil {
		return nil
	}
	var annotations []namedSensorInitialState
	var err error
	switch {
	case core.Story.Kind == "restoration" && scene.MapBubble == 13:
		annotations, err = generatedRestorationDockInitialAnnotations(scene)
	case core.Story.Kind == "warmind" && scene.MapBubble == 11:
		// The primary owns this authored Shore placement even though the
		// public-world companion transports its arrival incident. Scene entry
		// enables observation; the mission's reach_shore phase gates progression.
		annotations = []namedSensorInitialState{{Registry: "79d97fdd", Name: "cosmo_m2_phase01_dry_sea.obj_m2_o2a._player_trigger", Family: 29, State: SensorInitialState{Trigger: &TriggerInitialState{Enabled: true}}}}
	case core.Story.Kind == "warmind" && scene.MapBubble == 9:
		annotations, err = generatedWarmindTerrestrialInitialAnnotations(scene)
	case core.Story.Kind == "dark-within" && scene.MapBubble == 8:
		annotations, err = darkWithinLunarAnnotations(scene)
	}
	if err != nil {
		return err
	}
	return core.initializeMissionScene(scene, annotations, storySceneFilters(core.Story.Kind, scene.MapBubble))
}

// Named initial state is applied only once per owned controller. Later mission
// commands and observed generations survive scene refresh and ordinary re-entry.
func (core *selectedAccountCore) initializeMissionScene(scene packageSceneDefinition, annotations []namedSensorInitialState, filters []storySensorCommand) error {
	if core.SensorAuthority == nil {
		core.SensorAuthority = map[StorySensorKey]SensorInitialState{}
	}
	if core.MissionAuthority == nil {
		core.MissionAuthority = map[StorySensorKey]missionSensorState{}
	}
	for _, annotation := range annotations {
		def, err := scene.sensorNamed(annotation.Registry, annotation.Name, annotation.Family)
		if err != nil {
			return err
		}
		if !core.ownsSensorResource(def) {
			return fmt.Errorf("story entry policy addresses another service's sensor %s", annotation.Name)
		}
		key, err := def.sensorKey()
		if err != nil {
			return err
		}
		if _, exists := core.MissionAuthority[key]; exists {
			continue
		}
		if _, exists := core.SensorAuthority[key]; exists {
			continue
		}
		state := annotation.State
		var command missionSensorState
		restart := false
		switch {
		case state.Squad != nil:
			initial := state.Squad
			ref := initial.AIObjective
			command = SquadSensorState{AIObjective: resourcePointer(SensorReference{ref.Key, int8(ref.Variant), int16(ref.Index)}), DesiredMemberCounts: initial.DesiredMemberCounts, Unknown68: initial.Unknown68, ObjectiveAttachment: initial.ObjectiveAttachment}
			restart = initial.DesiredMemberCounts != nil
		case state.Trigger != nil:
			command = *state.Trigger
		case state.Object != nil:
			command = *state.Object
		default:
			core.SensorAuthority[key] = state
			continue
		}
		if _, _, err := core.applyMissionSensorCommand(key, command, restart, core.MissionClock); err != nil {
			return err
		}
	}
	for _, filter := range filters {
		def, err := scene.sensorNamed(fmt.Sprintf("%08x", filter.Registry), filter.Name, filter.Family)
		if err != nil {
			return err
		}
		if !core.ownsSensorResource(def) {
			return fmt.Errorf("story entry policy addresses another service's sensor %s", filter.Name)
		}
		key, err := def.sensorKey()
		if err != nil {
			return err
		}
		if _, exists := core.MissionAuthority[key]; !exists {
			if _, _, err := core.applyMissionSensorCommand(key, filter.State, false, core.MissionClock); err != nil {
				return err
			}
		}
	}
	return nil
}

func storySceneFilters(kind string, mapBubble int32) []storySensorCommand {
	if kind == "dark-within" && mapBubble == 8 {
		return []storySensorCommand{{Registry: 0x41d61614, Name: "obj_placement_m1_o1b._object_filter", Family: 33, State: ObjectFilterState{Predicates: []ObjectFilterPredicate{HashFilterPredicate{Hash: 1051069757}}}}}
	}
	if kind == "warmind" && mapBubble == 9 {
		return []storySensorCommand{{Registry: 0x85639451, Name: "obj_placement_m2_o3a._object_filter", Family: 33, State: ObjectFilterState{Predicates: []ObjectFilterPredicate{HashFilterPredicate{Hash: 2649989166}}}}}
	}
	return nil
}

func darkWithinLunarAnnotations(scene packageSceneDefinition) ([]namedSensorInitialState, error) {
	const registry = "41d61614"
	objective, err := scene.sensorNamed(registry, "obj_hive_dome_a01", 3)
	if err != nil {
		return nil, err
	}
	ref, err := objective.sensorKey()
	if err != nil {
		return nil, err
	}
	annotations := []namedSensorInitialState{{Registry: registry, Name: objective.Name, Family: 3, State: SensorInitialState{AIObjective: zeroAIObjectiveInitialState()}}}
	// These phase placements are local to the Lunar scene, despite using a
	// different registry from its encounter triggers. Retail 46221 and the
	// successful AD scene 8228 initialize both enabled. Their activity-owned
	// lifetime is retained by initializeStoryScene on refresh and re-entry.
	for _, name := range []string{
		"cosmo_m1_phase00_dome_a.obj_m1_o1a._player_trigger",
		"cosmo_m1_phase00_dome_a.obj_m1_o1c._player_trigger",
	} {
		annotations = append(annotations, namedSensorInitialState{Registry: "ff4a0c1a", Name: name, Family: 29, State: SensorInitialState{Trigger: &TriggerInitialState{Enabled: true}}})
	}
	for _, def := range scene.Sensors {
		if def.Key == registry && def.Variant == 1 {
			annotations = append(annotations, namedSensorInitialState{Registry: registry, Name: def.Name, Family: 1, State: SensorInitialState{Squad: &SquadInitialState{AIObjective: ref}}})
		}
	}
	for _, name := range []string{"pt_spawn_hive_scare02", "pt_spawn_hive_intro01", "pt_spawn_hive_intro02", "pt_spawn_hive_intro02_force", "pt_upper_spawn01", "pt_thrall_unfreeze", "pt_upper_knight_spawn", "pt_upper_rush01_spawn", "pt_upper_rush02_spawn", "pt_upper_wizard_fallback_disable"} {
		annotations = append(annotations, namedSensorInitialState{Registry: registry, Name: name, Family: 29, State: SensorInitialState{Trigger: &TriggerInitialState{Enabled: true}}})
	}
	filter, err := scene.sensorNamed(registry, "obj_placement_m1_o1b._object_filter", 33)
	if err != nil {
		return nil, err
	}
	filterKey, err := filter.sensorKey()
	if err != nil {
		return nil, err
	}
	annotations = append(annotations,
		namedSensorInitialState{Registry: registry, Name: "obj_placement_m1_o1b._object", Family: 4, State: SensorInitialState{Object: &ObjectInitialState{Enabled: true, Arguments: []ObjectInitialArgument{{Filter: &ObjectFilterArgument{Field0: 1, Reference: &filterKey}}, {Fields: &ObjectArgumentFields{Channel0Target: 1}}}}}},
		namedSensorInitialState{Registry: registry, Name: "o_door01", Family: 4, State: SensorInitialState{Object: &ObjectInitialState{Enabled: true, Arguments: []ObjectInitialArgument{{Fields: &ObjectArgumentFields{Channel0Target: 1}}}}}},
	)
	return annotations, nil
}

// These Steppes interaction controllers are identical in all three native story
// auxiliary admissions. Ambient population is separately owned by the public
// world controller; captured squad demand is not a mission-specific default.
func (core *selectedAccountCore) initializeStoryWorldScene(scene packageSceneDefinition) error {
	if scene.MapBubble != 7 {
		return nil
	}
	if core.MissionAuthority == nil {
		core.MissionAuthority = map[StorySensorKey]missionSensorState{}
	}
	for _, device := range []struct {
		name  string
		token uint32
	}{
		{"obj_placement_cable", 3522179077},
		{"obj_placement_m0_5_o1", 1711789050},
		{"obj_placement_m0_5_o2", 3725145051},
	} {
		filter, err := scene.sensorNamed("d7f68da0", device.name+"._object_filter", 33)
		if err != nil {
			return err
		}
		key, err := filter.sensorKey()
		if err != nil {
			return err
		}
		object, err := scene.sensorNamed("d7f68da0", device.name+"._object", 4)
		if err != nil {
			return err
		}
		objectKey, err := object.sensorKey()
		if err != nil {
			return err
		}
		for target, state := range map[StorySensorKey]missionSensorState{
			key:       interactionTokenFilter(device.token),
			objectKey: initialFilteredInteraction(key),
		} {
			if _, exists := core.MissionAuthority[target]; !exists {
				if _, _, err := core.applyMissionSensorCommand(target, state, false, core.MissionClock); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
