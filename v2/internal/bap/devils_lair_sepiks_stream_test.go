package bap

import (
	"bytes"
	"testing"
)

func TestDevilsLairSepiksInitialStartsNativeStream(t *testing.T) {
	t.Parallel()
	native, err := devilsBlastScene()
	if err != nil {
		t.Fatal(err)
	}
	initial, err := devilsSepiksScene()
	if err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string][]byte{"generated Blast": native, "generated Lair": initial} {
		parsed, err := parseSensorInitializationRecords(body)
		if err != nil || parsed.HeaderBits != 42 {
			t.Fatalf("%s header: %+v, %v", name, parsed, err)
		}
		r := newBubbleReader(body)
		r.u(8)
		if r.bit() {
			t.Fatal(name, "unexpected inline ownership")
		}
		r.u(32)
		if !r.bit() || r.err != nil || r.Position != 42 {
			t.Fatal(name, "does not open native stream gate at bit41")
		}
	}
	// The change starts the stream; it must not alter any constructor payload,
	// order, or ownership. In particular, it does not force arrival or spawn.
	parsed, err := parseSensorInitializationRecords(initial)
	if err != nil || len(parsed.Records) != 44 {
		t.Fatal("Lair roster", len(parsed.Records), err)
	}
	global, err := devilsLairSepiksGlobalInitial()
	if err != nil {
		t.Fatal(err)
	}
	local, err := generatedDevilsLairSepiksInitial(nil)
	if err != nil {
		t.Fatal(err)
	}
	i := 0
	for _, body := range [][]byte{global, local} {
		part, err := parseSensorInitializationRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range part.Records {
			got := parsed.Records[i]
			if got.Key != want.Key || got.Bits != want.Bits || !bytes.Equal(got.Data, want.Data) {
				t.Fatal("constructor changed", i, got.Key, want.Key)
			}
			i++
		}
	}
	// Exercise the same pending-scene delivery used after private admission.
	b := towerBubbleState{sensorEpoch: 7, sensorSequence: 100, purgeReceived: true, pendingScene: initial}
	rows := b.readySceneResponses([8]byte{})
	if len(rows) != 1 || b.pendingScene != nil {
		t.Fatal("pending-scene delivery", len(rows))
	}
	r := newBubbleReader(rows[0].Body)
	if r.u(8) != 7 || r.bit() || r.u(32) != 101 || !r.bit() || r.err != nil || r.Position != 42 {
		t.Fatal("live epoch/clock delivery lost stream start")
	}
	after, err := parseSensorInitializationRecords(rows[0].Body)
	if err != nil || len(after.Records) != len(parsed.Records) {
		t.Fatal("delivery roster", err)
	}
	for i, want := range parsed.Records {
		got := after.Records[i]
		if got.Key != want.Key || got.Bits != want.Bits || !bytes.Equal(got.Data, want.Data) {
			t.Fatal("delivery changed constructor", i)
		}
	}
}
