package bap

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func TestSepiksActorFilterNativeGuardian1069(t *testing.T) {
	t.Parallel()
	actor := StorySensorKey{Key: 0xfc0e45a3, Variant: 2, Index: 95}
	// Raw authoritative record from reassembled-through-first-weapon.jsonl,
	// frame1069, fc0e45a3:33:124; includes reset and authority, no sensed schema.
	want, _ := hex.DecodeString("c70100123afe0722d183805f")
	state := ObjectFilterState{Predicates: []ObjectFilterPredicate{ActorFilterPredicate{Actor: SensorReference{actor.Key, int8(actor.Variant), int16(actor.Index)}}}}
	record, err := missionCommandRecord(state, true)
	got, bits := record.Data, record.Bits
	if err != nil || bits != 96 || !bytes.Equal(got, want) {
		t.Fatalf("native filter got%x/%d err%v want%x", got, bits, err, want)
	}
	r := newBubbleReader(want)
	reset, present := r.bit(), r.bit()
	if !reset || !present || r.u(4) != 1 || !r.bit() || r.u(32) != 0x8080091d || r.u(2) != 1 {
		t.Fatal("native filter prefix")
	}
	ref := StorySensorKey{Key: uint32(r.u(32)), Variant: int(r.u(7)) - 1, Index: int(r.u(16)) - 32768}
	if ref != actor {
		t.Fatal("native actor reference", ref)
	}
	// A later complete filter publication keeps initialization enabled while
	// retaining the exact actor selection.
	record, err = missionCommandRecord(state, false)
	got, bits = record.Data, record.Bits
	if err != nil || bits != 96 || !bytes.Equal(got, want) {
		t.Fatal("complete filter update lost reset or retained actor", err)
	}
}
