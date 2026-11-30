package bap

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func TestDevilsLairSepiksHolderNativeEncoding(t *testing.T) {
	t.Parallel()
	ref := SensorReference{Registry: 0xfc0e45a3, Family: 33, Index: 124}
	for _, tc := range []struct {
		name string
		ref  *SensorReference
		hex  string
	}{
		{"native1069-attached", &ref, "d00000001f81c8b468a01f00"},
		{"native1125-detached", nil, "d0000000102393b8a01fffc0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := HolderSensorState{Filter: nullSensorReference()}
			if tc.ref != nil {
				state.Filter = *tc.ref
			}
			record, err := state.record(true)
			got, bits := record.Data, record.Bits
			want, _ := hex.DecodeString(tc.hex)
			if err != nil || bits != 92 || !bytes.Equal(got, want) {
				t.Fatalf("got %x/%d err=%v want %x", got, bits, err, want)
			}
			record, err = state.record(false)
			delta, n := record.Data, record.Bits
			want[0] &^= 0x80
			if err != nil || n != bits || !bytes.Equal(delta, want) {
				t.Fatal("delta changed fields beyond reset", err)
			}
		})
	}

}

func TestDevilsLairSepiksInitialRosterAndRetainedState(t *testing.T) {
	t.Parallel()
	body, err := generatedDevilsLairSepiksInitial(nil)
	if err != nil {
		t.Fatal(err)
	}
	records, err := readInitialSensorRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 35 {
		t.Fatalf("local roster: %d", len(records))
	}
	scene, err := devilsLairSepiksSceneDefinition()
	if err != nil {
		t.Fatal(err)
	}
	squads, objectives, triggers := 0, 0, 0
	for _, def := range scene.Sensors {
		key, _ := def.sensorKey()
		record, ok := records[key]
		if def.Global {
			if ok {
				t.Fatal("global reset in local init", key)
			}
			continue
		}
		if !ok {
			t.Fatal("missing local", key)
		}
		r := newBubbleReader(record.Data)
		if !r.bit() {
			t.Fatal("initial constructor omitted", key)
		}
		present := r.bit()
		if def.Key == devilsLairSepiksRegistry && def.Variant == 1 {
			squads++
			if !present || !r.bit() {
				t.Fatal("missing AI binding", key)
			}
			ref := StorySensorKey{Key: uint32(r.u(32)), Variant: int(r.u(7)) - 1, Index: int(r.u(16)) - 32768}
			want := StorySensorKey{Key: 0xfe8501fa, Variant: 3, Index: 1}
			if def.Index == 7 {
				want.Index = 2
			}
			if ref != want {
				t.Fatal("wrong inferred binding", key, ref)
			}
			if r.u(2) != 0 || r.bit() {
				t.Fatal("initial demanded population", key)
			}
		} else if def.Key == devilsLairSepiksRegistry && def.Variant == 3 {
			objectives++
			if !present {
				t.Fatal("AI vector missing")
			}
		} else if def.Key == devilsLairSepiksRegistry && def.Variant == 29 {
			triggers++
			if !present || !r.bit() {
				t.Fatal("arena trigger not enabled")
			}
		} else if present {
			t.Fatal("unsupported initial annotation", key)
		}
		if def.SenseSchema != nil && bitAt(record.Data, record.Bits-1) != 0 {
			t.Fatal("sensed state supplied", key)
		}
	}
	if squads != 17 || objectives != 2 || triggers != 1 {
		t.Fatal("binding roster", squads, objectives, triggers)
	}
	key := StorySensorKey{Key: 0xfe8501fa, Variant: 2, Index: 4}
	retained := initialSensorRecord{Data: []byte{0}, Bits: 3}
	got, err := generatedDevilsLairSepiksInitial(map[StorySensorKey]initialSensorRecord{key: retained})
	if err != nil {
		t.Fatal(err)
	}
	kept, err := readInitialSensorRecords(got)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(kept[key].Data, retained.Data) || kept[key].Bits != retained.Bits {
		t.Fatal("retained actor reset")
	}
	if _, err := generatedDevilsLairSepiksInitial(map[StorySensorKey]initialSensorRecord{{Key: 1}: retained}); err == nil {
		t.Fatal("foreign retained key accepted")
	}
	global, err := devilsLairSepiksGlobalInitial()
	if err != nil {
		t.Fatal(err)
	}
	globals, err := readInitialSensorRecords(global)
	if err != nil || len(globals) != 9 {
		t.Fatal("global dependency", err)
	}
	if _, ok := globals[StorySensorKey{Key: 0xfe8501fa, Variant: 33, Index: 38}]; !ok {
		t.Fatal("wrong filter dependency")
	}
}
