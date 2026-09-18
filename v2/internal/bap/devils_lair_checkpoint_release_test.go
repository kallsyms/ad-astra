package bap

import (
	"bytes"
	"testing"
)

func TestDevilsCheckpointPurgeKindIsNotSensorSlot(t *testing.T) {
	// Index152 maps to source slot19. It does not map to a three-bit enum19
	// (or its low bits3). This codec test does not enable Refinery checkpoints.
	for _, index := range []int{16, 152, 168} {
		slot := byte(index >> 3)
		abandon := make([]byte, entityMaskBytes+2)
		abandon[0], abandon[1], abandon[len(abandon)-1] = slot, 0x10, 0x80
		abdicate := make([]byte, entityMaskBytes+1)
		abdicate[0], abdicate[1] = slot, 0x20
		var p devilsCheckpointRelease
		var err error
		p, err = p.add(0x20, abdicate, slot)
		if err != nil {
			t.Fatal(err)
		}
		p, err = p.add(0x19, abandon, slot)
		if err != nil {
			t.Fatal(err)
		}
		body, err := p.response(17)
		if err != nil {
			t.Fatal(err)
		}
		r := newBubbleReader(body)
		if kind, epoch := r.u(3), r.u(8); kind != 2 || epoch != 17 {
			t.Fatalf("index%d: kind%d epoch%d", index, kind, epoch)
		}
		mask := readOpaqueBits(r, entityMaskBytes*8)
		want := make([]byte, entityMaskBytes)
		want[0] = 0x30
		if !bytes.Equal(mask, want) || !r.padding() {
			t.Fatal("mask or padding changed")
		}
	}
}

func TestDevilsCheckpointReleaseChecksOwnedSlotSeparately(t *testing.T) {
	body := make([]byte, entityMaskBytes+1)
	body[0] = 19
	p, err := (devilsCheckpointRelease{}).add(0x20, body, 19)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = p.add(0x20, body, 20); err == nil {
		t.Fatal("accepted wrong live ownership slot")
	}
	body[0] = 20
	if _, err = p.add(0x20, body, 20); err == nil {
		t.Fatal("accepted changed release slot")
	}
	body[0] = 65
	if _, err = (devilsCheckpointRelease{}).add(0x20, body, 65); err == nil {
		t.Fatal("accepted out-of-range slot")
	}
}
