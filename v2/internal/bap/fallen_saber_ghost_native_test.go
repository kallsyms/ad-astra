package bap

import (
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

func TestFallenSaberGhostCorrectsNativeRequiredNullFilter(t *testing.T) {
	t.Parallel()
	// Independently bracketed native read from ordinary285: the real object
	// exists, but a required null external filter leaves logical eligibility
	// false. Native005755e0/005749e0 establish the receiver and dispatcher.
	data, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261009-saber-ghost-eligibility/native-filter-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var witness struct {
		NativeObservations []struct {
			Received struct {
				Dispatch struct {
					Bytes []byte `json:"bytes1b8_1bb"`
				} `json:"dispatch"`
				Flags map[string]int `json:"flags"`
				Extra struct {
					Words []string `json:"words1bc_1c0_1c8_1cc_1d0"`
				} `json:"extra"`
			} `json:"received"`
		} `json:"native_observations"`
		AuthoredFilter struct {
			Key     string
			Variant int
			Index   int
			Name    string
		} `json:"authored_filter"`
	}
	if err := json.Unmarshal(data, &witness); err != nil {
		t.Fatal(err)
	}
	if len(witness.NativeObservations) == 0 {
		t.Fatal("native eligibility observations missing")
	}
	read := witness.NativeObservations[len(witness.NativeObservations)-1].Received
	if len(read.Dispatch.Bytes) != 4 || read.Dispatch.Bytes[0] != 1 ||
		read.Flags["191"] != 0 || len(read.Extra.Words) != 5 ||
		read.Extra.Words[0] != "811c9dc5" || read.Extra.Words[1] != "ff00ffff" {
		t.Fatal("native fixture no longer exercises required-null-filter denial", read)
	}

	scene, err := destinationPackageScene("fallen-saber", 120)
	if err != nil {
		t.Fatal(err)
	}
	authored := witness.AuthoredFilter
	filter, err := scene.sensorNamed(authored.Key, authored.Name, authored.Variant)
	if err != nil || !filter.Global {
		t.Fatal("authored Warsat player filter is not a retained global", filter, err)
	}
	key, err := filter.sensorKey()
	if err != nil {
		t.Fatal(err)
	}
	registry, err := strconv.ParseUint(authored.Key, 16, 32)
	if err != nil || key.Key != uint32(registry) || int(key.Variant) != authored.Variant || int(key.Index) != authored.Index {
		t.Fatal("catalog binding differs from independent authored filter", key, authored, err)
	}
	commands, err := fallenSaberObjective("warsat_deploy", map[string]any{"warsatRevision": float64(1)})
	if err != nil {
		t.Fatal(err)
	}
	initialized := false
	armed := false
	for _, command := range commands {
		commandKey, err := command.sensorKey("fallen-saber")
		if err != nil {
			t.Fatal(err)
		}
		if commandKey == key {
			state, ok := command.State.(ObjectFilterState)
			initialized = ok && len(state.Predicates) == 1 &&
				state.Predicates[0] == (PlayerFilterPredicate{Operation: ObjectFilterInclude})
		}
		if commandKey != (StorySensorKey{0x3e36929d, 4, 121}) {
			continue
		}
		state := command.State.(ObjectInitialState)
		argument := state.Arguments[0].Filter
		if !initialized || argument.Reference == nil || *argument.Reference != key ||
			argument.Field0 != 1 || argument.Field2 != 1 || argument.Field3 {
			t.Fatal("native required-filter denial was not corrected with inactive ACK", argument)
		}
		armed = true
	}
	if !initialized || !armed {
		t.Fatal("missing player filter or Ghost arming", initialized, armed)
	}
}
