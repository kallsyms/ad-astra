package bap

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestDevilsLairPhaseCountMatchesAuthoredListAndNativeEndPattern(t *testing.T) {
	t.Parallel()
	var receipt struct {
		Authored []struct {
			Tag    string `json:"object_tag"`
			Phases []struct {
				Name string `json:"name"`
			} `json:"phases"`
		} `json:"authored_phases"`
		Records []struct {
			Conn    int    `json:"conn"`
			Frame   int    `json:"frame"`
			State   int    `json:"root0"`
			Index   int    `json:"root3"`
			Hash    string `json:"root4"`
			Field5  int    `json:"root5"`
			Payload string `json:"payload_hex"`
		} `json:"records"`
	}
	data, err := os.ReadFile("../../../progress_logs/devils-lair-20260918-evidence/controller-phase-index.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &receipt); err != nil {
		t.Fatal(err)
	}
	scene, err := devilsLairSepiksSceneDefinition()
	if err != nil {
		t.Fatal(err)
	}
	count, err := devilsLairPhaseCount(scene)
	if err != nil || count != 8 {
		t.Fatal(count, err)
	}
	counts := make(map[string]int)
	for _, object := range receipt.Authored {
		counts[object.Tag] = len(object.Phases)
		if object.Tag != "80cb8f44" {
			continue
		}
		if len(object.Phases) != int(count) {
			t.Fatal("package phase count mismatch")
		}
		for _, phase := range object.Phases {
			found := false
			for _, sensor := range scene.Sensors {
				if sensor.Key == "3c3ec728" && sensor.Variant == 32 && strings.HasPrefix(sensor.Name, phase.Name+".") {
					found = true
				}
			}
			if !found {
				t.Fatal("authored phase missing from runtime catalog", phase.Name)
			}
		}
	}
	if counts["80cb8041"] != 3 || counts["80cb8080"] != 5 {
		t.Fatal("native mission phase lists unavailable")
	}
	seen := make(map[int]bool)
	for _, record := range receipt.Records {
		want := 0
		switch record.Frame {
		case 5352, 5478:
			want = counts["80cb8041"]
		case 60774, 60901:
			want = counts["80cb8080"]
		default:
			continue
		}
		if record.Hash != "811c9dc5" {
			continue
		} // first countdown row retains the last phase
		b, err := hex.DecodeString(record.Payload)
		if err != nil {
			t.Fatal(err)
		}
		if record.Index != want || int(readMSBUintBits(b, 10, 32))-0x80000000 != want || readMSBUintBits(b, 42, 32) != EmptyDefinitionHash || int64(readMSBUintBits(b, 74, 32))-0x80000000 != -1 {
			t.Fatal("native end phase/count pattern", record.Frame)
		}
		if record.State != 6 && record.State != 7 {
			t.Fatal("not postgame", record.Frame)
		}
		seen[record.Frame] = true
	}
	if len(seen) != 4 {
		t.Fatal("missing native prepare/present examples", seen)
	}
}

func TestDevilsLairPhaseCountRejectsMissingOrMalformedCatalog(t *testing.T) {
	t.Parallel()
	scene, err := devilsLairSepiksSceneDefinition()
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"empty", "gap", "bad-name", "bad-schema", "foreign-only"} {
		t.Run(mode, func(t *testing.T) {
			copyScene := scene
			copyScene.Sensors = nil
			for _, sensor := range scene.Sensors {
				if mode == "empty" || mode == "gap" && strings.HasPrefix(sensor.Name, "phase03.") {
					continue
				}
				if sensor.Key == "3c3ec728" && sensor.Variant == 32 {
					switch mode {
					case "bad-name":
						sensor.Name = "phase-1.objective"
					case "bad-schema":
						sensor.AuthSchema = nil
					case "foreign-only":
						sensor.Key = "fe8501fa"
					}
				}
				copyScene.Sensors = append(copyScene.Sensors, sensor)
			}
			if _, err := devilsLairPhaseCount(copyScene); err == nil {
				t.Fatal("unsupported phase list accepted")
			}
		})
	}
}
