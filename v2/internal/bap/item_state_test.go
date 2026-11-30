package bap

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestRuntimeItemValueSelectorsLegacyJSONAndWire(t *testing.T) {
	t.Parallel()
	const legacy = `{"objectiveSelectors":[447,448,-1,-1,-1,-1,-1,-1],"objectives":[3,7,0,0,0,0,0,0]}`
	var state RuntimeItemState
	if err := json.Unmarshal([]byte(legacy), &state); err != nil {
		t.Fatal(err)
	}
	want := [8]int16{447, 448, -1, -1, -1, -1, -1, -1}
	if state.ValueSelectors != want {
		t.Fatal("legacy JSON lost the installed value selectors")
	}
	body := BuildRuntimeItemState(state)
	fields, err := scanSelectedSchemaState(newBubbleReader(body), 0x80801732, -1, 0, true)
	if err != nil || len(fields) != 7 || !fields[5].Present || len(fields[5].Children) != 8 {
		t.Fatal("invalid root5 selector vector", err)
	}
	for i, selector := range want {
		if fields[5].Children[i].Value != uint64(uint16(selector)^0x8000) {
			t.Fatalf("selector %d changed its biased signed16 wire value", i)
		}
	}
	decoded, err := DecodeRuntimeItemState(body)
	if err != nil || decoded.ValueSelectors != want || decoded.Objectives != state.Objectives {
		t.Fatal("runtime item changed selectors or positional values", err)
	}
	encoded, err := json.Marshal(decoded)
	if err != nil {
		t.Fatal(err)
	}
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &keys); err != nil {
		t.Fatal(err)
	}
	if string(keys["objectiveSelectors"]) != "[447,448,-1,-1,-1,-1,-1,-1]" || keys["ValueSelectors"] != nil || keys["valueSelectors"] != nil {
		t.Fatalf("historical JSON key changed: %s", encoded)
	}
}

func TestUpgradeMaterialSetIndexLegacyJSONAndWire(t *testing.T) {
	t.Parallel()
	var state RuntimeItemState
	if err := json.Unmarshal([]byte(`{"materialVariant":3}`), &state); err != nil {
		t.Fatal(err)
	}
	if state.UpgradeMaterialSetIndex != 3 {
		t.Fatal("legacy JSON lost the nonzero material set index")
	}
	body := BuildRuntimeItemState(state)
	fields, err := scanSelectedSchemaState(newBubbleReader(body), 0x80801732, -1, 0, true)
	if err != nil || len(fields) != 7 || !fields[4].Present || len(fields[4].Children) != 6 {
		t.Fatal("invalid runtime item schema", err)
	}
	materialSet := fields[4].Children[5]
	if !materialSet.Present || materialSet.Value != 3 {
		t.Fatal("upgrade material set index changed its wire field")
	}
	decoded, err := DecodeRuntimeItemState(body)
	if err != nil || decoded.UpgradeMaterialSetIndex != 3 {
		t.Fatal("runtime item decoder lost the material set index", err)
	}
	encoded, err := json.Marshal(decoded)
	if err != nil {
		t.Fatal(err)
	}
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &keys); err != nil {
		t.Fatal(err)
	}
	if string(keys["materialVariant"]) != "3" || keys["UpgradeMaterialSetIndex"] != nil {
		t.Fatalf("historical JSON key changed: %s", encoded)
	}
}

func TestRuntimeItemStateCaptureRoundTrip(t *testing.T) {
	t.Parallel()
	for _, name := range []string{DefaultCharacterInventoryFixtureName, "guardian-inventory", BootstrapResourceFixtureName} {
		f, ok, err := LoadNamedResourceFixture(name)
		if err != nil || !ok {
			t.Fatal(name, err)
		}
		for _, p := range f.List.Parents {
			for _, c := range p.Children {
				if c.Token == runtimeItemChildToken {
					state, err := DecodeRuntimeItemState(c.Body)
					if err != nil {
						t.Fatal(name, err)
					}
					if !bytes.Equal(BuildRuntimeItemState(state), c.Body) {
						t.Fatal("item codec mismatch")
					}
				}
				if c.Token == selectedCharacterSummaryChildToken {
					spans, err := selectedFieldSpans(c.Body)
					if err != nil {
						t.Fatal(name, len(c.Body), err)
					}
					if len(spans) != 18 {
						t.Fatal("selected schema field count")
					}
					t.Log(name, spans)
				}
			}
		}
	}
}
