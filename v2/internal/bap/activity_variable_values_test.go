package bap

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"testing"
)

func TestActivityVariableNativeScalarFixtures(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("testdata/activity-variable-values.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Cases []struct {
			Schema string
			Value  int32
			Bits   int
			Wire   string
		}
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	for _, row := range fixture.Cases {
		t.Run(fmt.Sprintf("%s/%d", row.Schema, row.Value), func(t *testing.T) {
			schema, err := strconv.ParseUint(row.Schema, 16, 32)
			if err != nil {
				t.Fatal(err)
			}
			wire, err := hex.DecodeString(row.Wire)
			if err != nil {
				t.Fatal(err)
			}
			value := &ActivityVariableValue{Schema: uint32(schema)}
			if value.Schema == activityVariableInteger {
				value.Integer = row.Value
			} else {
				value.Enum = int8(row.Value)
			}
			var w SchemaBitWriter
			if err := value.write(&w); err != nil || w.BitLen() != row.Bits || !bytes.Equal(w.Bytes(), wire) {
				t.Fatalf("native scalar encoding: %x/%d, want %x/%d: %v", w.Bytes(), w.BitLen(), wire, row.Bits, err)
			}
			r := newBubbleReader(wire)
			if got := readActivityVariableValue(r); r.err != nil || !reflect.DeepEqual(got, value) || r.Position != row.Bits {
				t.Fatalf("native scalar decoding: %+v, %v", got, r.err)
			}
			// Independently exported native schemas must consume the same value.
			r = newBubbleReader(wire)
			r.u(33)
			if _, err := scanSelectedSchema(r, uint32(schema), -1, 0); err != nil || r.Position != row.Bits {
				t.Fatalf("native descriptor disagrees: %d, %v", r.Position, err)
			}
			r = newBubbleReader(wire[:len(wire)-1])
			readActivityVariableValue(r)
			if r.err == nil {
				t.Fatal("truncated typed scalar accepted")
			}
		})
	}
	for _, schema := range []uint32{activityVariableTier, activityVariableAIAggression} {
		for _, invalid := range []int8{-128, -2, 3, 127} {
			var w SchemaBitWriter
			if err := (&ActivityVariableValue{Schema: schema, Enum: invalid}).write(&w); err == nil {
				t.Fatalf("out-of-range enum %d accepted for %08x", invalid, schema)
			}
		}
	}
}

func TestStrikeOverlaysReplaceValuesWithoutSharingMutableState(t *testing.T) {
	t.Parallel()
	const activityTierKey = 0xf3bc4081
	initial := []ActivityVariable{{Key: activityTierKey, Value: &ActivityVariableValue{Schema: activityVariableTier, Enum: 0}}}
	variables, err := installedStrikeOverlayVariables([]uint32{0x80a585ac, 0x80a585b0}, initial)
	if err != nil || len(variables) != 1 || variables[0].Value.Enum != 2 {
		t.Fatalf("later overlay did not replace existing key: %+v, %v", variables, err)
	}
	variables[0].Value.Enum = -1
	if initial[0].Value.Enum != 0 || installedStrikeVariableLists[0x80a585b0][0].Value.Enum != 2 {
		t.Fatal("overlay mutated caller or shared catalog")
	}
	if _, err := installedStrikeOverlayVariables([]uint32{0}, initial); err == nil {
		t.Fatal("missing overlay accepted")
	}
}

func TestHungerPangsUsesAuthoredQuestModifiers(t *testing.T) {
	t.Parallel()
	definition, err := activityGlobalDefinition(installedStrikeActivities[297].Selection)
	if err != nil {
		t.Fatal(err)
	}
	values := make(map[uint32]*ActivityVariableValue)
	for _, variable := range definition.InitialVariables {
		if _, exists := values[variable.Key]; exists {
			t.Fatalf("duplicate activity variable %08x", variable.Key)
		}
		values[variable.Key] = variable.Value
	}
	if tier := values[0xf3bc4081]; tier == nil || tier.Schema != activityVariableTier || tier.Enum != 1 {
		t.Fatalf("quest activity tier: %+v", tier)
	}
	// The recovered FNV1 label is strike_faction_override; its native
	// recipient and visible effect remain unresolved.
	if integerOverride := values[0x620dbdcd]; integerOverride == nil || integerOverride.Schema != activityVariableInteger || integerOverride.Integer != 1 {
		t.Fatalf("quest keyed integer declaration: %+v", integerOverride)
	}
	if first := values[activityVariableFirstPlay]; first == nil || first.Boolean {
		t.Fatal("quest used ordinary first-play initializer")
	}
}
