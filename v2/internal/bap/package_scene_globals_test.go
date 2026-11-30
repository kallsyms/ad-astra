package bap

import (
	"bytes"
	"testing"
)

// Initialization streams are compared across reconnects and checkpoint
// rebuilds. Appending resident global placements must not depend on map order.
func TestSceneGlobalDefinitionsProduceStableInitializationStreams(t *testing.T) {
	t.Parallel()
	catalogs, err := loadPackageScenes()
	if err != nil {
		t.Fatal(err)
	}
	scenes := catalogs["fallen-saber"]
	globals, err := globalSensorDefinitions(scenes)
	if err != nil {
		t.Fatal(err)
	}
	if len(globals) < 2 {
		t.Fatalf("fixture needs several resident globals, found %d", len(globals))
	}
	scene := scenes[0]
	scene.Sensors = nil
	var first []byte
	for attempt := range 20 {
		combined, err := sceneWithGlobalDefinitions(scene, globals)
		if err != nil {
			t.Fatal(err)
		}
		stream, err := buildPackageSceneInitial(combined, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		if attempt == 0 {
			first = stream
		} else if !bytes.Equal(stream, first) {
			t.Fatalf("attempt %d produced a different initialization stream", attempt)
		}
	}
}
