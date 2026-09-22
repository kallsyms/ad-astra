package bap

import (
	"reflect"
	"testing"
)

func TestRestorationNativeNetworkWorldPlayerClear(t *testing.T) {
	key := StorySensorKey{0xeaaf16e2, 12, 0}
	before := nativePlayerObjectRecord(t, 2851, 51, key)
	after := nativePlayerObjectRecord(t, 3273, 63, key)
	start, end, err := playerObjectTokenSpan(before)
	if err != nil || end-start != 36 || readMSBUintBits(before.Data, start, 4) != 1 || readMSBUintBits(before.Data, start+4, 32) != 0xde0933db {
		t.Fatal("native network target token changed", err)
	}
	start, end, err = playerObjectTokenSpan(after)
	if err != nil || end-start != 4 || readMSBUintBits(after.Data, start, 4) != 0 {
		t.Fatal("native world completion does not clear tokens", err)
	}
	// Native world retains its own root4=-1 and owner, rather than copying
	// the primary stream's root4=0. Two preceding entries shift owner to240.
	if after.Bits != 372 || readMSBUintBits(after.Data, 240, 64) != 0x200000000ef35ec8 || readMSBUintBits(after.Data, after.Bits-33, 32) != 0x7fffffff {
		t.Fatal("world player metadata changed")
	}
	out, err := replacePlayerObjectTokens(after, nil)
	if err != nil || !reflect.DeepEqual(out, after) {
		t.Fatal("cleared state replacement changed unrelated fields", err)
	}
}

func TestRestorationNativeNetworkFinalObjectState(t *testing.T) {
	rows, err := parseSensorInitializationRecords(nativeInitialFrameForReplacement(t, 3403, 107))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows.Records) != 2 {
		t.Fatal("unexpected network closure row contents")
	}
	for _, row := range rows.Records {
		r := newBubbleReader(row.Data)
		reset, authority := r.bit(), r.bit()
		if !reset || !authority {
			t.Fatal("missing native reset/authority")
		}
		generation, enabled := r.u(32), r.bit()
		if r.u(32) != 0x811c9dc5 || r.u(7) != 0 || r.u(16) != 0x7fff {
			t.Fatal("nonempty source reference")
		}
		switch row.Key {
		case (StorySensorKey{0xd7f68da0, 4, 53}):
			if generation != 0x80000001 || !enabled || r.u(2) != 2 {
				t.Fatal("network object header")
			}
			if !r.bit() || r.u(32) != 0x80802140 || r.u(2) != 2 || r.u(32) != 0xd7f68da0 || r.u(7) != 34 || r.u(16) != 0x8048 || r.u(32) != 0x80000000 || r.bit() {
				t.Fatal("network object filter argument")
			}
			if !r.bit() || r.u(32) != 0x8080279a {
				t.Fatal("network object dynamic schema")
			}
			// Raw typed values only: field6=3 is not assigned an invented
			// completion meaning; generation1/enabled=true is unchanged.
			for _, want := range []uint64{0x80000000, 0x80000000, 0x3f800000, 0x80000000, 0x80000000, 0, 0x80000003, 0x80000000, 0} {
				if r.u(32) != want {
					t.Fatal("network object argument differs from native")
				}
			}
		case (StorySensorKey{0xd7f68da0, 4, 2}):
			if generation != 0x80000006 || enabled || r.u(2) != 0 {
				t.Fatal("map marker final state")
			}
		default:
			t.Fatalf("unexpected closure sensor %+v", row.Key)
		}
		if r.bit() || r.err != nil || r.Position != row.Bits {
			t.Fatal("unexpected sensed state or trailing fields")
		}
	}
}

func TestRestorationNativeNetworkSequenceStart(t *testing.T) {
	body := nativeInitialFrameForReplacement(t, 2832, 82)
	rows, err := parseSensorInitializationRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	if rows.HeaderBits != 42 || len(rows.Records) != 4 {
		t.Fatal("unexpected sequence-start framing")
	}
	clock := readMSBUintBits(body, 9, 32)
	if clock != 1293 {
		t.Fatal("native outer clock changed")
	}
	seen := map[StorySensorKey]bool{}
	for _, row := range rows.Records {
		if row.Key == (StorySensorKey{0x4786c0e0, 15, 0}) {
			// Normal mission projection removes this captured scoreboard.
			if row.Bits != 41 {
				t.Fatal("unexpected scoreboard extent")
			}
			continue
		}
		seen[row.Key] = true
		r := newBubbleReader(row.Data)
		reset, authoritative := r.bit(), r.bit()
		if !authoritative {
			t.Fatal("missing authority")
		}
		switch row.Key {
		case (StorySensorKey{0x1200a031, 32, 4}):
			if reset || !r.bit() || r.u(3) != 3 || r.u(15) != 0 {
				t.Fatal("network objective preactivation fields")
			}
		case (StorySensorKey{0x0de80b0d, 5, 7}), (StorySensorKey{0x0de80b0d, 5, 9}):
			// First field is consistent with an activation clock: both are
			// exactly one below this native S05's outer clock, not an enum.
			if !reset || r.u(32) != (clock-1)^0x80000000 || r.u(8) != 0 || r.u(2) != 0 {
				t.Fatal("network sequence activation fields")
			}
			if r.u(32) != 0x811c9dc5 || r.u(7) != 0 || r.u(16) != 0x7fff {
				t.Fatal("network sequence reference")
			}
		default:
			t.Fatalf("unexpected network-start sensor %+v", row.Key)
		}
		if r.err != nil || r.Position != row.Bits {
			t.Fatal("unexpected network-start schema tail")
		}
	}
	if len(seen) != 3 {
		t.Fatal("duplicate network-start records")
	}
}
