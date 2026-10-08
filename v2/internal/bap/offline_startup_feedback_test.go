//go:build offlineaudit

package bap

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// This is a stage-boundary oracle. The preceding Playing row supplies the
// already-applied lifetime/origin; the pending authored controllers are the
// declared next application. It does not infer the original C06 dispatch time
// or the later objective/timer scheduler from transport arrival timestamps.
func TestOfflineScriptedControllerStageFromPriorPlaying(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		path, err := resolveRepoRelativePath("captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl")
		if err != nil {
			t.Fatal(err)
		}
		prior := readStartupAuditPrior(t, path, 9, 44997)
		// Stop reading at the earlier row46, before comparison row47.
		prefix := startupAuditConnectionPrefix(t, path, 9, 45006, resourcePointer(uint32(46)))
		if len(prefix) == 0 || prefix[len(prefix)-1].Context != 46 {
			t.Fatal("preceding Playing publication missing")
		}
		last := prefix[len(prefix)-1]
		payload, err := hex.DecodeString(last.PayloadHex)
		if err != nil {
			t.Fatal(err)
		}
		playing, err := ParseSelectedAccountResponse(payload)
		if err != nil {
			t.Fatal(err)
		}
		stream, _, origin, _ := admissionStreamForTest(t, playing.Body)
		for _, record := range stream.Records {
			switch record.Key.Variant {
			case 16:
				prior.lifetime, err = readActivityLifetimeRecord(record.initialSensorRecord)
			case 12:
				var player PlayerSensorRecord
				player, err = parsePlayerSensorRecord(record.initialSensorRecord)
				if err == nil && player.Authority != nil {
					prior.retained[record.Key] = missionPlayerState{*player.Authority}
				}
			default:
				t.Fatal("unexpected preceding handshake record", record.Key)
			}
			if err != nil {
				t.Fatal(err)
			}
		}
		if prior.lifetime.Phase != ActivityLifetimePlaying {
			t.Fatal("prior lifetime has not begun Playing")
		}
		var generated []SelectedAccountResponse
		s, _, ctx := startupSessionWithJoin(t, darkWithinActivity, prior.token, prior.join, func(batch outboundBatch) {
			generated = append(generated, feedbackBatchRows(t, batch)...)
		})
		a := &activityInstance{kind: "dark-within"}
		a.sockets[0] = s
		s.activity, s.restorationSocket = a, 1
		s.serviceToken = prior.token
		for key, state := range prior.retained {
			s.selectedCore.MissionAuthority[key] = state
		}
		s.selectedCore.MissionAuthority[StorySensorKey{0x4786c0e0, 16, 3}] = prior.lifetime
		board := prior.retained[activityScoreboardKey].(ActivityScoreboard)
		if board.ClockReference == nil || board.ClockReference.WorldID == nil {
			t.Fatal("prior admission has no gameplay world reference")
		}
		board.gameplayClock, err = newGameplayClock(*board.ClockReference.WorldID, origin)
		if err != nil {
			t.Fatal(err)
		}
		s.selectedCore.MissionAuthority[activityScoreboardKey] = board
		s.towerBubble.responseContext = last.Context
		s.towerBubble.restoreSensorClock(sensorClockState{Sequence: origin, Frame: origin, At: time.Now()})
		commands, err := storyEffectCommands("activity.player-ready/dark-within")
		if err != nil {
			t.Fatal(err)
		}
		// The prior publication already applied the contiguous lifetime/player
		// handshake. The remaining production command stage is the input here.
		for len(commands) > 0 && (commands[0].Family == 16 || commands[0].Family == 12) {
			commands = commands[1:]
		}
		if err := a.projectStoryCommands(ctx, "declared-pending-startup-controllers", commands); err != nil {
			t.Fatal(err)
		}
		// Comparison data is first read after the real projector/writer returns.
		var expected []SelectedAccountResponse
		for _, frame := range startupAuditConnectionFrames(t, path, 9, 45006) {
			if frame.Order != 45006 || frame.Context != 47 || frame.ID != MsgSelectedAccountResp {
				continue
			}
			payload, err := hex.DecodeString(frame.PayloadHex)
			if err != nil {
				t.Fatal(err)
			}
			row, err := ParseSelectedAccountResponse(payload)
			if err != nil {
				t.Fatal(err)
			}
			row.Context = frame.Context
			expected = append(expected, row)
		}
		if len(generated) != 1 || len(expected) != 1 {
			t.Fatalf("controller stage rows %d/%d", len(generated), len(expected))
		}
		actual, target := generated[0], expected[0]
		if actual.Variant != target.Variant || actual.ServiceToken != target.ServiceToken || actual.RowKind != target.RowKind || actual.Context != target.Context || !bytes.Equal(actual.Body, target.Body) {
			got, _, gotSequence, _ := admissionStreamForTest(t, actual.Body)
			want, _, wantSequence, _ := admissionStreamForTest(t, target.Body)
			t.Logf("controller stage clocks%d/%d context%d/%d variant%d/%d tokenEqual%v records%d/%d", gotSequence, wantSequence, actual.Context, target.Context, actual.Variant, target.Variant, actual.ServiceToken == target.ServiceToken, len(got.Records), len(want.Records))
			for index := 0; index < min(len(got.Records), len(want.Records)); index++ {
				a, b := got.Records[index], want.Records[index]
				if a.Key != b.Key || a.Bits != b.Bits || !bytes.Equal(a.Data, b.Data) {
					t.Logf("record%d key%v/%v bits%d/%d bytes%x/%x", index, a.Key, b.Key, a.Bits, b.Bits, a.Data, b.Data)
				}
			}
			t.Fatal("complete selected controller row differs from independent target")
		}
		t.Logf("earlier Playing context%d/sequence%d -> complete controller selected row context%d byte-exact", last.Context, origin, actual.Context)
	})
}

// The admitted credential/roster/authorities and clock floor precede the real
// captured Started C06. Investment lease validation is a declared prerequisite;
// the production sensed handler and shared scripted startup adapter both run.
func TestOfflineScriptedStartupFromPriorState(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		path, err := resolveRepoRelativePath("captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl")
		if err != nil {
			t.Fatal(err)
		}
		const connection, inputFrame, targetFrame = 9, 44997, 45006
		prior := readStartupAuditPrior(t, path, connection, inputFrame)
		var generated []SelectedAccountResponse
		s, _, ctx := startupSessionWithJoin(t, darkWithinActivity, prior.token, prior.join, func(batch outboundBatch) {
			generated = append(generated, feedbackBatchRows(t, batch)...)
		})
		runtime, err := game.Open(ctx, "dark-startup-prior", "declared-prior-owner", "dark-within", game.DarkWithinScript, nil)
		if err != nil {
			t.Fatal(err)
		}
		a := &activityInstance{kind: "dark-within", game: runtime}
		a.sockets[0] = s
		s.activity, s.restorationSocket = a, 1
		s.serviceToken = prior.token
		core := s.selectedCore
		core.MissionAuthority[StorySensorKey{0x4786c0e0, 16, 3}] = prior.lifetime
		core.Story.Ready = prior.lifetime.Phase == ActivityLifetimeReady
		for key, state := range prior.retained {
			core.MissionAuthority[key] = state
		}
		s.towerBubble.current = &bubbleReference{Index: core.Definition.InitialInsertion}
		s.towerBubble.responseContext = prior.responseContext
		s.towerBubble.restoreSensorClock(sensorClockState{Sequence: prior.sequence, Frame: prior.sequence, At: time.Now()})
		if handled, err := s.handleSelectedAccountCore(ctx, prior.request); !handled || err != nil {
			t.Fatal("captured sense handler", err)
		}
		a.mu.Lock()
		err = a.advanceStoryStartup(ctx, s, prior.request, core)
		a.mu.Unlock()
		if err != nil {
			t.Fatal("scripted startup adapter", err)
		}
		// Targets are opened only after generation and all successful writer receipts.
		var expected []SelectedAccountResponse
		for _, frame := range startupAuditConnectionFrames(t, path, connection, targetFrame) {
			if frame.Order != targetFrame || frame.ID != MsgSelectedAccountResp {
				continue
			}
			payload, err := hex.DecodeString(frame.PayloadHex)
			if err != nil {
				t.Fatal(err)
			}
			row, err := ParseSelectedAccountResponse(payload)
			if err != nil {
				t.Fatal(err)
			}
			row.Context = frame.Context
			expected = append(expected, row)
		}
		if len(generated) == 0 || len(expected) == 0 {
			t.Fatal("missing startup publication or comparison rows")
		}
		for _, group := range []struct {
			name string
			rows []SelectedAccountResponse
		}{{"generated", generated}, {"expected", expected}} {
			for index, row := range group.rows {
				stream, _, sequence, _ := admissionStreamForTest(t, row.Body)
				var keys []StorySensorKey
				for _, record := range stream.Records {
					keys = append(keys, record.Key)
				}
				t.Logf("%s row%d context%d sequence%d ordered keys%v", group.name, index, row.Context, sequence, keys)
			}
		}
		actual, _, _, _ := admissionStreamForTest(t, generated[0].Body)
		want, _, _, _ := admissionStreamForTest(t, expected[0].Body)
		if len(actual.Records) != len(want.Records) {
			t.Fatalf("startup handshake records%d/%d", len(actual.Records), len(want.Records))
		}
		for index, record := range actual.Records {
			target := want.Records[index]
			if record.Key != target.Key || record.Bits != target.Bits || !bytes.Equal(record.Data, target.Data) {
				t.Errorf("handshake ordered record%d differs: %v/%v bits%d/%d", index, record.Key, target.Key, record.Bits, target.Bits)
				if record.Key.Variant == 16 && target.Key.Variant == 16 {
					actualLifetime, actualErr := readActivityLifetimeRecord(record.initialSensorRecord)
					wantedLifetime, wantedErr := readActivityLifetimeRecord(target.initialSensorRecord)
					t.Logf("prior lifetime%+v; generated%+v (%v); target%+v (%v)", prior.lifetime, actualLifetime, actualErr, wantedLifetime, wantedErr)
				}
			}
		}
		// Packet grouping, contexts and absolute samples are evidence, not the
		// acceptance boundary. DarkJ completed this generated startup through Orbit.
		t.Logf("transport diagnostic: startup rows%d/%d; preceding clock floor%d", len(generated), len(expected), prior.sequence)
		for index := 0; index < min(len(generated), len(expected)); index++ {
			actual, target := generated[index], expected[index]
			t.Logf("transport row%d context%d/%d bodyEqual=%t", index, actual.Context, target.Context, bytes.Equal(actual.Body, target.Body))
		}
		assertDarkStartupBehavior(t, s, prior, generated, expected)
		// Compare opening presentation with its independently recorded fully
		// resolved state, not the retail packet at which that presentation appeared.
		// This later target is also opened only after the real input has run.
		delivered := map[StorySensorKey]initialSensorRecord{}
		for _, row := range generated {
			stream, _, _, _ := admissionStreamForTest(t, row.Body)
			for _, record := range stream.Records {
				delivered[record.Key] = record.initialSensorRecord
			}
		}
		presentation := 0
		for _, frame := range startupAuditConnectionFrames(t, path, connection, 45091) {
			if frame.Order != 45091 || frame.ID != MsgSelectedAccountResp {
				continue
			}
			payload, err := hex.DecodeString(frame.PayloadHex)
			if err != nil {
				t.Fatal(err)
			}
			row, err := ParseSelectedAccountResponse(payload)
			if err != nil {
				t.Fatal(err)
			}
			if row.RowKind != SASensorAuthUpdate {
				continue
			}
			stream, _, _, _ := admissionStreamForTest(t, row.Body)
			for _, record := range stream.Records {
				if record.Key.Variant != 32 && record.Key.Variant != 39 {
					continue
				}
				actual, exists := delivered[record.Key]
				if !exists || actual.Bits != record.Bits || !bytes.Equal(actual.Data, record.Data) {
					t.Fatalf("opening presentation missing or differs from independent resolved target: %+v", record.Key)
				}
				presentation++
			}
		}
		if presentation != 2 {
			t.Fatalf("resolved opening target has%d objective/tutorial records", presentation)
		}
		snapshot := runtime.Snapshot()
		if !core.Story.Started || !snapshot.Seen["opening-ready"] || len(snapshot.Pending) != 0 || snapshot.State["phase"] != "reach_skywatch" {
			t.Fatal("startup did not finish delivery at the opening objective", snapshot)
		}
		written := len(generated)
		a.mu.Lock()
		err = a.advanceStoryStartup(ctx, s, prior.request, core)
		a.mu.Unlock()
		if err != nil || len(generated) != written || runtime.Snapshot().Revision != snapshot.Revision {
			t.Fatal("duplicate readiness replayed delivered startup", err)
		}
	})
}

// This checks causal, delivered behavior against independent captured states.
// It deliberately neither normalizes whole packets nor drops missing keys.
func assertDarkStartupBehavior(t *testing.T, s *Session, prior startupAuditPrior, generated, expected []SelectedAccountResponse) {
	t.Helper()
	core := s.selectedCore
	scene, err := destinationPackageScene(core.Catalog, core.Definition.InitialInsertion)
	if err != nil {
		t.Fatal(err)
	}
	owned := map[StorySensorKey]bool{}
	for _, def := range scene.Sensors {
		key, err := def.sensorKey()
		if err != nil {
			t.Fatal(err)
		}
		owned[key] = core.ownsSensorResource(def)
	}
	required := map[StorySensorKey]SequenceSensorState{}
	for _, row := range expected {
		stream, _, _, _ := admissionStreamForTest(t, row.Body)
		for _, record := range stream.Records {
			if record.Key.Variant == 5 {
				state := sequenceAuthorityForAudit(t, record.initialSensorRecord)
				if state == nil {
					t.Fatal("captured activation lacks authority", record.Key)
				}
				required[record.Key] = *state
			}
		}
	}
	if len(required) != 6 {
		t.Fatal("independent startup target lacks six controller activations")
	}
	opening, err := scene.sensorNamed("8bd80dbe", "seq_d_o1_s015", 5)
	if err != nil {
		t.Fatal(err)
	}
	openingKey, err := opening.sensorKey()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[StorySensorKey]bool{}
	published := map[StorySensorKey]bool{}
	lastSample, lastContext := prior.sequence, prior.responseContext
	for _, row := range generated {
		if row.ServiceToken != prior.token || row.Variant != expected[0].Variant || row.RowKind != SASensorAuthUpdate {
			t.Fatal("startup escaped admitted response identity")
		}
		stream, _, sample, _ := admissionStreamForTest(t, row.Body)
		if sample <= lastSample || row.Context <= lastContext {
			t.Fatal("startup publication order regressed")
		}
		lastSample, lastContext = sample, row.Context
		for _, record := range stream.Records {
			published[record.Key] = true
			if !owned[record.Key] {
				t.Fatal("startup published outside primary authored ownership", record.Key)
			}
			switch record.Key.Variant {
			case 5:
				state := sequenceAuthorityForAudit(t, record.initialSensorRecord)
				if state == nil || state.StartTick != int32(sample-1) {
					t.Fatal("activation is not bound to its own delivered publication", record.Key, state)
				}
				if want, required := required[record.Key]; required {
					if seen[record.Key] || state.Marker != want.Marker || !slices.Equal(state.Arguments, want.Arguments) || state.Source != want.Source {
						t.Fatal("required controller activation changed", record.Key, state, want)
					}
					seen[record.Key] = true
				} else if record.Key != openingKey || state.Marker != 0 || len(state.Arguments) != 0 || state.Source != nullSensorReference() {
					t.Fatal("startup activated a different opening sequence", record.Key, state)
				}
				retained, ok := core.MissionAuthority[record.Key].(SequenceSensorState)
				if !ok || retained.StartTick != state.StartTick || retained.Marker != state.Marker || retained.Source != state.Source || !slices.Equal(retained.Arguments, state.Arguments) {
					t.Fatal("written activation was not retained", record.Key)
				}
			case 12:
				player, err := parsePlayerSensorRecord(record.initialSensorRecord)
				if err != nil || player.Authority == nil {
					t.Fatal("invalid delivered player authority", err)
				}
				if record.Key.Index == 5 && player.Authority.CharacterKey != prior.join.Identity.CharacterKey {
					t.Fatal("startup changed admitted character")
				}
			case 15:
				board, reset, err := parseActivityScoreboard(record.initialSensorRecord)
				if err != nil || board.ClockReference == nil || board.ClockReference.Ticks < 0 {
					t.Fatal("startup lost gameplay clock", err)
				}
				before := prior.retained[record.Key].(ActivityScoreboard)
				// These are sparse clock samples: an omitted WorldID retains
				// the preceding reference. A reset cannot rely on that reference.
				if before.ClockReference == nil || before.ClockReference.WorldID == nil || reset && board.ClockReference.WorldID == nil {
					t.Fatal("gameplay clock sample lacks an established world identity")
				}
				if board.ClockReference.WorldID != nil && !reflect.DeepEqual(board.ClockReference.WorldID, before.ClockReference.WorldID) {
					t.Fatal("gameplay clock changed worlds")
				}
				retained, ok := core.MissionAuthority[record.Key].(ActivityScoreboard)
				if !ok || retained.ClockReference == nil || !reflect.DeepEqual(retained.ClockReference.WorldID, before.ClockReference.WorldID) {
					t.Fatal("written gameplay clock lost its retained world identity")
				}
			}
		}
	}
	if len(seen) != len(required) {
		t.Fatal("missing required delivered startup activations", seen, required)
	}
	if !published[openingKey] || !published[activityScoreboardKey] {
		t.Fatal("startup omitted its opening sequence or gameplay clock")
	}
	// The captured packet also rearms an independent ambient timer. At this
	// declared dispatch floor its preceding deadline has not arrived. Require
	// the prior running state to survive instead of pretending a timer was sent.
	timerKey := StorySensorKey{0xbdf3e29c, 17, 30}
	timer, ok := prior.retained[timerKey].(missionTimerState)
	if !ok || !timer.Running || int64(lastSample) >= int64(timer.SampleTick)+int64(timer.RemainingTicks) || !reflect.DeepEqual(core.MissionAuthority[timerKey], timer) {
		t.Fatal("ambient timer was absent, due, or changed during unrelated startup", timer, lastSample)
	}
	for key, state := range prior.retained {
		if (key.Variant == 17 || !published[key]) && !reflect.DeepEqual(core.MissionAuthority[key], state) {
			t.Fatal("startup discarded unrelated retained authority", key)
		}
	}
}

// Comparison-only targets are read after the real C06 handler has generated
// output. Earlier full records are declared retained world state. This bounded
// startup comparison does not infer periodic dispatch or captured cipher state.
func TestOfflineStartupFeedbackFromPriorState(t *testing.T) {
	path, err := resolveRepoRelativePath("captures/ps3/traffic/20260728-122404/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name                 string
		prior, input, target int
	}{{"ready", 14001, 14019, 14024}, {"started", 14024, 14076, 14081}} {
		t.Run(tc.name, func(t *testing.T) {
			input := readStartupAuditPrior(t, path, 2, tc.input)
			prior, request, join, token := input.lifetime, input.request, input.join, input.token
			retained, sequence, responseContext := input.retained, input.sequence, input.responseContext
			key := StorySensorKey{0x4786c0e0, 16, 3}
			var generated []SelectedAccountResponse
			s, _, ctx := startupSessionWithJoin(t, venusIshtarActivity, token, join, func(batch outboundBatch) {
				generated = append(generated, feedbackBatchRows(t, batch)...)
			})
			// The earlier admitted world owns this scriptless publication plan.
			// Selection/admission/replacement are covered by the normal lifecycle
			// test; this oracle restores the declared earlier world checkpoint.
			a := &activityInstance{kind: "venus"}
			a.sockets[0] = s
			s.activity, s.restorationSocket = a, 1
			s.selectedCore.Startup.Lifetime = prior
			s.selectedCore.MissionAuthority[key] = prior
			for k, state := range retained {
				s.selectedCore.MissionAuthority[k] = state
			}
			s.towerBubble.responseContext = responseContext
			// Declared immediate dispatch at the preceding sensor clock floor.
			// This diagnostic does not claim the capture's elapsed origin or flush.
			s.towerBubble.restoreSensorClock(sensorClockState{Sequence: sequence, Frame: sequence, At: time.Now()})
			handled, err := s.handleSelectedAccountCore(ctx, request)
			if !handled || err != nil {
				t.Fatal(err)
			}
			if len(generated) == 0 {
				t.Fatal("startup handler wrote no publication")
			}
			candidate, err := parseSensorInitializationRecords(generated[0].Body)
			if err != nil {
				t.Fatal(err)
			}
			got := feedbackRecordKeys(t, generated)
			var expectedRows []SelectedAccountResponse
			for _, frame := range startupAuditFrames(t, path, tc.target) {
				if frame.Order != tc.target || frame.ID != MsgSelectedAccountResp {
					continue
				}
				payload, err := hex.DecodeString(frame.PayloadHex)
				if err != nil {
					t.Fatal(err)
				}
				row, err := ParseSelectedAccountResponse(payload)
				if err != nil {
					t.Fatal(err)
				}
				row.Context = frame.Context
				expectedRows = append(expectedRows, row)
			}
			expected := feedbackRecordKeys(t, expectedRows)
			if len(expectedRows) == 0 {
				t.Fatal("startup comparison target has no selected response rows")
			}
			if len(generated) != len(expectedRows) {
				t.Fatalf("startup row count %d/%d", len(generated), len(expectedRows))
			}
			for index, row := range generated {
				want := expectedRows[index]
				actualStream, _, actualSequence, _ := admissionStreamForTest(t, row.Body)
				wantStream, _, wantSequence, _ := admissionStreamForTest(t, want.Body)
				if row.RowKind != want.RowKind || len(actualStream.Records) != len(wantStream.Records) {
					t.Fatalf("startup row%d kind/record count differs", index)
				}
				for recordIndex, record := range actualStream.Records {
					if record.Key != wantStream.Records[recordIndex].Key {
						t.Errorf("startup row%d record%d key/order differs", index, recordIndex)
					}
				}
				t.Logf("complete selected row%d context%d/%d sequence%d/%d bodyEqual=%t", index, row.Context, want.Context, actualSequence, wantSequence, bytes.Equal(row.Body, want.Body))
			}
			first, err := parseSensorInitializationRecords(expectedRows[0].Body)
			if err != nil {
				t.Fatal(err)
			}
			if len(candidate.Records) != len(first.Records) {
				t.Fatalf("typed handshake record count %d/%d", len(candidate.Records), len(first.Records))
			}
			for index, want := range first.Records {
				actual := candidate.Records[index]
				if actual.Key != want.Key || actual.Bits != want.Bits || !bytes.Equal(actual.Data, want.Data) {
					t.Errorf("typed handshake ordered record%d differs: %v/%v", index, actual.Key, want.Key)
				}
			}
			t.Logf("actual handler/writer handshake ordered records%d/%d; clock/context remain declared dispatch", len(candidate.Records), len(first.Records))
			for label, rows := range map[string][]SelectedAccountResponse{"generated": generated, "expected": expectedRows} {
				for index, row := range rows {
					stream, _, seq, _ := admissionStreamForTest(t, row.Body)
					keys := make([]StorySensorKey, 0, len(stream.Records))
					for _, record := range stream.Records {
						keys = append(keys, record.Key)
					}
					t.Logf("%s row%d context%d sequence%d ordered keys%+v", label, index, row.Context, seq, keys)
				}
			}
			exact := 0
			for k, want := range expected {
				actual := got[k]
				if actual.Bits == want.Bits && bytes.Equal(actual.Data, want.Data) {
					exact++
					continue
				}
				if k.Variant == 12 {
					changedReset := append([]byte(nil), actual.Data...)
					if len(changedReset) != 0 {
						changedReset[0] |= 0x80
					}
					t.Logf("player%+v reset-only difference=%t", k, actual.Bits == want.Bits && bytes.Equal(changedReset, want.Data))
					if k.Index == 5 || k.Index == 6 {
						gp, ge := parsePlayerSensorRecord(actual)
						wp, we := parsePlayerSensorRecord(want)
						if ge != nil || we != nil {
							t.Fatal(ge, we)
						}
						t.Logf("player%d actual%+v expected%+v", k.Index, gp.Authority, wp.Authority)
					}
				}
				if k.Variant == 15 {
					board, _, err := parseActivityScoreboard(want)
					if err != nil {
						t.Fatal(err)
					}
					t.Logf("expected scoreboard delta%+v clock%+v", board, board.ClockReference)
				}
				t.Logf("key%+v expected%d generated%d reset%d/%d", k, want.Bits, actual.Bits, bitAt(want.Data, 0), func() byte {
					if actual.Bits == 0 {
						return 0
					}
					return bitAt(actual.Data, 0)
				}())
			}
			t.Logf("prior%d input%d target%d exact%d/%d generated%d rows%d/%d", tc.prior, tc.input, tc.target, exact, len(expected), len(got), len(generated), len(expectedRows))
			if got[key].Bits != expected[key].Bits || !bytes.Equal(got[key].Data, expected[key].Data) {
				t.Errorf("causal lifetime differs: prior%+v", prior)
			}
		})
	}
}

type startupAuditPrior struct {
	lifetime                  ActivityLifetimeState
	request                   SelectedAccountRequest
	join                      SelectedAccountJoin
	token                     [8]byte
	retained                  map[StorySensorKey]missionSensorState
	sequence, responseContext uint32
}

func readStartupAuditPrior(t *testing.T, path string, connection, inputOrder int) startupAuditPrior {
	t.Helper()
	frames := startupAuditConnectionFrames(t, path, connection, inputOrder)
	var prior ActivityLifetimeState
	var request SelectedAccountRequest
	var join SelectedAccountJoin
	var token [8]byte
	retained := map[StorySensorKey]missionSensorState{}
	var sequence, responseContext uint32
	key := StorySensorKey{0x4786c0e0, 16, 3}
	found := false
	for _, frame := range frames {
		payload, err := hex.DecodeString(frame.PayloadHex)
		if err != nil {
			t.Fatal(err)
		}
		if frame.ID == MsgSelectedAccountReq {
			req, err := ParseSelectedAccountRequest(payload)
			if err != nil {
				t.Fatal(err)
			}
			if req.Kind == SAJoinRequest {
				token = req.ServiceToken
				join, err = ParseSelectedAccountJoin(req.Body)
				if err != nil {
					t.Fatal(err)
				}
			}
			if frame.Order == inputOrder {
				// Preserve the original sensor/incident boundary when this frame
				// also carries C15. A load-only window may use C15 as its input.
				if req.Kind == SAKind06 || req.Kind == SAIncident ||
					req.Kind == SAClientAuthoritativeDataUpdate && request.Kind != SAKind06 && request.Kind != SAIncident {
					request = req
				}
			}
		}
		if frame.ID != MsgSelectedAccountResp || frame.Order >= inputOrder {
			continue
		}
		row, err := ParseSelectedAccountResponse(payload)
		if err != nil {
			t.Fatal(err)
		}
		responseContext = frame.Context
		if row.RowKind != SASensorAuthUpdate {
			continue
		}
		parsed, err := parseSensorInitializationRecords(row.Body)
		if err != nil {
			t.Fatal(err)
		}
		_, _, precedingSequence, _ := admissionStreamForTest(t, row.Body)
		sequence = max(sequence, precedingSequence)
		for _, record := range parsed.Records {
			switch record.Key.Variant {
			case 4:
				// The intro phase's declared static object has no dynamic
				// arguments. Restore only its authority; the independent sensed
				// constructor suffix is outside this startup command oracle.
				if record.Key == (StorySensorKey{0x992bb471, 4, 0}) {
					r := newBubbleReader(record.Data)
					r.bit()
					if !r.bit() {
						continue
					}
					state := ObjectInitialState{Generation: int32(uint32(r.u(32)) ^ 0x80000000), Enabled: r.bit()}
					source := readSensorReference(r)
					if source != nullSensorReference() || r.u(2) != 0 || r.err != nil {
						t.Fatal("intro static object has undeclared source or arguments")
					}
					retained[record.Key] = state
				}
			case 5:
				if state := sequenceAuthorityForAudit(t, record.initialSensorRecord); state != nil {
					retained[record.Key] = *state
				}
			case 6:
				if record.Bits > 2 && bitAt(record.Data, 1) != 0 {
					state, err := readCinematicSensorRecord(record.initialSensorRecord)
					if err != nil {
						t.Fatal(err)
					}
					retained[record.Key] = state
				}
			case 12:
				player, err := parsePlayerSensorRecord(record.initialSensorRecord)
				if err != nil {
					t.Fatal(err)
				}
				if player.Authority != nil {
					retained[record.Key] = missionPlayerState{*player.Authority}
				}
			case 17:
				if record.Bits > 2 && bitAt(record.Data, 1) != 0 {
					state, err := readActivityTimerRecord(record.initialSensorRecord)
					if err != nil {
						t.Fatal(err)
					}
					retained[record.Key] = missionTimerState{state}
				}
			case 32:
				state, exists := retained[record.Key].(PlayerObjectiveState)
				if !exists || bitAt(record.Data, 0) != 0 {
					state = initialPlayerObjectiveState()
				}
				state, err := startupAuditObjective(record.initialSensorRecord, state)
				if err != nil {
					t.Fatal(err)
				}
				retained[record.Key] = state
			case 15:
				board, reset, err := parseActivityScoreboard(record.initialSensorRecord)
				if err != nil {
					t.Fatal(err)
				}
				// Full resets supersede earlier snapshots. Do not
				// silently discard optional retained fields in a later delta.
				if _, exists := retained[record.Key]; exists && !reset {
					t.Fatal("startup checkpoint requires typed scoreboard delta merge")
				}
				retained[record.Key] = board
			}
			if record.Key == key && record.Bits > 2 && bitAt(record.Data, 1) != 0 {
				prior, err = readActivityLifetimeRecord(record.initialSensorRecord)
				if err != nil {
					t.Fatal(err)
				}
				found = true
			}
		}
	}
	if !found || request.Kind != SAKind06 && request.Kind != SAIncident && request.Kind != SAClientAuthoritativeDataUpdate || join.Identity.CharacterKey == 0 {
		t.Fatal("incomplete preceding startup state/input")
	}
	return startupAuditPrior{prior, request, join, token, retained, sequence, responseContext}
}

func startupAuditFrames(t *testing.T, path string, cutoff int) []auditInputFrame {
	return startupAuditConnectionFrames(t, path, 2, cutoff)
}

func startupAuditConnectionFrames(t *testing.T, path string, wantedConnection, cutoff int) []auditInputFrame {
	return startupAuditConnectionPrefix(t, path, wantedConnection, cutoff, nil)
}

func startupAuditConnectionPrefix(t *testing.T, path string, wantedConnection, cutoff int, finalContext *uint32) []auditInputFrame {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 65536), 16<<20)
	connection := -1
	var frames []auditInputFrame
	for scanner.Scan() {
		var frame auditInputFrame
		if err := json.Unmarshal(scanner.Bytes(), &frame); err != nil {
			t.Fatal(err)
		}
		if frame.Kind == "bap_connection" {
			connection++
		}
		if frame.Kind != "bap_frame" {
			continue
		}
		conn := connection
		if frame.Connection != nil {
			conn = *frame.Connection
		}
		if conn == wantedConnection && frame.Order <= cutoff {
			frames = append(frames, frame)
			if finalContext != nil && frame.Order == cutoff && frame.Context == *finalContext && frame.ID == MsgSelectedAccountResp {
				return frames
			}
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	return frames
}
