package bap

import (
	"bytes"
	"testing"
)

func TestPackageSensorRosters(t *testing.T) {
	for _, test := range []struct {
		activity, state string
		count           int
	}{
		{"tower", "174dce22", 109}, {"tower", "a07af05d", 115}, {"tower", "dd34dc86", 100},
		{"guardian", "a38f9d03", 249}, {"guardian", "1eee6a63", 136},
		{"guardian", "194d9275", 121}, {"guardian", "439d9d22", 22},
		{"guardian", "da43c5ad", 139}, {"guardian", "00bc0bb1", 24},
	} {
		scene, err := packageScene(test.activity, test.state)
		if err != nil {
			t.Fatal(err)
		}
		body, err := buildPackageSceneInitial(scene, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(body)
		if err != nil || len(records) != test.count {
			t.Fatalf("%s:%s count=%d err=%v", test.activity, test.state, len(records), err)
		}
		for _, record := range records {
			if record.Bits > 3 || bitAt(record.Data, 0) != 1 || bitAt(record.Data, 1) != 0 {
				t.Fatal("not a native reset-only record")
			}
		}
	}
	if _, err := packageScene("guardian", "ffffffff"); err == nil {
		t.Fatal("unknown state accepted")
	}
}

func TestAnnotatedTowerFieldsMatchHardwareWithoutSensedReplay(t *testing.T) {
	defaults, err := loadTowerSensorDefaults()
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		index int32
		frame int
	}{{24, 917}, {16, 1110}} {
		scene, err := towerPackageScene(test.index)
		if err != nil {
			t.Fatal(err)
		}
		native, err := readInitialSensorRecords(crossingResponse(t, test.frame, SASensorAuthUpdate).Body)
		if err != nil {
			t.Fatal(err)
		}
		for _, def := range scene.Sensors {
			state, ok := defaults[def.Key+":"+def.Name]
			if !ok {
				continue
			}
			key, _ := def.sensorKey()
			want, ok := native[key]
			if !ok {
				continue
			}
			data, n, err := encodeSensorInitial(def, state)
			if err != nil {
				t.Fatal(err)
			}
			switch {
			case state.Performance != nil:
				if n != want.Bits || !bytes.Equal(data, want.Data) {
					t.Fatalf("performance mismatch: %s", def.Name)
				}
			case state.Actor != nil:
				// Native actor auth prefix, with the four remaining optional
				// fields omitted and no recorded senses copied afterwards.
				if n != 45 || !bytes.Equal(data[:5], want.Data[:5]) || data[5] != 0 {
					t.Fatalf("actor prefix mismatch: %s", def.Name)
				}
			case state.Object != nil && state.Object.Enabled:
				if n != 93 {
					t.Fatal("object length")
				}
				for i := 0; i < 92; i++ {
					if bitAt(data, i) != bitAt(want.Data, i) {
						t.Fatalf("object prefix mismatch: %s bit %d", def.Name, i)
					}
				}
			}
		}
	}
}

func TestSceneRetainedStateWinsOverDefaultsAndDoesNotLeak(t *testing.T) {
	scene, err := packageScene("tower", "174dce22")
	if err != nil {
		t.Fatal(err)
	}
	key, _ := scene.Sensors[0].sensorKey()
	retained := initialSensorRecord{[]byte{0x80}, 2}
	body, err := buildPackageSceneInitial(scene, nil, map[StorySensorKey]initialSensorRecord{
		key: retained, {0xdeadbeef, 1, 2}: {[]byte{0xff}, 8},
	})
	if err != nil {
		t.Fatal(err)
	}
	records, err := readInitialSensorRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != len(scene.Sensors) || !bytes.Equal(records[key].Data, retained.Data) || records[key].Bits != retained.Bits {
		t.Fatal("retained state lost or foreign sensor added")
	}
	scene.Sensors = append(append([]SensorInitialDefinition(nil), scene.Sensors...), scene.Sensors[0])
	if _, err := buildPackageSceneInitial(scene, nil, nil); err == nil {
		t.Fatal("duplicate sensor accepted")
	}
}

func TestSensorInitializationRejectsWrongSchemaAndConflictingPolicies(t *testing.T) {
	schema := "808007d9"
	d := SensorInitialDefinition{Key: "12345678", Variant: 4, Name: "device", AuthSchema: &schema}
	if _, _, err := encodeSensorInitial(d, SensorInitialState{Actor: &ActorInitialState{Enabled: true}}); err == nil {
		t.Fatal("actor policy on object schema accepted")
	}
	if _, _, err := encodeSensorInitial(d, SensorInitialState{Actor: &ActorInitialState{}, Object: &ObjectInitialState{}}); err == nil {
		t.Fatal("conflicting policies accepted")
	}
	d.AuthSchema = nil
	if _, _, err := encodeSensorInitial(d, SensorInitialState{}); err == nil {
		t.Fatal("non-sensor slot accepted")
	}
}

func TestTriggerInitializationMatchesHardware(t *testing.T) {
	rows, err := loadGuardianRows()
	if err != nil {
		t.Fatal(err)
	}
	body, err := guardianBubbleSnapshot(rows[guardianRow{2225, 384}].Body, 0x9243dffb)
	if err != nil {
		t.Fatal(err)
	}
	records, err := readInitialSensorRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	scene, err := packageScene("guardian", "1eee6a63")
	if err != nil {
		t.Fatal(err)
	}
	matched := 0
	for _, def := range scene.Sensors {
		if def.AuthSchema == nil || *def.AuthSchema != "80800463" || def.Key != "9243dffb" {
			continue
		}
		key, _ := def.sensorKey()
		want, ok := records[key]
		if !ok {
			t.Fatal("native trigger missing")
		}
		got, n, err := encodeSensorInitial(def, SensorInitialState{Trigger: &TriggerInitialState{Enabled: true}})
		if err != nil || n != want.Bits || !bytes.Equal(got, want.Data) {
			t.Fatalf("trigger %s mismatch: %v", def.Name, err)
		}
		matched++
	}
	if matched == 0 {
		t.Fatal("no trigger comparisons")
	}
}

func TestSensorOwnerSlotUsesSourceMapSliceSet(t *testing.T) {
	// The earlier destination lookup only happened to work for two-area paths.
	// In particular North -> Plaza must retire map0, not Hangar's map2.
	for _, test := range []struct {
		wire int32
		slot int
	}{{0, 0}, {16, 2}, {24, 3}, {31, 3}, {96, 12}, {104, 13}, {511, 63}} {
		got, ok := sensorSlotForBubble(test.wire)
		if !ok || got != test.slot {
			t.Fatalf("wire%d: %d/%t", test.wire, got, ok)
		}
	}
	for _, wire := range []int32{-1, 512, 1023} {
		if _, ok := sensorSlotForBubble(wire); ok {
			t.Fatalf("invalid map accepted: %d", wire)
		}
	}
}
