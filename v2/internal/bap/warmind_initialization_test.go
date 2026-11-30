package bap

import (
	"bytes"
	"testing"
)

// Decode independently of the encoder: demand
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
	t.Parallel()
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
	t.Parallel()
	source := nativeInitialFrameForReplacement(t, 58400, 0)
	original, err := parseSensorInitializationRecords(source)
	if err != nil {
		t.Fatal(err)
	}
	body, count, err := generatedWarmindInitialForTest(t, source)
	if err != nil || count != 53 {
		t.Fatal("initial state", count, err)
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
		native := original.Records[i]
		if record.Key != native.Key {
			t.Fatal("reordered record", i)
		}
		if !locals[record.Key] {
			preserved++
			if record.Bits != native.Bits || !bytes.Equal(record.Data, native.Data) {
				t.Fatal("changed nonlocal state", record.Key)
			}
		}
		bits, object := wantBits[record.Key]
		if record.Key.Key == 0x85639451 && record.Key.Variant == 1 && (record.Key.Index == 11 || record.Key.Index == 12) {
			assertWarmindPipeMemberFields(t, record)
		}
		if !object {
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
	again, count, err := generatedWarmindInitialForTest(t, body)
	if err != nil || count != 53 || !bytes.Equal(again, body) {
		t.Fatal("re-encoding changed state", err)
	}
}

func generatedWarmindInitialForTest(t *testing.T, source []byte) ([]byte, int, error) {
	t.Helper()
	scene, err := packageScene("warmind", "bec55037")
	if err != nil {
		t.Fatal(err)
	}
	annotations, err := generatedWarmindTerrestrialInitialAnnotations(scene)
	if err != nil {
		t.Fatal(err)
	}
	return generateLocalSceneInitial(scene, source, annotations)
}
