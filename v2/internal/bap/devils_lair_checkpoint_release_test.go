package bap

import (
	"bytes"
	"testing"
)

func TestDevilsCheckpointPurgeKindIsNotSensorSlot(t *testing.T) {
	t.Parallel()
	// Index152 maps to source slot19. It does not map to a three-bit enum19
	// (or its low bits3). This codec test does not enable Refinery checkpoints.
	for _, index := range []int{16, 152, 168} {
		slot := byte(index >> 3)
		abandon := make([]byte, entityMaskBytes+2)
		abandon[0], abandon[1], abandon[len(abandon)-1] = slot, 0x10, 0x80
		abdicate := make([]byte, entityMaskBytes+1)
		abdicate[0], abdicate[1] = slot, 0x20
		var p checkpointRelease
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
	t.Parallel()
	body := make([]byte, entityMaskBytes+1)
	body[0] = 19
	p, err := (checkpointRelease{}).add(0x20, body, 19)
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
	if _, err = (checkpointRelease{}).add(0x20, body, 65); err == nil {
		t.Fatal("accepted out-of-range slot")
	}
}

func TestCheckpointDirectPurgeRequiresOwnedAbdicationNotAbandonment(t *testing.T) {
	t.Parallel()
	body := checkpointWillOwnedRelease(t)
	slot := body[0]
	release, err := (checkpointRelease{}).add(0x20, body, slot)
	if err != nil {
		t.Fatal(err)
	}
	purge, err := release.response(17)
	if err != nil {
		t.Fatal("owned C20 incorrectly required optional C19", err)
	}
	r := newBubbleReader(purge)
	if r.u(3) != checkpointPurgeKind || r.u(8) != 17 {
		t.Fatal("direct purge changed kind or epoch")
	}
	if !bytes.Equal(readOpaqueBits(r, entityMaskBytes*8), body[1:]) || !r.padding() {
		t.Fatal("direct purge borrowed or changed an entity mask")
	}
	for _, kind := range []SelectedAccountKind{0x19, 0x20} {
		candidate := append([]byte(nil), body...)
		if kind == 0x19 {
			candidate = append(candidate, 0x80)
		}
		only, err := (checkpointRelease{}).add(kind, candidate, slot)
		if err != nil {
			t.Fatal(err)
		}
		_, err = only.response(17)
		if (err == nil) != (kind == 0x20) {
			t.Fatal("abandonment alone authorized direct checkpoint purge")
		}
	}
}
