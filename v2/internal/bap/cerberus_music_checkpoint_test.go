package bap

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Canonical native squad feedback, not edited retail bytes. The installed
// resident cohort has one finite category; allocation is read from its actual
// successful writer rather than supplied as a convenient script generation.
func cerberusResidentQuotaInput(t *testing.T, session *Session, key StorySensorKey, generation, sequence uint32, consumed int32) SelectedAccountRequest {
	t.Helper()
	schemas, err := loadSensedSchemas()
	if err != nil {
		t.Fatal(err)
	}
	var writer SchemaBitWriter
	writer.WriteUint(uint64(session.restorationWire().sensorEpoch)<<1, 10)
	writer.WriteBit(true)
	writer.WriteUint(uint64(key.Key), 32)
	writer.WriteUint(uint64(key.Variant+1), 7)
	writer.WriteUint(uint64(key.Index+32768), 16)
	writer.WriteBit(true)
	fields := bapwire.SchemaFields{
		0: {Scalar: uint64(generation)}, 3: {Scalar: 1}, 6: {}, 7: {}, 8: {}, 9: {},
		10: {Fields: bapwire.SchemaFields{
			0: {Scalar: 1},
			1: {Array: &bapwire.SchemaArray{Count: 1, Entries: map[int]bapwire.SchemaFields{
				0: {0: {Scalar: uint64(uint32(consumed) ^ 0x80000000)}},
			}}},
		}},
	}
	if err := (bapwire.SchemaRecord{Schema: bapwire.SchemaID(schemas[1]), Fields: fields}).WriteTo(&writer); err != nil {
		t.Fatal(err)
	}
	writer.WriteUint(uint64(sequence), 32)
	writer.WriteBit(false)
	return NewSelectedAccountRequest(session.serviceToken, SAKind06, writer.Bytes(), 0)
}

func cerberusEarnMusicFromNativeArenaQuota(t *testing.T, trial *retailPresentationTrial) SequenceSensorState {
	t.Helper()
	commands, err := cerberusEffects(game.Command{Type: "encounter.activate", Objective: "land-tank"}, trial.activity.game.Snapshot().State)
	if err != nil {
		t.Fatal(err)
	}
	if err := trial.activity.projectStoryCommands(trial.ctx, "test/earned-land-tank", commands); err != nil {
		t.Fatal(err)
	}
	session := trial.sessions[1]
	player := startupPlayerSensorRequest(t, SelectedAccountRequest{ServiceToken: session.serviceToken},
		session.selectedCore.primaryPlayerSensorKey(), 23, 1, true, true)
	input := func(request SelectedAccountRequest) {
		t.Helper()
		if _, err := session.destinationCoreSensorFeedback(request); err != nil {
			t.Fatal(err)
		}
		trial.activity.mu.Lock()
		err := trial.activity.input(trial.ctx, session, request)
		trial.activity.mu.Unlock()
		if err != nil {
			t.Fatal(err)
		}
	}
	input(player)
	key := earnedCheckpointSensor(t, "cerberus-vae-iii", cerberusLandTank, "sq_repair_resident_anchor1", 1)
	demand := session.selectedCore.MissionAuthority[key].(SquadSensorState)
	if demand.Generation == nil || demand.DesiredMemberCounts == nil || !reflect.DeepEqual(*demand.DesiredMemberCounts, []int16{2}) {
		t.Fatal("actual arena producer did not allocate the installed resident quota", demand)
	}
	mark := trial.Mark()
	input(cerberusResidentQuotaInput(t, session, key, *demand.Generation, 1, 0))
	input(cerberusResidentQuotaInput(t, session, key, *demand.Generation, 2, 1))
	trial.AssertNone(t, mark, cerberusMusicKey)
	input(cerberusResidentQuotaInput(t, session, key, *demand.Generation, 3, 2))
	if trial.activity.game.Snapshot().State["phase"] != "valus" {
		t.Fatal("actual resident quota ingress did not earn Valus admission")
	}
	return assertCerberusMusicSnapshot(t, trial, 0, nil)
}

func cerberusProposeCurrentCheckpoint(t *testing.T, trial *retailPresentationTrial, dispatch func(string, map[string]any)) {
	t.Helper()
	state := trial.activity.game.Snapshot().State
	dispatch("combat.report", map[string]any{"kind": "death", "checkpointWipe": true,
		"checkpointTarget": map[string]any{"scene": "land-tank", "phase": state["phase"], "index": 184, "epoch": state["sceneEpoch"]}})
	if trial.activity.game.Snapshot().State["interrupted"] != true {
		t.Fatal("qualified server checkpoint proposal did not hold gameplay")
	}
}

func cerberusArchiveCheckpointMusic(t *testing.T, trial *retailPresentationTrial, path string) {
	t.Helper()
	if path != "" {
		encoded, err := json.MarshalIndent(map[string]any{
			"presentation": trial.Observations(), "populations": trial.PopulationObservations(),
			"final_state": trial.activity.game.Snapshot().State,
		}, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, append(encoded, '\n'), 0600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCerberusMusicCancelledCheckpointRetainsPublishedOccurrence(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, dispatch := newCerberusMusicServingTrial(t)
		defer cerberusArchiveCheckpointMusic(t, trial, os.Getenv("D1_CERBERUS_CHECKPOINT_MUSIC_RUNTIME"))
		started := cerberusEarnMusicFromNativeArenaQuota(t, trial)
		mark := trial.Mark()
		dispatch("combat.report", map[string]any{"kind": "death", "checkpointWipe": true,
			"checkpointTarget": map[string]any{"scene": "land-tank", "phase": "valus", "index": 184, "epoch": -1}})
		trial.AssertNone(t, mark, cerberusMusicKey)
		if trial.activity.game.Snapshot().State["interrupted"] == true {
			t.Fatal("stale proposal interrupted earned music")
		}
		cerberusProposeCurrentCheckpoint(t, trial, dispatch)
		trial.AssertNone(t, mark, cerberusMusicKey)
		assertCerberusMusicSnapshot(t, trial, 0, &started)
		time.Sleep(time.Second)
		dispatch("player.respawned", map[string]any{"checkpointCancelled": true, "epoch": -1})
		dispatch("player.respawned", map[string]any{"checkpointCancelled": true, "scene": "iron-line"})
		if trial.activity.game.Snapshot().State["interrupted"] != true {
			t.Fatal("foreign cancellation released the gameplay hold")
		}
		dispatch("player.respawned", map[string]any{"checkpointCancelled": true})
		assertCerberusMusicSnapshot(t, trial, 0, &started)
		dispatch("player.respawned", map[string]any{"checkpointCancelled": true})
		trial.AssertNone(t, mark, cerberusMusicKey)
		if trial.activity.game.Snapshot().State["interrupted"] != false {
			t.Fatal("current cancellation did not resume the same encounter")
		}
	})
}

func TestCerberusMusicCommittedCheckpointRetiresOnlyAfterRetry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, dispatch := newCerberusMusicServingTrial(t)
		started := cerberusEarnMusicFromNativeArenaQuota(t, trial)
		cerberusProposeCurrentCheckpoint(t, trial, dispatch)
		assertCerberusMusicSnapshot(t, trial, 0, &started)
		time.Sleep(time.Second)
		state := trial.activity.game.Snapshot().State
		dispatch("strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
		assertCerberusMusicSnapshot(t, trial, SequenceStoppedMarker, nil)
		if trial.activity.game.Snapshot().State["phase"] != "clear-arena" {
			t.Fatal("committed retry failed to restore the real arena prerequisite")
		}
		dispatch("strike.observation.restarted", nil)
		assertCerberusMusicSnapshot(t, trial, SequenceStoppedMarker, nil)
		restarted := cerberusEarnMusicFromNativeArenaQuota(t, trial)
		if restarted.StartTick <= started.StartTick {
			t.Fatal("earned retry did not begin a new music occurrence", started, restarted)
		}
	})
}

func TestCerberusMusicLegacyRespawnRestoresEarnedOccurrence(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, dispatch := newCerberusMusicServingTrial(t)
		started := cerberusEarnMusicFromNativeArenaQuota(t, trial)
		dispatch("combat.report", map[string]any{"kind": "death", "solo": true})
		assertCerberusMusicSnapshot(t, trial, SequenceStoppedMarker, nil)
		time.Sleep(time.Second)
		dispatch("player.respawned", map[string]any{"epoch": -1})
		assertCerberusMusicSnapshot(t, trial, SequenceStoppedMarker, nil)
		dispatch("player.respawned", nil)
		resumed := assertCerberusMusicSnapshot(t, trial, 0, nil)
		if resumed.StartTick <= started.StartTick {
			t.Fatal("legacy immediate interruption did not restore earned music", started, resumed)
		}
		dispatch("player.respawned", nil)
		assertCerberusMusicSnapshot(t, trial, 0, &resumed)
	})
}

func TestCerberusMusicPendingCheckpointKeepsQueuedAndFrozenStartThroughReopen(t *testing.T) {
	for _, frozen := range []bool{false, true} {
		name := "queued"
		if frozen {
			name = "partial-write"
		}
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial, _ := newCerberusMusicServingTrial(t)
				if directory := os.Getenv("D1_CERBERUS_PENDING_MUSIC_RUNTIME_DIR"); directory != "" {
					defer cerberusArchiveCheckpointMusic(t, trial, filepath.Join(directory, name+".json"))
				}
				session := trial.sessions[1]
				var frozenStart *SequenceSensorState
				player := startupPlayerSensorRequest(t, SelectedAccountRequest{ServiceToken: session.serviceToken},
					session.selectedCore.primaryPlayerSensorKey(), 23, 1, true, true)
				if _, err := session.destinationCoreSensorFeedback(player); err != nil {
					t.Fatal(err)
				}
				if err := trial.activity.input(trial.ctx, session, player); err != nil {
					t.Fatal(err)
				}
				state := trial.activity.game.Snapshot().State
				// This isolated queue case uses the same declared earned quota
				// event as the previous music suite. Native ingress is exercised
				// separately above; here delivery deliberately stops before music.
				if err := trial.activity.game.Dispatch(trial.ctx, game.Event{ID: "test/queued-arena-clear", Type: "strike.squad", Data: map[string]any{
					"name": "sq_repair_resident_anchor1", "generation": 4, "authorityGeneration": 4,
					"quota": []int{2}, "consumedByTemplate": []int{2}, "sequence": 1,
					"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
				}}); err != nil {
					t.Fatal(err)
				}
				if frozen {
					projector := trial.activity.missionProjector(trial.activity.game.Snapshot().State)
					err := trial.activity.game.Drain(trial.ctx, func(command game.Command) error {
						if command.Type == "encounter.activate" && command.Objective == "music/valus" {
							trial.connections[1].fail.Store(true)
						}
						return projector(trial.ctx, command)
					})
					if !errors.Is(err, io.ErrClosedPipe) || len(trial.activity.storyPending) == 0 {
						t.Fatal("earned music start did not freeze at the selected writer", err)
					}
					prepared := session.selectedCore.MissionAuthority[cerberusMusicKey].(SequenceSensorState)
					frozenStart = &prepared
				}
				mark := trial.Mark()
				state = trial.activity.game.Snapshot().State
				if err := trial.activity.game.Dispatch(trial.ctx, game.Event{ID: "test/queued-checkpoint-proposal", Type: "combat.report", Data: map[string]any{
					"kind": "death", "checkpointWipe": true, "checkpointTarget": map[string]any{
						"scene": "land-tank", "phase": "valus", "index": 184, "epoch": state["sceneEpoch"],
					},
				}}); err != nil {
					t.Fatal(err)
				}
				snapshot := trial.activity.game.Snapshot()
				definition := game.CerberusVaeIIIDefinition()
				definition.ActivityHash = trial.activity.selection.ActivityHash
				reopened, err := game.OpenDefinition(t.Context(), snapshot.ID, snapshot.Owner, definition, trial.main.server.Store)
				if err != nil {
					t.Fatal(err)
				}
				trial.activity.game = reopened
				trial.connections[1].fail.Store(false)
				if err := trial.activity.drain(trial.ctx); err != nil {
					t.Fatal(err)
				}
				started := assertCerberusMusicSnapshot(t, trial, 0, nil)
				if frozenStart != nil && !equalRetailPresentationState(started, *frozenStart, true) {
					t.Fatal("frozen start retry resampled the earned activation", *frozenStart, started)
				}
				if reopened.Snapshot().State["interrupted"] != true {
					t.Fatal("writer retry silently cancelled the pending checkpoint")
				}
				for _, observation := range trial.Observations()[mark:] {
					if observation.Key == cerberusMusicKey && observation.State.Marker == SequenceStoppedMarker {
						t.Fatal("pending proposal rewrote queued music into a stop", observation)
					}
				}
				// Execute the registered adapter's Resume while the modern hold
				// is still journaled. It may retire that hold, but retains music.
				adapter := trial.activity.activityAdapter()
				if err := adapter.Resume(trial.ctx, trial.activity, "test/pending-primary-resume"); err != nil {
					t.Fatal(err)
				}
				if err := trial.activity.drain(trial.ctx); err != nil {
					t.Fatal(err)
				}
				assertCerberusMusicSnapshot(t, trial, 0, &started)
			})
		})
	}
}
