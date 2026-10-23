package bap

import (
	"encoding/json"
	"io"
	"net"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Allow earlier cohort retirement writes, then withhold the actual prepared
// active63 publication. The next outbox command must remain unprepared.
type lastArrayMusicEndWriteConn struct {
	net.Conn
	session   *Session
	fail      bool
	attempted bool
}

func (connection *lastArrayMusicEndWriteConn) Write(data []byte) (int, error) {
	state, ok := connection.session.selectedCore.MissionAuthority[lastArrayAVMusic].(SequenceSensorState)
	if connection.fail && ok && state.Marker == 0 && slices.Equal(state.Arguments, []uint32{63}) {
		connection.attempted = true
		return len(data) / 2, io.ErrClosedPipe
	}
	return connection.Conn.Write(data)
}

func lastArrayAVMusicEndAnchors(t *testing.T, source retailPresentationSegment) []retailPresentationAnchor {
	t.Helper()
	var expected []retailPresentationAnchor
	for _, frame := range []int{19920, 19927} {
		for _, anchor := range earthMoonRetailAnchors(t, source, frame, lastArrayPresentation) {
			if anchor.Resource.key(t) == lastArrayAVMusic {
				expected = append(expected, anchor)
			}
		}
	}
	if len(expected) != 2 || expected[0].Authority.Marker != 0 || expected[1].Authority.Marker != SequenceStoppedMarker ||
		expected[1].Authority.StartTick != -1 || !slices.Equal(expected[0].Authority.Arguments, []uint32{63}) ||
		!slices.Equal(expected[1].Authority.Arguments, []uint32{63}) {
		t.Fatal("original active63 then explicit stop oracle changed", expected)
	}
	return expected
}

// The field10 shape is independently capture-backed. These declared probes
// exercise the actual serving generation and quota boundaries, without claiming
// replay of the original sparse observations.
func lastArrayAVMusicEndQuota(t *testing.T, trial *retailPresentationTrial, generation uint32, consumed int32) error {
	t.Helper()
	fields := bapwire.SchemaFields{0: {Scalar: uint64(generation)}, 10: {Fields: bapwire.SchemaFields{
		0: {Scalar: 1}, 1: {Array: &bapwire.SchemaArray{Count: 1, Entries: map[int]bapwire.SchemaFields{
			0: {0: {Scalar: uint64(uint32(consumed) ^ 0x80000000)}},
		}}},
	}}}
	return lastArrayAVInput(t, trial, 1, lastArrayAVRequest(t, trial.sessions[1], StorySensorKey{lastArrayRoom, 1, 49}, fields))
}

func TestLastArrayAVDefenseClearWritesOriginalMusicEndingBeforeReturn(t *testing.T) {
	for _, failedWrite := range []bool{false, true} {
		name := "successful-writer"
		if failedWrite {
			name = "failed-writer-retry"
		}
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial, source := lastArrayAVDefenseTrial(t)
				expected := lastArrayAVMusicEndAnchors(t, source)
				for _, group := range []string{"sq_hive_assault_thrall_first1", "sq_hive_assault_heavy01a",
					"sq_hive_assault_trooper02a", "sq_hive_assault_heavy02a"} {
					lastArrayAVClear(t, trial, group)
				}
				session := trial.sessions[1]
				key := StorySensorKey{lastArrayRoom, 1, 49}
				demand := trial.activity.publishedStrikeCaptureAuthority(session, session.selectedCore, key).(SquadSensorState)
				if demand.Generation == nil || demand.DesiredMemberCounts == nil || !slices.Equal(*demand.DesiredMemberCounts, []int16{2}) {
					t.Fatal("final required cohort lacks its actual source allocation", demand)
				}
				before := lastArrayAVLiveMusic(t, trial)
				mark := trial.Mark()
				// Reverse the two final mandatory clears. An optional clear, a
				// foreign generation and partial quota cannot request the ending.
				lastArrayAVClear(t, trial, "sq_hive_assault_heavy03a")
				lastArrayAVClear(t, trial, "sq_hive_assault_trooper03b")
				for _, probe := range []struct {
					generation uint32
					consumed   int32
				}{{*demand.Generation + 1, 2}, {*demand.Generation, 0}, {*demand.Generation, 1}} {
					if err := lastArrayAVMusicEndQuota(t, trial, probe.generation, probe.consumed); err != nil {
						t.Fatal(err)
					}
				}
				trial.AssertNone(t, mark, lastArrayAVMusic)
				if state := trial.activity.game.Snapshot().State; state["phase"] != "defense" || state["wave"] != float64(3) || state["defenseComplete"] == true {
					t.Fatal("negative quota controls earned the ending", state)
				}
				mark = trial.Mark()
				writer := &lastArrayMusicEndWriteConn{Conn: session.conn, session: session, fail: failedWrite}
				session.conn = writer
				err := lastArrayAVMusicEndQuota(t, trial, *demand.Generation, 2)
				if failedWrite {
					if err == nil || !writer.attempted || len(trial.activity.storyPending) == 0 {
						t.Fatal("did not withhold a real final authority writer", err)
					}
					trial.AssertNone(t, mark, lastArrayAVMusic)
					prepared := session.selectedCore.MissionAuthority[lastArrayAVMusic].(SequenceSensorState)
					published := trial.activity.publishedStrikeCaptureAuthority(session, session.selectedCore, lastArrayAVMusic).(SequenceSensorState)
					if prepared.Marker != 0 || !slices.Equal(prepared.Arguments, []uint32{63}) || prepared.StartTick != before.State.StartTick ||
						published.Marker != 0 || !slices.Equal(published.Arguments, []uint32{31}) {
						t.Fatal("later unprepared stop overtook the frozen active63 write", prepared, published)
					}
					time.Sleep(time.Second)
					writer.fail = false
					trial.activity.mu.Lock()
					err = trial.activity.drain(trial.ctx)
					trial.activity.mu.Unlock()
				}
				if err != nil {
					t.Fatal("earned final authority writer", err)
				}
				trial.Assert(t, mark, []StorySensorKey{lastArrayAVMusic}, expected...)
				var music []retailPresentationObservation
				for _, row := range trial.Observations()[mark:] {
					if row.Key == lastArrayAVMusic && !row.Refresh {
						music = append(music, row)
					}
				}
				assertRetailPresentationRetainedAge(t, before, music[0])
				if music[1].State.StartTick != -1 || music[1].Header <= music[0].Header {
					t.Fatal("explicit stop omitted native sample or publication order", music)
				}
				if state := trial.activity.game.Snapshot().State; state["phase"] != "finish" || state["completed"] == true || state["defenseComplete"] != true {
					t.Fatal("music ending changed the earned return gate", state)
				}
				optionalKey := StorySensorKey{lastArrayRoom, 1, 51}
				optional := trial.activity.publishedStrikeCaptureAuthority(session, session.selectedCore, optionalKey).(SquadSensorState)
				if optional.DesiredMemberCounts == nil || !slices.Equal(*optional.DesiredMemberCounts, []int16{2}) {
					t.Fatal("music ending retired a living optional cohort", optional)
				}
				retainedMark := trial.Mark()
				if err := lastArrayAVMusicEndQuota(t, trial, *demand.Generation, 2); err != nil {
					t.Fatal(err)
				}
				trial.AssertNone(t, retainedMark, lastArrayAVMusic)
				// Use the real observer restoration API and a fresh owned player
				// report. Finish restoration must retain the stopped lifetime.
				trial.activity.mu.Lock()
				err = trial.activity.resumeMissionScene(trial.ctx, game.Event{ID: "array-ending-observer", Type: "strike.observation.restarted"})
				trial.activity.mu.Unlock()
				if err != nil {
					t.Fatal(err)
				}
				player := startupPlayerSensorRequest(t, SelectedAccountRequest{ServiceToken: session.serviceToken}, session.selectedCore.primaryPlayerSensorKey(), 9,
					session.selectedCore.Senses[session.selectedCore.primaryPlayerSensorKey()].Sequence+1, true, true)
				writeMSBUintBits(player.Body, 0, 10, uint64(session.restorationWire().sensorEpoch)<<1)
				if err := lastArrayAVInput(t, trial, 1, player); err != nil {
					t.Fatal(err)
				}
				trial.Refresh(t, 1)
				for _, row := range trial.Observations()[retainedMark:] {
					if row.Key == lastArrayAVMusic && (row.State.Marker != SequenceStoppedMarker || row.State.StartTick != -1 || !slices.Equal(row.State.Arguments, []uint32{63})) {
						t.Fatal("duplicate clear or retained finish resurrected the music", row)
					}
				}
				if state := trial.activity.game.Snapshot().State; state["ready"] != true || state["phase"] != "finish" || state["completed"] == true {
					t.Fatal("observer restoration lost the earned return gate", state)
				}
				body, err := json.Marshal(map[string]any{"failed_writer_retry": failedWrite, "observations": trial.Observations(),
					"final_state": trial.activity.game.Snapshot().State, "original_active_frame": 19920, "original_stop_frame": 19927,
					"limits": []string{"Canonical current-generation quota probes; not original field10 replay", "Best-effort earned defense completion anchor; no captured interval fitted", "Native bank owns40000ms Stop tail; no server timer or audible claim"}})
				if err != nil {
					t.Fatal(err)
				}
				t.Logf("LAST_ARRAY_SECOND_PASS_MUSIC_END %s", body)
			})
		})
	}
}
