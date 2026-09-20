package bap

import (
	"fmt"
	"math"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Only the authored fixed actor has this sensor. The additional dynamic boss
// from the old demand1 policy is not a second source of this health stream.
func devilsSepiksVitalityEvent(role int, scene string, epoch float64, r StorySenseRecord) (game.Event, bool) {
	raw, present := r.NativeFields[8]
	if role != 1 || scene != "lair" || epoch <= 0 || epoch >= 1<<53 || math.Trunc(epoch) != epoch ||
		r.Sensor != (StorySensorKey{0xfe8501fa, 2, 4}) || r.Sequence == 0 || !present || raw > 15 {
		return game.Event{}, false
	}
	return game.Event{ID: fmt.Sprintf("strike/sepiks/vitality/%g/%d", epoch, r.Sequence), Type: "strike.sepiks.vitality", Data: map[string]any{"scene": scene, "epoch": epoch, "sequence": r.Sequence, "raw": raw}}, true
}

// Reconstructed four-add round. Config93c8/93c9 resolve leaves93b4/93b5,
// each with two authored slots. Counts1/1 are policy, while entity variants
// remain the client's authored choice. Incrementing field5 starts a new squad
// operation only after the script proves the preceding round's actual clear.
func devilsLairSepiksReinforcementEffect(round uint32) ([]byte, error) {
	if round < 1 || round > 2 {
		return nil, fmt.Errorf("unsupported Sepiks reinforcement round%d", round)
	}
	scene, err := devilsLairSepiksSceneDefinition()
	if err != nil {
		return nil, err
	}
	objective, err := devilsLairSepiksNamedKey(scene, "obj_bossbattle_fallen", 3)
	if err != nil {
		return nil, err
	}
	selected := scene
	selected.Sensors = nil
	records := map[StorySensorKey]initialSensorRecord{}
	for _, spec := range []struct {
		name         string
		index        int
		slot, policy int32
	}{{"sq_bossbattle_reinf01", 5, 12, 8}, {"sq_bossbattle_reinf02", 6, 13, 9}} {
		def, err := scene.sensorNamed(devilsLairSepiksRegistry, spec.name, 1)
		if err != nil {
			return nil, err
		}
		key, err := def.sensorKey()
		if err != nil {
			return nil, err
		}
		if key != (StorySensorKey{0xfe8501fa, 1, spec.index}) {
			return nil, fmt.Errorf("unexpected Sepiks reinforcement binding")
		}
		counts := []int16{1, 1}
		data, bits, err := encodeSensorInitial(def, SensorInitialState{Squad: &SquadInitialState{AIObjective: objective, DesiredMemberCounts: &counts, Field5: &round, Field12: &spec.slot, Field13: &spec.policy}})
		if err != nil {
			return nil, err
		}
		data[0] &^= 0x80 // authority delta, no sensed state or constructor reset
		records[key] = initialSensorRecord{data, bits}
		selected.Sensors = append(selected.Sensors, def)
	}
	return buildPackageSceneInitial(selected, nil, records)
}
