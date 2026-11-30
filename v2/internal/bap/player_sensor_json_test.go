package bap

import (
	"encoding/json"
	"math"
	"testing"
)

func TestPlayerSensorLevelMetricPreservesHistoricalJSON(t *testing.T) {
	t.Parallel()
	var state PlayerSensorState
	if err := json.Unmarshal([]byte(`{"Level":53.5}`), &state); err != nil {
		t.Fatal(err)
	}
	if math.Float32bits(state.LevelMetric) != 0x42560000 {
		t.Fatalf("historical Level did not retain its float32 value: %v", state.LevelMetric)
	}

	raw, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatal(err)
	}
	if string(fields["Level"]) != "53.5" {
		t.Fatalf("historical Level JSON changed: %s", raw)
	}
	if _, renamed := fields["LevelMetric"]; renamed {
		t.Fatalf("source name leaked into historical JSON: %s", raw)
	}
}
