package bap

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"strconv"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestBlackGardenAVSourceChoicePredicatesAreSeparateFromSequencePrerequisites(t *testing.T) {
	blob, err := os.ReadFile("testdata/black-garden-av-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Spans []struct {
			Tag   string
			Spans []struct {
				Offset int
				Hex    string
			}
		} `json:"source_config_spans"`
	}
	if err := json.Unmarshal(blob, &source); err != nil {
		t.Fatal(err)
	}
	var checked bool
	for _, config := range source.Spans {
		if config.Tag != "80d0bcfd" {
			continue
		}
		checked = true
		for _, span := range config.Spans {
			raw, err := hex.DecodeString(span.Hex)
			if err != nil {
				t.Fatal(err)
			}
			switch span.Offset {
			case 480: //808026b9 root404 +4c: counted prerequisite array.
				if len(raw) != 12 || binary.BigEndian.Uint32(raw) != 0 || raw[8] != 0 {
					t.Fatal("Garden music acquired a whole-sequence AND prerequisite or different mode", raw)
				}
			case 560: // Four independent value+predicate choice rows.
				for i, expected := range []struct{ value, predicate uint32 }{
					{0x4c66e1f7, 0x3700002a}, {0x419c2c76, 0x3a000022},
					{0xbed9fdf0, 0x3a000025}, {0xbed9fdf1, 0x3a000027},
				} {
					row := raw[i*12 : (i+1)*12]
					if binary.BigEndian.Uint32(row) != expected.value || binary.BigEndian.Uint32(row[4:]) != blackGardenNarrative ||
						binary.BigEndian.Uint32(row[8:]) != expected.predicate {
						t.Fatal("allowed choice lost its own source predicate", i, row)
					}
				}
			}
		}
	}
	if !checked {
		t.Fatal("missing independently extracted Garden music config")
	}
	commands, handled := blackGardenAudioCommands(game.Command{Type: "encounter.activate", Objective: "music/garden"})
	if !handled || len(commands) != 3 {
		t.Fatal("missing exclusive Garden policy")
	}
	state := commands[2].State.(SequenceSensorState)
	if len(state.Arguments) != 1 || state.Arguments[0] != 15 {
		t.Fatal("policy excludes one of the four independently gated choices", state)
	}
}

func TestBlackGardenAVLowerMusicUsesDistinctSourceTrimsAndMedia(t *testing.T) {
	blob, err := os.ReadFile("testdata/black-garden-av-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Branches []struct {
			Controller string
			Bit        int `json:"allowed_mask_bit"`
			Tracks     []struct {
				Fields []struct{ Name, Value string } `json:"clip_fields"`
			}
			Media []string `json:"media_ids"`
		} `json:"music_branch_media"`
	}
	if err := json.Unmarshal(blob, &source); err != nil {
		t.Fatal(err)
	}
	bits := map[int]bool{}
	for _, branch := range source.Branches {
		if branch.Controller != "e44359c7:5:4" {
			continue
		}
		bits[branch.Bit] = true
		containsFirstBossSupport := false
		for _, track := range branch.Tracks {
			begin, end := float64(0), float64(0)
			for _, field := range track.Fields {
				value, err := strconv.ParseFloat(field.Value, 64)
				if err != nil {
					t.Fatal(err)
				}
				switch field.Name {
				case "fBeginTrimOffset":
					begin = value
				case "fEndTrimOffset":
					end = value
				case "fSrcDuration":
					end += value
					if branch.Bit == 1 && end > 132500.001 {
						t.Fatal("bit1 unexpectedly reaches first-boss reference support148..213s", end)
					}
					containsFirstBossSupport = containsFirstBossSupport || begin <= 148189.751 && end >= 213762.902
				}
			}
		}
		if branch.Bit == 2 && !containsFirstBossSupport {
			t.Fatal("bit2 lost the independently observed first-boss clip window")
		}
		if branch.Bit == 4 && (len(branch.Media) != 2 || branch.Media[0] != "01ec359d" || branch.Media[1] != "0ba4d3f9") ||
			branch.Bit == 8 && (len(branch.Media) != 2 || branch.Media[0] != "05e53f68" || branch.Media[1] != "30997d4e") {
			t.Fatal("later boss choices lost their independently identified distinct source media", branch)
		}
	}
	if len(bits) != 5 {
		t.Fatal("lost authored1/2/4/8/16 lower choices", bits)
	}
}

func TestBlackGardenAVSpireBindingUsesOwnSourceVolume(t *testing.T) {
	blob, err := os.ReadFile("testdata/black-garden-av-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Triggers []struct {
			Key, Name string
			Index     int
			Self      string `json:"self_reference_hex"`
			Volume    string `json:"volume_reference_hex"`
		} `json:"source_triggers"`
	}
	if err := json.Unmarshal(blob, &source); err != nil {
		t.Fatal(err)
	}
	for _, trigger := range source.Triggers {
		if trigger.Key != "369a44dd" || trigger.Index != 95 {
			continue
		}
		if trigger.Name != "pt_center" || trigger.Self != "369a44dd1d00005f" || trigger.Volume != "369a44dd3a0000a0" {
			t.Fatal("spire binding borrowed an unrelated source controller/volume", trigger)
		}
		scenes, err := blackGardenSpec().resolve()
		if err != nil {
			t.Fatal(err)
		}
		binding, exists := scenes[104].bindings[StorySensorKey{blackGardenLower, 29, 95}]
		if !exists || binding.ID != "narrative-spire" || binding.ReportRole != 0 {
			t.Fatal("source-owned Lower trigger lacks its primary adapter", binding)
		}
		return
	}
	t.Fatal("missing source Lower95")
}
