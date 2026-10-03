package bap

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func TestDevilsLairSepiksHolderNativeEncoding(t *testing.T) {
	auth, sense := "8080065c", "8080048a"
	def := SensorInitialDefinition{Variant: 24, AuthSchema: &auth, SenseSchema: &sense}
	ref := StorySensorKey{Key: 0xfc0e45a3, Variant: 33, Index: 124}
	for _, tc := range []struct {
		name string
		ref  *StorySensorKey
		hex  string
	}{
		{"native1069-attached", &ref, "d00000001f81c8b468a01f00"},
		{"native1125-detached", nil, "d0000000102393b8a01fffc0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, bits, err := encodeDevilsLairSepiksHolder(def, true, tc.ref)
			want, _ := hex.DecodeString(tc.hex)
			if err != nil || bits != 92 || !bytes.Equal(got, want) {
				t.Fatalf("got %x/%d err=%v want %x", got, bits, err, want)
			}
			delta, n, err := encodeDevilsLairSepiksHolder(def, false, tc.ref)
			want[0] &^= 0x80
			if err != nil || n != bits || !bytes.Equal(delta, want) {
				t.Fatal("delta changed fields beyond reset", err)
			}
		})
	}
	bad := StorySensorKey{Variant: -1, Index: 2}
	if _, _, err := encodeDevilsLairSepiksHolder(def, false, &bad); err == nil {
		t.Fatal("invalid ref accepted")
	}
	def.AuthSchema = &sense
	if _, _, err := encodeDevilsLairSepiksHolder(def, false, nil); err == nil {
		t.Fatal("wrong schema accepted")
	}
}

func TestDevilsLairSepiksInitialRosterAndRetainedState(t *testing.T) {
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

func TestDevilsLairSepiksEffectsAreBoundedAuthority(t *testing.T) {
	for _, stage := range []string{"guards", "boss"} {
		t.Run(stage, func(t *testing.T) {
			body, err := devilsLairSepiksEncounterEffect(stage)
			if err != nil {
				t.Fatal(err)
			}
			records, err := readInitialSensorRecords(body)
			if err != nil {
				t.Fatal(err)
			}
			wantCount := 8
			if stage == "boss" {
				wantCount = 2
			}
			if len(records) != wantCount {
				t.Fatal("effect scope", len(records))
			}
			for key, record := range records {
				r := newBubbleReader(record.Data)
				reset, auth := r.bit(), r.bit()
				fullAuthority := key == (StorySensorKey{0x3c3ec728, 4, 26}) || key == (StorySensorKey{0xfe8501fa, 33, 38})
				if reset != fullAuthority || !auth || (key.Variant != 33 && bitAt(record.Data, record.Bits-1) != 0) {
					t.Fatal("effect resets or carries senses", key)
				}
				if key == (StorySensorKey{0x3c3ec728, 4, 26}) {
					if stage != "guards" || record.Bits != 414 || r.u(32) != 0x80000001 || !r.bit() || readMSBUintBits(record.Data, 317, 32) != 0x80000001 || readMSBUintBits(record.Data, 381, 32) != 0x3f800000 {
						t.Fatal("hangar door candidate", stage, record)
					}
					continue
				}
				if key.Key != 0xfe8501fa {
					t.Fatal("foreign registry", key)
				}
				switch key.Variant {
				case 33:
					if stage != "guards" || key.Index != 38 || record.Bits != 96 || r.u(4) != 1 || !r.bit() || r.u(32) != 0x8080091d || r.u(2) != 1 {
						t.Fatal("actor filter layout", key)
					}
					ref := StorySensorKey{Key: uint32(r.u(32)), Variant: int(r.u(7)) - 1, Index: int(r.u(16)) - 32768}
					if ref != (StorySensorKey{Key: 0xfe8501fa, Variant: 2, Index: 4}) {
						t.Fatal("wrong boss actor filter", ref)
					}

				case 24:
					if key.Index != 33 || r.bit() || r.u(32) != 0x80000000 {
						t.Fatal("holder numeric fields", key)
					}
					ref := StorySensorKey{Key: uint32(r.u(32)), Variant: int(r.u(7)) - 1, Index: int(r.u(16)) - 32768}
					want := StorySensorKey{Key: 0xfe8501fa, Variant: 33, Index: 38}
					if stage == "boss" {
						want = StorySensorKey{Key: 0x811c9dc5, Variant: -1, Index: -1}
					}
					if ref != want {
						t.Fatal("holder target", ref)
					}
				case 2:
					if stage != "guards" || key.Index != 4 || !r.bit() || r.u(31) != 1 || r.u(2) != 1 || r.u(3) != 1 || !r.bit() {
						t.Fatal("fixed boss activation", key)
					}
				case 1:
					if !r.bit() {
						t.Fatal("missing AI ref")
					}
					r.u(32)
					r.u(7)
					r.u(16)
					if r.u(2) != 0 || !r.bit() {
						t.Fatal("member demand missing")
					}
					n := int(r.u(4))
					want := 1
					if stage == "guards" {
						if key.Index < 16 || key.Index > 19 {
							t.Fatal("unintended guards", key)
						}
						want = 2
						if key.Index < 18 {
							want = 3
						}
					} else if key.Index != 3 {
						t.Fatal("wrong boss squad", key)
					}
					if n != want {
						t.Fatal("arity", key, n, want)
					}
					wantDemand := 1
					if stage == "boss" {
						wantDemand = 0 // fixed actor4 supplies the boss
					}
					for range n {
						if int(r.u(16))-32768 != wantDemand {
							t.Fatal("unexpected dynamic member demand", key)
						}
					}
					if r.bit() || !r.bit() || r.u(31) != 1 {
						t.Fatal("field5", key)
					}
					if r.u(6) != 0 {
						t.Fatal("unexpected fields6..11", key)
					}
					if stage == "boss" {
						if !r.bit() || r.u(6) != 4 || !r.bit() || r.u(5) != 7 {
							t.Fatal("boss routing is not authored candidate3/6", key)
						}
					} else if r.u(2) != 0 {
						t.Fatal("ambiguous guard routing must remain omitted", key)
					}
					if r.bit() || r.u(2) != 1 || r.u(3) != 1 || r.bit() || r.bit() || r.err != nil || r.Position != record.Bits {
						t.Fatal("unexpected squad tail", key)
					}
				default:
					t.Fatal("unexpected effect sensor", key)
				}
			}
		})
	}
	if _, err := devilsLairSepiksEncounterEffect("complete"); err == nil {
		t.Fatal("invented completion accepted")
	}
}
