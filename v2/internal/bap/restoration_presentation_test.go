package bap

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"testing"
	"testing/synctest"
	"time"
)

func mustJSONRestorationObservations(t *testing.T, observations []retailPresentationObservation) string {
	t.Helper()
	var emissions []map[string]any
	for _, observation := range observations {
		if observation.Key.Key != 0x0de80b0d {
			continue
		}
		emissions = append(emissions, map[string]any{"controller_key": fmt.Sprintf("%08x:%d:%d", observation.Key.Key, observation.Key.Variant, observation.Key.Index),
			"marker": observation.State.Marker, "arguments": observation.State.Arguments, "source": "actual_selected_writer",
			"header_sequence": observation.Header, "start_tick": observation.State.StartTick, "refresh": observation.Refresh})
	}
	data, err := json.Marshal(map[string]any{"runtime_kind": "offline_contract_driver", "presentation_emissions": emissions,
		"limits": []string{"Actual registered script, projector and selected writer; synthetic clock is not registered to recording clock", "No native audibility claim"}})
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

var restorationWarpPresentationKeys = []StorySensorKey{
	{0x0de80b0d, 5, 15}, {0x0de80b0d, 5, 16}, {0x0de80b0d, 5, 1},
}

func restorationNetworkTrial(t *testing.T) (*retailPresentationTrial, retailPresentationSegment) {
	t.Helper()
	segment := loadRetailPresentationSegment(t, "restoration-network-ack.json", "restoration-network-target-acknowledgment")
	short := earthMoonRetailIncident(t, segment, 3262, 2934)
	trial := newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "restoration", Selection: restorationActivity, Scenes: map[int]int32{1: 56, 2: 56},
		OwnerCharacterKey: 0x200000000ef35ec8,
		CutoffState:       map[string]any{"phase": "access_cosmodrome_network", "scene": "route-7-0", "sceneEpoch": 1, "observationEpoch": 0},
		CutoffEvidence:    []string{"original3215 player and3262 owned network interaction; earlier ship scan remains outside this bounded case"},
		OriginUS:          short.TimestampUS,
	})
	trial.Observe(t, 1, earthMoonRetailPlayerInput(t, segment, 3215))
	return trial, segment
}

func restorationAcceptNetwork(t *testing.T, trial *retailPresentationTrial, segment retailPresentationSegment) {
	t.Helper()
	trial.Input(t, 2, earthMoonRetailIncident(t, segment, 3262, 2934))
	trial.Input(t, 2, earthMoonRetailIncident(t, segment, 3262, 2805))
	trial.Input(t, 2, earthMoonRetailInput(t, segment, 3262, SAKind06))
}

func restorationAssertNetworkTarget(t *testing.T, trial *retailPresentationTrial, revision int32, target float32) {
	t.Helper()
	s := trial.sessions[2]
	s.mu.Lock()
	object, ok := trial.activity.publishedObjectState(s, s.selectedCore, StorySensorKey{0xd7f68da0, 4, 53})
	s.mu.Unlock()
	if !ok || !object.Enabled || object.Generation <= 0 {
		t.Fatal("network object lacks published owned lifetime", object)
	}
	for _, argument := range object.Arguments {
		if argument.Fields != nil && argument.Fields.Channel2Revision == revision && argument.Fields.Channel2Target == target {
			return
		}
	}
	t.Fatal("network publication has wrong target/revision", object)
}

func TestRestorationRetailNetworkTargetAcknowledgment(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		trial, segment := restorationNetworkTrial(t)
		mark := trial.Mark()
		restorationAcceptNetwork(t, trial, segment)
		trial.AssertNone(t, mark, restorationWarpPresentationKeys...)
		restorationAssertNetworkTarget(t, trial, 2, 1)
		if state := trial.activity.game.Snapshot().State; state["phase"] != "find_warp_drive" || state["networkPresentationPending"] != true {
			t.Fatal("presentation must not delay the earned gameplay phase", state)
		}
		// The earlier revision1/target0.1 echo cannot release the presentation.
		trial.Input(t, 2, earthMoonRetailInput(t, segment, 3274, SAKind06))
		trial.AssertNone(t, mark, restorationWarpPresentationKeys...)
		restorationAssertNetworkTarget(t, trial, 2, 1)
		trial.Input(t, 2, earthMoonRetailInput(t, segment, 3313, SAKind06))
		anchors := earthMoonRetailAnchors(t, segment, 3317, 0x0de80b0d)
		trial.Assert(t, mark, restorationWarpPresentationKeys, anchors...)
		earthMoonAssertRetailNativeAge(t, trial, mark, anchors)
		restorationAssertNetworkTarget(t, trial, 3, 0)
		var prior []retailPresentationObservation
		for _, observation := range trial.Observations()[mark:] {
			for _, key := range restorationWarpPresentationKeys {
				if observation.Key == key {
					prior = append(prior, observation)
				}
			}
		}
		mark = trial.Mark()
		trial.Input(t, 2, earthMoonRetailInput(t, segment, 3313, SAKind06))
		trial.AssertNone(t, mark, restorationWarpPresentationKeys...)
		time.Sleep(time.Second)
		trial.Refresh(t, 1)
		for _, before := range prior {
			found := false
			for _, after := range trial.Observations()[mark:] {
				if after.Refresh && after.Key == before.Key {
					assertRetailPresentationRetainedAge(t, before, after)
					found = true
				}
			}
			if !found {
				t.Fatal("refresh omitted earned presentation", before.Key)
			}
		}
		t.Logf("RESTORATION_NETWORK_RUNTIME %s", mustJSONRestorationObservations(t, trial.Observations()))
	})
}

func restorationNetworkInput(t *testing.T, trial *retailPresentationTrial, input retailPresentationInput) error {
	t.Helper()
	trial.AdvanceTo(t, input.TimestampUS)
	s, request := trial.request(t, 2, input)
	if _, err := s.destinationCoreSensorFeedback(request); err != nil {
		return err
	}
	trial.activity.mu.Lock()
	defer trial.activity.mu.Unlock()
	return trial.activity.input(trial.ctx, s, request)
}

func TestRestorationNetworkAcknowledgmentRequiresPublishedTarget(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		trial, segment := restorationNetworkTrial(t)
		ack := earthMoonRetailInput(t, segment, 3313, SAKind06)
		mark := trial.Mark()
		// A decoded-looking acknowledgment before the interaction cannot earn
		// either the script's pending continuation or a published target.
		trial.Input(t, 2, ack)
		trial.AssertNone(t, mark, restorationWarpPresentationKeys...)
		if trial.activity.game.Snapshot().State["networkPresentationEarned"] == true {
			t.Fatal("unearned target echo advanced the script")
		}
	})
	t.Run("failed interaction publication", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			trial, segment := restorationNetworkTrial(t)
			trial.Input(t, 2, earthMoonRetailIncident(t, segment, 3262, 2934))
			trial.Input(t, 2, earthMoonRetailIncident(t, segment, 3262, 2805))
			mark := trial.Mark()
			trial.connections[2].fail.Store(true)
			if err := restorationNetworkInput(t, trial, earthMoonRetailInput(t, segment, 3262, SAKind06)); !errors.Is(err, io.ErrClosedPipe) {
				t.Fatal("original publication control did not fail at the writer", err)
			}
			trial.AssertNone(t, mark, restorationWarpPresentationKeys...)
			_, request := trial.request(t, 2, earthMoonRetailInput(t, segment, 3313, SAKind06))
			update, err := DecodeStorySense(request.Body)
			if err != nil {
				t.Fatal(err)
			}
			if trial.activity.restorationCommittedNetworkAcknowledgment(trial.sessions[2], update) {
				t.Fatal("prepared/unwritten target accepted acknowledgment")
			}
			trial.connections[2].fail.Store(false)
			if err := trial.activity.drain(trial.ctx); err != nil {
				t.Fatal(err)
			}
			restorationAssertNetworkTarget(t, trial, 2, 1)
			trial.Input(t, 2, earthMoonRetailInput(t, segment, 3313, SAKind06))
			trial.Assert(t, mark, restorationWarpPresentationKeys, earthMoonRetailAnchors(t, segment, 3317, 0x0de80b0d)...)
		})
	})
}

func TestRestorationNetworkAcknowledgmentRequiresFreshCommittedReport(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		trial, segment := restorationNetworkTrial(t)
		restorationAcceptNetwork(t, trial, segment)
		ack := earthMoonRetailInput(t, segment, 3313, SAKind06)
		// An explicitly separated decoder-boundary control: commit the packet
		// without dispatch, then present its already retained sequence again.
		// The actual ingress must clear the fresh-receipt map for that duplicate.
		trial.Observe(t, 2, ack)
		mark := trial.Mark()
		trial.Input(t, 2, ack)
		trial.AssertNone(t, mark, restorationWarpPresentationKeys...)
		restorationAssertNetworkTarget(t, trial, 2, 1)
		if trial.activity.game.Snapshot().State["networkPresentationPending"] != true {
			t.Fatal("stale retained report earned continuation")
		}
	})
}

func TestRestorationNetworkAcknowledgmentSurvivesUnrelatedPendingOutput(t *testing.T) {
	t.Parallel()
	for _, role := range []int{1, 2} {
		t.Run(fmt.Sprint("pending-role=", role), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial, segment := restorationNetworkTrial(t)
				restorationAcceptNetwork(t, trial, segment)
				var commands []storySensorCommand
				// These existing source commands are explicit publication-boundary
				// controls, not a claim that retail repeats this unrelated output.
				effect := "objective.complete/restoration_network"
				if role == 2 {
					effect = "objective.activate/restoration_warp_drive"
				}
				all, err := storyEffectCommands(effect)
				if err != nil {
					t.Fatal(err)
				}
				for _, command := range all {
					if role == 1 && command.Name == "seq_d_o2_s05" || role == 2 && command.Name == "o_m0_5_map_marker" {
						commands = append(commands, command)
					}
				}
				if len(commands) != 1 {
					t.Fatal("unrelated pending-output control lacks its exact source command", commands)
				}
				trial.connections[role].fail.Store(true)
				if err := trial.activity.projectStoryCommands(trial.ctx, "unrelated-output", commands); !errors.Is(err, io.ErrClosedPipe) {
					t.Fatal("unrelated output did not fail at actual writer", err)
				}
				restorationAssertNetworkTarget(t, trial, 2, 1)
				mark := trial.Mark()
				if err := restorationNetworkInput(t, trial, earthMoonRetailInput(t, segment, 3313, SAKind06)); !errors.Is(err, errStoryStreamPending) {
					t.Fatal("input did not preserve the existing pending delivery boundary", err)
				}
				state := trial.activity.game.Snapshot().State
				if state["networkPresentationEarned"] != true || state["networkPresentationPending"] != false {
					t.Fatal("fresh acknowledgment of published target was lost behind unrelated output", state)
				}
				trial.AssertNone(t, mark, restorationWarpPresentationKeys...)
				trial.connections[role].fail.Store(false)
				if err := trial.activity.projectStoryCommands(trial.ctx, "unrelated-output", commands); err != nil {
					t.Fatal("frozen unrelated output retry", err)
				}
				if err := trial.activity.drain(trial.ctx); err != nil {
					t.Fatal("durable acknowledgment outbox did not resume", err)
				}
				trial.Assert(t, mark, restorationWarpPresentationKeys, earthMoonRetailAnchors(t, segment, 3317, 0x0de80b0d)...)
				restorationAssertNetworkTarget(t, trial, 3, 0)
			})
		})
	}
}

func TestRestorationNetworkAcknowledgmentRetriesFrozenPresentation(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		trial, segment := restorationNetworkTrial(t)
		restorationAcceptNetwork(t, trial, segment)
		mark := trial.Mark()
		trial.connections[1].fail.Store(true)
		if err := restorationNetworkInput(t, trial, earthMoonRetailInput(t, segment, 3313, SAKind06)); !errors.Is(err, io.ErrClosedPipe) {
			t.Fatal("presentation publication control did not fail", err)
		}
		trial.AssertNone(t, mark, restorationWarpPresentationKeys...)
		// MissionAuthority also contains the prepared reset. The actual write
		// receipt, not that prepared state, establishes what reached the world.
		worldPending := false
		for _, plan := range trial.activity.storyPending {
			for _, batch := range plan.batches {
				if batch.role == 2 {
					worldPending = true
					if batch.receipt != nil && batch.receipt.written.Load() {
						t.Fatal("world reset was written after failed preceding presentation")
					}
				}
			}
		}
		if !worldPending || !trial.sessions[2].selectedCore.MissionPublishing {
			t.Fatal("failed ordered publication did not retain its world reset")
		}
		restorationAssertNetworkTarget(t, trial, 2, 1)
		prepared := trial.sessions[1].selectedCore.MissionAuthority[StorySensorKey{0x0de80b0d, 5, 1}].(SequenceSensorState)
		trial.connections[1].fail.Store(false)
		time.Sleep(time.Second)
		if err := trial.activity.drain(trial.ctx); err != nil {
			t.Fatal(err)
		}
		trial.Assert(t, mark, restorationWarpPresentationKeys, earthMoonRetailAnchors(t, segment, 3317, 0x0de80b0d)...)
		restorationAssertNetworkTarget(t, trial, 3, 0)
		for _, observation := range trial.Observations()[mark:] {
			if observation.Key == (StorySensorKey{0x0de80b0d, 5, 1}) && !equalRetailPresentationState(observation.State, prepared, true) {
				t.Fatal("writer retry resampled the frozen music activation", prepared, observation)
			}
		}
	})
}

func TestRestorationNetworkTargetAcknowledgmentLifetimeAndFields(t *testing.T) {
	t.Parallel()
	segment := loadRetailPresentationSegment(t, "restoration-network-ack.json", "restoration-network-target-acknowledgment")
	ack := earthMoonRetailInput(t, segment, 3313, SAKind06)
	inner := retailPresentationBytes(t, ack.InnerHex, ack.InnerSHA256, ack.ID)
	update, err := DecodeStorySense(inner[4:])
	if err != nil || len(update.Records) != 1 {
		t.Fatal("independent original acknowledgment changed", err)
	}
	commands, err := storyEffectCommands("objective.complete/restoration_network")
	if err != nil {
		t.Fatal(err)
	}
	var demand ObjectInitialState
	for _, command := range commands {
		if object, ok := command.State.(ObjectInitialState); ok && command.Name == "obj_placement_m0_5_o2._object" && object.Arguments[1].Fields.Channel2Revision == 2 {
			demand = object
		}
	}
	demand.Generation = 1
	if !restorationNetworkTargetAcknowledged(update.Records[0], demand) {
		t.Fatal("original acknowledgment does not match published source targets")
	}
	for _, change := range []struct {
		name string
		edit func(*StorySenseRecord)
	}{
		{"old lifetime", func(r *StorySenseRecord) { r.State = 0 }},
		{"future lifetime", func(r *StorySenseRecord) { r.State = 2 }},
		{"zero sequence", func(r *StorySenseRecord) { r.Sequence = 0 }},
		{"removed entity", func(r *StorySenseRecord) { r.Enabled = false }},
		{"wrong placement", func(r *StorySenseRecord) { r.Counter = 1 }},
		{"wrong revision", func(r *StorySenseRecord) { r.Values[1].Integers[4] = 1 }},
		{"different target", func(r *StorySenseRecord) { r.Values[1].Reals[2] = 0.1 }},
	} {
		t.Run(change.name, func(t *testing.T) {
			data, _ := json.Marshal(update.Records[0])
			var record StorySenseRecord
			if err := json.Unmarshal(data, &record); err != nil {
				t.Fatal(err)
			}
			change.edit(&record)
			if restorationNetworkTargetAcknowledged(record, demand) {
				t.Fatal("unqualified target acknowledgment accepted", record)
			}
		})
	}
}

func restorationReplacePrimary(t *testing.T, trial *retailPresentationTrial) *Session {
	t.Helper()
	old := trial.sessions[1]
	old.closed.Store(true)
	session, request := admitGeneratedMissionForTest(t, trial.main, t.Name()+"/replacement", restorationActivity, 5678)
	if err := session.attachGeneratedMission("restoration"); err != nil {
		t.Fatal(err)
	}
	core := session.selectedCore
	if core == old.selectedCore || !core.ResumedMission {
		t.Fatal("replacement did not exercise actual retained admission")
	}
	wire := session.restorationWire()
	wire.current, wire.active = &bubbleReference{Index: 56, Ordinal: 56, Kind: 1}, true
	if _, err := session.publishSelectedAccountCore(request); err != nil {
		t.Fatal(err)
	}
	core.Publication.stop()
	if _, err := core.buildDestinationSensorSnapshot(56, true, true); err != nil {
		t.Fatal(err)
	}
	core.Published, core.ClientSceneInitialized = true, true
	core.PendingMissionSceneLoad, core.Load.GoalPhase = nil, 0
	connection := &retailPresentationConn{}
	session.conn, session.outbound = connection, make(chan outboundBatch, 8)
	session.crypto, session.cryptoReady = newSessionCryptoFromPlaintext(sessionPlaintext()), true
	stop, stopped := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(stopped)
		for {
			select {
			case <-stop:
				return
			case batch := <-session.outbound:
				err := session.writeMessages(batch.messages)
				if err == nil {
					err = trial.record(1, batch.messages)
				}
				if batch.done != nil {
					batch.done <- err
				}
			}
		}
	}()
	t.Cleanup(func() { close(stop); <-stopped })
	trial.sessions[1], trial.connections[1] = session, connection
	return session
}

func TestRestorationNetworkPresentationNewPrimary(t *testing.T) {
	t.Parallel()
	for _, earned := range []bool{false, true} {
		t.Run(fmt.Sprint("earned=", earned), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial, segment := restorationNetworkTrial(t)
				restorationAcceptNetwork(t, trial, segment)
				if earned {
					trial.Input(t, 2, earthMoonRetailInput(t, segment, 3313, SAKind06))
				}
				before := map[StorySensorKey]SequenceSensorState{}
				for _, key := range restorationWarpPresentationKeys {
					if state, ok := trial.sessions[1].selectedCore.MissionAuthority[key].(SequenceSensorState); ok {
						before[key] = state
					}
				}
				mark := trial.Mark()
				replacement := restorationReplacePrimary(t, trial)
				trial.Refresh(t, 1)
				for _, observation := range trial.Observations()[mark:] {
					for _, key := range restorationWarpPresentationKeys {
						if observation.Key != key {
							continue
						}
						if state, retained := before[key]; retained {
							if !equalRetailPresentationState(observation.State, state, true) {
								t.Fatal("new-primary refresh lost retained activation", state, observation)
							}
						} else if observation.State.Marker != SequenceStoppedMarker {
							t.Fatal("cold missing authority fabricated unearned presentation", observation)
						}
					}
				}
				if earned {
					return
				}
				// Actual admission clears readmission readiness. An auxiliary echo
				// cannot borrow the old primary's Started state.
				_, request := trial.request(t, 2, earthMoonRetailInput(t, segment, 3313, SAKind06))
				update, err := DecodeStorySense(request.Body)
				if err != nil {
					t.Fatal(err)
				}
				if trial.activity.restorationCommittedNetworkAcknowledgment(trial.sessions[2], update) {
					t.Fatal("new-primary acknowledgment borrowed retired readiness")
				}
				trial.Observe(t, 1, earthMoonRetailPlayerInput(t, segment, 3215))
				if err := trial.activity.advanceRetainedStoryStartup(trial.ctx, replacement, replacement.selectedCore); err != nil {
					t.Fatal(err)
				}
				mark = trial.Mark()
				trial.Input(t, 2, earthMoonRetailInput(t, segment, 3313, SAKind06))
				trial.Assert(t, mark, restorationWarpPresentationKeys, earthMoonRetailAnchors(t, segment, 3317, 0x0de80b0d)...)
			})
		})
	}
}
