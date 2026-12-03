package bap

import (
	"compress/gzip"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestROIRaidContainmentVentFeedbackUsesInstalledSelectedLives(t *testing.T) {
	file, err := os.Open("../../../progress_logs/ps4-port/roi-raid-aksis-source.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	input, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	var source struct {
		Controllers []struct {
			Key, Name  string
			Variant    int
			Index      int
			Map        int `json:"map_bubble"`
			Placements []struct {
				Template string
			}
		}
	}
	if err := json.NewDecoder(input).Decode(&source); err != nil {
		t.Fatal(err)
	}
	ventKeys := map[string]StorySensorKey{}
	for _, controller := range source.Controllers {
		if controller.Key != "c51f1499" || controller.Variant != 4 || controller.Map != 9 || len(controller.Placements) != 1 {
			continue
		}
		ventKeys[controller.Placements[0].Template] = StorySensorKey{roiRaidGuardRegistry, controller.Variant, controller.Index}
	}
	selected, selectedOK := ventKeys["8179e401"]
	other, otherOK := ventKeys["8179e405"]
	if !selectedOK || !otherOK {
		t.Fatal("independent installed source lacks the vent placements")
	}
	for _, trial := range []string{"same-batch-retirement", "cold-zero", "unselected-vent", "wrong-generation", "wrong-load", "wrong-placement", "replacement-join", "uncommitted-terminal", "absent-bound-value", "unrequested-bound-value", "pending-new-round"} {
		t.Run(trial, func(t *testing.T) {
			activity, session := roiRaidInputFixture(t, "guard")
			roiRaidAdmitPlayerFixture(activity, session)
			session.resourceJoinGeneration = 1
			core := session.selectedCore
			key := selected
			if trial == "unselected-vent" {
				key = other
			}
			now := time.Now()
			if err := activity.game.Dispatch(t.Context(), game.Event{ID: "test-targets", Type: "roi.containment.targets", Data: map[string]any{
				"epoch": 1, "round": 0, "nodes": []int{0, 1}, "source": "test-policy", "sequence": 1, "generation": 1, "atUnixMilli": now.UnixMilli(),
			}}); err != nil {
				t.Fatal(err)
			}
			if trial != "pending-new-round" {
				if err := activity.game.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
					t.Fatal(err)
				}
			}
			core.MissionAuthority[key] = ObjectInitialState{Enabled: true, Generation: 7,
				Arguments: []ObjectInitialArgument{{ReportBoundEntity: true}}}
			positive := StorySenseRecord{Sensor: key, Sequence: 10, State: 7, Enabled: true,
				Values: []StoryValue{{Schema: 0x80800478, BoundEntity: &ObjectBoundEntitySenseState{}}}}
			terminal := positive
			terminal.Sequence, terminal.Enabled = 11, false
			send := func(loadEpoch byte, records ...StorySenseRecord) {
				t.Helper()
				body := carryRecoverySenseBatch(records...)
				writeMSBUintBits(body, 0, 10, uint64(loadEpoch)<<1)
				update, err := decodeStorySenseForBuild(body, bapwire.ClientBuildOrbis56578)
				if err != nil || len(update.Records) != len(records) {
					t.Fatalf("encoded F4 envelope failed: %v", err)
				}
				core.freshObjectSenses = map[committedObjectSenseKey]time.Time{}
				for i, record := range update.Records {
					if !record.Enabled && trial == "uncommitted-terminal" {
						continue
					}
					core.freshObjectSenses[committedObjectSenseKey{record.Sensor, record.Sequence, i}] = now
					core.Senses[record.Sensor] = record
				}
				roiRaidDispatchInput(t, activity, session, NewSelectedAccountRequest(session.serviceToken, SAKind06, body, 0))
			}
			switch trial {
			case "same-batch-retirement":
				send(3, positive, terminal)
			case "cold-zero":
				send(3, terminal)
			default:
				send(3, positive)
				load := byte(3)
				switch trial {
				case "wrong-generation":
					terminal.State++
				case "wrong-load":
					load++
				case "wrong-placement":
					terminal.Counter++
				case "replacement-join":
					session.resourceJoinGeneration++
				case "absent-bound-value":
					terminal.Values = nil
				case "unrequested-bound-value":
					core.MissionAuthority[key] = ObjectInitialState{Enabled: true, Generation: 7}
				}
				send(load, terminal)
			}
			state := activity.game.Snapshot().State
			containment := state["containment"].(map[string]any)
			vents, _ := containment["nativeVents"].(map[string]any)
			observation, _ := vents["id:0"].(map[string]any)
			if (trial == "cold-zero" || trial == "unselected-vent" || trial == "pending-new-round") && len(vents) != 0 {
				t.Fatal("unqualified vent feedback established a bound lifetime", vents)
			}
			if (observation["dead"] == true) != (trial == "same-batch-retirement") {
				t.Fatalf("bound vent retirement has wrong qualification: %v", observation)
			}
			if trial == "same-batch-retirement" {
				if observation["liveSequence"] != float64(10) || observation["sequence"] != float64(11) {
					t.Fatal("same-batch baseline/terminal chronology was lost", observation)
				}
				now = now.Add(time.Second)
				send(3, terminal)
				after := activity.game.Snapshot().State["containment"].(map[string]any)["nativeVents"].(map[string]any)["id:0"].(map[string]any)
				if after["at"] != observation["at"] {
					t.Fatal("duplicate refreshed the original retirement receipt", after)
				}
			}
			if containment["round"] != float64(0) || len(containment["nodes"].(map[string]any)) != 0 || state["phaseCleared"] == true {
				t.Fatal("target-side observation awarded impact credit", containment)
			}
		})
	}
}
