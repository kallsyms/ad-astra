package bap

import (
	"bytes"
	"testing"
)

func TestWarmindLocalInitializationPreservesOtherLifetimes(t *testing.T) {
	f, ok, err := LoadSelectedAccountBurstFixture("warmind-terrestrial-primary-scene")
	if err != nil || !ok {
		t.Fatal("native Terrestrial scene", err)
	}
	var source []byte
	for _, row := range f.Responses {
		if row.RowKind == SASensorAuthUpdate && len(row.Body) > len(source) {
			source = row.Body
		}
	}
	original, err := parseSensorInitializationRecords(source)
	if err != nil || original.HeaderBits != 42 || len(original.Records) != 124 {
		t.Fatal("unexpected native ownership header or roster", err)
	}
	scene, err := packageScene("warmind", "bec55037")
	if err != nil {
		t.Fatal(err)
	}
	locals := map[StorySensorKey]bool{}
	defaults := map[StorySensorKey]initialSensorRecord{}
	for _, def := range scene.Sensors {
		if !def.Global {
			key, _ := def.sensorKey()
			locals[key] = true
			data, bits, err := encodeSensorInitial(def, SensorInitialState{})
			if err != nil {
				t.Fatal(err)
			}
			defaults[key] = initialSensorRecord{Data: data, Bits: bits}
		}
	}
	triggersByKey := map[StorySensorKey]bool{}
	for _, name := range []string{"pt_fallen_guards_spawn01", "pt_fallen_guards_spawn02"} {
		def, err := scene.sensorNamed("85639451", name, 29)
		if err != nil {
			t.Fatal(err)
		}
		key, err := def.sensorKey()
		if err != nil {
			t.Fatal(err)
		}
		triggersByKey[key] = true
	}
	bindings, _, err := generatedWarmindTerrestrialInitial(source, "bindings")
	if err != nil {
		t.Fatal(err)
	}
	bindingRecords, err := parseSensorInitializationRecords(bindings)
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"constructor", "triggers", "bindings", "members"} {
		t.Run(mode, func(t *testing.T) {
			body, count, err := generatedWarmindTerrestrialInitial(source, mode)
			if err != nil || count != 53 {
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
			var squads, objectives, triggers, memberOverrides, others int
			bound := mode == "bindings" || mode == "members"
			for i, want := range original.Records {
				record := got.Records[i]
				if record.Key != want.Key {
					t.Fatal("record order changed")
				}
				if !locals[want.Key] {
					others++
					if record.Bits != want.Bits || !bytes.Equal(record.Data, want.Data) {
						t.Fatal("global/resident state changed", want.Key)
					}
					continue
				}
				memberOverride := mode == "members" && want.Key.Key == 0x85639451 && want.Key.Variant == 1 && (want.Key.Index == 11 || want.Key.Index == 12)
				if mode == "members" {
					base := bindingRecords.Records[i]
					equal := record.Bits == base.Bits && bytes.Equal(record.Data, base.Data)
					if memberOverride {
						memberOverrides++
						assertWarmindPipeMemberFields(t, record)
						if equal || record.Bits <= base.Bits {
							t.Fatal("missing desired population annotation", want.Key)
						}
					} else if !equal {
						t.Fatal("members mode changed an unrelated sensor", want.Key)
					}
				}
				if bound && want.Key.Variant == 1 {
					squads++
					if !memberOverride && record.Bits != 79 {
						t.Fatal("missing squad reference", want.Key)
					}
					for bit := range 58 {
						if bitAt(record.Data, bit) != bitAt(want.Data, bit) {
							t.Fatal("squad reference differs from native", want.Key)
						}
					}
				} else if bound && want.Key.Variant == 3 {
					objectives++
					if record.Bits != 228 {
						t.Fatal("missing AI objective", want.Key)
					}
					for bit := range 227 {
						if bitAt(record.Data, bit) != bitAt(want.Data, bit) {
							t.Fatal("AI objective differs from native", want.Key, bit)
						}
					}
				} else if mode != "constructor" && triggersByKey[want.Key] {
					triggers++
					if record.Bits != 35 || readMSBUintBits(record.Data, 0, 3) != 7 || readMSBUintBits(record.Data, 3, 32) != 0x80000000 {
						t.Fatal("entry trigger not annotated")
					}
				} else {
					reset := defaults[want.Key]
					if record.Bits != reset.Bits || !bytes.Equal(record.Data, reset.Data) {
						t.Fatal("unannotated local state was not reset", want.Key)
					}
				}
			}
			if others != 71 {
				t.Fatalf("preserved %d nonlocals, want 71", others)
			}
			if bound && (squads != 27 || objectives != 2) {
				t.Fatal("incomplete named bindings", squads, objectives)
			}
			if mode == "members" && memberOverrides != 2 {
				t.Fatal("incomplete pipe-room population annotation", memberOverrides)
			}
			if mode != "constructor" && triggers != 2 {
				t.Fatal("missing entry trigger")
			}
		})
	}
	if _, _, err := generatedWarmindTerrestrialInitial(source, "unknown"); err == nil {
		t.Fatal("unknown diagnostic mode accepted")
	}
}

// Decode independently of the encoder to keep the experiment bounded: demand
// and field5 may be present, while seed, routing and other options stay absent.
func assertWarmindPipeMemberFields(t *testing.T, record orderedInitialSensorRecord) {
	t.Helper()
	r := newBubbleReader(record.Data)
	r.u(58) // reset, authority, native-checked field0 reference
	if r.u(2) != 0 || !r.bit() || r.u(4) != 1 {
		t.Fatal("unexpected member vector layout")
	}
	want := uint64(32770)
	if record.Key.Index == 12 {
		want = 32769
	}
	if got := r.u(16); got != want {
		t.Fatalf("pipe %d member count: raw %d, want %d", record.Key.Index, got, want)
	}
	if r.bit() {
		t.Fatal("unexpected field4")
	}
	if !r.bit() || r.u(31) != 1 {
		t.Fatal("missing native field5=1")
	}
	if r.u(9) != 0 {
		t.Fatal("seed, routing or other options were annotated")
	}
	if r.u(2) != 1 || r.u(3) != 1 {
		t.Fatal("mandatory defaults changed")
	}
	field17, sensed := r.bit(), r.bit()
	if field17 || sensed || r.BitOffset() != record.Bits || !r.padding() {
		t.Fatal("unexpected trailing state", r.err)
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

func TestWarmindObjectsInitializationAddsOnlyNativeObjectAuthority(t *testing.T) {
	source := nativeInitialFrameForReplacement(t, 58400, 0)
	original, err := parseSensorInitializationRecords(source)
	if err != nil {
		t.Fatal(err)
	}
	members, count, err := generatedWarmindTerrestrialInitial(source, "members")
	if err != nil || count != 53 {
		t.Fatal("members baseline", count, err)
	}
	base, err := parseSensorInitializationRecords(members)
	if err != nil {
		t.Fatal(err)
	}
	body, count, err := generatedWarmindTerrestrialInitial(source, "objects")
	if err != nil || count != 53 {
		t.Fatal("objects mode", count, err)
	}
	got, err := parseSensorInitializationRecords(body)
	if err != nil || got.HeaderBits != original.HeaderBits || len(got.Records) != 124 {
		t.Fatal("changed framing or roster", err)
	}
	for bit := range original.HeaderBits {
		if bitAt(source, bit) != bitAt(body, bit) {
			t.Fatal("ownership header changed", bit)
		}
	}
	scene, err := packageScene("warmind", "bec55037")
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
	wantBits := map[StorySensorKey]int{}
	for name, bits := range map[string]int{
		"o_basement_door01":            414,
		"obj_placement_m2_o3a._object": 537,
		"obj_placement_m2_o4b._object": 485,
	} {
		def, err := scene.sensorNamed("85639451", name, 4)
		if err != nil {
			t.Fatal(err)
		}
		key, _ := def.sensorKey()
		wantBits[key] = bits
	}
	var preserved, changed int
	for i, record := range got.Records {
		native, prior := original.Records[i], base.Records[i]
		if record.Key != native.Key || record.Key != prior.Key {
			t.Fatal("reordered record", i)
		}
		if !locals[record.Key] {
			preserved++
			if record.Bits != native.Bits || !bytes.Equal(record.Data, native.Data) {
				t.Fatal("changed nonlocal state", record.Key)
			}
		}
		bits, object := wantBits[record.Key]
		if !object {
			if record.Bits != prior.Bits || !bytes.Equal(record.Data, prior.Data) {
				t.Fatal("objects mode changed members/seed/routing or another sensor", record.Key)
			}
			continue
		}
		changed++
		if record.Bits != bits || native.Bits <= bits || bitAt(native.Data, bits-1) != 1 {
			t.Fatal("authority/sense boundary not exercised", record.Key, record.Bits, native.Bits)
		}
		for bit := range bits - 1 {
			if bitAt(record.Data, bit) != bitAt(native.Data, bit) {
				t.Fatal("native authoritative field differs", record.Key, bit)
			}
		}
		if bitAt(record.Data, bits-1) != 0 {
			t.Fatal("captured sensed state leaked", record.Key)
		}
	}
	if preserved != 71 || changed != 3 {
		t.Fatal("incorrect replacement scope", preserved, changed)
	}
	again, count, err := generatedWarmindTerrestrialInitial(body, "objects")
	if err != nil || count != 53 || !bytes.Equal(again, body) {
		t.Fatal("same mode re-encoding changed state", err)
	}
}
