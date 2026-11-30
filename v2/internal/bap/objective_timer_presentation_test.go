package bap

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestObjectiveTimerCapturedHiddenRunningRecord(t *testing.T) {
	t.Parallel()
	var fixture struct {
		Record struct {
			Bits       int    `json:"bits"`
			PayloadHex string `json:"payload_hex"`
		} `json:"record"`
		ShowTimerValueBit      int `json:"show_timer_value_bit"`
		PlayerMaskValueBit     int `json:"player_mask_value_bit"`
		ObjectiveCountValueBit int `json:"objective_count_value_bit"`
	}
	blob, err := os.ReadFile("../../testdata/research/rpcs3/analysis/20261015-hud-countdown/shadow-hidden-running-objective.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	captured, err := hex.DecodeString(fixture.Record.PayloadHex)
	if err != nil {
		t.Fatal(err)
	}
	objective := initialPlayerObjectiveState()
	objective.Phase = 3
	objective.Timer = resourcePointer(ActivityTimerState{Running: true, MaxElapsedTicks: 2400,
		RemainingTicks: 2400, SampleTick: 2850, Rate: 1})
	hidden, err := objective.record(false)
	if err != nil {
		t.Fatal(err)
	}
	if hidden.Bits != fixture.Record.Bits || !bytes.Equal(hidden.Data, captured) {
		t.Fatal("typed hidden-running objective differs from independently captured authority")
	}
	// The full captured schema places native +2c0 at this independent extent.
	// Selecting GROUP4 changes its own low bit; selecting bit31 flips only the
	// signed wire bias. Neither selection changes clock or presentation fields.
	for _, selection := range []struct {
		mask ObjectivePlayerMask
		bit  int
	}{
		{mask: 1 << 4, bit: fixture.PlayerMaskValueBit + 31 - 4},
		{mask: -2147483648, bit: fixture.PlayerMaskValueBit},
	} {
		selected := objective
		selected.PlayerMask = resourcePointer(selection.mask)
		record, err := selected.record(false)
		if err != nil {
			t.Fatal(err)
		}
		expected := bytes.Clone(captured)
		expected[selection.bit/8] ^= 0x80 >> uint(selection.bit%8)
		if record.Bits != hidden.Bits || !bytes.Equal(record.Data, expected) {
			t.Fatal("objective player selection changed another field or signed wire encoding", selection.mask)
		}
	}
	counted := objective
	counted.ObjectiveCount = resourcePointer(int32(1))
	countRecord, err := counted.record(false)
	if err != nil {
		t.Fatal(err)
	}
	countExpected := bytes.Clone(captured)
	countBit := fixture.ObjectiveCountValueBit + 31
	countExpected[countBit/8] ^= 0x80 >> uint(countBit%8)
	if countRecord.Bits != hidden.Bits || !bytes.Equal(countRecord.Data, countExpected) {
		t.Fatal("integer HUD count changed a timer, player mask or another objective field")
	}
	// Native 003a6e38/003a72a4 consume this separate authority Boolean to
	// request timer presentation. It is not the timer core's Running flag.
	objective.ShowTimer = resourcePointer(true)
	shown, err := objective.record(false)
	if err != nil {
		t.Fatal(err)
	}
	expected := bytes.Clone(captured)
	bit := fixture.ShowTimerValueBit
	expected[bit/8] |= 0x80 >> uint(bit%8)
	if shown.Bits != hidden.Bits || !bytes.Equal(shown.Data, expected) {
		t.Fatal("presentation request changed the timer core or another objective field")
	}
	objective.Timer.Running = false
	paused, err := objective.record(false)
	if err != nil {
		t.Fatal(err)
	}
	// The full captured prefix places Running at bit96. Pausing retains the
	// presentation request and the sampled remaining value, without resuming.
	expected[96/8] &^= 0x80 >> uint(96%8)
	if paused.Bits != shown.Bits || !bytes.Equal(paused.Data, expected) {
		t.Fatal("paused displayed timer changed its sampled remaining value")
	}
	objective.Timer.ElapsedTicks = 2400
	objective.Timer.RemainingTicks = 0
	expired, err := objective.record(false)
	if err != nil {
		t.Fatal(err)
	}
	if bitAt(expired.Data, bit) == 0 || bitAt(expired.Data, 96) != 0 {
		t.Fatal("zero remaining hid the requested timer or resumed its clock")
	}
}

func TestShadowCallCountdownRequestsNativeTimerPresentation(t *testing.T) {
	t.Parallel()
	for _, objectiveName := range []string{"race", "failed", "finished"} {
		t.Run(objectiveName, func(t *testing.T) {
			commands, err := shadowCallEffects(game.Command{Type: "objective.activate", Objective: objectiveName},
				map[string]any{"scene": "spire", "deadline": float64(241000)})
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, command := range commands {
				objective, ok := command.State.(PlayerObjectiveState)
				if !ok {
					continue
				}
				found = true
				active := objectiveName == "race"
				if objective.ShowTimer == nil || *objective.ShowTimer != active || objective.Timer == nil || objective.Timer.Running != active {
					t.Fatal("objective countdown presentation differs from active/terminal state", objective)
				}
			}
			if !found {
				t.Fatal("phase did not publish its objective authority")
			}
		})
	}
}

func TestObjectiveTimerPresentationRetainsLegacyJSON(t *testing.T) {
	t.Parallel()
	var objective PlayerObjectiveState
	if err := json.Unmarshal([]byte(`{"Unknown2C":true,"Unknown2C0":-2147483648,"Unknown2C4":-2147483648,"Unknown38":{"Registry":622926557,"Family":4,"Index":41}}`), &objective); err != nil {
		t.Fatal(err)
	}
	if objective.ShowTimer == nil || !*objective.ShowTimer {
		t.Fatal("legacy objective presentation request was not decoded")
	}
	if objective.PlayerMask == nil || *objective.PlayerMask != ObjectivePlayerMask(-2147483648) {
		t.Fatal("legacy signed objective player mask was not decoded")
	}
	if objective.ObjectiveCount == nil || *objective.ObjectiveCount != -2147483648 {
		t.Fatal("legacy signed objective count was not decoded")
	}
	if objective.ProgressSource == nil || *objective.ProgressSource != (SensorReference{0x25211add, 4, 41}) {
		t.Fatal("legacy objective progress source was not decoded")
	}
	blob, err := json.Marshal(objective)
	if err != nil {
		t.Fatal(err)
	}
	var encoded map[string]json.RawMessage
	if err := json.Unmarshal(blob, &encoded); err != nil {
		t.Fatal(err)
	}
	if string(encoded["Unknown2C"]) != "true" || encoded["ShowTimer"] != nil {
		t.Fatal("field rename changed the serialized objective contract", string(blob))
	}
	if string(encoded["Unknown2C0"]) != "-2147483648" || encoded["PlayerMask"] != nil {
		t.Fatal("field rename changed the legacy signed player mask", string(blob))
	}
	if string(encoded["Unknown2C4"]) != "-2147483648" || encoded["ObjectiveCount"] != nil {
		t.Fatal("field rename changed the legacy signed objective count", string(blob))
	}
	var source SensorReference
	if err := json.Unmarshal(encoded["Unknown38"], &source); err != nil || source != *objective.ProgressSource || encoded["ProgressSource"] != nil {
		t.Fatal("field rename changed the legacy progress-source reference", string(blob), err)
	}
}

func TestObjectiveTimerPresentationSparseUpdatePreservesPausedSample(t *testing.T) {
	t.Parallel()
	key := StorySensorKey{9, 32, 1}
	original := initialPlayerObjectiveState()
	original.Phase = 3
	original.ShowTimer = resourcePointer(true)
	original.PlayerMask = resourcePointer(ObjectivePlayerMask(16))
	original.ObjectiveCount = resourcePointer(int32(2))
	original.ProgressSource = resourcePointer(SensorReference{0x25211add, 4, 41})
	original.Timer = resourcePointer(ActivityTimerState{Running: false, MaxElapsedTicks: 2400,
		ElapsedTicks: 600, RemainingTicks: 1800, SampleTick: 500, Rate: 1})
	core := selectedAccountCore{MissionAuthority: map[StorySensorKey]missionSensorState{key: original}}
	if _, _, err := core.applyMissionSensorCommand(key, PlayerObjectiveState{OmitPhase: true, Completed: resourcePointer(int32(3))}, false, 900); err != nil {
		t.Fatal(err)
	}
	retained := core.MissionAuthority[key].(PlayerObjectiveState)
	if retained.ShowTimer == nil || !*retained.ShowTimer || !reflect.DeepEqual(retained.PlayerMask, original.PlayerMask) || !reflect.DeepEqual(retained.ObjectiveCount, original.ObjectiveCount) || !reflect.DeepEqual(retained.ProgressSource, original.ProgressSource) || !reflect.DeepEqual(retained.Timer, original.Timer) {
		t.Fatal("sparse progress update resumed or hid the paused displayed timer", retained)
	}
}
