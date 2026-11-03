//go:build offlineaudit

package bap

import (
	"bytes"
	"encoding/hex"
	"testing"
	"testing/synctest"
	"time"
)

// The complete selected-stream retirement window uses earlier C03, S05, S0b,
// S01/S02 and the earlier S12 serial as typed prior state. Explicit simulation
// dispatch inputs are a separate conditional oracle, not recovered scheduling.
func TestOfflineCityPhaseAnnouncementFromPriorState(t *testing.T) {
	for _, explicit := range []bool{false, true} {
		name := "immediate"
		if explicit {
			name = "supplied-dispatch"
		}
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				path, err := resolveRepoRelativePath(cityArrivalSource)
				if err != nil {
					t.Fatal(err)
				}
				prior := readStartupAuditPrior(t, path, 2, 3621)
				var generated []SelectedAccountResponse
				var s *Session
				s, _, ctx := startupSessionWithJoin(t, cityArrivalActivity, prior.token, prior.join, func(batch outboundBatch) {
					rows := feedbackBatchRows(t, batch)
					generated = append(generated, rows...)
					if explicit && len(rows) == 2 && rows[0].RowKind == SAIncident {
						// Declared world-dispatch input for the next, independently
						// receipt-eligible installation stage. No target is read here.
						s.mu.Lock()
						s.towerBubble.restoreSensorClock(sensorClockState{Sequence: 126, Frame: 126, At: time.Now()})
						s.mu.Unlock()
					}
				})
				a := &activityInstance{kind: "city-arrival"}
				a.sockets[0] = s
				s.activity, s.restorationSocket, s.serviceToken = a, 1, prior.token
				defer s.retireSelectedAccountCore()
				restoreCityPhaseAuditPrior(t, s, path, prior, 3621)
				dispatch := prior.sequence
				if explicit {
					dispatch = 112
				}
				s.towerBubble.restoreSensorClock(sensorClockState{Sequence: dispatch, Frame: dispatch, At: time.Now()})
				for _, request := range guardianChronologyRequests(t, path, 2, 3621) {
					if err := s.handleSelectedAccount(ctx, request); err != nil {
						t.Fatal(err)
					}
				}
				// First target read occurs only after all actual writer receipts.
				var expected []SelectedAccountResponse
				for _, frame := range startupAuditConnectionFrames(t, path, 2, 3629) {
					if frame.Order <= 3621 || frame.ID != MsgSelectedAccountResp {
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
				if len(generated) != len(expected) || len(expected) != 5 {
					t.Fatal("complete phase window row counts", len(generated), len(expected))
				}
				exact := 0
				for index, row := range generated {
					want := expected[index]
					equal := row.Context == want.Context && bytes.Equal(row.Marshal(), want.Marshal())
					if equal {
						exact++
					}
					t.Logf("row%d kind%x/%x context%d/%d bytes%d/%d equal%v", index, row.RowKind, want.RowKind, row.Context, want.Context, len(row.Body), len(want.Body), equal)
					if explicit && !equal {
						t.Errorf("complete selected row%d differs", index)
					}
				}
				t.Logf("complete selected retirement/phase window%d/%d explicitDispatch%v", exact, len(expected), explicit)
			})
		})
	}
}

func restoreCityPhaseAuditPrior(t *testing.T, s *Session, path string, prior startupAuditPrior, input int) {
	t.Helper()
	var err error
	core := s.selectedCore
	if input > 3546 {
		core.City.Lifetime = prior.lifetime
		core.City.Phase = int(prior.lifetime.PhaseIndex)
		core.MissionAuthority[StorySensorKey{0x4786c0e0, 16, 3}] = prior.lifetime
	}
	core.City.CompletionPublished = core.City.Phase == 1
	for key, state := range prior.retained {
		core.MissionAuthority[key] = state
	}
	for i, key := range core.City.Keys {
		if movie, ok := prior.retained[key].(CinematicSensorState); ok {
			core.City.Movies[i] = movie
		}
	}
	core.Membership = towerMembership{}
	for _, frame := range startupAuditConnectionFrames(t, path, 2, input) {
		if frame.Order >= input {
			continue
		}
		payload, err := hex.DecodeString(frame.PayloadHex)
		if err != nil {
			t.Fatal(err)
		}
		if frame.ID == MsgSelectedAccountReq {
			request, err := ParseSelectedAccountRequest(payload)
			if err != nil {
				t.Fatal(err)
			}
			if request.Kind == 0x19 || request.Kind == 0x20 {
				mask, err := parseEntityAuthorityMask(request.Body, request.Kind == 0x19)
				if err != nil {
					t.Fatal(err)
				}
				// Earlier actual requests establish processed source masks. The
				// following captured responses restore wire counters/authority;
				// inferred replies here are not appended to the oracle output.
				next := s.towerBubble
				next.entityAuthorityResponses(prior.token, mask, request.Kind == 0x20)
				s.towerBubble.entityReleases = next.entityReleases
				s.towerBubble.claimEpochStarted = next.claimEpochStarted
			}
			if request.Kind == SAIncident {
				incident, err := DecodeStoryIncident(request.Body)
				if err != nil {
					t.Fatal(err)
				}
				if movie, err := DecodeCinematicIncident(incident); err == nil && movie.ownedBy(core.Join.Identity.CharacterKey) {
					key := StorySensorKey{movie.Sensor.Registry, int(movie.Sensor.Family), int(movie.Sensor.Index)}
					for index, movieKey := range core.City.Keys {
						if key != movieKey {
							continue
						}
						core.City.LastIncident[index] = resourcePointer(movie.Header.Serial)
						if incident.Events[0] == IncidentCinematicStarted {
							core.City.Started[index] = true
						}
					}
				}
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
		row.Context = frame.Context
		s.towerBubble.observe(row)
		switch row.RowKind {
		case SASensorAuthUpdate:
			stream, err := parseSensorInitializationRecords(row.Body)
			if err != nil {
				t.Fatal(err)
			}
			keys := make(map[StorySensorKey]bool, len(stream.Records))
			for _, record := range stream.Records {
				keys[record.Key] = true
				core.VisitedSensors[record.Key] = true
			}
			if bitAt(row.Body, stream.HeaderBits-1) != 0 && len(core.Membership.Load) != 0 {
				load, err := ParseMembershipLoadState(core.Membership.Load)
				if err != nil {
					t.Fatal(err)
				}
				if load.Goal.Index >= 0 {
					scene, err := destinationPackageScene(core.Catalog, load.Goal.Index)
					if err != nil {
						t.Fatal(err)
					}
					count, missing := 0, 0
					for _, definition := range scene.Sensors {
						if !sensorResourceScopeAllows(definition, core.Role) {
							continue
						}
						key, err := definition.sensorKey()
						if err != nil {
							t.Fatal(err)
						}
						count++
						if !keys[key] {
							missing++
						}
					}
					if count > 0 && missing == 0 {
						core.VisitedScenes[load.Goal.Index] = true
						core.ClientSceneInitialized = true
						t.Logf("prior full City scene frame%d insertion%d proves %d authored sensors", frame.Order, load.Goal.Index, count)
					}
				}
			}
		case SAReplicateMembership:
			delta, ok := decodeTowerMembership(row.Body)
			if !ok {
				t.Fatal("prior membership")
			}
			core.mergeMembership(delta)
		case SAGlobalActivityState:
			core.Globals, err = ParseGlobalActivityState(row.Body)
		case 2:
			core.World, err = ParseWorldGlobalsState(row.Body)
		case SAIncident:
			incident, decodeErr := DecodeStoryIncident(row.Body)
			if decodeErr != nil {
				t.Fatal(decodeErr)
			}
			reader := newBubbleReader(incident.Payload)
			header := readIncidentHeader(reader)
			if reader.err != nil || header.Subject.Key != core.MissionSeed {
				t.Fatal("prior event identity disagrees with admission", reader.err)
			}
			core.ActivityEvents = activityEventState{initialized: true, nextSerial: header.Serial + 1, subjectKey: header.Subject.Key}
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	core.Load, err = ParseMembershipLoadState(core.Membership.Load)
	activeMovie := core.City.Phase < len(core.City.Movies) && core.City.Movies[core.City.Phase].Revision != cinematicInitialRevision
	if err != nil || activeMovie && !core.City.Started[core.City.Phase] || input > 3546 && !core.ActivityEvents.initialized {
		t.Fatal("incomplete prior lifecycle", err)
	}
}
