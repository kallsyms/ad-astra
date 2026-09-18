package bap

import (
	"bytes"
	"testing"
)

func TestRestorationLocalInitializationPreservesOwnershipAndGlobals(t *testing.T) {
	f, ok, err := LoadSelectedAccountBurstFixture("restoration-dock-primary-scene")
	if err != nil || !ok {
		t.Fatal("native Dock scene", err)
	}
	var source []byte
	for _, row := range f.Responses {
		if row.RowKind == SASensorAuthUpdate && len(row.Body) > len(source) {
			source = row.Body
		}
	}
	original, err := parseSensorInitializationRecords(source)
	if err != nil || original.HeaderBits <= 42 {
		t.Fatal("missing native inline ownership map", err)
	}
	scene, err := packageScene("restoration", "d3ee6535")
	if err != nil {
		t.Fatal(err)
	}
	locals := map[StorySensorKey]bool{}
	for _, def := range scene.Sensors {
		if !def.Global {
			key, _ := def.sensorKey()
			locals[key] = true
		}
	}
	for _, mode := range []string{"constructor", "triggers", "bindings"} {
		t.Run(mode, func(t *testing.T) {
			body, count, err := generatedRestorationDockInitial(source, mode)
			if err != nil || count != 33 {
				t.Fatal("generated locals", count, err)
			}
			got, err := parseSensorInitializationRecords(body)
			if err != nil || got.HeaderBits != original.HeaderBits || len(got.Records) != len(original.Records) {
				t.Fatal("ownership or residency changed", err)
			}
			for bit := range original.HeaderBits {
				if bitAt(source, bit) != bitAt(body, bit) {
					t.Fatalf("ownership header changed at bit%d", bit)
				}
			}
			var squads, objectives, triggers int
			for i, want := range original.Records {
				record := got.Records[i]
				if record.Key != want.Key {
					t.Fatal("record order changed")
				}
				if !locals[want.Key] {
					if record.Bits != want.Bits || !bytes.Equal(record.Data, want.Data) {
						t.Fatal("global/resident state changed", want.Key)
					}
					continue
				}
				if mode == "bindings" && want.Key.Variant == 1 {
					squads++
					if record.Bits != 79 {
						t.Fatal("missing squad reference", want.Key)
					}
					for bit := range 58 {
						if bitAt(record.Data, bit) != bitAt(want.Data, bit) {
							t.Fatal("squad reference differs from native", want.Key)
						}
					}
				} else if mode == "bindings" && want.Key.Variant == 3 {
					objectives++
					if record.Bits != 228 {
						t.Fatal("missing AI objective", want.Key)
					}
					for bit := range 227 {
						if bitAt(record.Data, bit) != bitAt(want.Data, bit) {
							t.Fatal("AI objective differs from native", want.Key, bit)
						}
					}
				} else if mode != "constructor" && want.Key == (StorySensorKey{0x7556a7bb, 29, 9}) {
					triggers++
					if record.Bits != 35 {
						t.Fatal("entry trigger not annotated")
					}
				} else if record.Bits > 3 {
					t.Fatal("unannotated local state was not reset", want.Key)
				}
			}
			if mode == "bindings" && (squads != 17 || objectives != 2) {
				t.Fatal("incomplete named bindings", squads, objectives)
			}
			if mode != "constructor" && triggers != 1 {
				t.Fatal("missing entry trigger")
			}
		})
	}
	if _, _, err := generatedRestorationDockInitial(source, "unknown"); err == nil {
		t.Fatal("unknown diagnostic mode accepted")
	}
}
