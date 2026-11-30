package bap

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestBlightedChalicePassageBindingsMatchIndependentFixture(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261008-blighted-chalice/status-policy-review.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Passages []struct {
			Region  string `json:"region"`
			Sources []int  `json:"proposed_destruction_controller_indices"`
		} `json:"passage_clear_proposal"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Passages) != 5 {
		t.Fatal("fixture does not retain all five passage joins")
	}
	scenes, err := blightedChaliceSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]StorySensorKey{}
	for key, binding := range scenes[72].bindings {
		byID[binding.ID] = key
	}
	for _, passage := range fixture.Passages {
		if passage.Region == "reactor_hall" {
			continue // The hall uses the two reactor sources, not a third source.
		}
		id := "blight-" + passage.Region
		if passage.Region == "outer_tunnel" {
			id = "blight-outer-tunnel"
		} else if passage.Region == "reactor_tunnel" {
			id = "blight-reactor-tunnel"
		}
		if len(passage.Sources) != 1 || byID[id] != (StorySensorKey{blightedChaliceShrine, 4, passage.Sources[0]}) {
			t.Fatalf("%s does not bind the independently retained destruction controller", id)
		}
	}
}

func TestBlightedChaliceStatusFiltersMatchAuthoredVolumesAndIdentifier(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261008-blighted-chalice/arena-bindings.json")
	if err != nil {
		t.Fatal(err)
	}
	var arena struct {
		Bindings []struct {
			Filter string `json:"filter"`
			Volume string `json:"volume"`
		} `json:"miasma_bindings"`
	}
	if err := json.Unmarshal(data, &arena); err != nil {
		t.Fatal(err)
	}
	if len(arena.Bindings) != 8 {
		t.Fatal("fixture does not retain all eight miasma volume joins")
	}
	commands := map[StorySensorKey]storySensorCommand{}
	for _, command := range blightedChaliceMiasmaFilters() {
		key, err := command.sensorKey("blighted-chalice")
		if err != nil {
			t.Fatal(err)
		}
		commands[key] = command
	}
	for _, binding := range arena.Bindings {
		var registry uint32
		var family uint8
		var filter, volume int16
		if _, err := fmt.Sscanf(binding.Filter, "%x:%d:%d", &registry, &family, &filter); err != nil {
			t.Fatal(err)
		}
		if _, err := fmt.Sscanf(binding.Volume, "%x:%d:%d", &registry, &family, &volume); err != nil {
			t.Fatal(err)
		}
		predicates := commands[StorySensorKey{registry, 33, int(filter)}].State.(ObjectFilterState).Predicates
		if len(predicates) != 2 || predicates[0] != (PlayerFilterPredicate{Operation: ObjectFilterInclude}) ||
			predicates[1] != (VolumeFilterPredicate{Operation: ObjectFilterExclude, Inside: false, Volume: SensorReference{registry, 58, volume}}) {
			t.Fatalf("filter%d does not restrict players to its authored volume%d", filter, volume)
		}
	}
	data, err = os.ReadFile("../../../testdata/research/ps3/analysis/20261008-blighted-chalice/modifier-identity-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var modifiers struct {
		Resources []struct {
			Tag        string `json:"tag"`
			Identifier string `json:"embedded_identifier_54"`
		} `json:"resources"`
	}
	if err := json.Unmarshal(data, &modifiers); err != nil {
		t.Fatal(err)
	}
	var identifierText string
	for _, resource := range modifiers.Resources {
		if resource.Tag == "80d57781" {
			identifierText = resource.Identifier
		}
	}
	identifier, err := strconv.ParseUint(identifierText, 16, 32)
	if err != nil {
		t.Fatal(err)
	}
	regen := commands[StorySensorKey{blightedChaliceShrine, 33, 106}].State.(ObjectFilterState).Predicates
	if len(regen) != 2 || regen[0] != (PlayerFilterPredicate{Operation: ObjectFilterInclude}) ||
		regen[1] != (PlayerEffectFilterPredicate{Operation: ObjectFilterExclude, Identifier: uint32(identifier)}) {
		t.Fatal("regeneration eligibility changed the native identifier or added an unsupported countdown exclusion")
	}
}

func TestBlightedChaliceIndependentPassageClearsAndSharedReactorFloor(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name       string
		cleared    map[string]any
		inactive   map[string]bool
		reactorOff bool
	}{
		{"reactor", map[string]any{"blight-reactor": true}, map[string]bool{"reactor": true}, false},
		{"tunnel", map[string]any{"blight-reactor-tunnel": true}, map[string]bool{"reactor_tunnel": true}, false},
		{"both", map[string]any{"blight-reactor": true, "blight-reactor-tunnel": true}, map[string]bool{"reactor": true, "reactor_tunnel": true, "reactor_hall": true}, true},
		{"door", map[string]any{"blight-door": true}, map[string]bool{"door": true}, false},
		{"outer", map[string]any{"blight-outer-tunnel": true}, map[string]bool{"outer_tunnel": true}, false},
		{"central", map[string]any{"blight-left": true}, nil, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			commands := blightedChalicePassageCommands(map[string]any{"clearedBlights": test.cleared}, true)
			for _, command := range commands {
				switch state := command.State.(type) {
				case HolderSensorState:
					for _, side := range []string{"door", "reactor", "reactor_hall", "reactor_tunnel", "outer_tunnel"} {
						if command.Name == "pf_miasma.ho_blight_floor_status_vol_"+side &&
							(state.Filter == nullSensorReference()) != test.inactive[side] {
							t.Fatalf("%s cleared another source's %s holder", test.name, side)
						}
					}
				case ObjectInitialState:
					if (command.Name == "pf_miasma.o_blight_floor_reactor" || command.Name == "pf_miasma.o_blight_floor_reactor_fence") &&
						state.Enabled == test.reactorOff {
						t.Fatal("shared reactor floor/fence did not wait for both sources")
					}
				}
			}
		})
	}
}

func TestBlightedChaliceRefreshRearmsSourcesAndFinishClearsAllStatusDemand(t *testing.T) {
	t.Parallel()
	refresh, err := blightedChaliceEffects(game.Command{Type: "encounter.activate", Objective: "chalice-blights-refresh"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, blight := range blightedChaliceBlights[1:] {
		rearmed := false
		for _, command := range refresh {
			state, ok := command.State.(ObjectInitialState)
			if command.Name == blight.polypName() && ok && state.Enabled && command.Restart {
				rearmed = true
			}
		}
		if !rearmed {
			t.Fatalf("%s did not request a fresh native source generation", blight.ID)
		}
	}
	finished, err := blightedChaliceEffects(game.Command{Type: "encounter.activate", Objective: "chalice-finished"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	holders := 0
	for _, command := range finished {
		if state, ok := command.State.(HolderSensorState); ok {
			holders++
			if state.Filter != nullSensorReference() {
				t.Fatalf("completion retains holder target demand %s", command.Name)
			}
		}
		if state, ok := command.State.(ObjectInitialState); ok && state.Enabled {
			t.Fatalf("completion retains an enabled blight/floor %s", command.Name)
		}
	}
	if holders != 9 {
		t.Fatalf("completion cleared %d holders, want all 8 miasma plus regeneration", holders)
	}
}
