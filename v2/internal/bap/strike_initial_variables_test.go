package bap

import (
	"encoding/json"
	"os"
	"reflect"
	"strconv"
	"testing"
)

func TestStrikeInitialVariablesMatchExtractedDeclarations(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261008-strike-inventory/activity-variable-initializers.json")
	if err != nil {
		t.Fatal(err)
	}
	var evidence struct {
		Initializers []struct {
			Tag          string
			Declarations []struct {
				Key           string
				Kind          string
				Value         json.RawMessage
				RuntimeSchema string `json:"runtime_schema"`
			}
		}
	}
	if err := json.Unmarshal(data, &evidence); err != nil {
		t.Fatal(err)
	}
	for _, source := range evidence.Initializers {
		t.Run(source.Tag, func(t *testing.T) {
			tag, err := strconv.ParseUint(source.Tag, 16, 32)
			if err != nil {
				t.Fatal(err)
			}
			variables, err := installedStrikeOverlayVariables([]uint32{uint32(tag)}, nil)
			if err != nil || len(variables) != len(source.Declarations) {
				t.Fatalf("initializer declaration count: %d, %v", len(variables), err)
			}
			for i, declaration := range source.Declarations {
				key, err := strconv.ParseUint(declaration.Key, 16, 32)
				if err != nil || variables[i].Key != uint32(key) {
					t.Fatalf("declaration %d key mismatch: %+v, %v", i, variables[i], err)
				}
				value := variables[i].Value
				var actual any
				switch declaration.Kind {
				case "boolean":
					if value.Schema != activityVariableBoolean {
						t.Fatal("boolean schema mismatch")
					}
					actual = value.Boolean
				case "real":
					if value.Schema != activityVariableReal {
						t.Fatal("real schema mismatch")
					}
					actual = value.Real
				case "bytes16":
					if value.Schema != activityVariableBytes16 {
						t.Fatal("array schema mismatch")
					}
					actual = value.Bytes
				case "integer":
					if value.Schema != activityVariableInteger {
						t.Fatal("integer schema mismatch")
					}
					actual = value.Integer
				case "enum":
					schema, err := strconv.ParseUint(declaration.RuntimeSchema, 16, 32)
					if err != nil || value.Schema != uint32(schema) {
						t.Fatal("enum schema mismatch", err)
					}
					actual = value.Enum
				default:
					t.Fatalf("unhandled independent declaration %s", declaration.Kind)
				}
				encoded, err := json.Marshal(actual)
				var got, want any
				if err != nil || json.Unmarshal(encoded, &got) != nil || json.Unmarshal(declaration.Value, &want) != nil || !reflect.DeepEqual(got, want) {
					t.Fatalf("declaration %s got %s, want %s", declaration.Key, encoded, declaration.Value)
				}
			}
		})
	}
}

func TestStrikeInitialVariablesKeepMissionStateSeparate(t *testing.T) {
	t.Parallel()
	custom := activityBoolean(0x10203040, true)
	current := append(missionObjectiveVariables(), custom)
	variables, err := installedStrikeInitialVariables(strikeRepeatPlayVariables, current)
	if err != nil || len(variables) != 3 || variables[0].Value.Boolean || variables[2] != custom {
		t.Fatalf("repeat-play state: %+v, %v", variables, err)
	}
	if len(current) != 3 || current[0].Key != activityVariableObjectiveType {
		t.Fatal("initializer changed caller's state")
	}
	if _, err := installedStrikeInitialVariables(0, current); err == nil {
		t.Fatal("unknown initializer accepted")
	}
}
