package bap

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func TestSiegeAVPresentationCommandsMatchIndependentSource(t *testing.T) {
	data, err := os.ReadFile("testdata/siege-warmind-av-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Scenario    string
		Controllers []struct {
			Key, Name, Tag, SHA256 string
			RawHex                 string `json:"raw_hex"`
			Base                   int
			Parameters             []struct {
				Parameters []struct {
					Offset   int
					NameHash string `json:"name_hash"`
					Choices  []struct {
						Offset    int
						MaskBit   uint32 `json:"mask_bit"`
						ValueHash string `json:"value_hash"`
					}
				}
			}
		}
	}
	if err := json.Unmarshal(data, &fixture); err != nil || fixture.Scenario != "80cb8101" || len(fixture.Controllers) != 16 {
		t.Fatal("incomplete independently exported source", err)
	}
	declared := map[int]uint32{}
	for _, controller := range fixture.Controllers {
		raw, err := hex.DecodeString(controller.RawHex)
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != controller.SHA256 {
			t.Fatal("source config changed", controller.Tag, err)
		}
		key, err := (storySensorCommand{Registry: 0xef78ad7a, Family: 5, Name: controller.Name}).sensorKey("siege-warmind")
		if err != nil || fmt.Sprintf("%08x:5:%d", key.Key, key.Index) != controller.Key {
			t.Fatal("runtime controller differs from independent source", controller.Key, key, err)
		}
		for _, table := range controller.Parameters {
			for _, parameter := range table.Parameters {
				if binary.BigEndian.Uint32(raw[parameter.Offset:]) != fistCrotaHex(t, parameter.NameHash) {
					t.Fatal("parameter name differs from raw source")
				}
				for _, choice := range parameter.Choices {
					if binary.BigEndian.Uint32(raw[choice.Offset:]) != fistCrotaHex(t, choice.ValueHash) {
						t.Fatal("music choice differs from raw source")
					}
					declared[key.Index] |= choice.MaskBit
				}
			}
		}
	}
	for _, active := range []bool{false, true} {
		commands := siegeOfTheWarmindMusicCommands(map[string]any{"scene": "vault", "musicEarned": true, "consoleActivated": active}, false)
		state := commands[0].State.(SequenceSensorState)
		if len(state.Arguments) != 1 || state.Arguments[0] == 0 || state.Arguments[0]&^declared[1] != 0 {
			t.Fatal("earned score invented an undeclared argument", state.Arguments, declared)
		}
	}
}
