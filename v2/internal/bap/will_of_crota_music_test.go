package bap

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func willMusicState(t *testing.T, trial *earnedCheckpointTrial, want string, mask uint32) []storySensorCommand {
	t.Helper()
	commands, err := trial.spec.Effects(game.Command{Type: "objective.activate", Objective: "jovian"}, trial.runtime.Snapshot().State)
	if err != nil || len(commands) < 3 {
		t.Fatal("real objective projection missing", err)
	}
	var music []storySensorCommand
	active := ""
	for _, command := range commands {
		if command.Family != 5 || command.Name != "music_cue1" && command.Name != "music_cue2" && command.Name != "music_cue3" {
			continue
		}
		music = append(music, command)
		state := command.State.(SequenceSensorState)
		if state.Marker == 0 {
			active += command.Name
			if !reflect.DeepEqual(state.Arguments, []uint32{mask}) {
				t.Fatal("wrong authored playing bit", command)
			}
		} else if active != "" {
			t.Fatal("inactive shared-State mutation follows active Play", music)
		}
	}
	if len(music) != 3 || active != want {
		t.Fatal("earned music policy mismatch", trial.runtime.Snapshot().State, want, music)
	}
	return music
}

func runWillMusicMission(t *testing.T, verify bool) {
	t.Helper()
	trial := newEarnedCheckpointTrial(t, willOfCrotaDefinition(), willOfCrotaSpec())
	last := 0
	var emissions []map[string]any
	observe := func(label, want string, mask uint32) {
		t.Helper()
		if verify {
			willMusicState(t, trial, want, mask)
		}
		snapshot := trial.runtime.Snapshot()
		for _, pending := range snapshot.Pending[last:] {
			if pending.Type != "objective.activate" && pending.Type != "objective.complete" && pending.Type != "encounter.activate" {
				continue
			}
			if len(pending.Objective) >= 7 && pending.Objective[:7] == "strike." {
				continue
			}
			commands, err := trial.spec.Effects(pending, snapshot.State)
			if err != nil {
				t.Fatal(err)
			}
			for _, command := range commands {
				if command.Family != 5 {
					continue
				}
				key, err := command.sensorKey("will-of-crota")
				if err != nil {
					t.Fatal(err)
				}
				state := command.State.(SequenceSensorState)
				emissions = append(emissions, map[string]any{"controller_key": fmt.Sprintf("%08x:5:%d", key.Key, key.Index), "controller_name": command.Name, "marker": state.Marker, "arguments": state.Arguments, "scene": snapshot.State["scene"], "source": label})
			}
		}
		last = len(snapshot.Pending)
	}
	trial.send("strike.scene.ready", map[string]any{"id": "jovian"})
	trial.send("strike.trigger", map[string]any{"name": "final_chamber"})
	observe("premature-jovian", "", 0)
	trial.send("strike.scene.ready", map[string]any{"id": "terrestrial"})
	observe("earned-indoor-admission", "music_cue3", 2)
	trial.clear("sq_objective_endsquad")
	observe("future-clear-cannot-skip-indoor", "music_cue3", 2)
	for _, names := range [][]string{
		{"sq_fallen_initial01", "sq_fallen_initial02", "sq_fallen_initial03", "sq_fallen_shanks"},
		{"sq_hive_trash00", "sq_hive_trash01", "sq_hive_trash04", "sq_hive_trash05"},
	} {
		trial.clear(names...)
	}
	trial.send("strike.squad", map[string]any{"name": "sq_hive_trash06", "epoch": -1, "generation": 4, "authorityGeneration": 4, "quota": []int{1}, "consumedByTemplate": []int{1}})
	trial.clear("sq_fallen_captain02", "sq_fallen_stealth")
	observe("withheld-last-indoor-clear", "music_cue3", 2)
	trial.clear("sq_hive_trash06")
	observe("earned-outdoor-admission", "music_cue1", 2)
	trial.send("strike.observation.restarted", nil)
	observe("observer-replacement-retains-outdoor", "music_cue1", 2)
	for _, names := range [][]string{
		{"sq_phase02_initial01", "sq_phase02_initial02", "sq_fallen_sniper01", "sq_fallen_sniper02"},
		{"sq_phase02_reinforce01", "sq_phase02_reinforce01_1", "sq_phase02_reinforce02", "sq_phase02_reinforce02_1"},
		{"sq_objective_endsquad"},
	} {
		trial.clear(names...)
	}
	observe("earned-defense-completion", "", 0)
	trial.send("strike.scene.ready", map[string]any{"id": "jovian"})
	trial.send("strike.trigger", map[string]any{"name": "final_chamber"})
	observe("boss-volume-before-ghost", "", 0)
	trial.send("strike.interaction", map[string]any{"name": "jovian_ghost"})
	trial.send("strike.trigger", map[string]any{"name": "omnigul_reveal"})
	observe("pursuit-is-not-final-boss", "", 0)
	trial.send("strike.trigger", map[string]any{"name": "hillside"})
	trial.send("strike.trigger", map[string]any{"name": "final_hillside"})
	trial.send("strike.trigger", map[string]any{"name": "final_chamber", "observationEpoch": -1})
	observe("stale-final-volume", "", 0)
	trial.send("strike.trigger", map[string]any{"name": "final_chamber"})
	observe("earned-final-boss", "music_cue2", 4)
	trial.send("strike.trigger", map[string]any{"name": "final_chamber"})
	observe("duplicate-final-volume", "music_cue2", 4)
	trial.killFixed(80, "omnigul_final")
	observe("qualified-final-death", "", 0)
	trial.send("mission.countdown.elapsed", nil)
	if trial.runtime.Snapshot().State["phase"] != "postgame" {
		t.Fatal("music changed Results progression")
	}
	data, err := json.Marshal(map[string]any{"runtime_kind": "offline_contract_driver", "presentation_emissions": emissions, "limits": []string{"Real registered script and production effects; synthetic earned input premises", "No retail audio/clock or exact callback claim"}})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("WILL_MUSIC_RUNTIME %s", data)
}

func TestWillMusicFullRuntimeEvidence(t *testing.T)                  { runWillMusicMission(t, false) }
func TestWillMusicRequiresEarnedDefenseAndFinalChamber(t *testing.T) { runWillMusicMission(t, true) }

func TestWillMusicRetainsAgeAcrossReplacementInterruptionAndRetry(t *testing.T) {
	trial, store := willAudioDoorTrial(t)
	willMusicState(t, trial, "", 0)
	trial.send("strike.interaction", map[string]any{"name": "jovian_ghost"})
	trial.send("strike.trigger", map[string]any{"name": "final_chamber"})
	music := willMusicState(t, trial, "music_cue2", 4)
	saved := trial.runtime.Snapshot()
	reopened, err := game.OpenDefinition(t.Context(), saved.ID, saved.Owner, trial.spec.Definition(), store)
	if err != nil {
		t.Fatal(err)
	}
	trial.runtime = reopened
	trial.send("strike.observation.restarted", nil)
	willMusicState(t, trial, "music_cue2", 4)
	selection := installedStrikeActivities[300].Selection
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	_, _ = main.resourceActivity.selectActivity(selection)
	activity := &activityInstance{kind: "will-of-crota", id: t.Name(), game: trial.runtime, policy: &trial.activity}
	main.activity = activity
	primary, _ := admitGeneratedMissionForTest(t, main, "will-music-primary", selection)
	if err := primary.attachGeneratedMission("will-of-crota"); err != nil {
		t.Fatal(err)
	}
	prepare := func(session *Session) {
		t.Helper()
		scene, err := destinationPackageScene("will-of-crota", 80)
		if err != nil {
			t.Fatal(err)
		}
		if err := willOfCrotaDefinition().Adapter.InitializeScene(session.selectedCore, scene); err != nil {
			t.Fatal(err)
		}
		session.selectedCore.Published, session.selectedCore.ClientSceneInitialized = true, true
		session.towerBubble.current = &bubbleReference{Index: 80}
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
		_, err := runEchoOptionalPublication(t, session, func(ctx context.Context) error { return activity.projectStoryCommands(ctx, id, commands) })
		if err != nil {
			t.Fatal(err)
		}
	}
	prepare(primary)
	for _, index := range []int{1, 2, 19} {
		cold := primary.selectedCore.MissionAuthority[StorySensorKey{0x63a7c9c8, 5, index}].(SequenceSensorState)
		if cold.Marker != SequenceStoppedMarker || cold.StartTick != -1 {
			t.Fatal("cold constructor started future music", index, cold)
		}
	}
	project(primary, "boss-music", music)
	key := StorySensorKey{0x63a7c9c8, 5, 2}
	before := primary.selectedCore.MissionAuthority[key].(SequenceSensorState)
	transient := trial.runtime.Snapshot().State
	transient["scene"] = ""
	commands, err := trial.spec.Effects(game.Command{Type: "objective.activate", Objective: "jovian"}, transient)
	if err != nil || len(commands) == 0 {
		t.Fatal("transient objective was not actually projected", err)
	}
	for _, command := range commands {
		if command.Family == 5 {
			t.Fatal("missing scene observation mutated music", command)
		}
	}
	project(primary, "missing-scene-observation", commands)
	if got := primary.selectedCore.MissionAuthority[key].(SequenceSensorState); !reflect.DeepEqual(before, got) {
		t.Fatal("transient empty scene stopped or reset music", before, got)
	}
	primary.closed.Store(true)
	replacement, _ := admitGeneratedMissionForTest(t, main, "will-music-replacement", selection)
	if err := replacement.attachGeneratedMission("will-of-crota"); err != nil {
		t.Fatal(err)
	}
	if replacement.selectedCore == primary.selectedCore || !replacement.selectedCore.ResumedMission {
		t.Fatal("test did not exercise a replacement core")
	}
	prepare(replacement)
	project(replacement, "restore-boss-music", willMusicState(t, trial, "music_cue2", 4))
	if after := replacement.selectedCore.MissionAuthority[key].(SequenceSensorState); !reflect.DeepEqual(before, after) || before.StartTick < 0 {
		t.Fatal("replacement reset active music age", before, after)
	}
	trial.send("strike.scene.ready", map[string]any{"id": "route-11"})
	project(replacement, "owned-departure", willMusicState(t, trial, "", 0))
	if got := replacement.selectedCore.MissionAuthority[key].(SequenceSensorState); got.Marker != SequenceStoppedMarker {
		t.Fatal("owned departure retained boss music", got)
	}
	frame := uint32(before.StartTick + 1000)
	replacement.restorationWire().restoreSensorClock(sensorClockState{Sequence: frame, Frame: frame, At: time.Now()})
	trial.send("strike.scene.ready", map[string]any{"id": "jovian"})
	project(replacement, "earned-return", willMusicState(t, trial, "music_cue2", 4))
	returned := replacement.selectedCore.MissionAuthority[key].(SequenceSensorState)
	if returned.StartTick <= before.StartTick {
		t.Fatal("published stop/start retained old activation age", before, returned)
	}
	before = returned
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
			projected, err := trial.spec.Effects(command, snapshot.State)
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
		project(replacement, "accepted-interruption-stop", willMusicState(t, trial, "", 0))
		if got := replacement.selectedCore.MissionAuthority[key].(SequenceSensorState); got.Marker != SequenceStoppedMarker {
			t.Fatal("writer did not accept the interruption stop", got)
		}
		frame := uint32(before.StartTick + 1000)
		replacement.restorationWire().restoreSensorClock(sensorClockState{Sequence: frame, Frame: frame, At: time.Now()})
		trial.send("player.respawned", map[string]any{"checkpointCancelled": cancelled, "epoch": -1})
		willMusicState(t, trial, "", 0)
		trial.send("player.respawned", map[string]any{"checkpointCancelled": cancelled, "scene": "terrestrial"})
		willMusicState(t, trial, "", 0)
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
	trial.death()
	project(replacement, "wipe-stop", willMusicState(t, trial, "", 0))
	trial.resetRetry(80)
	frame = uint32(before.StartTick + 1000)
	replacement.restorationWire().restoreSensorClock(sensorClockState{Sequence: frame, Frame: frame, At: time.Now()})
	willMusicState(t, trial, "", 0)
	trial.send("strike.interaction", map[string]any{"name": "jovian_ghost"})
	trial.send("strike.trigger", map[string]any{"name": "final_chamber"})
	project(replacement, "earned-retry-start", willMusicState(t, trial, "music_cue2", 4))
	if restarted := replacement.selectedCore.MissionAuthority[key].(SequenceSensorState); restarted.StartTick <= before.StartTick {
		t.Fatal("wipe/retry did not use a new activation after a published stop", before, restarted)
	}
}
