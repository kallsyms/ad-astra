package bap

import (
	"bytes"
	"testing"
	"testing/fstest"
)

func TestPackageSceneCatalogDiscovery(t *testing.T) {
	t.Parallel()
	blob, err := sensorCatalogFiles.ReadFile("content/guardian_sensor_catalog.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	// A new activity catalog must not require editing a central name list.
	scenes, err := readPackageScenes(fstest.MapFS{
		"content/new_mission_sensor_catalog.json.gz": {Data: blob},
		"content/irrelevant.json":                    {Data: []byte("not a catalog")},
	})
	if err != nil || len(scenes) != 1 || len(scenes["new_mission"]) == 0 {
		t.Fatalf("catalog discovery: %v, %v", scenes, err)
	}
	if _, err := readPackageScenes(fstest.MapFS{}); err == nil {
		t.Fatal("empty catalog set accepted")
	}
}

func TestNamedSceneBindingsAreUnambiguousAndScoped(t *testing.T) {
	t.Parallel()
	scene, err := packageScene("guardian", "da43c5ad")
	if err != nil {
		t.Fatal(err)
	}
	def, err := scene.sensorNamed("ecf574b5", "pt_bubble", 29)
	if err != nil || def.Index != 31 {
		t.Fatalf("outdoor entry trigger: %+v, %v", def, err)
	}
	for _, query := range []struct {
		registry, name string
		family         int
	}{{"ecf574b5", "pt_bubble", 32}, {"992bb471", "pt_bubble", 29}, {"ecf574b5", "typo", 29}} {
		if _, err := scene.sensorNamed(query.registry, query.name, query.family); err == nil {
			t.Fatalf("invalid binding accepted: %+v", query)
		}
	}
	other, err := packageScene("guardian", "a38f9d03")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := other.sensorNamed("ecf574b5", "pt_bubble", 29); err == nil {
		t.Fatal("binding escaped its scenario state")
	}
	scene.Sensors = append(append([]SensorInitialDefinition(nil), scene.Sensors...), def)
	if _, err := scene.sensorNamed("ecf574b5", "pt_bubble", 29); err == nil {
		t.Fatal("ambiguous authored name accepted")
	}
}

func TestNamedInitialStateRetainsCurrentInstanceValues(t *testing.T) {
	t.Parallel()
	scene, err := packageScene("guardian", "da43c5ad")
	if err != nil {
		t.Fatal(err)
	}
	annotation := namedSensorInitialState{Registry: "ecf574b5", Name: "pt_bubble", Family: 29,
		State: SensorInitialState{Trigger: &TriggerInitialState{Enabled: true}}}
	def, err := scene.sensorNamed(annotation.Registry, annotation.Name, annotation.Family)
	if err != nil {
		t.Fatal(err)
	}
	key, err := def.sensorKey()
	if err != nil {
		t.Fatal(err)
	}
	body, err := buildNamedPackageSceneInitial(scene, []namedSensorInitialState{annotation}, nil)
	if err != nil {
		t.Fatal(err)
	}
	initial, err := readInitialSensorRecords(body)
	if err != nil || initial[key].Bits != 35 || !bytes.Equal(initial[key].Data, []byte{0xf0, 0, 0, 0, 0}) {
		t.Fatalf("enabled trigger not encoded: %+v, %v", initial[key], err)
	}
	data, bits, err := encodeSensorInitial(def, SensorInitialState{Trigger: &TriggerInitialState{Enabled: false}})
	if err != nil {
		t.Fatal(err)
	}
	body, err = buildNamedPackageSceneInitial(scene, []namedSensorInitialState{annotation}, map[StorySensorKey]initialSensorRecord{
		key: {Data: data, Bits: bits},
	})
	if err != nil {
		t.Fatal(err)
	}
	current, err := readInitialSensorRecords(body)
	if err != nil || !bytes.Equal(current[key].Data, data) || len(current) != len(scene.Sensors) {
		t.Fatal("first-visit default replaced retained state", err)
	}
	if _, err := buildNamedPackageSceneInitial(scene, []namedSensorInitialState{annotation, annotation}, nil); err == nil {
		t.Fatal("duplicate annotation accepted")
	}
	annotation.State = SensorInitialState{Actor: &ActorInitialState{Enabled: true}}
	if _, err := buildNamedPackageSceneInitial(scene, []namedSensorInitialState{annotation}, nil); err == nil {
		t.Fatal("actor default accepted for a trigger")
	}
}
