package bap

import "fmt"

const devilsLairSepiksRegistry = "fe8501fa"

// No complete retail Sepiks initialization is available. These are deliberately
// explicit initial-state policy, not recovered retail population or routing.
// One member per authored slot gives ten guards; the package proves the vector
// arities (3,3,2,2), not these counts or their activation predicate.
var devilsLairSepiksGuardCounts = []struct {
	Name   string
	Counts []int16
}{
	{"sq_bossbattle_fallen01", []int16{1, 1, 1}},
	{"sq_bossbattle_fallen02", []int16{1, 1, 1}},
	{"sq_bossbattle_fallen03", []int16{1, 1}},
	{"sq_bossbattle_fallen04", []int16{1, 1}},
}

func devilsLairSepiksSceneDefinition() (packageSceneDefinition, error) {
	return packageScene("devils-lair", devilsSceneIdentities["lair"].state)
}

// generatedDevilsLairSepiksInitial returns only the 35 local records. Admission
// ownership, sequence, and retained/global roster are the caller's concern.
// Retained local records override defaults; unrelated retained keys are rejected
// rather than silently implying that a foreign scene was restored.
func generatedDevilsLairSepiksInitial(retained map[StorySensorKey]initialSensorRecord) ([]byte, error) {
	scene, err := devilsLairSepiksSceneDefinition()
	if err != nil {
		return nil, err
	}
	local := scene
	local.Sensors = nil
	var annotations []namedSensorInitialState
	keys := map[StorySensorKey]bool{}
	for _, def := range scene.Sensors {
		if def.Global {
			continue
		}
		local.Sensors = append(local.Sensors, def)
		key, err := def.sensorKey()
		if err != nil {
			return nil, err
		}
		keys[key] = true
		var state SensorInitialState
		if def.Key == devilsLairSepiksRegistry {
			switch def.Variant {
			case 3:
				// Zero vectors are a tested constructor-compatible annotation
				// elsewhere, not an established Sepiks objective program.
				state.AIObjective = zeroAIObjectiveInitialState()
			case 1:
				objective := "obj_bossbattle_fallen"
				if def.Name == "sq_dropship_fallen01" {
					objective = "obj_ship_trash"
				}
				ref, err := devilsLairSepiksNamedKey(scene, objective, 3)
				if err != nil {
					return nil, err
				}
				state.Squad = &SquadInitialState{AIObjective: ref}
			case 29:
				if def.Name == "pt_arenaentry01" {
					state.Trigger = &TriggerInitialState{Enabled: true}
				}
			}
		}
		if state.Squad != nil || state.AIObjective != nil || state.Trigger != nil {
			annotations = append(annotations, namedSensorInitialState{Registry: def.Key, Name: def.Name, Family: def.Variant, State: state})
		}
	}
	for key := range retained {
		if !keys[key] {
			return nil, fmt.Errorf("foreign Sepiks retained sensor %+v", key)
		}
	}
	return buildNamedPackageSceneInitial(local, annotations, retained)
}

// devilsLairSepiksGlobalInitial initializes the named Lair-global dependencies.
// Merge only on a new lifetime, not over retained live state. The eight soul
// sequences are neutral, matching the native checkpoint; none is activated.
func devilsLairSepiksGlobalInitial() ([]byte, error) {
	scene, err := devilsLairSepiksSceneDefinition()
	if err != nil {
		return nil, err
	}
	return devilsLairSepiksGlobalRecords(scene)
}

func devilsLairSepiksNamedKey(scene packageSceneDefinition, name string, family int) (StorySensorKey, error) {
	def, err := scene.sensorNamed(devilsLairSepiksRegistry, name, family)
	if err != nil {
		return StorySensorKey{}, err
	}
	return def.sensorKey()
}
