package bap

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func cinematicEventForRevisionTest(owner uint64, key StorySensorKey, serial uint32) CinematicIncident {
	return CinematicIncident{SensorIncidentContext: SensorIncidentContext{
		Header: SensorIncidentHeader{Serial: serial, Subject: IncidentSubject{Kind: 1, Key: owner}},
		Player: SensorIncidentPlayer{CharacterKey: owner},
		Sensor: SensorReference{Registry: key.Key, Family: int8(key.Variant), Index: int16(key.Index)},
	}}
}

func TestCinematicRevisionLegacyJSONAndOriginalWire(t *testing.T) {
	data, err := os.ReadFile("testdata/cinematic-revision048.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Cases []struct {
			Name       string          `json:"name"`
			LegacyJSON json.RawMessage `json:"legacy_json"`
			Payload    string          `json:"payload_hex"`
			Bits       int             `json:"bits"`
			Reset      bool            `json:"reset"`
			Active     int             `json:"native_local_active"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	for _, trial := range fixture.Cases {
		t.Run(trial.Name, func(t *testing.T) {
			var state CinematicSensorState
			if err := json.Unmarshal(trial.LegacyJSON, &state); err != nil {
				t.Fatal(err)
			}
			encoded, err := json.Marshal(state)
			if err != nil {
				t.Fatal(err)
			}
			var before, after map[string]any
			if err := json.Unmarshal(trial.LegacyJSON, &before); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(encoded, &after); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(before, after) || after["Revision"] != nil {
				t.Fatalf("legacy Phase JSON changed: %s", encoded)
			}
			record, err := state.record(trial.Reset)
			if err != nil {
				t.Fatal(err)
			}
			original, err := hex.DecodeString(trial.Payload)
			if err != nil || record.Bits != trial.Bits || !bytes.Equal(record.Data, original) {
				t.Fatalf("original authority changed: bits=%d, bytes=%x, err=%v", record.Bits, record.Data, err)
			}
			decoded, err := readCinematicSensorRecord(record)
			if err != nil || !reflect.DeepEqual(decoded, state) {
				t.Fatalf("whole record did not round-trip: %#v %v", decoded, err)
			}
			// The original native A is inactive with flag true and revision2;
			// B is active with the same flags/activation and revision3.
			if trial.Name == "same" && (state.Revision != 2 || !state.Unknown08 || trial.Active != 0) ||
				trial.Name == "changed" && (state.Revision != 3 || !state.Unknown08 || trial.Active != 1) {
				t.Fatal("independent native witness changed")
			}
		})
	}
}

func TestCinematicActiveRevisionThreeAcceptsEnded(t *testing.T) {
	owner, key := uint64(42), StorySensorKey{0x368a1501, 6, 52}
	movie := CinematicSensorState{Unknown00: 3214, Revision: 3, Unknown08: true, Source: nullSensorReference(), Team: -1}
	feedback := cinematicFeedback{Lifecycle: cinematicPlaying, Started: true}
	next, changed, accepted := applyCinematicIncident(&movie, feedback, owner, key, true,
		IncidentCinematicEnded, cinematicEventForRevisionTest(owner, key, 10))
	if !accepted || !changed || next.Lifecycle != cinematicStopping || movie.Unknown08 || movie.Revision == 3 || movie.Unknown00 != 3214 ||
		!reflect.DeepEqual(movie.Unknown18, []uint64{owner}) {
		t.Fatalf("active revision3 was treated as a stopping mode: %#v %#v", movie, next)
	}
}

func TestCinematicTwoCyclesAndStaleFeedback(t *testing.T) {
	owner, key := uint64(42), StorySensorKey{0x368a1501, 6, 52}
	movie := CinematicSensorState{Revision: cinematicInitialRevision, Source: nullSensorReference(), Team: -1}
	feedback := cinematicFeedback{}
	for cycle := uint32(0); cycle < 2; cycle++ {
		clock := uint32(100 + cycle*100)
		previous := movie.Revision
		if err := startCinematic(&movie, feedback.Lifecycle, &clock); err != nil {
			t.Fatal(err)
		}
		feedback.Lifecycle, feedback.Started = cinematicPlaying, false
		if movie.Revision == previous || movie.Unknown00 != int32(clock) {
			t.Fatal("new cycle reused the received revision or activation")
		}
		frozen := movie
		later := clock + 9
		if err := startCinematic(&movie, feedback.Lifecycle, &later); err != nil || !reflect.DeepEqual(movie, frozen) {
			t.Fatal("idempotent start resampled its frozen command", err)
		}
		if cycle != 0 {
			stale := cinematicEventForRevisionTest(owner, key, 12)
			if _, _, accepted := applyCinematicIncident(&movie, feedback, owner, key, true, IncidentCinematicStarted, stale); accepted {
				t.Fatal("previous-cycle serial was accepted")
			}
		}
		for i, event := range []uint16{IncidentCinematicStarted, IncidentCinematicEnded, IncidentCinematicRetired} {
			in := cinematicEventForRevisionTest(owner, key, 10+cycle*10+uint32(i))
			var accepted bool
			feedback, _, accepted = applyCinematicIncident(&movie, feedback, owner, key, true, event, in)
			if !accepted {
				t.Fatalf("cycle%d event%d rejected", cycle, event)
			}
		}
		if feedback.Lifecycle != cinematicRetired || movie.Unknown08 || movie.Unknown00 != 0 {
			t.Fatal("cycle did not retire and clear its sample")
		}
	}
}

func TestRawCinematicRevisionDoesNotAuthorizeLifecycle(t *testing.T) {
	key, owner := StorySensorKey{0x368a1501, 6, 52}, uint64(42)
	for _, revision := range []CinematicRevision{2, 3, 0xffffffff} {
		core := &selectedAccountCore{MissionAuthority: map[StorySensorKey]missionSensorState{}}
		movie := CinematicSensorState{Unknown00: 3214, Revision: revision, Unknown08: true,
			Source: nullSensorReference(), Team: -1, Unknown18: []uint64{owner}}
		_, result, err := core.applyMissionSensorCommand(key, movie, false, 9999)
		if err != nil || !reflect.DeepEqual(result.Retained, movie) || core.cinematicLifecycle[key] != cinematicIdle {
			t.Fatal("raw wire input inferred a lifecycle or rewrote its activation", err)
		}
		if _, _, accepted := applyCinematicIncident(&movie, cinematicFeedback{}, owner, key, false,
			IncidentCinematicRetired, cinematicEventForRevisionTest(owner, key, 1)); accepted {
			t.Fatal("numeric wire value authorized retirement without a local command")
		}
	}
}

func TestCinematicStartRequiresExplicitInactiveCommand(t *testing.T) {
	key := StorySensorKey{0x368a1501, 6, 52}
	for _, phase := range []cinematicLifecycle{cinematicIdle, cinematicStopping, 255} {
		movie := CinematicSensorState{Revision: 3, Unknown08: true, Source: nullSensorReference(), Team: -1}
		before := movie
		if err := startCinematic(&movie, phase, nil); err == nil || !reflect.DeepEqual(movie, before) {
			t.Fatal("raw active flag authorized an unbound or stopping command")
		}
	}
	core := &selectedAccountCore{MissionAuthority: map[StorySensorKey]missionSensorState{}}
	core.setCinematicLifecycle(key, cinematicPlaying)
	start := CinematicSensorState{Revision: 3, Unknown08: true, Source: nullSensorReference(), Team: -1}
	if _, _, err := core.applyMissionSensorCommand(key, start, false, 10, cinematicStart); err == nil {
		t.Fatal("new start bypassed the active-command stop/drain policy")
	}
	fresh := &selectedAccountCore{MissionAuthority: map[StorySensorKey]missionSensorState{}}
	invalid := start
	invalid.Unknown18 = make([]uint64, 17)
	if _, _, err := fresh.applyMissionSensorCommand(key, invalid, false, 10, cinematicStart); err == nil ||
		fresh.cinematicLifecycle[key] != cinematicIdle || fresh.MissionAuthority[key] != nil {
		t.Fatal("invalid authority mutated the explicit command lifecycle")
	}
}

func TestCinematicFeedbackRejectsWrongOwnerSensorAndSerial(t *testing.T) {
	key, owner := StorySensorKey{0x368a1501, 6, 52}, uint64(42)
	baseline := CinematicSensorState{Unknown00: 3214, Revision: 3, Unknown08: true, Source: nullSensorReference(), Team: -1}
	for _, wrong := range []string{"subject", "player", "sensor", "duplicate", "older"} {
		t.Run(wrong, func(t *testing.T) {
			movie := baseline
			feedback := cinematicFeedback{Lifecycle: cinematicPlaying, Started: true, LastSerial: resourcePointer(uint32(10))}
			in := cinematicEventForRevisionTest(owner, key, 11)
			switch wrong {
			case "subject":
				in.Header.Subject.Key++
			case "player":
				in.Player.CharacterKey++
			case "sensor":
				in.Sensor.Index++
			case "duplicate":
				in.Header.Serial = 10
			case "older":
				in.Header.Serial = 9
			}
			if _, changed, accepted := applyCinematicIncident(&movie, feedback, owner, key, true, IncidentCinematicEnded, in); accepted || changed || !reflect.DeepEqual(movie, baseline) {
				t.Fatal("foreign/stale feedback mutated the current command")
			}
		})
	}
}

func TestMissionCinematicRevisionThreeEndedAndSecondCommand(t *testing.T) {
	session, join := laterMoonCinematicTrial(t, false)
	if _, err := drainLaterMovie(t, session, false); err != errStoryStreamPending {
		t.Fatal("first movie skipped its scene load", err)
	}
	first := session.activity.cinematic
	admitLaterMovie(t, session, join, first.definition.Scene)
	// This is an explicit already active local command with a valid wire
	// revision3, matching the native048 counterexample to numeric Stopping3.
	first.movie.Revision = 3
	session.selectedCore.MissionAuthority[first.key] = first.movie
	activation := first.movie.Unknown00
	advanceLaterMovieRequest(t, session, cinematicRequest(t, join, IncidentCinematicStarted, 10, first.owner, first.key))
	advanceLaterMovieRequest(t, session, cinematicRequest(t, join, IncidentCinematicEnded, 11, first.owner, first.key))
	if first.feedback.Lifecycle != cinematicStopping || first.movie.Unknown08 || first.movie.Unknown00 != activation || first.delivered == nil {
		t.Fatal("revision3 Ended did not produce its owned stop publication")
	}
	advanceLaterMovieRequest(t, session, cinematicRequest(t, join, IncidentCinematicRetired, 12, first.owner, first.key))
	if !first.completed || session.activity.game.Snapshot().State["retirements"] != float64(1) {
		t.Fatal("first command did not complete after its retirement receipt")
	}
	if err := session.activity.game.Dispatch(session.lifetime, game.Event{ID: "movie-request-second", Type: "test.movie.request"}); err != nil {
		t.Fatal(err)
	}
	if _, err := drainLaterMovie(t, session, false); err != errStoryStreamPending {
		t.Fatal("second movie skipped its scene load", err)
	}
	second := session.activity.cinematic
	if first == second || second.commandID == first.commandID || second.key != first.key || second.feedback.LastSerial == nil || *second.feedback.LastSerial != 12 {
		t.Fatal("new command lost its identity or same-producer serial floor")
	}
	admitLaterMovie(t, session, join, second.definition.Scene)
	advanceLaterMovieRequest(t, session, cinematicRequest(t, join, IncidentCinematicRetired, 12, second.owner, second.key))
	if second.completed || second.feedback.Lifecycle != cinematicPlaying {
		t.Fatal("prior-command consumed serial retired the second command")
	}
	advanceLaterMovieRequest(t, session, cinematicRequest(t, join, IncidentCinematicEnded, 13, second.owner, second.key))
	advanceLaterMovieRequest(t, session, cinematicRequest(t, join, IncidentCinematicRetired, 14, second.owner, second.key))
	if !second.completed || session.activity.game.Snapshot().State["retirements"] != float64(2) {
		t.Fatal("second command did not independently stop and retire")
	}
}
