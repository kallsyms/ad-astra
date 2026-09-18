package bap

import (
	"bytes"
	"testing"
)

func TestWarmindLocalInitializationPreservesOtherLifetimes(t *testing.T) {
	f, found, err := LoadSelectedAccountBurstFixture("warmind-terrestrial-primary-scene")
	if err != nil || !found {
		t.Fatalf("fixture: %v %v", found, err)
	}
	var source []byte
	for _, r := range f.Responses {
		if r.RowKind == SASensorAuthUpdate && len(r.Body) > 1000 {
			source = r.Body
		}
	}
	if source == nil {
		t.Fatal("no private scene")
	}
	original, err := readInitialSensorRecords(source)
	if err != nil {
		t.Fatal(err)
	}
	scene, err := packageScene("warmind", "bec55037")
	if err != nil {
		t.Fatal(err)
	}
	locals := map[StorySensorKey]bool{}
	for _, d := range scene.Sensors {
		if !d.Global {
			k, _ := d.sensorKey()
			locals[k] = true
		}
	}
	for _, mode := range []string{"constructor", "triggers"} {
		generated, n, err := generatedWarmindTerrestrialInitial(source, mode)
		if err != nil || n != 53 {
			t.Fatalf("%s: locals%d %v", mode, n, err)
		}
		for bit := range 42 {
			if readMSBUintBits(generated, bit, 1) != readMSBUintBits(source, bit, 1) {
				t.Fatal("header changed")
			}
		}
		records, err := readInitialSensorRecords(generated)
		if err != nil {
			t.Fatal(err)
		}
		if len(records) != len(original) {
			t.Fatal("changed residency roster")
		}
		for k, r := range original {
			if !locals[k] {
				got := records[k]
				if r.Bits != got.Bits || !bytes.Equal(r.Data, got.Data) {
					t.Fatalf("nonlocal record changed %+v", k)
				}
			}
		}
		for _, d := range scene.Sensors {
			k, _ := d.sensorKey()
			if !locals[k] {
				continue
			}
			state := SensorInitialState{}
			if mode == "triggers" && d.Variant == 29 {
				state.Trigger = &TriggerInitialState{Enabled: true}
			}
			want, bits, err := encodeSensorInitial(d, state)
			if err != nil {
				t.Fatal(err)
			}
			got := records[k]
			if got.Bits != bits || !bytes.Equal(got.Data, want) {
				t.Fatalf("local %s not generated", d.Name)
			}
		}
	}
	if _, _, err := generatedWarmindTerrestrialInitial(source, "typo"); err == nil {
		t.Fatal("invalid mode accepted")
	}
}

func TestWarmindLocalInitializationRejectsPartialPublicOwnership(t *testing.T) {
	rows, err := loadStoryProjection()
	if err != nil {
		t.Fatal(err)
	}
	source := rows[storyProjectionRow{1, 56603, 5179}].Body
	scene, err := packageScene("warmind", "cdc222ab")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := generateLocalSceneInitial(scene, source, nil); err == nil {
		t.Fatal("primary incorrectly initialized public-world-owned local actors")
	}
}
