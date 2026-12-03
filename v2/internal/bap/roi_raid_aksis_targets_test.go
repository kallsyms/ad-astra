package bap

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestROIRaidAksisVentPairsMatchSevenInstalledControllers(t *testing.T) {
	source := loadROIRaidAksisSource(t)
	var devices struct {
		Controllers []struct {
			Index      int
			Identity   string `json:"placement_identity"`
			Placements []struct {
				Identity string
				Tag      string
				Template string
			} `json:"target_placements"`
		}
	}
	loadROIRaidAksisArtifact(t, "roi-raid-aksis-vent-device-source.json.gz", &devices)
	if len(devices.Controllers) != 7 {
		t.Fatal("all seven device bindings must have unique physical target placements")
	}
	for vent, device := range devices.Controllers {
		if device.Index != 42+2*vent || len(device.Placements) != 1 ||
			device.Identity != device.Placements[0].Identity || device.Placements[0].Tag != fmt.Sprintf("%08x", 0x8179e400+2*vent) ||
			device.Placements[0].Template != fmt.Sprintf("%08x", 0x8179e401+2*vent) {
			t.Fatal("vent controller does not resolve its own exact physical object", device)
		}
	}
	commands := roiRaidAksisVentPairCommands(0b0100101, true)
	if len(commands) != 14 {
		t.Fatal("projection must address all seven exact pairs")
	}
	for vent := range 7 {
		for offset, family := range []int{4, 22} {
			command := commands[vent*2+offset]
			matched := false
			for _, row := range source.Controllers {
				if row.Key == "c51f1499" && row.Variant == family && row.Index == 41+2*vent+offset && row.Name == command.Name {
					want := "8080092e"
					if family == 22 {
						want = "80803087"
					}
					matched = row.Class == want
				}
			}
			if !matched || command.Registry != roiRaidGuardRegistry || command.Family != family {
				t.Fatal("vent projection differs from independently installed pair", command)
			}
		}
	}
}

func TestROIRaidAksisVentTargetsRetainFrozenMasksAndAllocationGenerations(t *testing.T) {
	for _, trial := range []struct {
		name    string
		mask    uint8
		restart bool
	}{
		{"aksis-containment-targets-0-5", 5, true},
		{"aksis-containment-targets-0-4", 4, false},
		{"aksis-containment-targets-0-0", 0, false},
		{"aksis-containment-targets-1-73", 73, true},
		{"aksis-containment-targets-2-127", 127, true},
	} {
		commands, handled, err := roiRaidAksisTargetCommands(game.Command{Type: "encounter.activate", Objective: trial.name},
			map[string]any{"phase": "guard", "containment": map[string]any{"round": float64(2)}})
		if err != nil || !handled {
			t.Fatal("historical frozen target command was reinterpreted from the new round", err)
		}
		for vent := range 7 {
			selected := trial.mask&(1<<vent) != 0
			object := commands[vent*2]
			initial := object.State.(ObjectInitialState)
			if initial.Enabled != selected || object.Restart != trial.restart || (len(initial.Arguments) == 1) != selected ||
				(selected && !initial.Arguments[0].ReportBoundEntity) {
				t.Fatal("selected vent lost its actual bound feedback or allocation fence", trial.name, vent, object)
			}
			want := float32(0)
			if selected {
				want = 1
			}
			if !reflect.DeepEqual(commands[vent*2+1].DeviceTargets, []DeviceChannelTarget{{Channel: 0, Target: want}}) {
				t.Fatal("paired device received a different frozen motion target")
			}
		}
	}
	for _, name := range []string{"aksis-containment-targets-0-7", "aksis-containment-targets-3-0", "aksis-containment-targets-0-128", "aksis-containment-targets-00-1", "aksis-containment-targets-0--1"} {
		if _, _, valid := roiRaidAksisTargetCommand(name); valid {
			t.Fatal("invalid or noncanonical target command accepted", name)
		}
	}
	state := map[string]any{"containment": map[string]any{"round": float64(1), "targets": []any{float64(0), float64(3), float64(6)},
		"nodes": map[string]any{"id:3": true}}}
	commands, err := roiRaidAksisContainmentVentCommands(state, false, false)
	if err != nil {
		t.Fatal(err)
	}
	for vent := range 7 {
		if got := commands[2*vent].State.(ObjectInitialState).Enabled; got != (vent == 0 || vent == 6) {
			t.Fatal("restore reopened a consumed target", fmt.Sprint(vent))
		}
	}
}
