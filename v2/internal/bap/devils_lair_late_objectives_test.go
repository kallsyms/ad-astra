package bap

import "testing"

func TestDevilsLateObjectivesUseAuthoredNativeSchema(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		command string
		indices []int
		states  []uint64
	}{
		{"objective.retire/devils_lair_approach", []int{0, 3, 6}, []uint64{0, 0, 0}},
		{"objective.complete/devils_lair_walker", []int{23}, []uint64{0}},
		{"objective.activate/devils_lair_reach_lair", []int{27}, []uint64{3}},
		{"objective.activate/devils_lair_sepiks_guards", []int{27, 30}, []uint64{0, 3}},
		{"objective.activate/devils_lair_sepiks", []int{30, 34}, []uint64{0, 3}},
		{"objective.complete/devils_lair_sepiks", []int{34}, []uint64{0}},
	} {
		t.Run(tc.command, func(t *testing.T) {
			body, ok, err := devilsLairLateObjective(tc.command)
			if err != nil || !ok {
				t.Fatal(ok, err)
			}
			parsed, err := parseSensorInitializationRecords(body)
			if err != nil {
				t.Fatal(err)
			}
			if len(parsed.Records) != len(tc.indices) {
				t.Fatal("wrong objective count")
			}
			for i, r := range parsed.Records {
				if r.Key != (StorySensorKey{0x3c3ec728, 32, tc.indices[i]}) || r.Bits != 2481 || readMSBUintBits(r.Data, 0, 3) != 3 || readMSBUintBits(r.Data, 3, 3) != tc.states[i]+1 || readMSBUintBits(r.Data, 6, 8) != 1 {
					t.Fatal("non-native objective delta", r)
				}
			}
		})
	}
	if _, ok, err := devilsLairLateObjective("objective.activate/unknown"); ok || err != nil {
		t.Fatal(ok, err)
	}
}

func TestDevilsSepiksSceneOnlyAuthoredNewResources(t *testing.T) {
	t.Parallel()
	body, err := devilsSepiksScene()
	if err != nil {
		t.Fatal(err)
	}
	p, err := parseSensorInitializationRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Records) != 44 {
		t.Fatal(len(p.Records))
	}
	scene, err := devilsLairSepiksSceneDefinition()
	if err != nil {
		t.Fatal(err)
	}
	allowed := map[StorySensorKey]bool{{0xfe8501fa, 33, 38}: true}
	for index := 22; index <= 29; index++ {
		allowed[StorySensorKey{0xfe8501fa, 5, index}] = true
	}
	for _, def := range scene.Sensors {
		if !def.Global {
			key, err := def.sensorKey()
			if err != nil {
				t.Fatal(err)
			}
			allowed[key] = true
		}
	}
	for _, r := range p.Records {
		if !allowed[r.Key] {
			t.Fatal("foreign encounter/player state", r.Key)
		}
	}
}
