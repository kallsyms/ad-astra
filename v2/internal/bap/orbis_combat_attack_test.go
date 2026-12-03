package bap

import (
	"compress/gzip"
	"encoding/hex"
	"encoding/json"
	"io"
	"math/bits"
	"os"
	"reflect"
	"testing"
)

func TestOrbisCombatAttackTagsUseInstalledDictionary(t *testing.T) {
	file, err := os.Open("../../../progress_logs/ps4-port/roi-raid-aksis-projectile-source-v3.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	compressed, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer compressed.Close()
	var contract struct {
		Version    int `json:"version"`
		Dictionary struct {
			Hashes []string `json:"hashes"`
			Flags  int      `json:"flags"`
			Ranges []struct {
				First uint8 `json:"first"`
				Count uint8 `json:"count"`
			} `json:"ranges"`
			Bits    int `json:"storage_bits"`
			Padding int `json:"padding_bits"`
		} `json:"attack_dictionary"`
	}
	if err := json.NewDecoder(io.LimitReader(compressed, 2<<20)).Decode(&contract); err != nil {
		t.Fatal(err)
	}
	dictionary := contract.Dictionary
	if contract.Version != 3 || len(dictionary.Hashes) != 225 || dictionary.Flags != 14 ||
		dictionary.Bits != 56 || dictionary.Padding != 0 || len(dictionary.Ranges) != len(orbisCombatAttackRanges) {
		t.Fatal("native dictionary shape changed")
	}
	end, used := dictionary.Flags, dictionary.Flags
	for index, source := range dictionary.Ranges {
		if int(source.First) != end || orbisCombatAttackRanges[index] != (combatTagRange{source.First, source.Count}) {
			t.Fatal("compact range no longer matches independent installed source", index)
		}
		end += int(source.Count)
		used += bits.Len8(source.Count)
	}
	if end != len(dictionary.Hashes) || used != 56 {
		t.Fatal("native classification is incomplete")
	}
	if dictionary.Hashes[3] != "b79bb03c" || dictionary.Hashes[94] != "02bb5344" || dictionary.Hashes[206] != "bcc56192" {
		t.Fatal("source cannon label indices changed")
	}
}

func TestOrbisCombatAttackTagsDecodeActualNativeReports(t *testing.T) {
	raw, err := os.ReadFile("testdata/roi-native-combat-incidents.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Incidents []struct {
			Frame   int      `json:"frame"`
			Events  []uint16 `json:"native_events"`
			Payload string   `json:"payload_hex"`
		} `json:"incidents"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil || len(fixture.Incidents) != 2 {
		t.Fatal("missing native reports", err)
	}
	want := map[int][]uint8{1649: {3, 149, 182, 183, 206, 217}, 1838: {9, 149, 182, 183}}
	for _, captured := range fixture.Incidents {
		payload, err := hex.DecodeString(captured.Payload)
		if err != nil {
			t.Fatal(err)
		}
		outer, err := (StoryIncident{Events: captured.Events, Payload: payload}).Marshal()
		if err != nil {
			t.Fatal(err)
		}
		canonical, err := fromOrbisIncident.translate(outer)
		if err != nil {
			t.Fatal(err)
		}
		incident, err := DecodeStoryIncident(canonical)
		if err != nil {
			t.Fatal(err)
		}
		report, err := DecodeCombatIncident(incident)
		if err != nil {
			t.Fatal(err)
		}
		tags, err := DecodeOrbisCombatAttackTags(report.Context.AppliedHitTags)
		if err != nil {
			t.Fatal(err)
		}
		var indices []uint8
		for index := range 256 {
			if tags.Contains(uint8(index)) {
				indices = append(indices, uint8(index))
			}
		}
		if !reflect.DeepEqual(indices, want[captured.Frame]) {
			t.Fatalf("frame %d classification changed: %v", captured.Frame, indices)
		}
		// The Golden Gun-associated report shares two cannon source labels.
		// Neither those labels nor a decoded type byte prove a held cannon.
		if tags.Contains(94) {
			t.Fatal("native non-cannon fixture acquired the cannon source's full label set")
		}
	}
}

func TestOrbisCombatAttackTagsRejectMalformedSelectorsAndKeepFinalBit(t *testing.T) {
	for index, group := range orbisCombatAttackRanges {
		width := bits.Len8(group.count)
		if int(group.count) == 1<<width-1 {
			continue
		}
		var compact [7]byte
		offset := 14
		for prior := 0; prior < index; prior++ {
			offset += bits.Len8(orbisCombatAttackRanges[prior].count)
		}
		writeMSBUintBits(compact[:], offset, width, uint64(group.count)+1)
		if _, err := DecodeOrbisCombatAttackTags(compact); err == nil {
			t.Fatalf("range %d accepted an out-of-range selector", index)
		}
	}
	tags, err := DecodeOrbisCombatAttackTags([7]byte{0, 0, 0, 0, 0, 0, 1})
	if err != nil || !tags.Contains(222) {
		t.Fatal("the last native bit was treated as PS3 padding", err)
	}
	if _, err := DecodeOrbisCombatAttackTags([7]byte{}); err != nil {
		t.Fatal("empty native set is valid", err)
	}
}
