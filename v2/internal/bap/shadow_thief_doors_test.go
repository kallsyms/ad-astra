package bap

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestShadowPhysicalGateAliasesMatchIndependentPlacements(t *testing.T) {
	path := filepath.Join("..", "..", "..", "testdata", "research", "rpcs3", "analysis",
		"20261010-shadow-depot-overlap", "native-and-placement-v2.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("%x", sha256.Sum256(data)) != "d4cbabe487980f438702785d10929d144d5446107f7aff618267c64e3ea84566" {
		t.Fatal("independent raw placement/native owner fixture changed")
	}
	var fixture struct {
		Placements []struct {
			Name      string `json:"name"`
			Raw       string `json:"placement_raw132"`
			Placement struct {
				Arguments []struct {
					Schema         string `json:"schema"`
					ComponentIndex int    `json:"component_index"`
					DeviceGroup    string `json:"device_group"`
				} `json:"arguments"`
			} `json:"placement"`
		} `json:"placements"`
		Physical []struct {
			Owner string `json:"entity_handle"`
			Live  bool   `json:"sensed_has_live_entity"`
		} `json:"native_physical"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Placements) != len(shadowThiefDoors) || len(fixture.Physical) != 3 {
		t.Fatal("incomplete independent audit")
	}
	raw := map[string][]byte{}
	bindings := map[string]string{}
	for _, placement := range fixture.Placements {
		bytes, err := hex.DecodeString(placement.Raw)
		if err != nil || len(bytes) != 132 || binary.BigEndian.Uint32(bytes[8:12]) != 0x80800906 {
			t.Fatal("invalid authored entity placement", placement.Name, err)
		}
		raw[placement.Name] = bytes
		for _, argument := range placement.Placement.Arguments {
			if argument.Schema == "808028fa" && argument.ComponentIndex == 0 && argument.DeviceGroup != "" {
				if bindings[placement.Name] != "" {
					t.Fatal("ambiguous placed device-group initialization", placement.Name)
				}
				bindings[placement.Name] = argument.DeviceGroup
			}
		}
	}
	for _, name := range shadowThiefDoors {
		if raw[name] == nil {
			t.Fatal("baseline door missing from independent audit", name)
		}
	}
	seen := map[string]bool{}
	for _, gate := range shadowPhysicalGates {
		canonical := raw[gate.Controller]
		for _, alias := range gate.Aliases {
			candidate := raw[alias]
			if seen[alias] || candidate == nil ||
				binary.BigEndian.Uint32(candidate[:4]) != binary.BigEndian.Uint32(canonical[:4]) ||
				!reflect.DeepEqual(candidate[32:44], canonical[32:44]) ||
				bindings[alias] == "" || bindings[alias] != bindings[gate.Controller] {
				t.Fatal("gate alias differs in template/position/device group or is repeated", gate.Name, alias)
			}
			seen[alias] = true
			dot := float64(0)
			for offset := 16; offset < 32; offset += 4 {
				dot += float64(math.Float32frombits(binary.BigEndian.Uint32(candidate[offset:offset+4]))) *
					float64(math.Float32frombits(binary.BigEndian.Uint32(canonical[offset:offset+4])))
			}
			if math.Abs(math.Abs(dot)-1) > 0.000001 {
				t.Fatal("gate alias rotation is not equivalent", gate.Name, alias, dot)
			}
		}
	}
	owners := map[string]bool{}
	for _, physical := range fixture.Physical {
		if !physical.Live || physical.Owner == "ffffffff" || owners[physical.Owner] {
			t.Fatal("native duplicate spawner owners are not distinct live entities", physical)
		}
		owners[physical.Owner] = true
	}
	// A different template at another gate is not a phase alias.
	screen := "phase_launchtubes_main.o_gate_exit_screen"
	if seen[screen] || shadowPhysicalGateController(screen) != screen ||
		binary.BigEndian.Uint32(raw[screen][:4]) == binary.BigEndian.Uint32(raw[shadowPhysicalGates[0].Controller][:4]) {
		t.Fatal("independent launch screen was merged into a physical door gate")
	}
}

func TestShadowPhysicalGatesKeepOneStableSpawner(t *testing.T) {
	core := &selectedAccountCore{Catalog: "shadow-thief"}
	policy := shadowThiefDefinition()
	if err := policy.Checkpoints.Reset(core, "ketch"); err != nil {
		t.Fatal(err)
	}
	assertOwners := func() {
		t.Helper()
		for _, gate := range shadowPhysicalGates {
			for _, alias := range gate.Aliases {
				key := earnedCheckpointSensor(t, core.Catalog, shadowMission, alias, 4)
				state := core.MissionAuthority[key].(ObjectInitialState)
				if state.Enabled != (alias == gate.Controller) {
					t.Fatal("physical gate has an overlapping or missing spawner", gate.Name, alias, state)
				}
			}
		}
	}
	assertOwners()
	project := func(command game.Command) {
		t.Helper()
		sensors, err := shadowThiefEffects(command, nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, sensor := range sensors {
			if sensor.DeviceTargets == nil {
				continue
			}
			key, err := sensor.sensorKey(core.Catalog)
			if err != nil {
				t.Fatal(err)
			}
			state, err := core.deviceTargetState(key, sensor.DeviceTargets)
			if err != nil {
				t.Fatal(err)
			}
			if _, _, err := core.applyMissionSensorCommand(key, state, sensor.Restart, 1); err != nil {
				t.Fatal(err)
			}
		}
		assertOwners()
	}
	for _, encounter := range []string{"walker", "chase", "chase-retreat", "final"} {
		project(game.Command{Type: "encounter.activate", Objective: encounter})
	}
	key := earnedCheckpointSensor(t, core.Catalog, shadowMission,
		"phase_moonbay_chase.depot_entrance_door_object", 4)
	opened := core.MissionAuthority[key].(ObjectInitialState)
	if opened.Arguments[0].Fields.Channel2Target != 1 {
		t.Fatal("earned retreat did not open the sole depot spawner", opened)
	}
	project(game.Command{Type: "encounter.activate", Objective: "chase-retreat"})
	project(game.Command{Type: "encounter.activate", Objective: "final"})
	if !reflect.DeepEqual(opened, core.MissionAuthority[key]) {
		t.Fatal("duplicate phase commands recreated or revised the physical gate")
	}
	for _, gate := range shadowPhysicalGates {
		for _, alias := range gate.Aliases {
			command := shadowThiefDoor(alias, true)
			if command.Name != gate.Controller || command.Restart {
				t.Fatal("phase alias targets another spawner or replaces its lifetime", gate.Name, command)
			}
		}
	}
	if command := shadowThiefDoor("phase_moonbay_pretank.bay_entrance_door_object", true); command.Name != "phase_moonbay_pretank.bay_entrance_door_object" {
		t.Fatal("Walker opening changed its authored entrance controller", command)
	}
}
