package bap

import (
	"bytes"
	"testing"
)

func TestTowerSensorMapCaptureAndRepeat(t *testing.T) {
	b := towerBubbleState{}
	b.observe(crossingResponse(t, 836, SASensorAuthUpdate))
	originalOwner := b.sensorOwner
	if originalOwner == 0 || b.sensorOwners[2].generation != 1 {
		t.Fatal("initial sensor ownership missing")
	}
	for lap := 0; lap < 2; lap++ {
		for _, trip := range []struct{ slot, release, acquire int }{{3, 1099, 1106}, {2, 1402, 1408}} {
			for _, acquiring := range []bool{false, true} {
				frame, bits := trip.release, 335
				if acquiring {
					frame, bits = trip.acquire, 351
				}
				got := b.sensorMapResponse([8]byte{1}, trip.slot, acquiring)
				if len(got.Body)*8 < bits+34 || readMSBUintBits(got.Body, bits+32, 2) != 0 {
					t.Fatal("active entity stream requires both empty-stream bits")
				}
				if lap == 0 {
					want := crossingResponse(t, frame, SASensorAuthUpdate).Body
					// Compare every map bit, excluding the live sequence and entity delta.
					for bit := 0; bit < bits; bit++ {
						if readMSBUintBits(got.Body, bit, 1) != readMSBUintBits(want, bit, 1) {
							t.Fatalf("frame %d map differs at bit %d", frame, bit)
						}
					}
				}
				observed := b
				observed.observe(got)
				if observed.sensorOwners != b.sensorOwners {
					t.Fatal("generated map did not preserve state")
				}
			}
			if b.sensorOwners[trip.slot].generation != uint16(lap+2) || b.sensorOwners[trip.slot].owner != originalOwner {
				t.Fatal("stale generation or owner")
			}
		}
	}
	// Malformed maps must not partly replace the current state.
	before := b.sensorOwners
	b.observeSensorMap(bytes.Repeat([]byte{0xff}, 20))
	if b.sensorOwners != before {
		t.Fatal("truncated map changed ownership")
	}
}
