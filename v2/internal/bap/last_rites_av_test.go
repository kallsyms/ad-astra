package bap

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"reflect"
	"slices"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

// Observe encrypted transport only after the real selected writer completed it.
// This wraps the existing authenticated C03/Current/Ready/Started fixture.
type lastRitesAVConn struct {
	storyPartialWriteConn
	key, nonce []byte
	recorder   *retailPresentationTrial
	fail       atomic.Bool
}

func (connection *lastRitesAVConn) Write(data []byte) (int, error) {
	reader := bytes.NewReader(data)
	var messages []outboundMessage
	for reader.Len() > 0 {
		frame, err := ReadFrame(reader, defaultMaxBody)
		if err != nil {
			return 0, err
		}
		plain := frame.Body
		if frame.Kind == FrameKindEncrypted {
			if len(plain) < bapGCMTagSize {
				return 0, io.ErrUnexpectedEOF
			}
			plain, err = bapwire.OpenClientFrame(connection.key, connection.nonce, plain[:bapGCMTagSize], plain[bapGCMTagSize:])
			if err != nil {
				return 0, err
			}
		}
		message, err := ParsePlaintext(plain)
		if err != nil {
			return 0, err
		}
		messages = append(messages, outboundMessage{msgID: message.ID, payload: message.Payload})
	}
	// Sealing advances the connection nonce even when the transport rejects
	// the batch. Follow that cipher cursor without recording a false receipt.
	if connection.fail.Load() {
		return len(data) / 2, io.ErrClosedPipe
	}
	if err := connection.recorder.record(1, messages); err != nil {
		return 0, err
	}
	return connection.storyPartialWriteConn.Write(data)
}

type lastRitesAVServing struct {
	lastRitesInputTrial
	recorder *retailPresentationTrial
	conn     *lastRitesAVConn
	serial   uint32
}

func newLastRitesAVServing(t *testing.T) *lastRitesAVServing {
	t.Helper()
	recorder := &retailPresentationTrial{origin: time.Now(), ctx: t.Context(), sessions: map[int]*Session{}}
	var connection *lastRitesAVConn
	trial := newLastRitesAbyssAdmissionTrial(t, true, func(primary *Session, activity *activityInstance) {
		recorder.sessions[1], recorder.activity = primary, activity
		connection = &lastRitesAVConn{key: bytes.Clone(primary.crypto.key), nonce: bytes.Clone(primary.crypto.txNonce), recorder: recorder}
		primary.conn = connection
	})
	if trial.activity.game.Snapshot().ActivityHash != lastRitesSelection.ActivityHash {
		t.Fatal("actual normal265 selection lost persisted activity identity")
	}
	return &lastRitesAVServing{lastRitesInputTrial: trial, recorder: recorder, conn: connection, serial: 1000}
}

func (trial *lastRitesAVServing) lens(t *testing.T) {
	t.Helper()
	trial.advance(lastRitesExitRequest(t, trial.lastRitesInputTrial, trial.core.Join.Identity.CharacterKey, trial.serial))
	trial.serial++
	trial.current(32, 4)
	trial.advance(startupPlayerSensorRequest(t, trial.join, trial.core.primaryPlayerSensorKey(), 4, 3, true, false))
	if trial.activity.game.Snapshot().State["lensEntered"] == true {
		t.Fatal("Ready-only armed new Lens presentation")
	}
	trial.advance(startupPlayerSensorRequest(t, trial.join, trial.core.primaryPlayerSensorKey(), 4, 4, true, true))
}

func (trial *lastRitesAVServing) trigger(t *testing.T, index int) SelectedAccountRequest {
	t.Helper()
	trial.serial++
	var body SchemaBitWriter
	owner := trial.core.Join.Identity.CharacterKey
	for _, write := range []func(*SchemaBitWriter) error{
		(SensorIncidentHeader{Serial: trial.serial, Subject: IncidentSubject{Kind: 1, Key: owner}}).write,
		(SensorIncidentPlayer{CharacterKey: owner}).write,
		(SensorReference{lastRitesMission, 29, int16(index)}).write,
	} {
		if err := write(&body); err != nil {
			t.Fatal(err)
		}
	}
	body.WriteUint(0, 32)
	encoded, err := (StoryIncident{Events: []uint16{2665}, Payload: body.Bytes()}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return NewSelectedAccountRequest(trial.primary.serviceToken, SAIncident, encoded, 0)
}

func (trial *lastRitesAVServing) funeral(t *testing.T) {
	t.Helper()
	trial.lens(t)
	earnLastRitesFuneralInput(t, trial.lastRitesInputTrial, func() { trial.advance(trial.trigger(t, 42)) })
}

func (trial *lastRitesAVServing) scan(scanning bool, progress float32, revision int32) SelectedAccountRequest {
	trial.serial++
	key := StorySensorKey{lastRitesMission, 63, 35}
	var body SchemaBitWriter
	body.WriteUint(0, 10)
	body.WriteBit(true)
	body.WriteUint(uint64(key.Key), 32)
	body.WriteUint(uint64(key.Variant+1), 7)
	body.WriteUint(uint64(key.Index+32768), 16)
	body.WriteBit(true)
	body.WriteBit(scanning)
	body.WriteUint(uint64(math.Float32bits(progress)), 32)
	body.WriteUint(uint64(uint32(revision)^0x80000000), 32)
	body.WriteUint(uint64(trial.serial), 32)
	body.WriteBit(false)
	return NewSelectedAccountRequest(trial.primary.serviceToken, SAKind06, body.Bytes(), 0)
}

func (trial *lastRitesAVServing) music(t *testing.T, mask uint32) {
	t.Helper()
	key := StorySensorKey{lastRitesAudio, 11, 26}
	state, present := trial.core.MissionAuthority[key].(MusicSensorState)
	if !present || !slices.Equal(state.Arguments, []uint32{mask}) {
		t.Fatal("published complete music word differs", state, mask)
	}
	found := false
	for _, row := range trial.recorder.MusicObservations() {
		found = found || row.Key == key && slices.Equal(row.State.Arguments, []uint32{mask})
	}
	if !found {
		t.Fatal("actual encrypted selected writer omitted music word", mask)
	}
}

func (trial *lastRitesAVServing) consumer(t *testing.T, request SelectedAccountRequest) error {
	t.Helper()
	if _, err := trial.primary.destinationCoreSensorFeedback(request); err != nil {
		return err
	}
	scenes, err := lastRitesSpec().resolve()
	if err != nil {
		return err
	}
	trial.activity.mu.Lock()
	defer trial.activity.mu.Unlock()
	return trial.activity.authoredStrikeInput(t.Context(), trial.primary, request, scenes)
}

func TestLastRitesAVActualC03InputsWriterAndResults(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newLastRitesAVServing(t)
		trial.music(t, 1)
		trial.funeral(t)
		trial.music(t, 4)
		scanner := StorySensorKey{lastRitesMission, 63, 35}
		revision := trial.core.MissionAuthority[scanner].(GhostLinkState).RestartRevision
		for _, request := range []SelectedAccountRequest{trial.scan(true, 0.25, revision-1), trial.scan(true, 0, revision), trial.scan(false, 0.25, revision)} {
			trial.advance(request)
			if trial.activity.game.Snapshot().State["coffinAnalysisStarted"] == true {
				t.Fatal("stale, zero or non-scanning partial acquired narrative")
			}
		}
		request := trial.scan(true, 0.25, revision)
		trial.advance(request)
		voice := trial.core.MissionAuthority[StorySensorKey{lastRitesAudio, 5, 17}].(SequenceSensorState)
		if voice.Marker == 255 || trial.activity.game.Snapshot().State["coffinAnalysisStarted"] != true {
			t.Fatal("owned published partial scan omitted its narrative")
		}
		trial.advance(request)
		trial.advance(trial.scan(true, 0.5, revision))
		if !reflect.DeepEqual(voice, trial.core.MissionAuthority[StorySensorKey{lastRitesAudio, 5, 17}]) {
			t.Fatal("duplicate/second partial restarted essence speech")
		}
		trial.advance(trial.scan(false, 1.05, revision))
		trial.music(t, 16)
		// Virtual wall time runs the existing gameplay scheduler. No kills or
		// presentation duration grant extraction, and no fitted AV timer exists.
		time.Sleep(181 * time.Second)
		synctest.Wait()
		if trial.activity.game.Snapshot().State["phase"] != "extract" {
			t.Fatal("existing full survival timer did not arm extraction")
		}
		monitor := trial.core.MissionAuthority[StorySensorKey{lastRitesMission, 28, 46}].(PlayerMonitorState)
		trial.advance(lastRitesMonitorRequest(t, trial.primary, 6001, monitor.Unknown08, 1))
		trial.music(t, 32)
		ending := trial.core.MissionAuthority[StorySensorKey{lastRitesAudio, 5, 24}]
		time.Sleep(31 * time.Second)
		synctest.Wait()
		if trial.activity.game.Snapshot().State["phase"] != "postgame" || !trial.activity.resultsDelivered {
			t.Fatal("actual main completion/Results drain failed")
		}
		trial.music(t, 32)
		if !reflect.DeepEqual(ending, trial.core.MissionAuthority[StorySensorKey{lastRitesAudio, 5, 24}]) {
			t.Fatal("Results stopped or replayed existing rescue speech")
		}
		trial.current(16, 2)
		trial.advance(startupPlayerSensorRequest(t, trial.join, trial.core.primaryPlayerSensorKey(), 2, 6002, true, false))
		trial.advance(startupPlayerSensorRequest(t, trial.join, trial.core.primaryPlayerSensorKey(), 2, 6003, true, true))
		trial.music(t, 0)
		var emissions []map[string]any
		for _, row := range trial.recorder.Observations() {
			emissions = append(emissions, map[string]any{"controller_key": fmt.Sprintf("%08x:%d:%d", row.Key.Key, row.Key.Variant, row.Key.Index),
				"marker": row.State.Marker, "arguments": row.State.Arguments, "source": "actual_encrypted_selected_writer"})
		}
		for _, row := range trial.recorder.MusicObservations() {
			emissions = append(emissions, map[string]any{"controller_key": fmt.Sprintf("%08x:%d:%d", row.Key.Key, row.Key.Variant, row.Key.Index),
				"arguments": row.State.Arguments, "source": "actual_selected_writer_family11_ungraded"})
		}
		body, err := json.Marshal(map[string]any{"runtime_kind": "registered_last_rites_actual_C03_collectors_encrypted_selected_writer",
			"presentation_emissions": emissions, "population_records": len(trial.recorder.PopulationObservations()),
			"limits": []string{"Generated inputs except retained captured coffin ACK cohort", "No video clock alignment/audible acceptance", "F11 remains ungraded"}})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("D1_LAST_RITES_WRITER_JSON=%s", body)
	})
}

func TestLastRitesAVPartialScanUsesPublishedAuthorityDuringFrozenWrites(t *testing.T) {
	for _, prepared := range []bool{false, true} {
		t.Run(fmt.Sprintf("prepared=%v", prepared), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := newLastRitesAVServing(t)
				trial.funeral(t)
				key := StorySensorKey{lastRitesMission, 63, 35}
				revision := trial.core.MissionAuthority[key].(GhostLinkState).RestartRevision
				commands := []storySensorCommand{primarySensorCommand(lastRitesMission, "lens_funeral_phase.crota_ghost_link", 63,
					GhostLinkState{Enabled: true, RestartRevision: revision})}
				if prepared {
					if err := trial.activity.projectStoryCommands(t.Context(), "scan-disable", []storySensorCommand{
						primarySensorCommand(lastRitesMission, "lens_funeral_phase.crota_ghost_link", 63, GhostLinkState{RestartRevision: revision})}); err != nil {
						t.Fatal(err)
					}
				} else {
					commands = []storySensorCommand{primarySensorCommand(lastRitesFuneral, "teleport_point", 4, ObjectInitialState{})}
				}
				trial.conn.fail.Store(true)
				if err := trial.activity.projectStoryCommands(t.Context(), "scan-frozen", commands); !errors.Is(err, io.ErrClosedPipe) {
					t.Fatal("negative did not freeze actual transport", err)
				}
				// The strict general startup wrapper may reject before this
				// already-admitted consumer. Exercise actual receiver feedback
				// plus the shared collector without relaxing that outer policy.
				err := trial.consumer(t, trial.scan(true, 0.25, revision))
				if err != nil && !errors.Is(err, errStoryStreamPending) {
					t.Fatal(err)
				}
				if earned := trial.activity.game.Snapshot().State["coffinAnalysisStarted"] == true; earned == prepared {
					t.Fatal("partial scan confused committed and prepared authority", earned, prepared)
				}
				trial.conn.fail.Store(false)
				if err := trial.activity.projectStoryCommands(t.Context(), "scan-frozen", commands); err != nil {
					t.Fatal(err)
				}
				if err := trial.activity.drain(t.Context()); err != nil {
					t.Fatal(err)
				}
				trial.advance(trial.scan(true, 0.4, revision))
				if trial.activity.game.Snapshot().State["coffinAnalysisStarted"] != true {
					t.Fatal("written scanner did not admit a new positive partial")
				}
			})
		})
	}
}

func TestLastRitesAVPartialScanRequiresCurrentAdmittedPrimary(t *testing.T) {
	for _, test := range []struct {
		name    string
		change  func(*lastRitesAVServing)
		refusal string
	}{
		{"foreign selection", func(trial *lastRitesAVServing) { trial.core.Selection.ActivityHash++ }, ""},
		{"stale load", func(trial *lastRitesAVServing) { trial.core.Load.GoalPhase = 2 }, ""},
		{"unpublished", func(trial *lastRitesAVServing) { trial.core.Published = false }, "destination observation before publication"},
		{"uninitialized scene", func(trial *lastRitesAVServing) { trial.core.ClientSceneInitialized = false }, ""},
		{"withdrawn peer", func(trial *lastRitesAVServing) { trial.core.PeerWithdrawn = true }, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := newLastRitesAVServing(t)
				trial.funeral(t)
				revision := trial.core.MissionAuthority[StorySensorKey{lastRitesMission, 63, 35}].(GhostLinkState).RestartRevision
				test.change(trial)
				if err := trial.consumer(t, trial.scan(true, 0.25, revision)); err != nil && err.Error() != test.refusal || err == nil && test.refusal != "" {
					t.Fatal("negative returned a different receiver/consumer result", err, test.refusal)
				}
				if trial.activity.game.Snapshot().State["coffinAnalysisStarted"] == true {
					t.Fatal("foreign/unready source earned essence speech")
				}
			})
		})
	}
}

func TestLastRitesAVFailedCoffinPublicationAndObserverPreserveEarnedState(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newLastRitesAVServing(t)
		trial.funeral(t)
		mark := trial.recorder.MusicMark()
		trial.conn.fail.Store(true)
		request := NewSelectedAccountRequest(trial.primary.serviceToken, SAKind06, capturedLastRitesCoffinACK(t), 0)
		if err := trial.primary.handleGeneratedStory(t.Context(), request); !errors.Is(err, io.ErrClosedPipe) {
			t.Fatal("coffin input did not freeze actual failed presentation output", err)
		}
		if trial.activity.game.Snapshot().State["coffinScanned"] != true || len(trial.activity.game.Snapshot().Pending) == 0 {
			t.Fatal("failed delivery lost its independently earned coffin transition")
		}
		if len(trial.recorder.MusicObservations()) != mark {
			t.Fatal("failed batch was recorded as delivered music")
		}
		trial.conn.fail.Store(false)
		if err := trial.activity.drain(t.Context()); err != nil {
			t.Fatal(err)
		}
		trial.music(t, 16)
		deadline := trial.activity.game.Snapshot().State["survivalDeadline"]
		voiceMark := trial.recorder.Mark()
		time.Sleep(20 * time.Second)
		if err := trial.activity.activityAdapter().Resume(t.Context(), trial.activity, "survival-observer"); err != nil {
			t.Fatal(err)
		}
		trial.advance(startupPlayerSensorRequest(t, trial.join, trial.core.primaryPlayerSensorKey(), 4, 9100, true, true))
		if trial.activity.game.Snapshot().State["survivalDeadline"] != deadline {
			t.Fatal("observer replacement restarted an already earned survival interval")
		}
		trial.music(t, 16)
		for _, row := range trial.recorder.Observations()[voiceMark:] {
			if row.State.Marker != SequenceStoppedMarker {
				t.Fatal("survival observer replayed exposure or arrival speech", row)
			}
		}
	})
}

func TestLastRitesAVQuotaAndObserverRetainSurvivors(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newLastRitesAVServing(t)
		trial.lens(t)
		first := StorySensorKey{lastRitesBridge, 1, 5}
		other := StorySensorKey{lastRitesBridge, 1, 7}
		before := trial.core.MissionAuthority[other].(SquadSensorState)
		quota := trial.core.MissionAuthority[first].(SquadSensorState)
		trial.advance(NewSelectedAccountRequest(trial.primary.serviceToken, SAKind06,
			enemyOfMyEnemyQuotaBody(t, first, 9001, *quota.Generation, *quota.DesiredMemberCounts), 0))
		if state := trial.activity.game.Snapshot().State; state["cleared"].(map[string]any)["patrol:right_balcony_patrol_squad"] != true {
			t.Fatal("actual current quota did not clear its own optional patrol")
		}
		if after := trial.core.MissionAuthority[other].(SquadSensorState); !reflect.DeepEqual(after, before) {
			t.Fatal("one patrol's quota replenished surviving patrol", before, after)
		}
		cleared := trial.core.MissionAuthority[first].(SquadSensorState)
		voiceMark := trial.recorder.Mark()
		if err := trial.activity.activityAdapter().Resume(t.Context(), trial.activity, "last-rites-observer"); err != nil {
			t.Fatal(err)
		}
		trial.advance(startupPlayerSensorRequest(t, trial.join, trial.core.primaryPlayerSensorKey(), 4, 9002, true, true))
		trial.music(t, 4)
		if after := trial.core.MissionAuthority[other].(SquadSensorState); !reflect.DeepEqual(after, before) {
			t.Fatal("observer replacement replenished surviving patrol", before, after)
		}
		if after := trial.core.MissionAuthority[first].(SquadSensorState); after.DesiredMemberCounts == nil ||
			!slices.Equal(*after.DesiredMemberCounts, *cleared.DesiredMemberCounts) || slices.ContainsFunc(*after.DesiredMemberCounts, func(v int16) bool { return v > 0 }) {
			t.Fatal("observer replacement rearmed a cleared patrol", after)
		}
		for _, row := range trial.recorder.Observations()[voiceMark:] {
			if row.State.Marker != SequenceStoppedMarker {
				t.Fatal("observer replacement replayed finite speech", row)
			}
		}
	})
}
