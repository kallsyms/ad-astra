//go:build offlineaudit

package bap

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"os"
	"testing"
	"testing/synctest"
	"time"
)

// Inventory precedes City stage composition changes. Hardware and the earlier
// successful generated/replay run are separate evidence, not equal wire inputs.
func TestOfflineCityPublicationInventory(t *testing.T) {
	retail, err := resolveRepoRelativePath(cityArrivalSource)
	if err != nil {
		t.Fatal(err)
	}
	sources := []struct{ name, path string }{{"hardware", retail}}
	if historical := os.Getenv("D1_CITY_HISTORICAL_TRACE"); historical != "" {
		sources = append(sources, struct{ name, path string }{"historical-p", historical})
	}
	for _, source := range sources {
		t.Run(source.name, func(t *testing.T) {
			starts, retirements := 0, 0
			var membership towerMembership
			for _, frame := range startupAuditConnectionFrames(t, source.path, 2, 1000000) {
				payload, err := hex.DecodeString(frame.PayloadHex)
				if err != nil {
					t.Fatal(err)
				}
				if frame.ID == MsgSelectedAccountReq {
					req, err := ParseSelectedAccountRequest(payload)
					if err != nil {
						t.Fatal(err)
					}
					switch req.Kind {
					case SAClientAuthoritativeDataUpdate:
						authority, ok := decodeWorldAuthority(req.Body)
						if !ok {
							t.Fatal("C15", frame.Order)
						}
						var goal *WorldSliceTransitionState
						if authority.SliceTransitionState != nil {
							value, err := ParseWorldSliceTransitionState(authority.SliceTransitionState)
							if err != nil {
								t.Fatal(err)
							}
							goal = &value
						}
						t.Logf("input frame%d C15 context%d current%+v requested%+v goal%+v", frame.Order, frame.Context, authority.Current, authority.Requested, goal)
					case SAKind06:
						sense, err := DecodeStorySense(req.Body)
						if err != nil {
							t.Fatal(err)
						}
						for _, record := range sense.Records {
							if record.PlayerState != nil {
								t.Logf("input frame%d C06 context%d player%v content%d ready%v started%v", frame.Order, frame.Context, record.Sensor, record.PlayerState.Core.ContentOrdinal, record.PlayerState.Core.Ready(), record.PlayerState.Core.Started())
							}
						}
					case SAIncident:
						incident, err := DecodeStoryIncident(req.Body)
						if err != nil {
							t.Fatal(err)
						}
						t.Logf("input frame%d C12 context%d events%v", frame.Order, frame.Context, incident.Events)
					default:
						t.Logf("input frame%d C%02x context%d body%x", frame.Order, req.Kind, frame.Context, req.Body[:min(16, len(req.Body))])
					}
					continue
				}
				if frame.ID != MsgSelectedAccountResp {
					continue
				}
				row, err := ParseSelectedAccountResponse(payload)
				if err != nil {
					t.Fatal(err)
				}
				if row.RowKind == SAReplicateMembership {
					delta, ok := decodeTowerMembership(row.Body)
					if !ok {
						t.Fatal("membership", frame.Order)
					}
					mergeTowerMembership(&membership, delta)
					if len(membership.Load) != 0 {
						load, err := ParseMembershipLoadState(membership.Load)
						if err != nil {
							t.Fatal(err)
						}
						t.Logf("membership frame%d context%d revision%d explicitLoad%v retainedLoad%+v", frame.Order, frame.Context, delta.Revision, len(delta.Load) != 0, load)
					}
				}
				if row.RowKind != SASensorAuthUpdate {
					if row.RowKind == 0x12 {
						incident, decodeErr := DecodeStoryIncident(row.Body)
						t.Logf("server12 frame%d bytes%x structuralIncident%+v error%v", frame.Order, row.Body, incident, decodeErr)
					}
					t.Logf("output frame%d S%02x context%d bytes%d", frame.Order, row.RowKind, frame.Context, len(row.Body))
					continue
				}
				stream, _, sequence, _ := admissionStreamForTest(t, row.Body)
				keys := make([]StorySensorKey, 0, len(stream.Records))
				for _, record := range stream.Records {
					keys = append(keys, record.Key)
					if record.Key.Variant == 6 {
						movie, err := readCinematicSensorRecord(record.initialSensorRecord)
						if err != nil {
							t.Fatal(err)
						}
						if movie.Revision == cinematicStartRevision {
							starts++
						}
						if movie.Revision == cinematicClearRevision {
							retirements++
						}
						t.Logf("movie frame%d context%d sequence%d key%v phase%d sample%d reset%v", frame.Order, frame.Context, sequence, record.Key, movie.Revision, movie.Unknown00, bitAt(record.Data, 0) != 0)
					}
					if record.Key.Variant == 16 {
						life, err := readActivityLifetimeRecord(record.initialSensorRecord)
						if err != nil {
							t.Fatal(err)
						}
						t.Logf("lifetime frame%d context%d sequence%d phase%d phaseIndex%d map%d", frame.Order, frame.Context, sequence, life.Phase, life.PhaseIndex, life.MapBubble)
					}
				}
				if len(keys) != 0 {
					t.Logf("S05 frame%d context%d sequence%d ordered keys%v", frame.Order, frame.Context, sequence, keys)
				}
			}
			if starts < 2 || retirements < 2 {
				t.Fatal("incomplete City movie inventory", starts, retirements)
			}
		})
	}
}

// Earlier typed authority, membership and the actual request are inputs. The
// supplied simulation sample is exogenous; immediate dispatch remains a separate
// diagnostic. This selects S05 stages, not the unresolved S12/load companions.
func TestOfflineCityStartupFromPriorState(t *testing.T) {
	type sampleSpec struct {
		name, path                string
		priorInput, input, target int
		dispatch                  uint32
		prefixFrame               int
		prefixContext             *uint32
		expectedContext           uint32
	}
	samples := []sampleSpec{
		{name: "ready", path: cityArrivalSource, priorInput: 3591, input: 3591, target: 3596, dispatch: 64},
		{name: "ready-after-coordinator", path: cityArrivalSource, priorInput: 3591, input: 3591, target: 3596, dispatch: 64, prefixFrame: 3594},
		{name: "cinematic", path: cityArrivalSource, priorInput: 3600, input: 3600, target: 3602, dispatch: 69},
		{name: "first-movie-after-handshake", path: cityArrivalSource, priorInput: 3600, input: 3600, target: 3602, dispatch: 71, prefixFrame: 3602, prefixContext: resourcePointer(uint32(38)), expectedContext: 39},
		{name: "second-movie", path: cityArrivalSource, priorInput: 3680, input: 3688, target: 3689, dispatch: 148},
	}
	if historical := os.Getenv("D1_CITY_HISTORICAL_TRACE"); historical != "" {
		samples = append(samples, sampleSpec{name: "historical-second-movie", path: historical, priorInput: 4508, input: 4515, target: 4516, dispatch: 148})
	}
	for _, sample := range samples {
		for _, explicit := range []bool{false, true} {
			mode := "immediate"
			if explicit {
				mode = "supplied-dispatch"
			}
			t.Run(sample.name+"/"+mode, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					path, err := resolveRepoRelativePath(sample.path)
					if err != nil {
						t.Fatal(err)
					}
					prior := readStartupAuditPrior(t, path, 2, sample.priorInput)
					var generated []SelectedAccountResponse
					s, _, ctx := startupSessionWithJoin(t, cityArrivalActivity, prior.token, prior.join, func(batch outboundBatch) { generated = append(generated, feedbackBatchRows(t, batch)...) })
					a := &activityInstance{kind: "city-arrival"}
					a.sockets[0] = s
					s.activity, s.restorationSocket, s.serviceToken = a, 1, prior.token
					s.lifetime = ctx
					defer s.retireSelectedAccountCore()
					core := s.selectedCore
					core.City.Lifetime = prior.lifetime
					core.City.Phase = int(prior.lifetime.PhaseIndex)
					core.MissionAuthority[StorySensorKey{0x4786c0e0, 16, 3}] = prior.lifetime
					for key, state := range prior.retained {
						core.MissionAuthority[key] = state
					}
					for i, key := range core.City.Keys {
						movie, ok := prior.retained[key].(CinematicSensorState)
						if !ok {
							t.Fatal("prior movie missing", key)
						}
						core.City.Movies[i] = movie
					}
					// History41 delivery is an earlier main-stream prerequisite for fly-in
					// (hardware3686/P preceding4515); this selected-stream oracle does not
					// reconstruct that independent resource publication.
					core.City.CompletionPublished = core.City.Phase == 1
					core.Membership = towerMembership{}
					var publishedLoad *cityLoadPublication
					prefixFrame := sample.input
					if sample.prefixFrame != 0 {
						prefixFrame = sample.prefixFrame
					}
					// Stage variants declare the earlier request still pending after
					// already-applied coordinator/handshake rows. These are distinct
					// from the complete immediate handler-input diagnostic above.
					for _, frame := range startupAuditConnectionPrefix(t, path, 2, prefixFrame, sample.prefixContext) {
						if sample.prefixFrame == 0 && frame.Order >= sample.input {
							continue
						}
						payload, err := hex.DecodeString(frame.PayloadHex)
						if err != nil {
							t.Fatal(err)
						}
						if frame.ID == MsgSelectedAccountReq {
							req, err := ParseSelectedAccountRequest(payload)
							if err != nil {
								t.Fatal(err)
							}
							if req.Kind == SAMembershipAcknowledgement && len(req.Body) == 4 {
								core.MembershipAcknowledged = binary.BigEndian.Uint32(req.Body)
							}
						}
						if frame.ID != MsgSelectedAccountResp {
							continue
						}
						row, err := ParseSelectedAccountResponse(payload)
						if err != nil {
							t.Fatal(err)
						}
						row.Context = frame.Context
						s.towerBubble.observe(row)
						switch row.RowKind {
						case SASensorAuthUpdate:
							if frame.Order >= sample.input {
								stream, err := parseSensorInitializationRecords(row.Body)
								if err != nil {
									t.Fatal(err)
								}
								for _, record := range stream.Records {
									switch record.Key.Variant {
									case 16:
										life, err := readActivityLifetimeRecord(record.initialSensorRecord)
										if err != nil {
											t.Fatal(err)
										}
										core.City.Lifetime = life
										core.MissionAuthority[record.Key] = life
									case 12:
										player, err := parsePlayerSensorRecord(record.initialSensorRecord)
										if err != nil {
											t.Fatal(err)
										}
										if player.Authority != nil {
											core.MissionAuthority[record.Key] = missionPlayerState{*player.Authority}
										}
									default:
										t.Fatal("undeclared preceding startup-stage authority", record.Key)
									}
								}
							}
						case SAReplicateMembership:
							membership, ok := decodeTowerMembership(row.Body)
							if !ok {
								t.Fatal("prior membership")
							}
							core.mergeMembership(membership)
							if len(membership.Load) != 0 {
								load, err := ParseMembershipLoadState(membership.Load)
								if err != nil {
									t.Fatal(err)
								}
								if load.GoalPhase == 0 {
									publishedLoad = &cityLoadPublication{revision: membership.Revision, load: load}
								}
							}
						case SAGlobalActivityState:
							core.Globals, err = ParseGlobalActivityState(row.Body)
						case 2:
							core.World, err = ParseWorldGlobalsState(row.Body)
						}
						if err != nil {
							t.Fatal(err)
						}
					}
					core.Load, err = ParseMembershipLoadState(core.Membership.Load)
					if err != nil {
						t.Fatal(err)
					}
					core.noteCityLoadPublished(publishedLoad)
					if core.City.Phase == 1 && core.City.loadRevision == 0 {
						t.Fatal("prior phase1 applied load missing")
					}
					dispatch := s.towerBubble.sensorSequence
					if explicit {
						dispatch = sample.dispatch
					}
					s.towerBubble.restoreSensorClock(sensorClockState{Sequence: dispatch, Frame: dispatch, At: time.Now()})
					for _, input := range guardianChronologyRequests(t, path, 2, sample.input) {
						if err := s.handleSelectedAccount(ctx, input); err != nil {
							t.Fatal(err)
						}
					}
					// No target data was available to preparation or the actual writer.
					var expected []SelectedAccountResponse
					excluded := 0
					for _, frame := range startupAuditConnectionFrames(t, path, 2, sample.target) {
						if frame.Order != sample.target || frame.ID != MsgSelectedAccountResp {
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
						if row.RowKind != SASensorAuthUpdate || sample.expectedContext != 0 && row.Context != sample.expectedContext {
							excluded++
							continue
						}
						expected = append(expected, row)
					}
					if len(generated) != len(expected) || len(expected) == 0 {
						t.Fatal("selected sensor stage counts", len(generated), len(expected))
					}
					exact := 0
					for index, row := range generated {
						want := expected[index]
						gotRecords, _, gotSequence, _ := admissionStreamForTest(t, row.Body)
						wantRecords, _, wantSequence, _ := admissionStreamForTest(t, want.Body)
						if len(gotRecords.Records) != len(wantRecords.Records) {
							t.Fatal("record count", index, len(gotRecords.Records), len(wantRecords.Records))
						}
						equal := row.Context == want.Context && bytes.Equal(row.Marshal(), want.Marshal())
						if equal {
							exact++
						}
						if explicit && sample.name != "ready" && (sample.name != "cinematic" || index == 0) && !equal {
							t.Errorf("selected stage%d differs clock%d/%d context%d/%d", index, gotSequence, wantSequence, row.Context, want.Context)
						}
						t.Logf("stage%d records%d clock%d/%d context%d/%d completeEqual%v", index, len(gotRecords.Records), gotSequence, wantSequence, row.Context, want.Context, equal)
					}
					t.Logf("complete selected S05 stages%d/%d; excluded targets outside selected stage%d; explicitDispatch%v; no retirement/companion-window claim", exact, len(expected), excluded, explicit)
				})
			})
		}
	}
}
