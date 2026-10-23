package bap

import (
	"context"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func undyingMusicClearLower(trial *earnedCheckpointTrial) {
	trial.t.Helper()
	for _, groups := range [][]string{
		{"sq_harpy_right", "sq_harpy_left", "sq_sniper_right", "sq_sniper_left"},
		{"wave_1_back._squad[0]", "wave_1_front._squad[0]", "wave_1_front_1._squad[0]"},
		{"wave_2_front._squad[0]", "wave_2_top._squad[0]", "wave_2_top_1._squad[0]", "wave_2_harpy1._squad[0]", "wave_2_harpy2._squad[0]"},
		{"wave_3_back._squad[0]", "wave_boss._squad[0]", "wave_3_harpy1._squad[0]", "wave_3_harpy2._squad[0]"},
	} {
		trial.clear(groups...)
	}
}

func undyingMusicProjection(t *testing.T, trial *earnedCheckpointTrial, ascent, boss uint8) []storySensorCommand {
	t.Helper()
	commands, err := ordinaryUndyingMindPolicy().effects(game.Command{Type: "objective.activate", Objective: "upper"}, trial.runtime.Snapshot().State)
	if err != nil || len(commands) < 3 {
		t.Fatal("real objective and music projection missing", err, commands)
	}
	var music []storySensorCommand
	for _, command := range commands {
		if command.Family != 5 {
			continue
		}
		music = append(music, command)
	}
	if len(music) != 2 || music[0].State.(SequenceSensorState).Marker != ascent ||
		music[1].State.(SequenceSensorState).Marker != boss ||
		!reflect.DeepEqual(music[1].State.(SequenceSensorState).Arguments, []uint32{2}) {
		t.Fatal("earned phase lost music selection/stop policy", trial.runtime.Snapshot().State, music)
	}
	return music
}

func TestUndyingMindMusicRequiresEarnedAscentAndBothBossPrerequisites(t *testing.T) {
	trial := newEarnedCheckpointTrial(t, undyingMindDefinition(), ordinaryUndyingMindPolicy().spec())
	trial.send("strike.scene.ready", map[string]any{"id": "lower"})
	undyingMusicProjection(t, trial, SequenceStoppedMarker, SequenceStoppedMarker)
	trial.send("strike.scene.ready", map[string]any{"id": "upper"})
	undyingMusicProjection(t, trial, SequenceStoppedMarker, SequenceStoppedMarker)
	trial.send("strike.scene.ready", map[string]any{"id": "lower"})
	undyingMusicClearLower(trial)
	undyingMusicProjection(t, trial, SequenceStoppedMarker, SequenceStoppedMarker)
	trial.send("strike.scene.ready", map[string]any{"id": "upper"})
	undyingMusicProjection(t, trial, 0, SequenceStoppedMarker)
	trial.send("strike.observation.restarted", nil)
	undyingMusicProjection(t, trial, 0, SequenceStoppedMarker)
	// A missing scene observation during replacement is not an owned departure.
	state := trial.runtime.Snapshot().State
	state["scene"] = ""
	commands, err := ordinaryUndyingMindPolicy().effects(game.Command{Type: "objective.activate", Objective: "upper"}, state)
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range commands {
		if command.Family == 5 {
			t.Fatal("transient missing scene stopped retained music")
		}
	}
	trial.clear("sq_bottom", "sq_bottom_1", "sq_stair_a", "sq_stair_b", "sq_stair_c", "sq_stair_d", "sq_stair_upper")
	undyingMusicProjection(t, trial, 0, SequenceStoppedMarker)
	trial.killFixed(200, "cyclops")
	undyingMusicProjection(t, trial, SequenceStoppedMarker, SequenceStoppedMarker)
	trial.send("strike.scene.ready", map[string]any{"id": "boss-room"})
	trial.clear("sq_entry_probe", "sq_entry_anchor", "sq_entry_upper")
	undyingMusicProjection(t, trial, SequenceStoppedMarker, SequenceStoppedMarker)
	trial.send("strike.trigger", map[string]any{"name": "boss-start", "observationEpoch": -1})
	undyingMusicProjection(t, trial, SequenceStoppedMarker, SequenceStoppedMarker)
	trial.send("strike.trigger", map[string]any{"name": "boss-start"})
	undyingMusicProjection(t, trial, SequenceStoppedMarker, 0)
	trial.send("strike.trigger", map[string]any{"name": "boss-start"})
	undyingMusicProjection(t, trial, SequenceStoppedMarker, 0)
	trial.death()
	undyingMusicProjection(t, trial, SequenceStoppedMarker, SequenceStoppedMarker)
	trial.resetRetry(88)
	trial.send("strike.trigger", map[string]any{"name": "boss-start"})
	undyingMusicProjection(t, trial, SequenceStoppedMarker, SequenceStoppedMarker)
	trial.clear("sq_entry_probe", "sq_entry_anchor", "sq_entry_upper")
	undyingMusicProjection(t, trial, SequenceStoppedMarker, 0)
	trial.killFixed(88, "undying-mind")
	undyingMusicProjection(t, trial, SequenceStoppedMarker, SequenceStoppedMarker)
	trial.send("mission.countdown.elapsed", nil)
	if trial.runtime.Snapshot().State["phase"] != "postgame" {
		t.Fatal("music policy changed completion")
	}
}

func TestUndyingMindMusicRetainsAgeAcrossActualPrimaryReplacement(t *testing.T) {
	selection := installedStrikeActivities[303].Selection
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	if _, err := main.resourceActivity.selectActivity(selection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, selection); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	primary, _ := admitGeneratedMissionForTest(t, main, "music-primary", selection)
	if err := primary.attachGeneratedMission("undying-mind"); err != nil {
		t.Fatal(err)
	}
	spec := ordinaryUndyingMindPolicy().spec()
	scenes, err := spec.resolve()
	if err != nil {
		t.Fatal(err)
	}
	trial := &earnedCheckpointTrial{t: t, runtime: activity.game, activity: undyingMindDefinition(), spec: spec, scenes: scenes}
	trial.send("activity.created", nil)
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "lower"})
	undyingMusicClearLower(trial)
	trial.send("strike.scene.ready", map[string]any{"id": "upper"})
	music := undyingMusicProjection(t, trial, 0, SequenceStoppedMarker)
	prepare := func(session *Session) {
		t.Helper()
		scene, err := destinationPackageScene("undying-mind", 200)
		if err != nil {
			t.Fatal(err)
		}
		if err := session.selectedCore.initializeStoryScene(scene); err != nil {
			t.Fatal(err)
		}
		session.selectedCore.Published, session.selectedCore.ClientSceneInitialized = true, true
		session.towerBubble.current = &bubbleReference{Index: 200}
		admitStrikePresentationSceneForTest(t, session)
		session.outbound = make(chan outboundBatch, 8)
		session.conn = &storyPartialWriteConn{}
		session.cryptoReady, session.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
	}
	publication := 0
	project := func(session *Session, id string, commands []storySensorCommand) {
		t.Helper()
		publication++
		id = fmt.Sprintf("%s-%d", id, publication)
		_, err := runEchoOptionalPublication(t, session, func(ctx context.Context) error {
			return activity.projectStoryCommands(ctx, id, commands)
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	prepare(primary)
	for _, index := range []int{0, 2} {
		cold := primary.selectedCore.MissionAuthority[StorySensorKey{0x26b38439, 5, index}].(SequenceSensorState)
		if cold.Marker != SequenceStoppedMarker || cold.StartTick != -1 {
			t.Fatal("cold constructor started future music", index, cold)
		}
	}
	project(primary, "earned-ascent", music)
	key := StorySensorKey{0x26b38439, 5, 0}
	before := primary.selectedCore.MissionAuthority[key].(SequenceSensorState)
	if before.Marker != 0 || before.StartTick < 0 {
		t.Fatal("successful selected-writer music publication has no active age", before)
	}
	primary.closed.Store(true)
	replacement, _ := admitGeneratedMissionForTest(t, main, "music-replacement", selection)
	if err := replacement.attachGeneratedMission("undying-mind"); err != nil {
		t.Fatal(err)
	}
	if replacement.selectedCore == primary.selectedCore || !replacement.selectedCore.ResumedMission {
		t.Fatal("test did not replace the actual admitted primary core")
	}
	prepare(replacement)
	trial.send("strike.observation.restarted", nil)
	project(replacement, "restore-ascent", undyingMusicProjection(t, trial, 0, SequenceStoppedMarker))
	after := replacement.selectedCore.MissionAuthority[key].(SequenceSensorState)
	if !reflect.DeepEqual(before, after) {
		t.Fatal("replacement/refresh reset earned music age or selection", before, after)
	}
	// Resume through commands actually emitted by the registered handler. Merely
	// asking the projector for current state would hide a missing refresh effect.
	resume := func(label string, data map[string]any) SequenceSensorState {
		t.Helper()
		pending := len(trial.runtime.Snapshot().Pending)
		trial.send("player.respawned", data)
		snapshot := trial.runtime.Snapshot()
		var commands []storySensorCommand
		for _, command := range snapshot.Pending[pending:] {
			if command.Type != "encounter.activate" || command.Objective != "music-state" {
				continue
			}
			projected, err := ordinaryUndyingMindPolicy().effects(command, snapshot.State)
			if err != nil {
				t.Fatal(err)
			}
			commands = append(commands, projected...)
		}
		if len(commands) == 0 {
			t.Fatal("accepted resume omitted the music refresh", label)
		}
		project(replacement, label, commands)
		return replacement.selectedCore.MissionAuthority[key].(SequenceSensorState)
	}
	trial.death()
	if got := resume("pending-stop-cancel", map[string]any{"checkpointCancelled": true}); !reflect.DeepEqual(before, got) {
		t.Fatal("cancellation before stop delivery replaced active age", before, got)
	}
	for _, cancelled := range []bool{true, false} {
		trial.death()
		project(replacement, "accepted-interruption-stop", undyingMusicProjection(t, trial, SequenceStoppedMarker, SequenceStoppedMarker))
		if got := replacement.selectedCore.MissionAuthority[key].(SequenceSensorState); got.Marker != SequenceStoppedMarker {
			t.Fatal("writer did not accept the interruption stop", got)
		}
		frame := uint32(before.StartTick + 1000)
		replacement.restorationWire().restoreSensorClock(sensorClockState{Sequence: frame, Frame: frame, At: time.Now()})
		trial.send("player.respawned", map[string]any{"checkpointCancelled": cancelled, "epoch": -1})
		undyingMusicProjection(t, trial, SequenceStoppedMarker, SequenceStoppedMarker)
		trial.send("player.respawned", map[string]any{"checkpointCancelled": cancelled, "scene": "bunker"})
		undyingMusicProjection(t, trial, SequenceStoppedMarker, SequenceStoppedMarker)
		got := resume(fmt.Sprint("accepted-resume-", cancelled), map[string]any{"checkpointCancelled": cancelled})
		if got.Marker != 0 || got.StartTick <= before.StartTick {
			t.Fatal("accepted stop was not followed by a fresh music activation", before, got)
		}
		before = got
		if cancelled {
			if duplicate := resume("duplicate-cancel", map[string]any{"checkpointCancelled": true}); !reflect.DeepEqual(before, duplicate) {
				t.Fatal("duplicate cancellation restarted active music", before, duplicate)
			}
		}
	}
	trial.send("strike.scene.ready", map[string]any{"id": "route-12"})
	project(replacement, "owned-departure", undyingMusicProjection(t, trial, SequenceStoppedMarker, SequenceStoppedMarker))
	if stopped := replacement.selectedCore.MissionAuthority[key].(SequenceSensorState); stopped.Marker != SequenceStoppedMarker || stopped.StartTick != -1 {
		t.Fatal("owned departure retained old active music", stopped)
	}
	trial.send("strike.scene.ready", map[string]any{"id": "upper"})
	project(replacement, "return-ascent", undyingMusicProjection(t, trial, 0, SequenceStoppedMarker))
	returned := replacement.selectedCore.MissionAuthority[key].(SequenceSensorState)
	if returned.StartTick <= before.StartTick {
		t.Fatal("published stop/start did not establish a new activation age", before, returned)
	}
	trial.death()
	project(replacement, "wipe-ascent", undyingMusicProjection(t, trial, SequenceStoppedMarker, SequenceStoppedMarker))
	trial.resetRetry(200)
	project(replacement, "retry-ascent", undyingMusicProjection(t, trial, 0, SequenceStoppedMarker))
	if restarted := replacement.selectedCore.MissionAuthority[key].(SequenceSensorState); restarted.StartTick <= returned.StartTick {
		t.Fatal("qualified wipe/retry did not restart after a separately published stop", returned, restarted)
	}
}

func TestUndyingMindMusicDoesNotLeakToTakenOrHungerPangs(t *testing.T) {
	for _, p := range []undyingMindPolicy{takenUndyingMindPolicy(false), takenUndyingMindPolicy(true)} {
		commands, err := p.effects(game.Command{Type: "objective.activate", Objective: "boss"}, map[string]any{
			"scene": "boss-room", "phase": "boss", "upperCleared": true, "entryCleared": true, "bossTrigger": true})
		if err != nil || len(commands) == 0 {
			t.Fatal("variant objective was not really projected", err)
		}
		for _, command := range commands {
			if command.Registry == 0x26b38439 && command.Family == 5 {
				t.Fatal("ordinary music leaked to another variant")
			}
		}
	}
}
