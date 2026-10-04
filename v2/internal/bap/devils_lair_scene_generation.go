package bap

import "fmt"

// Every declared controller gets a reset, including scenario-local dependencies.
// Reset constructors install native defaults; no captured sensed state is sent.
func generatedDevilsLairScene(state string) ([]byte, error) {
	if state != "aa58dac2" && state != "e54193d4" {
		return nil, fmt.Errorf("unsupported strike checkpoint scene %q", state)
	}
	scene, err := packageScene("devils-lair", state)
	if err != nil {
		return nil, err
	}
	commands, err := devilsLairEntryCommands(state)
	if err != nil {
		return nil, err
	}
	retained := map[StorySensorKey]initialSensorRecord{}
	for _, command := range commands {
		key, err := command.sensorKey("devils-lair")
		if err != nil {
			return nil, err
		}
		var record initialSensorRecord
		if passenger, ok := command.State.(PassengerSensorState); ok {
			// This builder establishes the explicit fresh checkpoint lifetime.
			passenger.initialSense = freshPassengerSense()
			record, err = passenger.recordWithInitialSense(true, true)
		} else {
			record, err = command.State.record(true)
		}
		if err != nil {
			return nil, err
		}
		retained[key] = record
	}
	selected := scene
	selected.Sensors = nil
	for _, def := range scene.Sensors {
		key, err := def.sensorKey()
		if err != nil {
			return nil, err
		}
		if def.Global && key.Key != 0x4786c0e0 && def.Variant != 33 {
			continue
		}
		if checkpointOwnedPlayerFamily(key.Variant) {
			continue
		}
		if key.Key == 0x4786c0e0 && key.Variant != 16 && key.Variant != 34 && key.Variant != 39 {
			continue
		}
		selected.Sensors = append(selected.Sensors, def)
		if _, exists := retained[key]; exists {
			continue
		}
		var value missionSensorState
		switch key.Variant {
		case 16:
			life, supported, err := devilsLairSceneEntryLifetime(scene, initialActivityLifetimeState(ActivityLifetimePlaying))
			if err != nil {
				return nil, fmt.Errorf("strike checkpoint entry phase unavailable: %w", err)
			}
			if !supported {
				return nil, fmt.Errorf("strike checkpoint entry phase unavailable for %s", state)
			}
			value = life
		case 34:
			value = devilsLairIdleWipe(false)
		case 39:
			value = NewUserExperienceState{}
		case 3:
			ai := zeroAIObjectiveInitialState()
			data, bits, err := encodeSensorInitial(def, SensorInitialState{AIObjective: ai})
			if err != nil {
				return nil, err
			}
			retained[key] = initialSensorRecord{data, bits}
		}
		if value != nil {
			record, err := value.record(true)
			if err != nil {
				return nil, err
			}
			retained[key] = record
		}
	}
	return buildPackageSceneInitial(selected, nil, retained)
}

func devilsLairIdleWipe(ready bool) HardWipeState {
	return HardWipeState{Unknown00: true, Unknown01: ready, Timer: inactiveActivityTimer()}
}

func devilsLairNeutralGlobalState(def SensorInitialDefinition) (missionSensorState, error) {
	var state missionSensorState
	switch def.Variant {
	case 5:
		sequence := SequenceSensorState{StartTick: -1, Marker: 255, Source: nullSensorReference()}
		if def.Key == "c65adeef" && (def.Name == "cue1" || def.Name == "cue2" || def.Name == "cue3" || def.Name == "music_intro01") {
			sequence.Arguments = []uint32{0}
		}
		state = sequence
	case 16:
		life := initialActivityLifetimeState(ActivityLifetimeInitial)
		life.PhaseIndex, life.PhaseHash, life.MapBubble = 4, 0x45bc13aa, 2
		state = life
	case 34:
		state = devilsLairIdleWipe(false)
	case 39:
		state = NewUserExperienceState{}
	case 29:
		state = TriggerInitialState{Enabled: true}
	case 33:
		filter := ObjectFilterState{}
		if def.Name == "sp_placement_array._object_filter" {
			filter.Predicates = []ObjectFilterPredicate{HashFilterPredicate{Hash: 0x1c450a3d}}
		}
		state = filter
	case 32:
		state = initialPlayerObjectiveState()
	default:
		return nil, fmt.Errorf("unclassified strike global %s family %d", def.Name, def.Variant)
	}
	return state, nil
}

func devilsLairNeutralGlobal(def SensorInitialDefinition) (initialSensorRecord, error) {
	state, err := devilsLairNeutralGlobalState(def)
	if err != nil {
		return initialSensorRecord{}, err
	}
	return state.record(true)
}

// Entry defaults belong to the admitted mission. A refresh never resurrects
// cleared encounters or re-arms an interaction that has already completed.
func (core *selectedAccountCore) initializeDevilsLairScene(scene packageSceneDefinition) error {
	if core.Catalog != "devils-lair" || core.Role != SelectedAccountPrimaryStream {
		return nil
	}
	if core.MissionAuthority == nil {
		core.MissionAuthority = map[StorySensorKey]missionSensorState{}
	}
	if core.SensorAuthority == nil {
		core.SensorAuthority = map[StorySensorKey]SensorInitialState{}
	}
	for _, def := range scene.Sensors {
		if !sensorResourceScopeAllows(def, core.Role) {
			continue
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
		if def.Global && !checkpointOwnedPlayerFamily(key.Variant) {
			value, err := devilsLairNeutralGlobalState(def)
			if err != nil {
				return err
			}
			if key.Variant == 16 {
				life := initialActivityLifetimeState(ActivityLifetimeInitial)
				life.PhaseIndex, life.PhaseHash, life.MapBubble = 0, 0x45bc13ae, 20
				value = life
			}
			core.MissionAuthority[key] = value
		} else if key.Variant == 3 {
			ai := zeroAIObjectiveInitialState()
			core.SensorAuthority[key] = SensorInitialState{AIObjective: ai}
		}
	}
	state := ""
	switch scene.MapBubble {
	case 20:
		state = "16ef45fe"
	case 19:
		state = "aa58dac2"
	case 2:
		state = "e54193d4"
	}
	if scene.MapBubble == 21 {
		for _, def := range scene.Sensors {
			if def.Global || def.Key != devilsLairSepiksRegistry {
				continue
			}
			key, err := def.sensorKey()
			if err != nil {
				return err
			}
			if _, exists := core.MissionAuthority[key]; exists {
				continue
			}
			switch def.Variant {
			case 3:
				core.SensorAuthority[key] = SensorInitialState{AIObjective: zeroAIObjectiveInitialState()}
			case 1:
				name := "obj_bossbattle_fallen"
				if def.Name == "sq_dropship_fallen01" {
					name = "obj_ship_trash"
				}
				ref, err := devilsLairSepiksNamedKey(scene, name, 3)
				if err != nil {
					return err
				}
				core.MissionAuthority[key] = SquadSensorState{AIObjective: resourcePointer(SensorReference{ref.Key, int8(ref.Variant), int16(ref.Index)})}
			case 29:
				if def.Name == "pt_arenaentry01" {
					core.MissionAuthority[key] = TriggerInitialState{Enabled: true}
				}
			}
		}
	}
	if state == "" {
		return nil
	}
	commands, err := devilsLairEntryCommands(state)
	if err != nil {
		return err
	}
	for _, command := range commands {
		key, err := command.sensorKey("devils-lair")
		if err != nil {
			return err
		}
		if _, exists := core.MissionAuthority[key]; exists {
			continue
		}
		if _, _, err := core.applyMissionSensorCommand(key, command.State, command.Restart, core.MissionClock); err != nil {
			return err
		}
	}
	return nil
}

// A successful checkpoint reset establishes a new observation lifetime while
// preserving the mission's durable statistics and reward receipt. Reinitialize
// every declared global and local controller so refresh cannot revive a wave.
func (core *selectedAccountCore) resetDevilsLairScene(sceneName string) error {
	policy, ok := devilsCheckpointPolicy(sceneName)
	if !ok {
		return fmt.Errorf("unknown checkpoint %s", sceneName)
	}
	scene, err := destinationPackageScene(core.Catalog, policy.Index)
	if err != nil {
		return err
	}
	for _, def := range scene.Sensors {
		if !sensorResourceScopeAllows(def, core.Role) {
			continue
		}
		key, err := def.sensorKey()
		if err != nil {
			return err
		}
		if key == activityScoreboardKey {
			// Manager reconstruction does not retire the scoreboard's world.
			// Its received supplement merges statistics after the same-world
			// pause receipt; preserve that receipt metadata until then.
			continue
		}
		delete(core.MissionAuthority, key)
		delete(core.SensorAuthority, key)
		delete(core.Senses, key)
		delete(core.passengerSenseRetired, key)
		delete(core.VisitedSensors, key)
	}
	if err := core.initializeDevilsLairScene(scene); err != nil {
		return err
	}
	if sceneName == "lair" {
		def, err := scene.sensorNamed("3c3ec728", devilsLairHangarDoorName, 4)
		if err != nil {
			return err
		}
		key, err := def.sensorKey()
		if err != nil {
			return err
		}
		core.MissionAuthority[key] = devilsLairHangarDoorState()
	}
	globals, err := devilsLairGlobalDefinitions()
	if err != nil {
		return err
	}
	for key, def := range globals {
		delete(core.Senses, key)
		if checkpointOwnedPlayerFamily(key.Variant) {
			continue
		}
		value, err := devilsLairNeutralGlobalState(def)
		if err != nil {
			return err
		}
		core.MissionAuthority[key] = value
	}
	return nil
}

func devilsLairLifetime(phase ActivityLifetimePhase, index int32, hash uint32, mapBubble int32) ActivityLifetimeState {
	life := initialActivityLifetimeState(phase)
	life.PhaseIndex, life.PhaseHash, life.MapBubble = index, hash, mapBubble
	return life
}
