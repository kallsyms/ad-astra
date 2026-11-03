package bap

import (
	"errors"
	"io"
	"reflect"
	"testing"
)

func TestMissionCinematicPartialActivationFeedbackThenReplacement(t *testing.T) {
	for _, trial := range []struct {
		name  string
		event uint16
	}{
		{"no-feedback", 0},
		{"started", IncidentCinematicStarted},
		{"ended", IncidentCinematicEnded},
		{"retired", IncidentCinematicRetired},
	} {
		t.Run(trial.name, func(t *testing.T) {
			previous, join := laterMoonCinematicTrial(t, false)
			if _, err := drainLaterMovie(t, previous, false); !errors.Is(err, errStoryStreamPending) {
				t.Fatal("prepare movie scene", err)
			}
			activity, state := previous.activity, previous.activity.cinematic
			advanceLaterMovieRequest(t, previous, movieCurrentRequest(join, 25, EmptyDefinitionHash))
			advanceLaterMovieRequest(t, previous, startupPlayerRequest(t, join, 3, 1, true, true))
			advanceLaterMovieRequest(t, previous, startupLoadRequest(join, 3, state.definition.Scene))
			advanceLaterMovieRequest(t, previous, startupLoadRequest(join, 0, state.definition.Scene))
			if _, err := drainLaterMovie(t, previous, true); !errors.Is(err, io.ErrClosedPipe) || state.playing {
				t.Fatal("partial activation claimed a complete playback receipt", err)
			}
			activation, ok := coreMissionCinematic(previous.selectedCore, state.key)
			if !ok || !activation.Unknown08 {
				t.Fatal("failed activation did not retain its prepared authority")
			}
			if trial.event != 0 {
				feedback := cinematicRequest(t, join, trial.event, 31, state.owner, state.key)
				if _, err := runCinematicStoryRequest(t, previous, feedback, true); !errors.Is(err, io.ErrClosedPipe) {
					t.Fatal("retain owned feedback behind failed activation", err)
				}
				if !state.feedback.Observed || state.feedback.LastSerial == nil || *state.feedback.LastSerial != 31 ||
					state.playing || state.completed || state.delivered != nil {
					t.Fatal("feedback advanced without its whole-write receipt")
				}
			}
			wanted := state.movie
			if trial.event == 0 {
				wanted = activation
			}
			oldCore := state.core
			replacement, written := cinematicReplacementWithWrites(t, previous, join)
			written = append(written, prepareCinematicReadmission(t, replacement, join)...)
			ordinal := replacement.selectedCore.Load.Goal.Index >> 3
			written = append(written, cinematicReadmissionRequest(t, replacement, startupPlayerRequest(t, join, ordinal, 200, true, false))...)
			if state.core != oldCore || replacement.selectedCore.Story.Started {
				t.Fatal("Ready-only replacement inherited cinematic ownership")
			}
			started := cinematicReadmissionRequest(t, replacement, startupPlayerRequest(t, join, ordinal, 201, true, true))
			requireCinematicReadmissionAck(t, replacement, started)
			written = append(written, started...)
			ordinary := NewSelectedAccountRequest(join.ServiceToken, SAActivityClientKeepaliveRequest, nil, 0)
			for range 3 {
				written = append(written, cinematicReadmissionRequest(t, replacement, ordinary)...)
			}
			current, ok := coreMissionCinematic(replacement.selectedCore, state.key)
			if !ok || !reflect.DeepEqual(current, wanted) || state.core != replacement.selectedCore || !state.playing || len(activity.storyPending) != 0 {
				t.Fatalf("replacement lost activation or feedback: activation=%d current=%+v wanted=%+v oldCore=%v playing=%v delivered=%v pending=%d",
					activation.Unknown00, current, wanted, state.core == oldCore, state.playing, state.delivered, len(activity.storyPending))
			}
			if trial.event == 0 {
				if state.feedback.Observed || state.delivered != nil || state.feedback.LastSerial != nil || state.feedback.Lifecycle != cinematicPlaying {
					t.Fatal("replacement invented feedback or lost the active command")
				}
			} else if state.delivered == nil || *state.delivered != 31 || state.feedback.LastSerial == nil || *state.feedback.LastSerial != 31 {
				t.Fatal("replacement lost its owned feedback receipt")
			}
			starts := 0
			for _, batch := range written {
				for _, row := range feedbackBatchRows(t, batch) {
					if row.RowKind != SASensorAuthUpdate {
						continue
					}
					parsed, err := parseSensorInitializationRecords(row.Body)
					if err != nil {
						t.Fatal(err)
					}
					for _, record := range parsed.Records {
						if record.Key != state.key {
							continue
						}
						if record.Bits < 2 {
							t.Fatal("truncated cinematic record")
						}
						if bitAt(record.Data, 1) == 0 {
							continue // Registration/sense-only rows carry no authority.
						}
						movie, err := readCinematicSensorRecord(record.initialSensorRecord)
						if err != nil {
							t.Fatal(err)
						}
						if movie.Unknown08 {
							starts++
							if !reflect.DeepEqual(movie, activation) {
								t.Fatal("replacement resampled the original activation", movie, activation)
							}
						}
					}
				}
			}
			if starts == 0 {
				t.Fatal("replacement did not write the frozen activation")
			}
			wantRetirements := float64(0)
			if trial.event == IncidentCinematicRetired {
				wantRetirements = 1
			}
			if state.completed != (trial.event == IncidentCinematicRetired) || activity.game.Snapshot().State["retirements"] != wantRetirements {
				t.Fatal("replacement lost once-only retirement policy")
			}
		})
	}
}
