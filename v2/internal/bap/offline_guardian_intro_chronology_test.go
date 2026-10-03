//go:build offlineaudit

package bap

import (
	"bufio"
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The current simulation samples are explicit stage inputs, not a prediction
// from packet arrival or a production delay. Prior authority and incidents are
// read strictly before the Retired input; both targets remain unopened until
// the full handler and both separate write receipts have completed.
func TestOfflineGuardianIntroSuccessorChronology(t *testing.T) {
	for _, sample := range []struct {
		name, path                         string
		input, retired, playing, keepalive int
		firstDispatch, nextDispatch        uint32
	}{
		{"may", "captures/ps3/analysis/guardian-intro/reassembled-full-mission.jsonl", 621, 622, 624, 0, 132, 143},
		{"july30", "captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl", 3065, 3066, 3072, 3071, 1101, 1116},
	} {
		t.Run(sample.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				path, err := resolveRepoRelativePath(sample.path)
				if err != nil {
					t.Fatal(err)
				}
				prior := readStartupAuditPrior(t, path, 1, sample.input)
				var generated []SelectedAccountResponse
				var batches int
				var s *Session
				var connectionContext context.Context
				var keepalive Plaintext
				keepaliveDone := make(chan error, 1)
				if sample.keepalive != 0 {
					keepalive = guardianChronologyRequest(t, path, 1, sample.keepalive)
					request, err := ParseSelectedAccountRequest(keepalive.Payload)
					if err != nil || request.Kind != SAActivityClientKeepaliveRequest {
						t.Fatal("unexpected intervening input", err)
					}
				}
				var req SelectedAccountRequest
				s, req, ctx := startupSessionWithJoin(t, guardianActivity, prior.token, prior.join, func(batch outboundBatch) {
					rows := feedbackBatchRows(t, batch)
					generated = append(generated, rows...)
					batches++
					if batches == 1 {
						// The next simulation sample is supplied only after the retirement
						// whole-write receipt. The frozen first row is never rewritten.
						s.mu.Lock()
						s.towerBubble.restoreSensorClock(sensorClockState{Sequence: sample.nextDispatch, Frame: sample.nextDispatch, At: time.Now()})
						s.mu.Unlock()
						if len(keepalive.Payload) != 0 {
							// Dispatch the actual intervening request after retirement
							// succeeds, before releasing the writer to the next stage.
							// Its deferred drain may wait on the current activity owner.
							go func() { keepaliveDone <- s.handleSelectedAccount(connectionContext, keepalive) }()
						}
					}
				})
				connectionContext, s.lifetime = ctx, ctx
				defer s.retireSelectedAccountCore()
				runtime, err := game.Open(ctx, "intro-chronology", "prior-owner", "guardian-intro", game.GuardianScript, nil)
				if err != nil {
					t.Fatal(err)
				}
				a := &activityInstance{kind: "guardian-intro", game: runtime}
				a.sockets[0] = s
				s.activity, s.restorationSocket, s.serviceToken = a, 1, prior.token
				core := s.selectedCore
				core.MissionAuthority[StorySensorKey{0x4786c0e0, 16, 3}] = prior.lifetime
				for key, state := range prior.retained {
					core.MissionAuthority[key] = state
				}
				// Restore the prior applied load from earlier S0b, and manager-owned
				// cinematic serial/Started witnesses from earlier actual C12 input.
				var priorSensor SelectedAccountResponse
				for _, frame := range startupAuditConnectionFrames(t, path, 1, sample.input) {
					if frame.Order >= sample.input {
						continue
					}
					payload, err := hex.DecodeString(frame.PayloadHex)
					if err != nil {
						t.Fatal(err)
					}
					if frame.ID == MsgSelectedAccountResp {
						row, err := ParseSelectedAccountResponse(payload)
						if err != nil {
							t.Fatal(err)
						}
						if row.RowKind == SASensorAuthUpdate {
							priorSensor = row
						}
						if row.RowKind == SAReplicateMembership {
							membership, ok := decodeTowerMembership(row.Body)
							if !ok {
								t.Fatal("prior membership")
							}
							if len(membership.Load) != 0 {
								core.Load, err = ParseMembershipLoadState(membership.Load)
								if err != nil {
									t.Fatal(err)
								}
							}
						}
						continue
					}
					if frame.ID != MsgSelectedAccountReq {
						continue
					}
					request, err := ParseSelectedAccountRequest(payload)
					if err != nil {
						t.Fatal(err)
					}
					if request.Kind != SAIncident {
						continue
					}
					incident, err := DecodeStoryIncident(request.Body)
					if err != nil || len(incident.Events) != 1 {
						continue
					}
					event := incident.Events[0]
					if event != IncidentCinematicStarted && event != IncidentCinematicEnded {
						continue
					}
					movie, err := DecodeCinematicIncident(incident)
					if err != nil {
						t.Fatal(err)
					}
					key := StorySensorKey{movie.Sensor.Registry, int(movie.Sensor.Family), int(movie.Sensor.Index)}
					if key != core.Guardian.MovieKeys[0] || !movie.ownedBy(core.Join.Identity.CharacterKey) {
						continue
					}
					if event == IncidentCinematicStarted {
						core.Guardian.Started[key] = true
					}
					core.Guardian.LastIncident[key] = movie.Header.Serial
				}
				if !core.Guardian.Started[core.Guardian.MovieKeys[0]] || core.Load.GoalPhase != 0 {
					t.Fatal("missing preceding movie/load ownership")
				}
				if sample.firstDispatch < prior.sequence {
					t.Fatal("external clock precedes prior floor")
				}
				s.towerBubble.responseContext = prior.responseContext
				s.towerBubble.restoreSensorClock(sensorClockState{Sequence: sample.firstDispatch, Frame: sample.firstDispatch, At: time.Now()})
				// The earlier S05 was successfully written at the declared cutoff.
				// Virtual time does not advance between these supplied stage samples,
				// so its independent three-second idle deadline is not due here.
				receipt := s.captureSensorWrite(selectedAccountResponseBatch([]SelectedAccountResponse{priorSensor}))
				if receipt == nil {
					t.Fatal("missing prior successful sensor publication")
				}
				s.finishSensorWrite(receipt, true)
				var input Plaintext
				for _, frame := range startupAuditConnectionFrames(t, path, 1, sample.input) {
					if frame.Order == sample.input && frame.ID == MsgSelectedAccountReq {
						payload, err := hex.DecodeString(frame.PayloadHex)
						if err != nil {
							t.Fatal(err)
						}
						request, err := ParseSelectedAccountRequest(payload)
						if err != nil {
							t.Fatal(err)
						}
						if request.Kind == SAIncident {
							input = Plaintext{Payload: payload, Context: frame.Context}
						}
					}
				}
				if len(input.Payload) == 0 || req.ServiceToken != prior.token {
					t.Fatal("missing owned retirement input")
				}
				if err := s.handleSelectedAccount(ctx, input); err != nil {
					t.Fatal(err)
				}
				if len(keepalive.Payload) != 0 {
					if err := waitStartupDelivery(t, ctx, keepaliveDone); err != nil {
						t.Fatal(err)
					}
				}
				var expected []SelectedAccountResponse
				for _, frame := range startupAuditConnectionFrames(t, path, 1, sample.playing) {
					if frame.ID != MsgSelectedAccountResp || frame.Order != sample.retired && frame.Order != sample.playing {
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
				if batches != 2 || len(generated) != 2 || len(expected) != 2 {
					t.Fatal("retirement and successor must be separate single-row writes", batches, len(generated), len(expected))
				}
				for i, row := range generated {
					if row.Context != expected[i].Context || !bytes.Equal(row.Marshal(), expected[i].Marshal()) {
						t.Fatalf("complete selected cinematic response%d differs: got context%d body%x want context%d body%x", i, row.Context, row.Body, expected[i].Context, expected[i].Body)
					}
				}
				t.Logf("prior sequence%d, supplied dispatch samples%d/%d: frames%d/%d complete responses2/2 in distinct receipt-ordered batches; no native cadence/cipher claim", prior.sequence, sample.firstDispatch, sample.nextDispatch, sample.retired, sample.playing)
			})
		})
	}
}

// Only request payloads at the named input boundary are opened. In particular,
// scanning the intervening request's metadata never exposes expected S05 bodies
// to the generator before both publications have completed.
func guardianChronologyRequest(t *testing.T, path string, wantedConnection, order int) Plaintext {
	t.Helper()
	requests := guardianChronologyRequests(t, path, wantedConnection, order)
	if len(requests) != 1 {
		t.Fatal("expected one chronology request", order, len(requests))
	}
	return requests[0]
}

func guardianChronologyRequests(t *testing.T, path string, wantedConnection, order int) []Plaintext {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 65536), 16<<20)
	connection := -1
	var requests []Plaintext
	for scanner.Scan() {
		var metadata struct {
			Kind       string `json:"kind"`
			Connection *int   `json:"conn_index"`
			ID         uint16 `json:"id"`
			Order      int    `json:"frame_order"`
		}
		if err := json.Unmarshal(scanner.Bytes(), &metadata); err != nil {
			t.Fatal(err)
		}
		if metadata.Kind == "bap_connection" {
			connection++
		}
		conn := connection
		if metadata.Connection != nil {
			conn = *metadata.Connection
		}
		if metadata.Kind != "bap_frame" || conn != wantedConnection || metadata.Order != order || metadata.ID != MsgSelectedAccountReq {
			continue
		}
		var frame auditInputFrame
		if err := json.Unmarshal(scanner.Bytes(), &frame); err != nil {
			t.Fatal(err)
		}
		payload, err := hex.DecodeString(frame.PayloadHex)
		if err != nil {
			t.Fatal(err)
		}
		requests = append(requests, Plaintext{Payload: payload, Context: frame.Context})
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if len(requests) == 0 {
		t.Fatal("missing chronology request", order)
	}
	return requests
}
