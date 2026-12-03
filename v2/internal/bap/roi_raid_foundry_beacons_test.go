package bap

import (
	"compress/gzip"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestROIRaidFoundryBeaconsUseActualPlacedContactPolarity(t *testing.T) {
	file, err := os.Open("../../../progress_logs/ps4-port/roi-raid-encounter-source.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	var encounter struct {
		Controllers []struct {
			Key, Name  string
			Index      int
			Token      string `json:"object_token"`
			Map        int    `json:"map_bubble"`
			Placements []struct {
				Template string
			}
		}
	}
	if err := json.NewDecoder(reader).Decode(&encounter); err != nil {
		t.Fatal(err)
	}
	planned, err := roiRaidFoundryBeaconCommands(true, nil)
	if err != nil || len(planned) != 40 {
		t.Fatal("opening did not account for every possible source allocation", err)
	}
	selected := make(map[string]bool)
	for _, command := range planned {
		matches := 0
		for _, source := range encounter.Controllers {
			if source.Key != "9248431d" || source.Name != command.Name {
				continue
			}
			matches++
			if source.Map != 21 || source.Token != "811c9dc5" || len(source.Placements) != 1 || source.Placements[0].Template != "8179eea1" {
				t.Fatal("beacon no longer joins its actual empty-token native template", source.Name)
			}
		}
		if matches != 1 || !command.Restart {
			t.Fatal("beacon lacks a unique source placement or fresh opening allocation", command.Name)
		}
		state, ok := command.State.(ObjectInitialState)
		if !ok {
			t.Fatal("beacon is not an actual F4 publication")
		}
		if !state.Enabled {
			continue
		}
		pool := strings.Split(command.Name, "[")[0]
		if selected[pool] || !strings.HasSuffix(command.Name, "[0]") {
			t.Fatal("opening selected multiple or undeclared placements in one pool", command.Name)
		}
		selected[pool] = true
		var requested, motion bool
		for _, argument := range state.Arguments {
			requested = requested || argument.ReportBoundEntity
			if fields := argument.Fields; fields != nil {
				motion = fields.Channel2Revision == 1 && fields.Channel2ImmediateRevision == 1 && fields.Channel2Target == 0 &&
					fields.Channel0Revision == 0 && fields.Channel1Revision == 0
			}
		}
		if !requested || !motion {
			t.Fatal("beacon does not request its real bound entity at contact position0", command.Name)
		}
	}
	if len(selected) != 4 {
		t.Fatal("opening did not select one source beacon in each of four pools")
	}

	raw, err := os.ReadFile("../../../progress_logs/ps4-port/roi-raid-foundry-operands.json")
	if err != nil {
		t.Fatal(err)
	}
	var operands struct {
		Components map[string]struct {
			Triggers []struct {
				Index      int
				Range      []float64
				InputIndex int `json:"input_index"`
				Children   []struct{ Namespace, Index int }
			}
			OneShots []struct {
				Index  int
				Offset int
				Kind   int `json:"dispatch_kind"`
			} `json:"one_shots"`
			Inputs []struct {
				Name string `json:"name_hash"`
			}
		}
	}
	if err := json.Unmarshal(raw, &operands); err != nil {
		t.Fatal(err)
	}
	event := operands.Components["8179eee7"]
	if len(event.Inputs) != 1 || event.Inputs[0].Name != "6d408b83" || len(event.Triggers) != 7 ||
		len(event.Triggers[1].Range) != 2 || event.Triggers[1].Range[1] != 0 || event.Triggers[1].InputIndex != 0 {
		t.Fatal("source beacon contact no longer selects device_position<=0")
	}
	for _, edge := range []struct{ From, Namespace, To int }{{1, 0, 2}, {2, 0, 3}, {3, 2, 3}} {
		found := false
		for _, child := range event.Triggers[edge.From].Children {
			found = found || child.Namespace == edge.Namespace && child.Index == edge.To
		}
		if !found {
			t.Fatal("source beacon contact scheduling edge changed", edge)
		}
	}
	if len(event.OneShots) < 4 || event.OneShots[3].Offset != 0x1200 || event.OneShots[3].Kind != 26 {
		t.Fatal("position0 branch no longer reaches the qualified native contact action")
	}
}

func TestROIRaidFoundryRetreatAndWipeRetireAllBeacons(t *testing.T) {
	for _, effect := range []string{"foundry-retreat", "raid-wipe"} {
		commands, handled, err := roiRaidFoundryCommands(game.Command{Type: "encounter.activate", Objective: effect},
			map[string]any{"phase": "foundry", "sceneEpoch": float64(1)})
		if err != nil || !handled {
			t.Fatal(effect, err)
		}
		retired := 0
		for _, command := range commands {
			if !strings.Contains(command.Name, "_beacon[") {
				continue
			}
			state, ok := command.State.(ObjectInitialState)
			if !ok || state.Enabled || !command.Restart || len(state.Arguments) != 0 {
				t.Fatal("retirement leaves a usable or prior-lifetime beacon", effect, command.Name)
			}
			retired++
		}
		if retired != 40 {
			t.Fatal("retirement omitted a possible source beacon allocation", effect, retired)
		}
	}
}
