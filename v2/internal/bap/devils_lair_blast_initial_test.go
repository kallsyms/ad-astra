package bap

import (
	"bytes"
	"os"
	"testing"
)

func nativeDevilsBlastInitial(t *testing.T) []byte {
	t.Helper()
	path, err := resolveRepoRelativePath(devilsPrivateSceneSource)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	frame, err := parseFixtureFrame(raw)
	if err != nil || frame.FrameOrder != 8770 || frame.ConnIndex != 1 {
		t.Fatal("native initial fixture", err)
	}
	row, err := ParseSelectedAccountResponse(frame.Payload)
	if err != nil {
		t.Fatal(err)
	}
	return row.Body
}
func TestDevilsBlastInitialRetainsAllAuthoredMapLocalDependencies(t *testing.T) {
	native := nativeDevilsBlastInitial(t)
	body, err := devilsBlastInitial(native)
	if err != nil {
		t.Fatal(err)
	}
	got, err := readInitialSensorRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	want, err := readInitialSensorRecords(native)
	if err != nil {
		t.Fatal(err)
	}
	scene, err := packageScene("devils-lair", "e54193d4")
	if err != nil {
		t.Fatal(err)
	}
	locals := map[StorySensorKey]bool{}
	for _, def := range scene.Sensors {
		if def.Global {
			continue
		}
		key, err := def.sensorKey()
		if err != nil {
			t.Fatal(err)
		}
		locals[key] = true
	}
	if len(locals) != 25 {
		t.Fatal("authored map-local roster changed", len(locals))
	}
	for key := range locals {
		r, ok := got[key]
		if !ok {
			t.Fatal("missing local initial", key)
		}
		expected, ok := want[key]
		if !ok || r.Bits != expected.Bits || !bytes.Equal(r.Data, expected.Data) {
			t.Fatal("changed native local", key)
		}
	}
	for key := range got {
		if locals[key] {
			continue
		}
		if key.Key != 0x4786c0e0 && key.Key != 0x992bb471 && key.Key != 0x3c2f5ed5 {
			t.Fatal("unrelated encounter retained", key)
		}
		if key.Variant == 12 || key.Variant == 15 || key.Variant == 17 {
			t.Fatal("captured player authority retained", key)
		}
	}
	if len(got) != 28 {
		t.Fatal("unexpected roster", len(got))
	}
	for _, key := range []StorySensorKey{{0x3c3ec728, 4, 22}, {0x3c3ec728, 29, 48}} {
		missing, _, err := filterSensorRecords(native, func(k StorySensorKey) bool { return k != key })
		if err != nil {
			t.Fatal(err)
		}
		if _, err = devilsBlastInitial(missing); err == nil {
			t.Fatal("missing required native dependency accepted", key)
		}
	}
	if _, err := devilsBlastInitial(native[:len(native)-1]); err == nil {
		t.Fatal("truncated initialization accepted")
	}
}
