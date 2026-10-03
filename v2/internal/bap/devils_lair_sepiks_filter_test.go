package bap

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func TestSepiksActorFilterNativeGuardian1069(t *testing.T) {
	auth := "80800750"
	def := SensorInitialDefinition{Variant: 33, AuthSchema: &auth}
	actor := StorySensorKey{Key: 0xfc0e45a3, Variant: 2, Index: 95}
	// Raw authoritative record from reassembled-through-first-weapon.jsonl,
	// frame1069, fc0e45a3:33:124; includes reset and authority, no sensed schema.
	want, _ := hex.DecodeString("c70100123afe0722d183805f")
	got, bits, err := encodeDevilsLairSepiksActorFilter(def, true, actor)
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
	got, bits, err = encodeDevilsLairSepiksActorFilter(def, false, actor)
	if err != nil || bits != 96 || !bytes.Equal(got, want) {
		t.Fatal("complete filter update lost reset or retained actor", err)
	}
}

func TestSepiksActorFilterRejectsUnsupportedReferences(t *testing.T) {
	auth, sense := "80800750", "8080048a"
	def := SensorInitialDefinition{Variant: 33, AuthSchema: &auth}
	for _, ref := range []StorySensorKey{{Key: 1, Variant: 1, Index: 4}, {Key: 1, Variant: 2, Index: -1}, {Key: 1, Variant: 2, Index: 32768}, {Key: 0x811c9dc5, Variant: 2, Index: 4}} {
		if _, _, err := encodeDevilsLairSepiksActorFilter(def, false, ref); err == nil {
			t.Fatal("invalid actor accepted", ref)
		}
	}
	def.SenseSchema = &sense
	if _, _, err := encodeDevilsLairSepiksActorFilter(def, false, StorySensorKey{Key: 1, Variant: 2, Index: 4}); err == nil {
		t.Fatal("sensed filter accepted")
	}
}
