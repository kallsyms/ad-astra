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

func TestScourgeOfWinterAVTriggerBindingsUseIndependentRawReferences(t *testing.T) {
	blob, err := os.ReadFile("testdata/scourge-of-winter-av-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Ordinary int `json:"ordinary_node"`
		Heroic   int `json:"heroic_node"`
		Triggers []struct {
			Name, SHA256, Key string
			Sensor            string `json:"sensor_reference_raw"`
			Volume            string `json:"volume_reference_raw"`
		}
	}
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Ordinary != 188 || fixture.Heroic != 189 || scourgeOfWinterSelection.ActivityHash != 0xcaa57e4f {
		t.Fatal("ordinary source identity borrowed an alternate selection")
	}
	scenes, err := scourgeOfWinterSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	for _, proposed := range scourgePresentationTriggerSources {
		matched := false
		for _, source := range fixture.Triggers {
			if source.Name != proposed.Name {
				continue
			}
			matched = true
			sensor, err := hex.DecodeString(source.Sensor)
			if err != nil || len(sensor) != 8 || len(source.SHA256) != 64 || sensor[4] != 29 {
				t.Fatal("invalid independently extracted controller span", source)
			}
			key := StorySensorKey{binary.BigEndian.Uint32(sensor), int(sensor[4]), int(binary.BigEndian.Uint16(sensor[6:]))}
			if fmt.Sprintf("%08x:%d:%d", key.Key, key.Variant, key.Index) != source.Key {
				t.Fatal("raw controller identity differs from exported identity", source.Key)
			}
			volume, err := hex.DecodeString(source.Volume)
			if err != nil || len(volume) != 8 || binary.BigEndian.Uint32(volume) != key.Key || volume[4] != 58 {
				t.Fatal("trigger borrowed a different registry or non-volume reference", source)
			}
			for _, mapBubble := range proposed.Maps {
				binding, ok := scenes[mapBubble*8].bindings[key]
				if !ok || binding.ID != proposed.ID || binding.sourceRole() != 1 {
					t.Fatal("source-owned current/reporter binding missing", proposed.ID, mapBubble, key)
				}
			}
		}
		if !matched {
			t.Fatal("presentation trigger has no independent installed reference", proposed.Name)
		}
	}
}

func TestScourgeOfWinterAVMusicMasksHaveDirectOwnedBankPaths(t *testing.T) {
	blob, err := os.ReadFile("testdata/scourge-of-winter-av-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Banks map[string]struct {
			SHA   string `json:"bank_sha256"`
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
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	for _, source := range []struct {
		command, bank string
		index         int
		bit           uint32
		silent        bool
	}{
		{"music/dock-low", "80fe1896", 1, 2, false},
		{"music/dock-lower", "80fe1896", 1, 4, false},
		{"music/dock-ramp", "80fe1896", 1, 8, false},
		{"music/ketch-silent", "81656ce2", 2, 1, true},
		{"music/ketch-hall", "81656ce2", 2, 2, false},
		{"music/ketch-throne", "81656ce2", 2, 4, false},
	} {
		bank := fixture.Banks[source.bank]
		if len(bank.SHA) != 64 {
			t.Fatal("bank lacks exact source identity", source.bank)
		}
		matched := false
		for _, join := range bank.Joins {
			if join.Controller == fmt.Sprintf("9ed3bc2b:5:%d", source.index) && join.Bit == source.bit {
				matched = join.Evidence.Status == "direct_descriptor_bank" && len(join.Paths) == 1 &&
					(join.Paths[0].Node == "00000000") == source.silent
			}
		}
		if !matched {
			t.Fatal("source choice borrowed another bank or missing tree path", source.command)
		}
		commands, ok := scourgeAudioCommands(game.Command{Type: "encounter.activate", Objective: source.command}, nil)
		if !ok || len(commands) != 3 {
			t.Fatal("music owner handoff missing", source.command)
		}
		for index, command := range commands {
			state := command.State.(SequenceSensorState)
			if index < 2 {
				if state.Marker != SequenceStoppedMarker {
					t.Fatal("old owner was not released before new start", source.command)
				}
				continue
			}
			key, err := command.sensorKey("scourge-of-winter")
			if err != nil || key != (StorySensorKey{scourgeNarrative, 5, source.index}) || command.Restart ||
				len(state.Arguments) != 1 || state.Arguments[0] != source.bit || state.Marker != 0 {
				t.Fatal("source mask/native sequence lifetime changed", source.command, command, err)
			}
		}
	}
}

func TestScourgeOfWinterAVColdMusicAuthoritiesAreStopped(t *testing.T) {
	definition := activityDefinitions[scourgeOfWinterSelection]
	core := &selectedAccountCore{Catalog: definition.Catalog, Selection: scourgeOfWinterSelection,
		Definition: definition.Global, Role: SelectedAccountPrimaryStream}
	body, err := core.destinationSensorSnapshot(24, true)
	if err != nil {
		t.Fatal(err)
	}
	records, err := readInitialSensorRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	for index := range 4 {
		state, err := decodeRetailPresentationSequence(records[StorySensorKey{scourgeNarrative, 5, index}])
		if err != nil || state.Marker != SequenceStoppedMarker || state.StartTick != -1 {
			t.Fatal("unearned cold music activation", index, state, err)
		}
	}
}
