package bap

import (
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"strconv"
	"testing"
)

//go:embed testdata/actor-route-parameter-native.json
var actorRouteParameterNativeFixture []byte

func TestActorRouteParameterIndexPreservesNativeFixtureAndLegacyJSON(t *testing.T) {
	t.Parallel()
	var fixture struct {
		Records []struct {
			Frame          int
			Bits           int
			PayloadHex     string
			ParameterIndex int64
			State          ActorSensorState
		}
	}
	if err := json.Unmarshal(actorRouteParameterNativeFixture, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Records) != 2 {
		t.Fatal("missing original retail route records")
	}
	for _, original := range fixture.Records {
		t.Run(strconv.Itoa(original.Frame), func(t *testing.T) {
			route := original.State.Route
			if route == nil || route.ParameterIndex != original.ParameterIndex {
				t.Fatal("legacy Operation JSON did not populate the parameter index", route)
			}
			record, err := original.State.record(false)
			if err != nil {
				t.Fatal(err)
			}
			if record.Bits != original.Bits || hex.EncodeToString(record.Data) != original.PayloadHex {
				t.Fatal("route naming migration changed the original native body", record)
			}
			encoded, err := json.Marshal(route)
			if err != nil {
				t.Fatal(err)
			}
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(encoded, &fields); err != nil {
				t.Fatal(err)
			}
			if string(fields["Operation"]) != strconv.FormatInt(original.ParameterIndex, 10) || fields["ParameterIndex"] != nil {
				t.Fatal("route naming migration changed the persisted JSON key", string(encoded))
			}
		})
	}
	var disabled ActorRouteState
	if err := json.Unmarshal([]byte(`{"Operation":-1}`), &disabled); err != nil || disabled.ParameterIndex != -1 {
		t.Fatal("legacy disabled parameter index changed", disabled, err)
	}
}
