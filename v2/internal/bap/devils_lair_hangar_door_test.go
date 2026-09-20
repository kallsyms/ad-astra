package bap

import (
	"bytes"
	"testing"
)

func TestDevilsLairHangarDoorMatchesNativeWarmindAuthority(t *testing.T) {
	scene, err := devilsLairSepiksSceneDefinition()
	if err != nil {
		t.Fatal(err)
	}
	def, initial, err := devilsLairHangarDoor(scene, true)
	if err != nil {
		t.Fatal(err)
	}
	records, err := readInitialSensorRecords(nativeInitialFrameForReplacement(t, 58520, 85))
	if err != nil {
		t.Fatal(err)
	}
	native, ok := records[StorySensorKey{0x85639451, 4, 0}]
	if !ok || native.Bits != 414 || initial.Bits != native.Bits || !bytes.Equal(initial.Data, native.Data) {
		t.Fatal("hangar candidate differs from native Warmind opening authority")
	}
	delta, err := buildDevilsLairHangarDoor(def, false)
	if err != nil {
		t.Fatal(err)
	}
	if delta.Bits != 414 || bitAt(delta.Data, 0) != 0 {
		t.Fatal("runtime reset")
	}
	for bit := 1; bit < 414; bit++ {
		if bitAt(delta.Data, bit) != bitAt(native.Data, bit) {
			t.Fatal("runtime authority changed", bit)
		}
	}
	if bitAt(delta.Data, 413) != 0 {
		t.Fatal("captured sensed state")
	}
	initial.Data[0] ^= 0xff
	_, fresh, err := devilsLairHangarDoor(scene, true)
	if err != nil || bytes.Equal(fresh.Data, initial.Data) {
		t.Fatal("shared mutable authority", err)
	}
}

func TestDevilsLairHangarGuardAndCheckpointConsistency(t *testing.T) {
	body, err := devilsLairSepiksEncounterEffect("guards")
	if err != nil {
		t.Fatal(err)
	}
	guards, err := readInitialSensorRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	key := StorySensorKey{0x3c3ec728, 4, 26}
	door, ok := guards[key]
	if !ok || len(guards) != 8 || door.Bits != 414 || bitAt(door.Data, 0) != 1 {
		t.Fatal("guard door scope")
	}
	again, err := devilsLairSepiksEncounterEffect("guards")
	if err != nil || !bytes.Equal(body, again) {
		t.Fatal("guard retry changes door operation", err)
	}
	boss, err := devilsLairSepiksEncounterEffect("boss")
	if err != nil {
		t.Fatal(err)
	}
	bossRecords, err := readInitialSensorRecords(boss)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := bossRecords[key]; ok || len(bossRecords) != 2 {
		t.Fatal("boss stage rewrites door")
	}
	checkpoint, err := devilsLairCheckpointScene()
	if err != nil {
		t.Fatal(err)
	}
	reset, err := readInitialSensorRecords(checkpoint)
	if err != nil {
		t.Fatal(err)
	}
	expected := append([]byte(nil), door.Data...)
	expected[0] |= 0x80
	if reset[key].Bits != 414 || !bytes.Equal(reset[key].Data, expected) {
		t.Fatal("checkpoint loses opened door")
	}
	// First-entry initialization stays constructor-only until gameplay-ready
	// arrival emits guards. There is no new trigger49/50 or preload activation.
	initial, err := generatedDevilsLairSepiksInitial(nil)
	if err != nil {
		t.Fatal(err)
	}
	idle, err := readInitialSensorRecords(initial)
	if err != nil {
		t.Fatal(err)
	}
	if idle[key].Bits != 3 || readMSBUintBits(idle[key].Data, 0, 3) != 4 {
		t.Fatal("preload unexpectedly activates door")
	}
	for _, index := range []int{49, 50} {
		r := idle[StorySensorKey{0x3c3ec728, 29, index}]
		if r.Bits != 2 || readMSBUintBits(r.Data, 0, 2) != 2 {
			t.Fatal("unrequested trigger change", index)
		}
	}
}

func TestDevilsLairHangarRejectsForeignBinding(t *testing.T) {
	scene, err := devilsLairSepiksSceneDefinition()
	if err != nil {
		t.Fatal(err)
	}
	def, _, err := devilsLairHangarDoor(scene, true)
	if err != nil {
		t.Fatal(err)
	}
	wrong := "808014e4"
	for _, mutate := range []func(*SensorInitialDefinition){func(d *SensorInitialDefinition) { d.Index = 22 }, func(d *SensorInitialDefinition) { d.Key = "85639451" }, func(d *SensorInitialDefinition) { d.Name = "wrong" }, func(d *SensorInitialDefinition) { d.Global = true }, func(d *SensorInitialDefinition) { d.AuthSchema = nil }, func(d *SensorInitialDefinition) { d.AuthSchema = &wrong }, func(d *SensorInitialDefinition) { d.SenseSchema = nil }, func(d *SensorInitialDefinition) { d.SenseSchema = &wrong }} {
		bad := def
		mutate(&bad)
		if _, err := buildDevilsLairHangarDoor(bad, true); err == nil {
			t.Fatal("foreign/schema binding accepted", bad)
		}
	}
}
