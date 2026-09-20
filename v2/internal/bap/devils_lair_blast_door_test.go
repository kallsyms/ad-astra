package bap

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func TestDevilsBlastDoorCandidatePreservesNativeClosedAuthority(t *testing.T) {
	scene, err := packageScene("devils-lair", "e54193d4")
	if err != nil {
		t.Fatal(err)
	}
	def, err := scene.sensorNamed("3c3ec728", devilsBlastDoorName, 4)
	if err != nil {
		t.Fatal(err)
	}
	// Native July27 primary9868/11424, key3c3ec728:4:22,414bits.
	// Durable source: mission-player-state-20260917-evidence/devils-lair-late-objectives-doors.json.
	native, err := hex.DecodeString("e0000000702393b8a01fffdc04013cd40000000400000001fc0000040000000400000000000000040000000c0000000000000000")
	if err != nil {
		t.Fatal(err)
	}
	closed, err := buildDevilsBlastDoor(def, false)
	if err != nil {
		t.Fatal(err)
	}
	if closed.Bits != 414 || !bytes.Equal(closed.Data, native) {
		t.Fatalf("closed authority differs from native: %d %x", closed.Bits, closed.Data)
	}
	opened, err := buildDevilsBlastDoor(def, true)
	if err != nil {
		t.Fatal(err)
	}
	if opened.Bits != 414 || readMSBUintBits(opened.Data, 317, 32) != 0x80000002 || readMSBUintBits(opened.Data, 349, 32) != 0x80000000 || readMSBUintBits(opened.Data, 381, 32) != 0x3f800000 {
		t.Fatal("candidate third triplet")
	}
	changes := 0
	for bit := range closed.Bits {
		if bitAt(closed.Data, bit) == bitAt(opened.Data, bit) {
			continue
		}
		changes++
		if !(bit >= 317 && bit < 349 || bit >= 381 && bit < 413) {
			t.Fatal("changed unrelated authority/sensed bit", bit)
		}
	}
	if changes == 0 || bitAt(opened.Data, 413) != 0 {
		t.Fatal("no change or captured sensed state")
	}
	// Callers receive independent records; an outbox retry repeats an identical
	// generation and operation value, never increments merely because of retry.
	opened.Data[0] ^= 0xff
	fresh, err := buildDevilsBlastDoor(def, true)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(fresh.Data, opened.Data) {
		t.Fatal("shared mutable door record")
	}
}

func TestDevilsBlastDoorCommandAndCheckpointScope(t *testing.T) {
	body, ok, err := devilsLairWalkerDoor("objective.complete/devils_lair_walker")
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	records, err := readInitialSensorRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[StorySensorKey{0x3c3ec728, 4, 22}].Bits != 414 {
		t.Fatal("door scope", records)
	}
	again, ok, err := devilsLairWalkerDoor("objective.complete/devils_lair_walker")
	if err != nil || !ok || !bytes.Equal(body, again) {
		t.Fatal("non-idempotent retry", err)
	}
	for _, command := range []string{"objective.activate/devils_lair_walker", "encounter.activate/devils_lair_walker", "objective.activate/devils_lair_reach_lair", "objective.complete/devils_lair_sepiks", "unknown"} {
		if b, ok, err := devilsLairWalkerDoor(command); err != nil || ok || len(b) != 0 {
			t.Fatal("unowned/premature door effect", command, err)
		}
	}
	// A completed Walker's reach_lair phase currently cannot enter the Blast
	// checkpoint reset, so native closed-door reload cannot overwrite this effect.
	// Extending that policy requires a cleared-exit baseline, not reusing8770.
	if devilsCheckpointPhase("blast", "reach_lair") {
		t.Fatal("cleared exit can reload pre-Walker closed door")
	}
	if !devilsCheckpointPhase("blast", "walker") {
		t.Fatal("Walker combat checkpoint unexpectedly removed")
	}
}

func TestDevilsBlastDoorRejectsForeignBinding(t *testing.T) {
	scene, err := packageScene("devils-lair", "e54193d4")
	if err != nil {
		t.Fatal(err)
	}
	def, err := scene.sensorNamed("3c3ec728", devilsBlastDoorName, 4)
	if err != nil {
		t.Fatal(err)
	}
	wrong := "808014e4"
	for _, mutate := range []func(*SensorInitialDefinition){
		func(d *SensorInitialDefinition) { d.Index = 26 }, func(d *SensorInitialDefinition) { d.Key = "fe8501fa" }, func(d *SensorInitialDefinition) { d.Name = "wrong" }, func(d *SensorInitialDefinition) { d.Global = true }, func(d *SensorInitialDefinition) { d.AuthSchema = nil }, func(d *SensorInitialDefinition) { d.AuthSchema = &wrong }, func(d *SensorInitialDefinition) { d.SenseSchema = nil }, func(d *SensorInitialDefinition) { d.SenseSchema = &wrong },
	} {
		bad := def
		mutate(&bad)
		if _, err := buildDevilsBlastDoor(bad, true); err == nil {
			t.Fatal("foreign/unsupported door admitted", bad)
		}
	}
}
