package bap

import "fmt"

const devilsLairSepiksScene = "9c04bad4"
const devilsLairSepiksRegistry = "fe8501fa"

// No complete retail Sepiks initialization is available. These are deliberately
// opt-in experiment annotations, not recovered retail population or routing.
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
	return packageScene("devils-lair", devilsLairSepiksScene)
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
				state.AIObjective = &AIObjectiveInitialState{}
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

// devilsLairSepiksEncounterEffect supplies only explicit authoritative deltas.
// The caller must persist its phase/lifetime and active4->clear2 witnesses:
// guards: after gameplay-ready Sepiks arrival; boss: after all four guard squads
// genuinely clear in that lifetime. A default clear2 is not completion evidence.
// This helper neither dispatches commands nor invents checkpoint recovery.
func devilsLairSepiksEncounterEffect(stage string) ([]byte, error) {
	scene, err := devilsLairSepiksSceneDefinition()
	if err != nil {
		return nil, err
	}
	selected := scene
	selected.Sensors = nil
	records := map[StorySensorKey]initialSensorRecord{}
	add := func(name string, family int, state SensorInitialState) error {
		def, err := scene.sensorNamed(devilsLairSepiksRegistry, name, family)
		if err != nil {
			return err
		}
		data, bits, err := encodeSensorInitial(def, state)
		if err != nil {
			return err
		}
		// All these schemas have a reset prefix. Runtime effects preserve the
		// live constructor state and never replay observed/sensed fields.
		data[0] &^= 0x80
		key, _ := def.sensorKey()
		records[key] = initialSensorRecord{data, bits}
		selected.Sensors = append(selected.Sensors, def)
		return nil
	}
	objective, err := devilsLairSepiksNamedKey(scene, "obj_bossbattle_fallen", 3)
	if err != nil {
		return nil, err
	}
	field5 := uint32(1)
	var target *StorySensorKey
	switch stage {
	case "guards":
		// Reconstructed ready-entry timing, not a new proximity-trigger policy.
		// Repeating the guard command preserves the same door operation value.
		doorDef, door, err := devilsLairHangarDoor(scene, true)
		if err != nil {
			return nil, err
		}
		doorKey, _ := doorDef.sensorKey()
		records[doorKey] = door
		selected.Sensors = append(selected.Sensors, doorDef)
		ref, err := devilsLairSepiksNamedKey(scene, "of_ultra_servitor", 33)
		if err != nil {
			return nil, err
		}
		target = &ref
		// Constructor-only filter38 has no actor selection. Native Guardian1069
		// populates the same filter schema alongside its holder attachment.
		filter, err := scene.sensorNamed(devilsLairSepiksRegistry, "of_ultra_servitor", 33)
		if err != nil {
			return nil, err
		}
		actor, err := devilsLairSepiksNamedKey(scene, "sq_bossbattle_boss01__servitor", 2)
		if err != nil {
			return nil, err
		}
		data, bits, err := encodeDevilsLairSepiksActorFilter(filter, false, actor)
		if err != nil {
			return nil, err
		}
		records[ref] = initialSensorRecord{data, bits}
		selected.Sensors = append(selected.Sensors, filter)
	case "boss":
	default:
		return nil, fmt.Errorf("unsupported Sepiks encounter stage %q", stage)
	}
	// Put attachment/detachment before actor/member updates. Its target and
	// choice of holder33 are inferred from authored names, not captured Sepiks.
	holder, err := scene.sensorNamed(devilsLairSepiksRegistry, "ho_servitor_invulnerable01", 24)
	if err != nil {
		return nil, err
	}
	data, bits, err := encodeDevilsLairSepiksHolder(holder, false, target)
	if err != nil {
		return nil, err
	}
	key, _ := holder.sensorKey()
	records[key] = initialSensorRecord{data, bits}
	selected.Sensors = append(selected.Sensors, holder)
	if stage == "guards" {
		if err := add("sq_bossbattle_boss01__servitor", 2, SensorInitialState{Actor: &ActorInitialState{Generation: 1, Enabled: true}}); err != nil {
			return nil, err
		}
		for _, guard := range devilsLairSepiksGuardCounts {
			counts := append([]int16(nil), guard.Counts...)
			if err := add(guard.Name, 1, SensorInitialState{Squad: &SquadInitialState{AIObjective: objective, DesiredMemberCounts: &counts, Field5: &field5}}); err != nil {
				return nil, err
			}
		}
	} else {
		// Actor4 already supplies the fixed boss. Native Walker8813 likewise
		// enables its fixed actor while requesting zero additional squad members.
		// A demand of one here produced two live Sepiks in trial AA.
		counts := []int16{0}
		// Reconstructed boss-stage routing: authored policy6/slot3 selects
		// fa_bossbattle_boss01. Guards and teleport/reinforcement policy stay
		// unassigned; this is not a recovered retail Sepiks command.
		field12, field13 := int32(3), int32(6)
		if err := add("sq_bossbattle_boss01", 1, SensorInitialState{Squad: &SquadInitialState{AIObjective: objective, DesiredMemberCounts: &counts, Field5: &field5, Field12: &field12, Field13: &field13}}); err != nil {
			return nil, err
		}
	}
	return buildPackageSceneInitial(selected, nil, records)
}

// Schema8080065c, validated against Guardian native1069/1125. The bool and
// signed integer remain their captured false/0 values; no semantic enum name
// is assigned. A null target uses the observed invalid FNV-empty reference.
// Dynamic arguments (type34) are absent; unsupported nonempty arguments cannot
// be supplied by this bounded codec.
func encodeDevilsLairSepiksHolder(def SensorInitialDefinition, reset bool, target *StorySensorKey) ([]byte, int, error) {
	if def.Variant != 24 || def.AuthSchema == nil || *def.AuthSchema != "8080065c" || def.SenseSchema == nil || *def.SenseSchema != "8080048a" {
		return nil, 0, fmt.Errorf("unsupported Sepiks holder schema")
	}
	ref := StorySensorKey{Key: 0x811c9dc5, Variant: -1, Index: -1}
	if target != nil {
		ref = *target
		if ref.Variant < 0 || ref.Variant > 125 || ref.Index < 0 || ref.Index > 32767 {
			return nil, 0, fmt.Errorf("invalid Sepiks holder reference")
		}
	}
	var w SchemaBitWriter
	w.WriteBit(reset)
	w.WriteBit(true)
	w.WriteBit(false)
	w.WriteUint(0x80000000, 32)
	w.WriteUint(uint64(ref.Key), 32)
	w.WriteUint(uint64(ref.Variant+1), 7)
	w.WriteUint(uint64(ref.Index+32768), 16)
	w.WriteBit(false) // no type34 argument
	w.WriteBit(false) // no sensed observation
	return w.Bytes(), w.BitLen(), nil
}
