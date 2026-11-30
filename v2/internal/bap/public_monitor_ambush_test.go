package bap

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"
)

func TestPublicMonitorAmbushIndependentCaptureConstraints(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("testdata/public-monitor-ambushes.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		ActivationBrackets []struct {
			Input, Output int
			Counts        []int16
			OriginalInput struct {
				BodyHex string `json:"body_hex"`
			} `json:"original_input"`
		} `json:"activation_brackets"`
		Suppressed struct {
			Input struct {
				BodyHex string `json:"body_hex"`
			} `json:"input"`
			Consumed []int32 `json:"retained_consumed"`
		} `json:"suppressed_reentry"`
		Consumed struct {
			BodyHex string `json:"body_hex"`
		} `json:"consumed_before_refill"`
		RuntimeSource struct {
			RuntimeObject  struct{ Tag string } `json:"runtime_object"`
			OriginalObject struct{ Tag string } `json:"original_object"`
			Monitors       []struct {
				Index  int
				Config string `json:"config_tag"`
				SHA256 string
				Volume string
			} `json:"monitors"`
			Volume struct{ Tag, SHA256 string } `json:"volume_container"`
		} `json:"runtime_source_join"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.ActivationBrackets) != 4 {
		t.Fatal("missing independent positive brackets")
	}
	if fixture.RuntimeSource.RuntimeObject.Tag != "80ccaeca" || fixture.RuntimeSource.OriginalObject.Tag != "80cc2fbf" ||
		fixture.RuntimeSource.Volume.Tag != "80ccaa4d" || fixture.RuntimeSource.Volume.SHA256 != "7580f0901d4672d5040e25131fde5620562afe8f63193e6f3149de57e4e12da4" || len(fixture.RuntimeSource.Monitors) != 2 {
		t.Fatal("cross-scenario object/volume identity was flattened or omitted")
	}
	for i, monitor := range fixture.RuntimeSource.Monitors {
		binding := steppesMonitorAmbushBindings[i]
		volume := "d7f68da0:58:188"
		if monitor.Index == 61 {
			volume = "d7f68da0:58:141"
		}
		if monitor.Index != binding.Monitor.Index || monitor.Config != binding.MonitorConfigTag || monitor.SHA256 != binding.MonitorConfigSHA256 || monitor.Volume != volume {
			t.Fatal("runtime monitor config/volume does not match the independent source join")
		}
	}
	decode := func(text string) StorySenseUpdate {
		t.Helper()
		body, err := hex.DecodeString(text)
		if err != nil {
			t.Fatal(err)
		}
		update, err := DecodeStorySense(body)
		if err != nil {
			t.Fatal(err)
		}
		return update
	}
	for _, bracket := range fixture.ActivationBrackets {
		found := false
		for _, record := range decode(bracket.OriginalInput.BodyHex).Records {
			if sense, valid := playerMonitorSense(record); valid && sense.AnyMatched && sense.MatchedCount == 1 {
				found = true
			}
		}
		if !found || bracket.Input >= bracket.Output {
			t.Fatal("original input no longer establishes nonempty entry before demand", bracket.Input)
		}
	}
	if update := decode(fixture.Suppressed.Input.BodyHex); len(update.Records) == 0 || !reflect.DeepEqual(fixture.Suppressed.Consumed, []int32{0, 0}) {
		t.Fatal("suppressed re-entry lost its independent outstanding quota")
	}
	found := false
	for _, record := range decode(fixture.Consumed.BodyHex).Records {
		if state, valid := record.SquadState(); valid && record.Sensor == (StorySensorKey{0xd7f68da0, 1, 30}) && reflect.DeepEqual(state.ConsumedByTemplate, []int32{1, 2}) {
			found = true
		}
	}
	if !found {
		t.Fatal("original pre-refill consumed quota changed")
	}
}

func TestPublicMonitorAmbushActualSceneBudgetPartition(t *testing.T) {
	t.Parallel()
	for _, budget := range []int{0, 2, 3, 5, 6, 16} {
		t.Run(fmt.Sprintf("budget%d", budget), func(t *testing.T) {
			_, world := admittedPublicWorldForTest(t, cosmodromePatrolActivity)
			world.selectedCore.PublicWorld.PopulationBudget = budget
			if _, err := world.selectedCore.destinationSensorSnapshot(56, true); err != nil {
				t.Fatal(err)
			}
			scene := world.selectedCore.PublicWorld.Scenes[56]
			if len(scene.Ambushes) != 2 {
				t.Fatal("actual Steppes source did not bind both monitor ambushes")
			}
			reservation := 0
			for _, ambush := range scene.Ambushes {
				for _, count := range ambush.Binding.Increment {
					reservation += int(count)
				}
				demand := scene.Authority[ambush.Binding.Squad].(SquadSensorState)
				if *demand.Generation != 1 || *demand.ObjectiveAttachment != 0 ||
					!reflect.DeepEqual(*demand.DesiredMemberCounts, []int16{0, 0}) {
					t.Fatal("cold ambush was activated or bypassed normal lifetime machinery", demand)
				}
				selector := int32(2)
				if ambush.Binding.Squad.Index == 46 {
					selector = 1
				}
				if demand.Unknown68 == nil || *demand.Unknown68 != selector {
					t.Fatal("source/capture-qualified routing field was omitted")
				}
			}
			ordinary := publicMonitorAmbushReserved(scene)
			if ordinary > max(0, budget-reservation) || ordinary > budget {
				t.Fatal("ordinary source scene spent the reserved ambush capacity", ordinary, budget, reservation)
			}
			if budget == 16 && ordinary == 0 {
				t.Fatal("reservation removed all ordinary Steppes population")
			}
			if _, err := world.selectedCore.destinationSensorSnapshot(48, true); err != nil {
				t.Fatal(err)
			}
			if len(world.selectedCore.PublicWorld.Scenes[48].Ambushes) != 0 {
				t.Fatal("Steppes binding leaked into another public scene")
			}
		})
	}
}
