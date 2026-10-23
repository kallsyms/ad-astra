package bap

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"math"
	"os"
	"testing"
	"testing/synctest"
)

func TestWolvesGambitAVIndependentSourcePlacementsAndSpatialMusicChoices(t *testing.T) {
	raw, err := os.ReadFile("testdata/wolves-gambit-av-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Sources []struct {
			Tag, SHA256 string
			Raw         string `json:"raw_hex"`
		}
		Oracles []struct {
			Index     int
			Config    string `json:"config_tag"`
			Placement struct {
				Offset   int
				Position []float32
				Template string
			}
		}
		Music []struct {
			Choices []struct {
				Offset    int
				Value     string `json:"value_hash"`
				Predicate struct {
					Key           string
					Family, Index int
				} `json:"predicate_reference"`
			}
		} `json:"music_parameters"`
		Volumes map[string]struct{ Minimum, Maximum []float32 }
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Sources) != 20 || len(fixture.Oracles) != 6 || len(fixture.Music) != 1 || len(fixture.Music[0].Choices) != 3 {
		t.Fatal("incomplete independent source subset")
	}
	sources := map[string][]byte{}
	for _, source := range fixture.Sources {
		body, err := hex.DecodeString(source.Raw)
		sum := sha256.Sum256(body)
		if err != nil || hex.EncodeToString(sum[:]) != source.SHA256 {
			t.Fatal("raw source hash changed", source.Tag, err)
		}
		sources[source.Tag] = body
	}
	for ordinal, oracle := range fixture.Oracles {
		if oracle.Index != []int{48, 44, 52, 56, 60, 64}[ordinal] || oracle.Placement.Template != "80fe659f" || len(oracle.Placement.Position) != 3 {
			t.Fatal("spatially inferred order or source template changed")
		}
		body := sources[oracle.Config]
		if binary.BigEndian.Uint32(body[oracle.Placement.Offset:]) != 0x80fe659f {
			t.Fatal("placement template differs from raw")
		}
		for axis, coordinate := range oracle.Placement.Position {
			actual := math.Float32frombits(binary.BigEndian.Uint32(body[oracle.Placement.Offset+32+axis*4:]))
			if actual != coordinate {
				t.Fatal("Oracle position differs from raw", oracle.Index, axis)
			}
		}
	}
	body := sources["80fe7bbf"]
	for index, choice := range fixture.Music[0].Choices {
		row := body[choice.Offset:]
		value := []uint32{0x4c66e1f7, 0x419c2c76, 0xbed9fdf0}[index]
		volume := []uint16{57, 38, 38}[index]
		if binary.BigEndian.Uint32(row) != value || binary.BigEndian.Uint32(row[4:]) != wolvesMission || row[8] != 58 || binary.BigEndian.Uint16(row[10:]) != volume {
			t.Fatal("installed client spatial mask changed", index)
		}
	}
	// These independent source slabs are disjoint. The two late objective
	// callbacks cannot be forward-travel playback anchors for those finite
	// mode2 lines; an earlier actual producer remains unimplemented.
	if fixture.Volumes["41"].Maximum[1] >= fixture.Volumes["50"].Minimum[1] ||
		fixture.Volumes["51"].Maximum[1] >= fixture.Volumes["49"].Minimum[1] {
		t.Fatal("source no longer establishes the late-producer contradiction")
	}
}

func TestWolvesGambitAVLateTravelCallbacksKeepProgressWithoutContradictedSpeech(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newWolvesAVTrial(t)
		trial.scene("ruins", 16)
		trial.trigger("ruins-arrival")
		trial.scene("vault", 128)
		trial.trigger("vault-arrival")
		state := trial.serving.activity.game.Snapshot().State
		if state["ruinsReached"] != true || state["vaultReached"] != true || state["phase"] != "opening-approach" {
			t.Fatal("speech correction gated existing travel")
		}
		for _, row := range trial.serving.Observations() {
			if !row.Refresh && row.Key.Key == wolvesMission && (row.Key.Index == 2 || row.Key.Index == 4) && row.State.Marker != SequenceStoppedMarker {
				t.Fatal("late source objective re-emitted contradicted finite speech", row.Key)
			}
		}
	})
}
