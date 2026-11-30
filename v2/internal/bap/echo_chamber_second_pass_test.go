package bap

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The native F11 contract makes [0] a handle release, not a neutral refresh.
// These use registered mission logic and the successful selected writer; the
// inputs are admitted checkpoint-event contracts, not a retail audio replay.
func TestEchoSecondPassCancellableCheckpointRetainsMusicAndIntroHistory(t *testing.T) {
	for _, stage := range []string{"intro", "north", "boss"} {
		t.Run(stage, func(t *testing.T) {
			trial := newEchoMusicTrial(t)
			mask := uint32(1)
			switch stage {
			case "intro":
				trial.scene("campus", 168)
			case "north":
				trial.north()
				trial.deposit("north_deposit")
				mask = 2
			case "boss":
				trial.boss()
				mask = 4
			}
			trial.expect(mask)
			before := trial.trial.activity.game.Snapshot().State
			introRetired := before["musicIntroRetired"]
			mark := trial.trial.MusicMark()
			// Leave a real registered refresh in the durable outbox. It will
			// first project after the following checkpoint proposal arrives.
			trial.serial++
			if err := trial.trial.activity.game.Dispatch(trial.trial.ctx, game.Event{
				ID: fmt.Sprintf("echo-second/queued-refresh/%d", trial.serial), Type: "strike.observation.restarted",
				Data: map[string]any{"scene": before["scene"], "epoch": before["sceneEpoch"], "observationEpoch": before["observationEpoch"]},
			}); err != nil {
				t.Fatal(err)
			}
			queued := false
			for _, command := range trial.trial.activity.game.Snapshot().Pending {
				queued = queued || command.Type == "encounter.activate" && command.Objective == "music"
			}
			if !queued {
				t.Fatal("control did not queue an actual registered music refresh")
			}
			current := trial.trial.sessions[1].restorationWire().current.Index
			target := map[string]any{"scene": before["scene"], "phase": before["phase"], "index": current, "epoch": before["sceneEpoch"]}
			trial.send("combat.report", map[string]any{"kind": "death", "solo": false, "checkpointWipe": true, "checkpointTarget": target})
			state := trial.trial.activity.game.Snapshot().State
			if state["interrupted"] != true {
				t.Fatal("control did not propose an owned cancellable checkpoint", state)
			}
			trial.expect(mask)
			if state["musicIntroRetired"] != introRetired {
				t.Fatal("checkpoint proposal consumed finite intro history", before, state)
			}
			trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
			trial.expect(mask)
			for _, row := range trial.trial.MusicObservations()[mark:] {
				if row.Key == echoMusicKey && reflect.DeepEqual(row.State.Arguments, []uint32{0}) {
					t.Fatal("cancelled proposal released the native F11 handle", stage, row)
				}
			}
			trial.t.Logf("ECHO_SECOND_CANCEL stage=%s mask=%d target=%v writer=%v", stage, mask, target, trial.trial.MusicObservations()[mark:])
		})
	}
}

func TestEchoSecondPassLegacyInterruptionStillReleasesMusic(t *testing.T) {
	trial := newEchoMusicTrial(t)
	trial.boss()
	trial.expect(4)
	trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
	trial.expect(0)
	trial.send("player.respawned", nil)
	trial.expect(4)
	state := trial.trial.activity.game.Snapshot().State
	if state["completed"] == true || state["phase"] != "boss" {
		t.Fatalf("music recovery changed earned boss progression: %v", state)
	}
}

// Retain the capture's typed player-death/respawn payload, rebinding only its
// independently decoded identity and serial. Unlike the contract cases above,
// checkpointTarget is produced by the real native incident qualification.
func TestEchoSecondPassNativeDeathProducesCancellableMusicTarget(t *testing.T) {
	trial := newEchoMusicTrial(t)
	trial.scene("campus", 168)
	activity, main, primary := trial.trial.activity, trial.trial.main, trial.trial.sessions[1]
	activity.startedAt = time.Now()
	primary.lifetime = trial.trial.ctx
	main.resourceActivity.prepare(primary.resourceJoinGeneration, primary.selectedCore.Join.ServiceToken)
	account, character, err := main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	publishInitialMissionLevelForTest(t, main, account, character)
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	participant := darknessParticipantTrial{activity: activity, session: primary}
	participant.reconcile(t)
	if !activity.effectiveRespawnRestriction(primary) {
		t.Fatal("native incident premise lacks delivered Echo restriction")
	}
	lifecycle := fallbackLifecycleTrial(t, participant)
	lifecycle.player(t, 1001, true)
	mark := trial.trial.MusicMark()
	runTriggerAdmissionRequest(t, primary, fallbackDeathRequest(t, participant, 0xec020001))
	lifecycle.stopCountdown(t)
	state := activity.game.Snapshot().State
	target, ok := state["checkpointTarget"].(map[string]any)
	if !ok || target["scene"] != "campus" || target["index"] != float64(168) || state["interrupted"] != true {
		t.Fatal("actual native incident did not qualify the modern target", state)
	}
	trial.expect(1)
	lifecycle.player(t, 1002, false)
	runTriggerAdmissionRequest(t, primary, lifecycle.respawnRequest(t, primary))
	if state = activity.game.Snapshot().State; state["interrupted"] != false || state["checkpointTarget"] != nil {
		t.Fatal("actual native resurrection did not cancel target", state)
	}
	trial.expect(1)
	for _, row := range trial.trial.MusicObservations()[mark:] {
		if row.Key == echoMusicKey && reflect.DeepEqual(row.State.Arguments, []uint32{0}) {
			t.Fatal("native cancellation released the finite music handle", row)
		}
	}
	t.Logf("ECHO_SECOND_NATIVE target=%v writer=%v", target, trial.trial.MusicObservations()[mark:])
}

func TestEchoSecondPassCommittedResetOwnsColdMusicThenEarnedRetry(t *testing.T) {
	for _, stage := range []string{"intro", "north", "boss"} {
		t.Run(stage, func(t *testing.T) {
			trial := newEchoMusicTrial(t)
			want := uint32(0)
			switch stage {
			case "intro":
				trial.scene("campus", 168)
			case "north":
				trial.north()
				trial.deposit("north_deposit")
				want = 2
			case "boss":
				trial.boss()
				want = 2 // Committed tracker retry reconstructs the initial Harpies.
			}
			activity, primary := trial.trial.activity, trial.trial.sessions[1]
			state := activity.game.Snapshot().State
			trial.send("combat.report", map[string]any{"kind": "death", "checkpointWipe": true,
				"checkpointTarget": map[string]any{"scene": state["scene"], "phase": state["phase"],
					"index": primary.restorationWire().current.Index, "epoch": state["sceneEpoch"]}})
			// Native reset completion is a declared boundary, not a fabricated
			// music command. Exercise the registered Reset and constructor, then
			// serialize that cold state through the actual selected refresh.
			if err := activity.policy.Checkpoints.Reset(primary.selectedCore, state["scene"].(string)); err != nil {
				t.Fatal(err)
			}
			if _, err := primary.selectedCore.buildDestinationSensorSnapshot(primary.restorationWire().current.Index, true, true); err != nil {
				t.Fatal(err)
			}
			trial.expect(0)
			trial.send("strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
			trial.expect(want)
			if activity.game.Snapshot().State["musicIntroRetired"] != true {
				t.Fatal("committed reset did not retire finite intro history")
			}
			trial.send("strike.observation.restarted", nil)
			trial.expect(want)
			t.Logf("ECHO_SECOND_RESET stage=%s cold=0 retry=%d", stage, want)
		})
	}
}

func TestEchoSecondPassTravelNarrationUsesEarnedEventsAndRetainsOccurrence(t *testing.T) {
	trial := newEchoMusicTrial(t)
	keys := []StorySensorKey{{0xde6a20d5, 5, 2}, {0xde6a20d5, 5, 6}, {0xde6a20d5, 5, 7}}
	active := func(index int, want bool) SequenceSensorState {
		t.Helper()
		trial.trial.Refresh(t, 1)
		state, ok := trial.trial.sessions[1].selectedCore.MissionAuthority[keys[index]].(SequenceSensorState)
		if !ok && !want {
			return state
		}
		if !ok || (state.Marker == 0 && state.StartTick >= 0) != want {
			t.Fatal("actual selected narration differs from earned boundary", keys[index], want, state, ok)
		}
		return state
	}
	for i := range keys {
		active(i, false)
	}
	trial.deposit("north_deposit")
	trial.scene("tracker", 200)
	for i := range keys {
		active(i, false)
	}
	trial.scene("campus", 168)
	trial.clear("sq_charge_guard[0]", "sq_charge_guard[1]")
	trial.deposit("southern_deposit_0")
	active(0, false)
	trial.send("strike.object", map[string]any{"name": "southern_deposit_1", "epoch": -1,
		"generation": 4, "authorityGeneration": 4, "hasLiveEntity": true,
		"authorityInteractionRevision": 3, "interactionRevision": 3, "interactionActive": true})
	active(0, false)
	trial.deposit("southern_deposit_1")
	organic := active(0, true)
	trial.deposit("southern_deposit_1")
	if got := active(0, true); !reflect.DeepEqual(got, organic) {
		t.Fatal("duplicate southern deposit restarted the native occurrence", organic, got)
	}
	trial.deposit("southern_deposit_2")
	trial.scene("steps", 104)
	active(1, false)
	trial.deposit("north_deposit")
	ascent := active(1, true)
	active(2, false)
	trial.deposit("north_deposit")
	trial.scene("tracker", 200)
	bridge := active(2, true)
	if trial.trial.activity.game.Snapshot().State["arenaCleared"] != false {
		t.Fatal("bridge narration waited for the initial Harpy clear")
	}
	trial.scene("steps", 104)
	trial.scene("tracker", 200)
	trial.send("strike.observation.restarted", nil)
	for i, before := range []SequenceSensorState{organic, ascent, bridge} {
		if got := active(i, true); !reflect.DeepEqual(got, before) {
			t.Fatal("reentry/restart replayed narration", keys[i], before, got)
		}
	}
	body, err := json.Marshal(map[string]any{"runtime_kind": "registered_selected_writer", "sequence_observations": trial.trial.Observations(),
		"limits": "Admitted earned-event contracts and actual selected F5 output; recording anchors are approximate, no audible/native callback equivalence"})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("D1_ECHO_SECOND_PASS_RUNTIME_JSON=%s", body)
}

// Export the same unasserted route before and after the proposal. The actual
// writer, rather than inferred capability or the command list, supplies rows.
func TestEchoSecondPassExportTravelNarration(t *testing.T) {
	trial := newEchoMusicTrial(t)
	var events []map[string]any
	capture := func(name string, run func()) {
		t.Helper()
		mark := trial.trial.Mark()
		run()
		var emissions []map[string]any
		for _, row := range trial.trial.Observations()[mark:] {
			if row.Refresh || row.State.Marker != 0 {
				continue
			}
			emissions = append(emissions, map[string]any{"controller_key": fmt.Sprintf("%08x:%d:%d", row.Key.Key, row.Key.Variant, row.Key.Index),
				"marker": row.State.Marker, "start_tick": row.State.StartTick, "arguments": row.State.Arguments, "source": "actual_selected_writer"})
		}
		events = append(events, map[string]any{"event": name, "presentation_emissions": emissions})
	}
	capture("campus-entry", func() { trial.scene("campus", 168) })
	capture("both-guards-clear", func() { trial.clear("sq_charge_guard[0]", "sq_charge_guard[1]") })
	for gate := range 3 {
		capture(fmt.Sprintf("southern-deposit-%d", gate), func() { trial.deposit(fmt.Sprintf("southern_deposit_%d", gate)) })
	}
	capture("steps-entry", func() { trial.scene("steps", 104) })
	capture("northern-deposit", func() { trial.deposit("north_deposit") })
	capture("tracker-entry", func() { trial.scene("tracker", 200) })
	capture("first-harpy-cohort", func() { trial.clear("sq_initial_harpies[0]") })
	capture("initial-harpies-clear", func() { trial.clear("sq_initial_harpies[1]") })
	capture("initial-deposit", func() { trial.deposit("initial_deposit") })
	var emissions []map[string]any
	for _, event := range events {
		emissions = append(emissions, event["presentation_emissions"].([]map[string]any)...)
	}
	body, err := json.Marshal(map[string]any{"runtime_kind": "registered_selected_writer", "events": events, "presentation_emissions": emissions,
		"limits": []string{"Admitted earned-event contracts; original source-native action delays/alternatives retained", "No video-clock or audible acceptance; elapsed fixture time is not retail pacing"}})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("D1_ECHO_SECOND_PASS_EXPORT_JSON=%s", body)
}

func TestEchoSecondPassTravelNarrationFrozenWriterSurvivesVMReopen(t *testing.T) {
	trial := newEchoMusicTrial(t)
	trial.scene("campus", 168)
	trial.clear("sq_charge_guard[0]", "sq_charge_guard[1]")
	trial.deposit("southern_deposit_0")
	activity, primary := trial.trial.activity, trial.trial.sessions[1]
	key := StorySensorKey{0xde6a20d5, 5, 2}
	before := activity.publishedStrikeCaptureAuthority(primary, primary.selectedCore, key)
	state := activity.game.Snapshot().State
	trial.serial++
	if err := activity.game.Dispatch(trial.trial.ctx, game.Event{ID: fmt.Sprintf("echo-second/frozen/%d", trial.serial), Type: "strike.object",
		Data: map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"], "sequence": trial.serial,
			"name": "southern_deposit_1", "generation": 4, "authorityGeneration": 4, "hasLiveEntity": true,
			"authorityInteractionRevision": 3, "authorityInteractionActive": false, "interactionRevision": 3, "interactionActive": true}}); err != nil {
		t.Fatal(err)
	}
	mark := trial.trial.Mark()
	failedCue := false
	projectionState := activity.game.Snapshot().State
	err := activity.game.Drain(trial.trial.ctx, func(command game.Command) error {
		if command.Objective == "presentation/organic-vex" {
			failedCue = true
			trial.trial.connections[1].fail.Store(true)
			defer trial.trial.connections[1].fail.Store(false)
		}
		return activity.policy.Adapter.Project(trial.trial.ctx, activity, command, projectionState)
	})
	if !failedCue || !errors.Is(err, io.ErrClosedPipe) || len(activity.storyPending) == 0 ||
		!reflect.DeepEqual(before, activity.publishedStrikeCaptureAuthority(primary, primary.selectedCore, key)) {
		t.Fatal("failed actual cue write advanced publication or lost its frozen plan", failedCue, err)
	}
	for _, row := range trial.trial.Observations()[mark:] {
		if row.Key == key && row.State.Marker == 0 {
			t.Fatal("failed output was counted as delivered narration", row)
		}
	}
	saved := activity.game.Snapshot()
	definition := game.EchoChamberDefinition()
	definition.ActivityHash = activity.selection.ActivityHash
	reopened, err := game.OpenDefinition(t.Context(), saved.ID, saved.Owner, definition, trial.trial.main.server.Store)
	if err != nil {
		t.Fatal(err)
	}
	activity.game = reopened
	projectionState = activity.game.Snapshot().State
	err = activity.game.Drain(trial.trial.ctx, func(command game.Command) error {
		return activity.policy.Adapter.Project(trial.trial.ctx, activity, command, projectionState)
	})
	if err != nil || len(activity.storyPending) != 0 {
		t.Fatal("reopened VM lost the frozen cue retry", err)
	}
	count := 0
	for _, row := range trial.trial.Observations()[mark:] {
		if row.Key == key && row.State.Marker == 0 && !row.Refresh {
			count++
		}
	}
	if count != 1 {
		t.Fatal("frozen retry did not deliver exactly one narration occurrence", count)
	}
	if got, ok := activity.publishedStrikeCaptureAuthority(primary, primary.selectedCore, key).(SequenceSensorState); !ok || got.Marker != 0 || got.StartTick < 0 {
		t.Fatal("successful retry did not acknowledge the exact cue", got)
	}
}
