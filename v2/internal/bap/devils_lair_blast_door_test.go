package bap

import (
	"encoding/hex"
	"testing"
)

func TestDevilsBlastDoorClearPreservesNativeArguments(t *testing.T) {
	t.Parallel()
	// Native July27 primary9868/11424 closed authority, 3c3ec728:4:22.
	// Opening policy changes only the final8080279a triplet; reset/generation
	// belong to the live stream. Trial W verifies the resulting door opening.
	native, err := hex.DecodeString("e0000000702393b8a01fffdc04013cd40000000400000001fc0000040000000400000000000000040000000c0000000000000000")
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: "devils-lair"}
	records := devilsLatePolicyRecords(t, core, "objective.complete/devils_lair_walker")
	door, ok := records[StorySensorKey{0x3c3ec728, 4, 22}]
	if !ok || len(records) != 2 || door.Bits != 414 || readMSBUintBits(door.Data, 317, 32) != 0x80000002 || readMSBUintBits(door.Data, 381, 32) != 0x3f800000 {
		t.Fatal("missing clear/door command")
	}
	for bit := 34; bit < 414; bit++ {
		if bit >= 317 && bit < 349 || bit >= 381 && bit < 413 {
			continue
		}
		if bitAt(door.Data, bit) != bitAt(native, bit) {
			t.Fatal("opening changed unrelated authority", bit)
		}
	}
	if missionCheckpointPhase("devils-lair", "blast", "reach_lair") || !missionCheckpointPhase("devils-lair", "blast", "walker") {
		t.Fatal("completed Walker can reload closed combat baseline")
	}
}
