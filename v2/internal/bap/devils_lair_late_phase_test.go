package bap

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
)

func TestDevilsLairLatePhasePreservesNativeControllerTail(t *testing.T) {
	t.Parallel()
	baseline, err := devilsLairWalkerController()
	if err != nil {
		t.Fatal(err)
	}
	// Applying the captured phase tuple reproduces every meaningful bit except
	// intentional reset=false. This verifies the common active-state prefix.
	rebuilt, err := rewriteDevilsLairPhaseController(baseline, 4, 0x45bc13aa, 2)
	if err != nil {
		t.Fatal(err)
	}
	want := append([]byte(nil), baseline.Data...)
	want[0] &^= 0x80
	if rebuilt.Bits != 341 || !bytes.Equal(want, rebuilt.Data) {
		t.Fatal("native Walker controller mismatch")
	}
	for _, tc := range []struct {
		command string
		index   uint64
		hash    uint64
	}{
		{"objective.activate/devils_lair_reach_lair", 5, 0x45bc13ab},
		{"objective.activate/devils_lair_sepiks_guards", 5, 0x45bc13ab},
		{"objective.activate/devils_lair_sepiks", 6, 0x45bc13a8},
	} {
		body, ok, err := devilsLairLatePhaseController(tc.command)
		if !ok || err != nil {
			t.Fatal(tc.command, ok, err)
		}
		parsed, err := parseSensorInitializationRecords(body)
		if err != nil || len(parsed.Records) != 1 {
			t.Fatal("scope", err)
		}
		r := parsed.Records[0]
		if r.Key != (StorySensorKey{0x4786c0e0, 16, 3}) || r.Bits != 341 || readMSBUintBits(r.Data, 10, 32) != tc.index+0x80000000 || readMSBUintBits(r.Data, 42, 32) != tc.hash || readMSBUintBits(r.Data, 74, 32) != 0x80000015 {
			t.Fatal("late phase tuple", tc.command)
		}
		for bit := 106; bit < 341; bit++ {
			if bitAt(r.Data, bit) != bitAt(baseline.Data, bit) {
				t.Fatal("opaque tail changed", bit)
			}
		}
	}
	for _, command := range []string{"objective.complete/devils_lair_sepiks", "objective.retire/devils_lair_approach", "encounter.activate/devils_lair_sepiks", "unknown"} {
		if body, ok, err := devilsLairLatePhaseController(command); len(body) != 0 || ok || err != nil {
			t.Fatal("invented phase transition", command)
		}
	}
}

func TestDevilsLairLatePhaseRejectsInvalidAuthority(t *testing.T) {
	t.Parallel()
	baseline, err := devilsLairWalkerController()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		index  int32
		hash   uint32
		bubble int32
	}{
		{-1, 0x45bc13ab, 21}, {8, 0x45bc13ab, 21}, {5, EmptyDefinitionHash, 21}, {5, 0x45bc13ab, -1}, {5, 0x45bc13ab, 65},
	} {
		if _, err := rewriteDevilsLairPhaseController(baseline, tc.index, tc.hash, tc.bubble); err == nil {
			t.Fatal("invalid phase accepted", tc)
		}
	}
	baseline.Bits--
	if _, err := rewriteDevilsLairPhaseController(baseline, 5, 0x45bc13ab, 21); err == nil {
		t.Fatal("truncation accepted")
	}
}

func TestDevilsLairLatePhaseMatchesAuthoredPlacement(t *testing.T) {
	t.Parallel()
	var receipt struct {
		Objects []struct {
			Tag        string `json:"tag"`
			Placements []struct {
				Bubble int32    `json:"map_bubble"`
				Hash   string   `json:"phase_hash"`
				Names  []string `json:"phase_names"`
			} `json:"placements"`
		} `json:"objects"`
	}
	data, err := os.ReadFile("../../../progress_logs/devils-lair-20260918-evidence/late-controller-placements.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &receipt); err != nil {
		t.Fatal(err)
	}
	scene, err := devilsLairSepiksSceneDefinition()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, object := range receipt.Objects {
		if object.Tag != "80cb930d" {
			continue
		}
		for _, placement := range object.Placements {
			for _, name := range placement.Names {
				want := map[string]string{"phase05": "45bc13ab", "phase06": "45bc13a8"}[name]
				if want == "" || placement.Hash != want || placement.Bubble != scene.MapBubble {
					t.Fatal("late phase placement mismatch", name)
				}
				seen[name] = true
			}
		}
	}
	if len(seen) != 2 {
		t.Fatal("missing package placements", seen)
	}
}
