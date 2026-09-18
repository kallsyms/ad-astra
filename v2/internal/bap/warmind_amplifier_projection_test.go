package bap

import (
	"bytes"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestWarmindAmplifierProgressMatchesNative(t *testing.T) {
	rows, err := loadStoryProjection()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		row       storyProjectionRow
		count     int32
		remaining int
	}{{storyProjectionRow{1, 57291, 1184}, 1, 45}, {storyProjectionRow{1, 57910, 1097}, 2, -1}} {
		native, err := readInitialSensorRecords(rows[tc.row].Body)
		if err != nil {
			t.Fatal(err)
		}
		want := native[StorySensorKey{0x79d97fdd, 32, 6}]
		got := buildWarmindAmplifierProgress(tc.count, tc.remaining)
		if got.Bits != want.Bits || !bytes.Equal(got.Data, want.Data) {
			for bit := range min(got.Bits, want.Bits) {
				if bitAt(got.Data, bit) != bitAt(want.Data, bit) {
					t.Fatalf("count%d differs from native at bit%d", tc.count, bit)
				}
			}
			t.Fatalf("count%d extent differs: %d/%d", tc.count, got.Bits, want.Bits)
		}
	}
}

func TestWarmindAmplifierEitherOrderAndRetry(t *testing.T) {
	for _, first := range []string{"ship", "coast"} {
		t.Run(first, func(t *testing.T) {
			second := "ship"
			if first == second {
				second = "coast"
			}
			progress := map[string]any{}
			state := map[string]any{"amplifiers": progress}
			for step, terminal := range []string{first, second, first} {
				progress["amplifier_"+terminal] = true
				c := game.Command{Type: "objective.activate", Objective: "warmind_amplifier_" + terminal}
				rows, record, err := warmindAmplifierProjection(c, state)
				if err != nil {
					t.Fatal(err)
				}
				worldFrame := 57293
				if terminal == "coast" {
					worldFrame = 57911
				}
				primaryFrame, count := 57291, uint64(1)
				if step != 0 {
					primaryFrame, count = 57910, 2
				}
				if len(rows) != 3 || rows[0].frame != primaryFrame || rows[1].frame != worldFrame {
					t.Fatal("UI stage or terminal effects depend on retail order", rows)
				}
				playerFrame := 57303
				if step != 0 {
					playerFrame = 57915
				}
				if rows[2].frame != playerFrame {
					t.Fatal("world player tokens do not follow scan count")
				}
				if readMSBUintBits(record.Data, 8, 32)^0x80000000 != count {
					t.Fatal("counter does not reflect owned state")
				}
				if step == 0 {
					index := int(readMSBUintBits(record.Data, 273, 16)) - 32768
					want := 45
					if first == "coast" {
						want = 46
					}
					if index != want {
						t.Fatalf("remaining target%d, want%d", index, want)
					}
				} else if !bytes.Equal(record.Data, buildWarmindAmplifierProgress(2, -1).Data) {
					t.Fatal("retry restored an incomplete marker")
				}
			}
		})
	}
	for _, state := range []map[string]any{nil, {"amplifiers": map[string]any{}}, {"amplifiers": map[string]any{"amplifier_ship": "true"}}} {
		if _, _, err := warmindAmplifierProjection(game.Command{Type: "objective.activate", Objective: "warmind_amplifier_ship"}, state); err == nil {
			t.Fatal("unowned progress accepted")
		}
	}
}

// Native-order projection is byte-identical for both streams. Reversing the
// first scan changes only the owned player's remaining token and HUD marker,
// including in a world row that also carries unrelated state.
func TestWarmindAmplifierBodyProjectionPreservesNativeState(t *testing.T) {
	fixtures, err := loadStoryProjection()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		row       storyProjectionRow
		count     int32
		remaining int
		tokens    []uint32
	}{
		{storyProjectionRow{1, 57291, 1184}, 1, 45, []uint32{warmindAmplifierCoastToken}},
		{storyProjectionRow{4, 57303, 67}, 1, 45, []uint32{warmindAmplifierCoastToken}},
		{storyProjectionRow{1, 57910, 1097}, 2, -1, nil},
		{storyProjectionRow{4, 57915, 63}, 2, -1, nil},
	} {
		body := fixtures[tc.row].Body
		native, err := projectWarmindAmplifierBody(tc.row, body, buildWarmindAmplifierProgress(tc.count, tc.remaining), tc.tokens)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(native, body) {
			t.Fatalf("native projection changed frame%d", tc.row.frame)
		}
		if tc.count == 2 {
			continue
		}
		reversed, err := projectWarmindAmplifierBody(tc.row, body, buildWarmindAmplifierProgress(1, 46), []uint32{warmindAmplifierShipToken})
		if err != nil {
			t.Fatal(err)
		}
		before, err := readInitialSensorRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		after, err := readInitialSensorRecords(reversed)
		if err != nil {
			t.Fatal(err)
		}
		player := StorySensorKey{0x4786c0e0, 12, 5}
		if tc.row.role == 4 {
			player = StorySensorKey{0xeaaf16e2, 12, 0}
		}
		for key, record := range before {
			want := record
			if key == player {
				want, err = replacePlayerObjectTokens(record, []uint32{warmindAmplifierShipToken})
				if err != nil {
					t.Fatal(err)
				}
			} else if key == (StorySensorKey{0x79d97fdd, 32, 6}) {
				want = buildWarmindAmplifierProgress(1, 46)
			}
			if got := after[key]; got.Bits != want.Bits || !bytes.Equal(got.Data, want.Data) {
				t.Fatalf("incorrect reverse-order record %+v", key)
			}
		}
	}
}
