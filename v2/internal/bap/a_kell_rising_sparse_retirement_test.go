package bap

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Byte-exact complete C06 bodies from the owned211 Dock lifetime. Frame2999
// carries the one explicit generation1;3620 carries nonlethal BODY14/seq109;
// 3635 carries BODY0/retired/seq110 with generation absent. No fields are
// rebased in these three actual inputs. Earlier earned progress is scaffolding.
func aKellRisingCapturedSkolasRetirement(t *testing.T) []SelectedAccountRequest {
	t.Helper()
	fixtures := []struct {
		name   string
		frame  int
		hex    string
		sha256 string
	}{
		{name: "birth", frame: 2999, hex: "002a753a7ae0a002b0000000220c9400000003a9d4e9eb83800bc0000000a000000042410000000200", sha256: "d883066f8ab03e0b4eb2c450b96e3a6092976904547b1a642b9d370b306b27e7"},
		{name: "damage", frame: 3620, hex: "002a753a7ae0e002e02f10000006da3c360700d8005c0000003408e4ee2e4a5981f11945803000165cb1e24428400042200000000000000000000000018000020000000000000070", sha256: "446b919d40c5ae704b8c44dcf31488aed5ae39ca97bdba46a23973d5fd1bb0ca"},
		{name: "retirement", frame: 3635, hex: "002a753a7ae0a002a207f9580000006553a9d3d707001701418000003700", sha256: "b2d59c0f0e58f0a8a1c4504bc705d76a2fa4f456e6930b7c91caecca5d2fb45a"},
	}
	var requests []SelectedAccountRequest
	key := StorySensorKey{aKellRisingDock, 2, 11}
	for index, fixture := range fixtures {
		body, err := hex.DecodeString(fixture.hex)
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(body)) != fixture.sha256 {
			t.Fatal("captured complete body changed", fixture.name, fixture.frame, err)
		}
		batch, err := DecodeStorySense(body)
		if err != nil {
			t.Fatal("captured native C06 framing", fixture.name, err)
		}
		var selected []StorySenseRecord
		for _, record := range batch.Records {
			if record.Sensor == key {
				selected = append(selected, record)
			}
		}
		if len(selected) != 1 {
			t.Fatal("captured actor is not unique", fixture.name)
		}
		record := selected[0]
		generation, present := record.NativeFields[0]
		if index == 0 {
			if !present || generation != 1 || record.Sequence != 2 {
				t.Fatal("actual allocation birth changed", record)
			}
		} else if present || record.Sequence != uint32(108+index) ||
			record.NativeFields[8] != []uint64{14, 0}[index-1] ||
			record.NativeFields[10] != uint64(index-1) {
			t.Fatal("actual sparse damage/removal changed", fixture.name, record)
		}
		requests = append(requests, SelectedAccountRequest{Kind: SAKind06, Body: body})
	}
	return requests
}

func TestAKellRisingSkolasSparseRetirement(t *testing.T) {
	scenarios := []string{"actual ordered", "duplicate retirement", "missing birth",
		"full default only", "same sequence", "wrong generation", "authority replacement",
		"Resume", "observation reset", "foreign role"}
	for _, scenario := range scenarios {
		t.Run(scenario, func(t *testing.T) {
			activity, primary, _ := aKellRisingDockPrimary(t)
			core := primary.selectedCore
			key := StorySensorKey{aKellRisingDock, 2, 11}
			demand := core.MissionAuthority[key].(ActorSensorState)
			if demand.Generation == nil || *demand.Generation != 1 || !demand.Enabled ||
				primary.restorationWire().current.Index != 48 {
				t.Fatal("ordinary Dock publication did not establish the captured allocation")
			}
			captured := aKellRisingCapturedSkolasRetirement(t)
			send := func(request SelectedAccountRequest) {
				t.Helper()
				request = NewSelectedAccountRequest(primary.serviceToken, request.Kind, request.Body, 0)
				aKellRisingWalkerHandlerInput(t, primary, request)
			}
			if scenario != "missing birth" {
				send(captured[0])
			}
			if scenario == "full default only" {
				send(SelectedAccountRequest{Kind: SAKind06,
					Body: aKellRisingActorSense(t, key, 1, 109, 15, false)})
			} else {
				send(captured[1])
			}
			want := scenario == "actual ordered" || scenario == "duplicate retirement"
			if scenario != "missing birth" && scenario != "full default only" &&
				activity.game.Snapshot().State["skolasDamaged"] != true {
				t.Fatal("captured real nonlethal damage did not commit before escape")
			}
			performance := core.MissionAuthority[StorySensorKey{aKellRisingDock, 40, 31}].(PerformanceSensorState)
			if want && (performance.Command == nil || performance.Command.Task != 0xd5b8056c) {
				t.Fatal("actual damage did not publish the exact escape performance")
			}
			retirement := captured[2]
			switch scenario {
			case "same sequence":
				batch, err := DecodeStorySense(retirement.Body)
				if err != nil {
					t.Fatal(err)
				}
				var selected *StorySenseRecord
				for index := range batch.Records {
					if batch.Records[index].Sensor == key {
						selected = &batch.Records[index]
					}
				}
				if selected == nil {
					t.Fatal("captured stale-sequence control has no Skolas record")
				}
				selected.Sequence = 109 // Labelled stale-sequence negative only.
				retirement.Body = aKellRisingNativeActorBatch(t, *selected)
			case "wrong generation":
				retirement.Body = aKellRisingActorSense(t, key, 2, 110, 0, true)
			case "authority replacement":
				demand.Generation = resourcePointer(uint32(2))
				core.MissionAuthority[key] = demand
			case "Resume":
				if err := activity.policy.Adapter.Resume(t.Context(), activity, "captured-retirement-after-Resume"); err != nil {
					t.Fatal(err)
				}
			case "observation reset":
				state := activity.game.Snapshot().State
				if err := activity.game.Dispatch(t.Context(), game.Event{
					ID: "captured-retirement-observation-reset", Type: "strike.observation.restarted",
					Data: map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"]},
				}); err != nil {
					t.Fatal(err)
				}
			case "foreign role":
				core.Role = SelectedAccountCurrentWorldStream
			}
			send(retirement)
			state := activity.game.Snapshot().State
			if (state["dockSkolasRemoved"] == true) != want || state["completed"] == true {
				t.Fatal("wrong sparse retirement outcome", scenario, state)
			}
			if want && state["phase"] != "pursuit" {
				t.Fatal("fresh sparse retirement did not release pursuit", state)
			}
			if stats := state["stats"].(map[string]any); stats["kills"] != float64(0) {
				t.Fatal("escape acquired personal kill credit", stats)
			}
			if want {
				revision := activity.game.Snapshot().Revision
				send(retirement)
				if activity.game.Snapshot().Revision != revision {
					t.Fatal("duplicate sparse retirement emitted another transition")
				}
			}
		})
	}
}
