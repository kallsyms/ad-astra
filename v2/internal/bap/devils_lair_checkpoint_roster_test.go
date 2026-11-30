package bap

import (
	"bytes"
	"testing"
)

func TestDevilsCheckpointCompleteRosterAndOwnedSupplement(t *testing.T) {
	t.Parallel()
	globals, err := devilsCheckpointGlobals()
	if err != nil {
		t.Fatal(err)
	}
	if len(globals) != 88 {
		t.Fatal("neutral globals", len(globals))
	}
	for _, tc := range []struct {
		scene, state  string
		locals, total int
	}{{"refinery", "aa58dac2", 73, 179}, {"blast", "e54193d4", 25, 131}, {"lair", "9c04bad4", 35, 141}} {
		t.Run(tc.scene, func(t *testing.T) {
			phase := map[string]string{"refinery": "barrier", "blast": "walker", "lair": "sepiks"}[tc.scene]
			definition, err := missionCheckpointDefinition("devils-lair", tc.scene, phase)
			if err != nil {
				t.Fatal(err)
			}
			c := checkpointSession{definition: definition, generate: func(scene string, _ byte) ([]byte, error) { return devilsCheckpointCompleteScene(scene) }}
			body, err := c.ownedGenerator(tc.scene, 7)
			if err != nil {
				t.Fatal(err)
			}
			p, err := parseSensorInitializationRecords(body)
			if err != nil {
				t.Fatal(err)
			}
			if p.HeaderBits != 42 || len(p.Records) != tc.total-18 {
				t.Fatalf("header/records %d/%d", p.HeaderBits, len(p.Records))
			}
			scene, err := packageScene("devils-lair", tc.state)
			if err != nil {
				t.Fatal(err)
			}
			wanted := map[StorySensorKey]bool{}
			localCount := 0
			for key := range globals {
				wanted[key] = true
			}
			for _, def := range scene.Sensors {
				if !def.Global {
					key, _ := def.sensorKey()
					wanted[key] = true
					localCount++
				}
			}
			if localCount != tc.locals {
				t.Fatal("authored locals", localCount)
			}
			seen := map[StorySensorKey]bool{}
			for _, r := range p.Records {
				if seen[r.Key] || !wanted[r.Key] || checkpointReservedSensor(r.Key, 0x4786c0e0) {
					t.Fatal("duplicate, foreign or captured player", r.Key)
				}
				seen[r.Key] = true
				if r.Data[0]&0x80 == 0 {
					t.Fatal("noninitial record", r.Key)
				}
				if native, ok := globals[r.Key]; ok && r.Key.Key != 0x4786c0e0 && r.Key.Variant != 33 {
					if native.Bits != r.Bits || !bytes.Equal(native.Data, r.Data) {
						t.Fatal("changed neutral native global", r.Key)
					}
				}
			}
			for key := range wanted {
				if !seen[key] {
					t.Fatal("missing authored record", key)
				}
			}
			const player = 0x20000000abcdef01
			supplements, err := checkpointPlayerRecords(checkpointTestAdmission(), player, missionStats{Kills: 17, Primary: 11, Precision: 3, Deaths: 2}, nil)
			if err != nil {
				t.Fatal(err)
			}
			full, err := checkpointAppendPlayers(checkpointTestAdmission(), body, supplements)
			if err != nil {
				t.Fatal(err)
			}
			final, err := readInitialSensorRecords(full)
			if err != nil {
				t.Fatal(err)
			}
			if len(final) != tc.total {
				t.Fatal("complete count", len(final))
			}
			for _, r := range supplements {
				got := final[r.Key]
				if got.Bits != r.Bits || !bytes.Equal(got.Data, r.Data) {
					t.Fatal("owned supplement changed", r.Key)
				}
			}
			if _, err = checkpointOwnedScene(full, 0x4786c0e0); err == nil {
				t.Fatal("captured/previous player supplement allowed back as scene")
			}
			before := append([]byte(nil), body...)
			body[0] ^= 0xff
			fresh, err := c.ownedGenerator(tc.scene, 7)
			if err != nil || !bytes.Equal(fresh, before) {
				t.Fatal("mutable cached baseline", err)
			}
		})
	}
}

func TestDevilsCheckpointCompleteRosterPreservesLairFilterAndRetiresFullObjective(t *testing.T) {
	t.Parallel()
	body, err := devilsCheckpointCompleteScene("lair")
	if err != nil {
		t.Fatal(err)
	}
	got, err := readInitialSensorRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	local, err := devilsSepiksScene()
	if err != nil {
		t.Fatal(err)
	}
	want, err := readInitialSensorRecords(local)
	if err != nil {
		t.Fatal(err)
	}
	// The checkpoint restores the candidate open door rather than its preload
	// constructor; every other generated local resource stays unchanged.
	nativeDoor, err := readInitialSensorRecords(nativeInitialFrameForReplacement(t, 58520, 85))
	if err != nil {
		t.Fatal(err)
	}
	want[StorySensorKey{0x3c3ec728, 4, 26}] = nativeDoor[StorySensorKey{0x85639451, 4, 0}]
	for key, r := range want {
		v := got[key]
		if v.Bits != r.Bits || !bytes.Equal(v.Data, r.Data) {
			t.Fatal("generated Lair state changed", key)
		}
	}
	objective := got[StorySensorKey{0x3c3ec728, 32, 34}]
	if objective.Bits != 3160 || objective.Data[0]&0x80 == 0 {
		t.Fatal("sparse retirement replaced complete objective initialization")
	}
}

func TestDevilsCheckpointCompleteRosterRejectsForeignAndMissingLocal(t *testing.T) {
	t.Parallel()
	body, err := devilsBlastScene()
	if err != nil {
		t.Fatal(err)
	}
	p, err := parseSensorInitializationRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	// A roster from another map cannot be passed off as the current checkpoint.
	if _, err = devilsCheckpointCompleteRoster("9c04bad4", body); err == nil {
		t.Fatal("foreign scene allowed")
	}
	removed := StorySensorKey{0x634863c2, 3, 0}
	var w SchemaBitWriter
	copySchemaBits(&w, body, 0, p.HeaderBits)
	for _, r := range p.Records {
		if r.Key == removed {
			continue
		}
		w.WriteBit(true)
		w.WriteUint(uint64(r.Key.Key), 32)
		w.WriteUint(uint64(r.Key.Variant+1), 7)
		w.WriteUint(uint64(r.Key.Index+32768), 16)
		w.WriteUint(uint64(r.Bits), 32)
		writeOpaqueBits(&w, r.Data, r.Bits)
	}
	w.WriteBit(false)
	if _, err = devilsCheckpointCompleteRoster("e54193d4", w.Bytes()); err == nil {
		t.Fatal("missing local allowed")
	}
	player, err := checkpointPlayerRecords(checkpointTestAdmission(), 0x20000000abcdef01, missionStats{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	full, err := checkpointAppendPlayers(checkpointTestAdmission(), body, player)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = devilsCheckpointCompleteRoster("e54193d4", full); err == nil {
		t.Fatal("source captured player silently accepted")
	}
}
