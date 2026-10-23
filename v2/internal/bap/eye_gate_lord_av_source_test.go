package bap

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestEyeGateLordAVSourceVolumesAndDirectBankChoices(t *testing.T) {
	blob, err := os.ReadFile("testdata/eye-of-a-gate-lord-av-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Triggers []struct {
			Index     int
			SHA256    string
			SelfHex   string `json:"self_reference_hex"`
			VolumeHex string `json:"volume_reference_hex"`
		} `json:"source_triggers"`
		Banks map[string]struct {
			Joins []struct {
				Controller string
				Bit        uint32 `json:"allowed_mask_bit"`
				Paths      []struct {
					Node string `json:"audio_node_id"`
				}
				Evidence struct {
					Status string
				} `json:"source_bank_evidence"`
			} `json:"controller_choice_joins"`
		} `json:"music_banks"`
	}
	if err := json.Unmarshal(blob, &source); err != nil {
		t.Fatal(err)
	}
	scenes, err := eyeGateLordSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	if len(source.Triggers) != 4 {
		t.Fatal("source fixture lost four independently extracted triggers")
	}
	for _, row := range source.Triggers {
		self, err := hex.DecodeString(row.SelfHex)
		if err != nil || len(self) != 8 || binary.BigEndian.Uint32(self) != gateLordNarrative || self[4] != 29 || int(binary.BigEndian.Uint16(self[6:])) != row.Index || len(row.SHA256) != 64 {
			t.Fatal("source trigger identity differs from raw authored reference", row.Index, err)
		}
		volume, err := hex.DecodeString(row.VolumeHex)
		if err != nil || len(volume) != 8 || binary.BigEndian.Uint32(volume) != gateLordNarrative || volume[4] != 58 {
			t.Fatal("trigger borrowed a non-volume prerequisite", row.Index, err)
		}
		found := false
		for _, scene := range scenes {
			if _, exists := scene.bindings[StorySensorKey{gateLordNarrative, 29, row.Index}]; exists {
				found = true
			}
		}
		if !found {
			t.Fatal("authored narrative trigger lacks an adapter binding", row.Index)
		}
	}
	for _, expected := range []struct {
		Effect, Bank string
		Index        int
		Bit          uint32
		Silent       bool
	}{
		{"music/campus", "80fe1bac", 1, 2, false},
		{"music/ascent", "80fe1bae", 2, 2, true},
		{"music/boss", "80fe1bae", 2, 4, false},
	} {
		commands, handled := gateLordAudioCommands(game.Command{Type: "encounter.activate", Objective: expected.Effect}, nil)
		if !handled || len(commands) != 3 {
			t.Fatal("music policy omitted exclusive source owner", expected.Effect)
		}
		state := commands[2].State.(SequenceSensorState)
		if len(state.Arguments) != 1 || state.Arguments[0] != expected.Bit {
			t.Fatal("music policy differs from source choice", expected.Effect, state)
		}
		found := false
		for _, join := range source.Banks[expected.Bank].Joins {
			if join.Controller != fmt.Sprintf("3854b365:5:%d", expected.Index) || join.Bit != expected.Bit {
				continue
			}
			if join.Evidence.Status != "direct_descriptor_bank" || len(join.Paths) != 1 || (join.Paths[0].Node == "00000000") != expected.Silent {
				t.Fatal("choice lost its direct source bank or literal silent branch", expected.Effect, join)
			}
			found = true
		}
		if !found {
			t.Fatal("policy choice has no independent source bank join", expected.Effect)
		}
	}
}
