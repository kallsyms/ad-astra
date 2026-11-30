package bap

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"math"
	"os"
	"strconv"
	"testing"
)

func TestFirstFirewallPlacementSourcesMatchIndependentRegions(t *testing.T) {
	t.Parallel()
	var fixture struct {
		Providers []struct {
			Name   string `json:"name"`
			Index  int    `json:"index"`
			Arrays struct {
				Hex string `json:"hex"`
			} `json:"placement_arrays_span"`
			Region struct {
				Hex      string    `json:"hex"`
				Position []float64 `json:"position"`
			} `json:"region"`
		} `json:"providers"`
	}
	raw, err := os.ReadFile("../../testdata/research/ps3/analysis/20261015-sleeper/first-firewall-placement-sources.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	scene, err := destinationPackageScene("first-firewall", 136)
	if err != nil {
		t.Fatal(err)
	}
	providers := map[int]bool{}
	for _, provider := range fixture.Providers {
		arrays, err := hex.DecodeString(provider.Arrays.Hex)
		if err != nil || len(arrays) != 20 || binary.BigEndian.Uint32(arrays[:4]) != 0 ||
			binary.BigEndian.Uint32(arrays[8:12]) != 1 {
			t.Fatal("provider is not an independently sourced region-only squad", provider.Name, err)
		}
		region, err := hex.DecodeString(provider.Region.Hex)
		if err != nil || len(region) != 144 || len(provider.Region.Position) != 3 {
			t.Fatal("invalid independent placement region", provider.Name, err)
		}
		for axis, expected := range provider.Region.Position {
			actual := math.Float32frombits(binary.BigEndian.Uint32(region[axis*4 : axis*4+4]))
			if float64(actual) != expected {
				t.Fatal("region label differs from its source bytes", provider.Name, axis)
			}
		}
		sensor, err := scene.sensorNamed("c2348fd9", provider.Name, 1)
		if err != nil || sensor.Index != provider.Index || providers[provider.Index] {
			t.Fatal("placement provider did not resolve uniquely in its owned scene", provider.Name, err)
		}
		providers[provider.Index] = true
	}
	if len(providers) != 14 {
		t.Fatal("installed placement provider set changed", len(providers))
	}
	// These are explicit preservation-policy pairings, independently checked
	// against the source provider indices above. No authored assignment is claimed.
	for name, index := range map[string]int16{
		"sq_minions_a0": 96, "sq_minions_a7": 103, "sq_minions_a8": 104,
		"sq_minions_c10": 105, "sq_minions_c14": 109, "sq_minions_e0": 96,
	} {
		reference, err := firstFirewallPlacementSource(scene, name)
		if err != nil || reference != (SensorReference{firstFirewallCore, 1, index}) {
			t.Fatal("formation slot selected a foreign placement provider", name, reference, err)
		}
	}
	for _, phase := range []string{"waves", "boss"} {
		commands, err := firstFirewallPopulation("current", map[string]any{"scene": "vault", "phase": phase, "wave": float64(0)})
		if err != nil {
			t.Fatal(err)
		}
		for _, command := range commands {
			squad, ok := command.State.(SquadSensorState)
			if !ok {
				continue
			}
			if squad.PlacementSource == nil || squad.PlacementSource.Registry != firstFirewallCore ||
				squad.PlacementSource.Family != 1 || !providers[int(squad.PlacementSource.Index)] {
				t.Fatal("actual population command omitted its owned source placement", command.Name, squad.PlacementSource)
			}
		}
	}
	foreign := scene
	foreign.MapBubble = 18
	if _, err := firstFirewallPlacementSource(foreign, "sq_minions_a0"); err == nil {
		t.Fatal("another scene borrowed the vault placement provider")
	}
	provider, err := scene.sensorNamed("c2348fd9", "spawner00", 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, ambiguous := range []bool{false, true} {
		changed := scene
		changed.Sensors = nil
		for _, sensor := range scene.Sensors {
			if sensor.Key != provider.Key || sensor.Variant != provider.Variant || sensor.Name != provider.Name || ambiguous {
				changed.Sensors = append(changed.Sensors, sensor)
			}
		}
		if ambiguous {
			changed.Sensors = append(changed.Sensors, provider)
		}
		if _, err := firstFirewallPlacementSource(changed, "sq_minions_a0"); err == nil {
			t.Fatal("missing or ambiguous provider was accepted", ambiguous)
		}
	}
}

func TestFirstFirewallFixedBindingsMatchIndependentSource(t *testing.T) {
	t.Parallel()
	path, err := resolveRepoRelativePath("v2/testdata/research/ps3/analysis/20261015-sleeper/first-firewall-fixed-actors.json")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Actors []struct {
			SquadName  string `json:"squad_name"`
			SquadIndex int    `json:"squad_index"`
			ActorName  string `json:"actor_name"`
			ActorIndex int    `json:"actor_index"`
			Member     string `json:"member_name_hash"`
			Combatant  string `json:"resolved_combatant_hash"`
			Binding    struct {
				Hex string `json:"hex"`
			} `json:"actor_binding_span"`
		} `json:"actors"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	scenes, err := firstFirewallSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	if len(fixture.Actors) != 36 {
		t.Fatal("incomplete source actor cohort", len(fixture.Actors))
	}
	for _, actor := range fixture.Actors {
		raw, err := hex.DecodeString(actor.Binding.Hex)
		if err != nil || len(raw) != 40 {
			t.Fatal("invalid independent actor binding bytes", actor.ActorName, err)
		}
		member, err := strconv.ParseUint(actor.Member, 16, 32)
		if err != nil {
			t.Fatal(err)
		}
		combatant, err := strconv.ParseUint(actor.Combatant, 16, 32)
		if err != nil {
			t.Fatal(err)
		}
		if binary.BigEndian.Uint32(raw[:4]) != firstFirewallCore ||
			binary.BigEndian.Uint32(raw[4:8]) != 0x02000000|uint32(actor.ActorIndex) ||
			binary.BigEndian.Uint32(raw[16:20]) != uint32(member) ||
			binary.BigEndian.Uint32(raw[32:36]) != firstFirewallCore ||
			binary.BigEndian.Uint32(raw[36:40]) != 0x01000000|uint32(actor.SquadIndex) {
			t.Fatal("fixture labels disagree with independent fixed-actor bytes", actor.ActorName)
		}
		binding, ok := scenes[136].bindings[StorySensorKey{firstFirewallCore, 2, actor.ActorIndex}]
		wantID := actor.SquadName
		if actor.SquadName == "sq_minions_e0" {
			wantID = "kandorak"
		}
		if !ok || binding.ID != wantID || binding.Name != actor.ActorName ||
			binding.MemberNameHash != uint32(member) || binding.CombatantHash != uint32(combatant) ||
			!binding.RequireDeathWitness {
			t.Fatalf("fixed binding disagrees with source %s: %+v", actor.ActorName, binding)
		}
	}
}

func TestFirstFirewallProjectionUsesOwnedSourceControllersWithoutDuplicateActors(t *testing.T) {
	t.Parallel()
	spec := firstFirewallSpec()
	scenes, err := spec.resolve()
	if err != nil {
		t.Fatal(err)
	}
	for _, resolved := range scenes {
		scene, err := destinationPackageScene(spec.Catalog, resolved.Index)
		if err != nil {
			t.Fatal(err)
		}
		_, commands, err := firstFirewallInitialize(scene)
		if err != nil {
			t.Fatal(err)
		}
		for _, command := range commands {
			if _, err := command.sensorKey(spec.Catalog); err != nil {
				t.Fatal(err)
			}
			if actor, ok := command.State.(ActorSensorState); ok && actor.Enabled {
				t.Fatal("cold scene independently spawned a fixed puzzle Knight")
			}
		}
	}
	for wave, count := range []int{9, 8, 10, 8} {
		commands, err := firstFirewallPopulation("current", map[string]any{"scene": "vault", "phase": "waves", "wave": float64(wave)})
		if err != nil {
			t.Fatal(err)
		}
		population := 0
		for _, command := range commands {
			if actor, ok := command.State.(ActorSensorState); ok && actor.Enabled {
				if command.Name == "sq_minions_e0__ai" {
					t.Fatal("wave also spawned the boss")
				}
				population++
			}
			if squad, ok := command.State.(SquadSensorState); ok && squad.DesiredMemberCounts != nil {
				for _, desired := range *squad.DesiredMemberCounts {
					if desired != 0 {
						t.Fatal("placed actor also received dynamic spawn demand")
					}
				}
			}
		}
		if population != count {
			t.Fatal("puzzle formation has extra or missing Knights", wave, population, count)
		}
	}
}
