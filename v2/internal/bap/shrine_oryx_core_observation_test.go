package bap

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type shrineColdCoreTrial struct {
	activity      *activityInstance
	main, primary *Session
	join          SelectedAccountRequest
	inputs        map[int][]byte
}

// Cold72 is an explicit constructor choice in this fixture, identical to the
// released continuation's source-named insertion. Admission, publication and
// readiness still pass through the authenticated real request handler.
func newShrineColdCoreTrial(t *testing.T) shrineColdCoreTrial {
	t.Helper()
	shrineOryxRegisterForTest(t)
	definition := activityDefinitions[shrineOryxSelection]
	definition.Global.InitialInsertion = 72
	definition.Global.InitialSpawnHash = 0x21b54d87
	definition.Global.InitialLoad = InitialActivityLoadIdle
	definition.Adapter.Startup = nil
	activityDefinitions[shrineOryxSelection] = definition
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(shrineOryxSelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, shrineOryxSelection); err != nil {
		t.Fatal(err)
	}
	primary, join := admitTriggerReporter(t, main, "shrine-cold-core-primary", 179)
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	runTriggerAdmissionRequest(t, primary, movieCurrentRequest(join, 72, 0x21b54d87))
	raw, err := os.ReadFile("testdata/shrine-oryx-cold-core-order.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Records []struct {
			Frame int    `json:"frame"`
			Hex   string `json:"inner_hex"`
			SHA   string `json:"inner_sha256"`
		} `json:"records"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	inputs := map[int][]byte{}
	for _, row := range fixture.Records {
		body, err := hex.DecodeString(row.Hex)
		if err != nil {
			t.Fatal(err)
		}
		if fmt.Sprintf("%x", sha256.Sum256(body)) != row.SHA {
			t.Fatal("actual input fixture changed", row.Frame)
		}
		if _, err := DecodeStorySense(body); err != nil {
			t.Fatal(err)
		}
		inputs[row.Frame] = body
	}
	if len(inputs) != 3 {
		t.Fatal("actual ordering fixture changed")
	}
	return shrineColdCoreTrial{activity: main.missionInstance(), main: main, primary: primary, join: join, inputs: inputs}
}

func (trial shrineColdCoreTrial) input(t *testing.T, frame int) {
	t.Helper()
	runTriggerAdmissionRequest(t, trial.primary, NewSelectedAccountRequest(trial.primary.serviceToken, SAKind06, trial.inputs[frame], 0))
}

func shrineColdCoreWitness(t *testing.T, trial shrineColdCoreTrial, want bool) {
	t.Helper()
	state := trial.activity.game.Snapshot().State
	if (state["coreLive"] != nil) != want || state["coreRemovalObserved"] == true || state["completed"] == true {
		t.Fatalf("wrong current presence/diagnostic boundary: live=%v removal=%v completed=%v", state["coreLive"], state["coreRemovalObserved"], state["completed"])
	}
	for _, command := range trial.activity.game.Snapshot().Pending {
		if command.Type == "activity.complete" || command.Type == "activity.results" || command.Type == "strike.quest.credit" {
			t.Fatal("presence invented an earned effect", command.Type)
		}
	}
}

func TestShrineOryxColdCoreActualReadyBirthStarted(t *testing.T) {
	for _, restore := range []bool{false, true} {
		t.Run(fmt.Sprintf("restore_%t", restore), func(t *testing.T) {
			trial := newShrineColdCoreTrial(t)
			if restore {
				state := trial.activity.game.Snapshot().State
				if err := trial.activity.game.Dispatch(t.Context(), game.Event{ID: "fixture/shrine", Type: "strike.scene.ready", Data: map[string]any{"id": "shrine", "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"]}}); err != nil {
					t.Fatal(err)
				}
				if err := trial.activity.policy.Adapter.Resume(t.Context(), trial.activity, "cold-core-before-ready"); err != nil {
					t.Fatal(err)
				}
			}
			before := trial.activity.game.Snapshot().State
			trial.input(t, 440)
			if trial.primary.selectedCore.Story.Started {
				t.Fatal("Ready-only acquired Started")
			}
			trial.input(t, 442)
			shrineColdCoreWitness(t, trial, false)
			if trial.activity.game.Snapshot().State["phase"] != before["phase"] {
				t.Fatal("pre-Started presence advanced policy")
			}
			trial.input(t, 481)
			shrineColdCoreWitness(t, trial, true)
			state := trial.activity.game.Snapshot().State
			live := state["coreLive"].(map[string]any)
			if live["generation"] != float64(1) || live["sequence"] != float64(1) || live["observationEpoch"] != state["observationEpoch"] {
				t.Fatal("presence lost native provenance", live)
			}
			revision := trial.activity.game.Snapshot().Revision
			trial.input(t, 481)
			if trial.activity.game.Snapshot().Revision != revision {
				t.Fatal("duplicate Started emitted another reconciliation")
			}
		})
	}
}

func TestShrineOryxColdCoreInvalidation(t *testing.T) {
	cases := []struct {
		name       string
		invalidate func(*testing.T, shrineColdCoreTrial)
	}{
		{"newer_absence", func(t *testing.T, x shrineColdCoreTrial) {
			demand := x.primary.selectedCore.MissionAuthority[shrineOryxCoreKey].(ObjectInitialState)
			body := carryRecoverySenseBatch(StorySenseRecord{Sensor: shrineOryxCoreKey, State: demand.Generation, Enabled: false, Sequence: 2, Values: []StoryValue{{Schema: 0x80800478, BoundEntity: &ObjectBoundEntitySenseState{}}}})
			runTriggerAdmissionRequest(t, x.primary, NewSelectedAccountRequest(x.primary.serviceToken, SAKind06, body, 0))
		}},
		{"newer_missing_getter", func(t *testing.T, x shrineColdCoreTrial) {
			demand := x.primary.selectedCore.MissionAuthority[shrineOryxCoreKey].(ObjectInitialState)
			body := carryRecoverySenseBatch(StorySenseRecord{Sensor: shrineOryxCoreKey, State: demand.Generation, Enabled: true, Sequence: 2})
			runTriggerAdmissionRequest(t, x.primary, NewSelectedAccountRequest(x.primary.serviceToken, SAKind06, body, 0))
		}},
		{"duplicate_core_records", func(t *testing.T, x shrineColdCoreTrial) {
			demand := x.primary.selectedCore.MissionAuthority[shrineOryxCoreKey].(ObjectInitialState)
			record := StorySenseRecord{Sensor: shrineOryxCoreKey, State: demand.Generation, Enabled: true, Sequence: 2, Values: []StoryValue{{Schema: 0x80800478, BoundEntity: &ObjectBoundEntitySenseState{}}}}
			body := carryRecoverySenseBatch(record, record)
			runTriggerAdmissionRequest(t, x.primary, NewSelectedAccountRequest(x.primary.serviceToken, SAKind06, body, 0))
		}},
		{"duplicate_getter", func(t *testing.T, x shrineColdCoreTrial) {
			demand := x.primary.selectedCore.MissionAuthority[shrineOryxCoreKey].(ObjectInitialState)
			value := StoryValue{Schema: 0x80800478, BoundEntity: &ObjectBoundEntitySenseState{}}
			body := carryRecoverySenseBatch(StorySenseRecord{Sensor: shrineOryxCoreKey, State: demand.Generation,
				Enabled: true, Sequence: 2, Values: []StoryValue{value, value}})
			runTriggerAdmissionRequest(t, x.primary, NewSelectedAccountRequest(x.primary.serviceToken, SAKind06, body, 0))
		}},
		{"observation_restart", func(t *testing.T, x shrineColdCoreTrial) {
			if err := x.activity.policy.Adapter.Resume(t.Context(), x.activity, "invalidate-cold-core"); err != nil {
				t.Fatal(err)
			}
		}},
		{"restart_then_old_input_replay", func(t *testing.T, x shrineColdCoreTrial) {
			if err := x.activity.policy.Adapter.Resume(t.Context(), x.activity, "cold-core-old-replay"); err != nil {
				t.Fatal(err)
			}
			x.input(t, 440)
			x.input(t, 442)
		}},
		{"authority_reset", func(t *testing.T, x shrineColdCoreTrial) {
			if err := x.activity.projectStoryCommands(t.Context(), "fixture-core-reset", []storySensorCommand{{Role: 1, Registry: shrineOryxReactor, Name: "sp_specops_reactor.o_reactor_core", Family: 4, Restart: true, State: ObjectInitialState{Enabled: true, Arguments: []ObjectInitialArgument{{ReportBoundEntity: true}}}}}); err != nil {
				t.Fatal(err)
			}
		}},
		{"join_replacement", func(_ *testing.T, x shrineColdCoreTrial) { x.primary.resourceJoinGeneration++ }},
		{"new_core_with_inherited_senses", func(_ *testing.T, x shrineColdCoreTrial) {
			next := *x.primary.selectedCore
			x.primary.selectedCore = &next
		}},
		{"withdrawn_core", func(_ *testing.T, x shrineColdCoreTrial) { x.primary.selectedCore.PeerWithdrawn = true }},
		{"different_current", func(t *testing.T, x shrineColdCoreTrial) {
			runTriggerAdmissionRequest(t, x.primary, movieCurrentRequest(x.join, 104, EmptyDefinitionHash))
		}},
		{"scene_reentry", func(t *testing.T, x shrineColdCoreTrial) {
			state := x.activity.game.Snapshot().State
			if err := x.activity.game.Dispatch(t.Context(), game.Event{ID: "fixture/reentry", Type: "strike.scene.ready", Data: map[string]any{"id": "wisdom", "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"]}}); err != nil {
				t.Fatal(err)
			}
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			trial := newShrineColdCoreTrial(t)
			trial.input(t, 440)
			trial.input(t, 442)
			if cache := getActivityExtension[shrineOryxCoreObservationCache](&trial.primary.selectedCore.extensions); cache == nil || cache.pending == nil {
				t.Fatal("invalidation fixture lacks the actual pending birth")
			}
			c.invalidate(t, trial)
			// Use the owned adapter directly for deliberately invalid transport seams;
			// positive admission above and the actual Started body remain real handlers.
			if c.name == "join_replacement" || c.name == "withdrawn_core" {
				if err := trial.activity.policy.Adapter.Input(t.Context(), trial.activity, trial.primary, NewSelectedAccountRequest(trial.primary.serviceToken, SAKind06, trial.inputs[481], 0)); err != nil {
					t.Fatal(err)
				}
			} else {
				trial.input(t, 481)
			}
			shrineColdCoreWitness(t, trial, false)
			if cache := getActivityExtension[shrineOryxCoreObservationCache](&trial.primary.selectedCore.extensions); cache != nil && cache.pending != nil {
				t.Fatal("invalidated evidence remained pending", c.name)
			}
		})
	}
}

func TestShrineOryxColdCorePreReadyInputIsNotBorrowed(t *testing.T) {
	trial := newShrineColdCoreTrial(t)
	trial.input(t, 442)
	trial.input(t, 440)
	trial.input(t, 481)
	shrineColdCoreWitness(t, trial, false)
}

func TestShrineOryxColdCoreFailedStartedWriteRetainsEvidence(t *testing.T) {
	trial := newShrineColdCoreTrial(t)
	trial.input(t, 440)
	trial.input(t, 442)
	connection := trial.primary.conn.(*storyPartialWriteConn)
	connection.fail = true
	request := NewSelectedAccountRequest(trial.primary.serviceToken, SAKind06, trial.inputs[481], 0)
	err := trial.primary.handleGeneratedStory(trial.primary.lifetime, request)
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("failed whole startup write did not refuse", err)
	}
	shrineColdCoreWitness(t, trial, false)
	cache := getActivityExtension[shrineOryxCoreObservationCache](&trial.primary.selectedCore.extensions)
	if cache == nil || cache.pending == nil || cache.pending.Sequence != 1 {
		t.Fatal("failed startup publication discarded received evidence")
	}
	connection.fail = false
	trial.input(t, 481)
	shrineColdCoreWitness(t, trial, true)
}
