package bap

import (
	"bytes"
	"testing"
	"testing/synctest"
	"time"
)

func TestDelayedOwnershipPublicationUsesWorldClock(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		admission := towerBubbleState{}
		admission.restoreSensorClock(sensorClockState{Sequence: 10, At: time.Now(), Frame: 10})
		b := towerBubbleState{sensorOwner: 7}
		b.restoreSensorClock(sensorClockState{Sequence: 10, At: time.Now(), Frame: 10})
		b.sensorOwners[3] = bubbleSensorOwner{enabled: true, owner: 7, generation: 1}
		time.Sleep(30 * time.Second)
		admission.initialSensorOwnership([8]byte{}, 65, false, nil)
		if admission.sensorSequence != 11 {
			t.Fatal("initial S05 drifted from its already sampled S04 anchor")
		}
		admission.initialSensorOwnership([8]byte{}, 65, true, nil)
		if admission.sensorSequence != 311 {
			t.Fatal("later ownership acquisition did not sample the running clock")
		}
		next, rows := b.prepareEntityAuthority([8]byte{}, EntityAuthorityMask{SourceMapSlot: 3}, true)
		if len(rows) != 1 || b.sensorSequence != 311 || next.sensorSequence != 311 {
			t.Fatalf("delayed map did not reserve elapsed world tick: rows=%d tick=%d", len(rows), b.sensorSequence)
		}
		var observed towerBubbleState
		observed.observeSensorMap(rows[0].Body)
		if observed.sensorSequence != 311 || observed.sensorOwners[3].enabled {
			t.Fatal("ownership wire did not carry the reserved clock and withdrawal")
		}
		if !b.sensorOwners[3].enabled || b.handoff || next.sensorOwners[3].enabled || !next.handoff {
			t.Fatal("clock reservation committed ownership before successful write")
		}
		b.sensorResponse([8]byte{}, make([]byte, 6))
		if b.sensorSequence != 312 {
			t.Fatal("record publication did not continue the shared clock")
		}
	})
}

func TestTowerSensorMapCaptureAndRepeat(t *testing.T) {
	t.Parallel()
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
