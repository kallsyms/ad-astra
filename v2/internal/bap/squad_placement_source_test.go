package bap

import (
	"encoding/hex"
	"encoding/json"
	"testing"
)

func TestSquadPlacementSourcePreservesWireAndHistoricalJSON(t *testing.T) {
	t.Parallel()
	// Authority+0x50 occupies the ninth optional field. The following 55-bit
	// reference is registry c2348fd9, family1, index96. This golden is assembled
	// from the native schema field order, independently of the Go writer.
	reference := SensorReference{0xc2348fd9, 1, 96}
	state := SquadSensorState{PlacementSource: &reference}
	var writer SchemaBitWriter
	if err := state.write(&writer); err != nil {
		t.Fatal(err)
	}
	if writer.BitLen() != 76 || hex.EncodeToString(writer.Bytes()) != "00e11a47ec8280600120" {
		t.Fatal("placement source moved in squad authority", writer.BitLen(), hex.EncodeToString(writer.Bytes()))
	}
	var restored SquadSensorState
	if err := json.Unmarshal([]byte(`{"Unknown50":{"Registry":3258224601,"Family":1,"Index":96}}`), &restored); err != nil {
		t.Fatal(err)
	}
	if restored.PlacementSource == nil || *restored.PlacementSource != reference {
		t.Fatal("historical authority JSON lost the placement source", restored.PlacementSource)
	}
	raw, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil || fields["Unknown50"] == nil || fields["PlacementSource"] != nil {
		t.Fatal("serialized compatibility key changed", string(raw), err)
	}
	merged := mergeSquadSensorState(state, SquadSensorState{})
	if merged.PlacementSource == nil || *merged.PlacementSource != reference {
		t.Fatal("sparse authority update discarded its placement source")
	}
	null := nullSensorReference()
	merged = mergeSquadSensorState(state, SquadSensorState{PlacementSource: &null})
	if merged.PlacementSource == nil || *merged.PlacementSource != null {
		t.Fatal("explicit null failed to clear the placement source")
	}
}
