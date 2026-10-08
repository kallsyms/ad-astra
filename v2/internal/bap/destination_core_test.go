package bap

import (
	"context"
	"encoding/binary"
	"testing"
)

func TestDestinationsPublishOwnedSceneWithoutCaptureFiles(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, selection := range []DirectorSelection{moonDarkBeyondActivity, marsExclusionZoneActivity, venusIshtarActivity, cityArrivalActivity, guardianActivity, devilsLairActivity, restorationActivity, darkWithinActivity, warmindActivity, cosmodromePatrolActivity, moonPatrolActivity, venusPatrolActivity, marsPatrolActivity, reefActivity} {
		t.Run(destinationCatalog(selection), func(t *testing.T) {
			join := SelectedAccountJoin{ServiceToken: 9, Identity: SelectedAccountJoinIdentity{CharacterKey: 0x123456, ConnectionIdentity: 88}}
			body, err := join.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			token := [8]byte{7: 9}
			req := NewSelectedAccountRequest(token, SAJoinRequest, body, 0)
			s := &Session{role: "activity"}
			if _, err := s.admitSelectedAccountCore(context.Background(), req, selection); err != nil {
				t.Fatal(err)
			}
			rows, err := s.publishSelectedAccountCore(req)
			if err != nil {
				t.Fatal(err)
			}
			state, err := ParseGlobalActivityState(rows[0].Body)
			if err != nil || state.ActiveActivityIndex == 1 {
				t.Fatal("destination became Tower", err)
			}
			if bitAt(rows[len(rows)-1].Body, 41) != 1 {
				t.Fatal("admission did not open sensor stream")
			}
			sensors, err := readInitialSensorRecords(rows[len(rows)-1].Body)
			if err != nil {
				t.Fatal(err)
			}
			playerKey := StorySensorKey{0x4786c0e0, 12, 5}
			if selection == reefActivity {
				playerKey = StorySensorKey{0x40aebf90, 12, 4}
				// Retail July30 frame37247 admits the resident controllers on
				// this primary, despite their authored resource group1.
				if len(sensors) != 101 {
					t.Fatalf("Reef admission omitted resident controllers: %d sensors", len(sensors))
				}
				for _, key := range []StorySensorKey{{0xe525f723, 2, 7}, {0xe525f723, 2, 28}, {0xe525f723, 40, 55}} {
					if _, ok := sensors[key]; !ok {
						t.Fatalf("Reef admission omitted resident %+v", key)
					}
				}
			}
			player, err := parsePlayerSensorRecord(sensors[playerKey])
			if err != nil || player.Authority == nil || player.Authority.CharacterKey != join.Identity.CharacterKey {
				t.Fatal("destination lost admitted player", err)
			}
			for key := range sensors {
				if (key.Key == 0x40aebf90 && selection != reefActivity) || key.Key == 0xf2d88bd0 || (selection == reefActivity && key.Key == 0x4786c0e0) {
					t.Fatal("foreign common registry leaked into destination")
				}
			}
			if repeated, err := s.publishSelectedAccountCore(req); err != nil || len(repeated) != 0 {
				t.Fatal("duplicate publication reset the scene", err)
			}
			refresh, err := s.destinationCoreSensorSnapshot(req)
			if err != nil {
				t.Fatal(err)
			}
			if bitAt(refresh[0].Body, 41) != 0 {
				t.Fatal("ordinary refresh restarted sensor stream")
			}
			refreshed, err := readInitialSensorRecords(refresh[0].Body)
			if err != nil {
				t.Fatal(err)
			}
			player, err = parsePlayerSensorRecord(refreshed[playerKey])
			if err != nil || player.Reset || player.Sense != nil {
				t.Fatal("refresh reset observed player", err)
			}
			if selection == reefActivity {
				otherScene, err := s.selectedCore.destinationSensorSnapshot(8, true)
				if err != nil {
					t.Fatal(err)
				}
				otherSensors, err := readInitialSensorRecords(otherScene)
				if err != nil {
					t.Fatal(err)
				}
				if _, leaked := otherSensors[StorySensorKey{0xe525f723, 2, 7}]; leaked {
					t.Fatal("local Reef resident leaked across authored map slices")
				}
				if _, resident := otherSensors[StorySensorKey{0xe525f723, 6, 38}]; !resident {
					t.Fatal("Reef crossing dropped resident global controller")
				}
			}
		})
	}
}

func TestDestinationServiceLeasesProtectPrimaryAndSelection(t *testing.T) {
	ctx := context.Background()
	r := NewRegistry()
	main := newPeerPublicationSession(t, r, nil, "leases")
	account, character, err := main.server.selectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	accountKey, _ := parseHexUint64(account.ParentKeyHex)
	characterKey, _ := parseHexUint64(character.RuntimeKeyHex)
	open := func(id string, connection uint64) *Session {
		t.Helper()
		s := &Session{id: id, role: "activity", server: main.server, authenticatedAccountID: main.authenticatedAccountID}
		r.register(s)
		if err := s.issueActivityServiceLease(nil); err != nil {
			t.Fatal(err)
		}
		token := s.currentServiceToken()
		join := SelectedAccountJoin{ServiceToken: binary.BigEndian.Uint64(token[:]), Identity: SelectedAccountJoinIdentity{AccountKey: accountKey, CharacterKey: characterKey, ConnectionIdentity: connection}}
		body, err := join.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		req := NewSelectedAccountRequest(token, SAJoinRequest, body, 0)
		if err := s.observeResourceJoin(ctx, req.Marshal()); err != nil {
			t.Fatal(err)
		}
		if _, err := s.admitSelectedAccountCore(ctx, req, main.resourceActivity.Selection); err != nil {
			t.Fatal(err)
		}
		return s
	}
	primary := open("primary", 100)
	bound := main.resourceActivity.AdmissionToken
	for i, auxiliary := range []*Session{open("world-zero", 0), open("world-nonzero", 200)} {
		if auxiliary.selectedAccountStreamRole() == SelectedAccountPrimaryStream || main.resourceActivity.AdmissionToken != bound {
			t.Fatal("auxiliary stream replaced primary binding", i)
		}
	}
	oldToken := primary.currentServiceToken()
	if err := primary.issueActivityServiceLease(nil); err != nil || primary.currentServiceToken() != oldToken {
		t.Fatal("service-select retry replaced credentials", err)
	}
	_, _ = main.resourceActivity.selectActivity(moonDarkBeyondActivity)
	fresh := open("new-primary", 300)
	if fresh.selectedAccountStreamRole() != SelectedAccountPrimaryStream || fresh.currentServiceToken() == oldToken {
		t.Fatal("new selection reused old admission")
	}
	if err := primary.validateActivityServiceLease(*primary.resourceJoin); err == nil {
		t.Fatal("old stream claimed new activity")
	}
	oldRows, err := primary.publishSelectedAccountCore(NewSelectedAccountRequest(oldToken, SASendClientHeartbeat, nil, 0))
	if err != nil {
		t.Fatal(err)
	}
	state, err := ParseGlobalActivityState(oldRows[0].Body)
	if err != nil || state.ActiveActivityIndex != 184 {
		t.Fatal("old world received new selection", err)
	}
	fresh.closed.Store(true)
	replacement := open("reconnect", 400)
	if replacement.selectedAccountStreamRole() != SelectedAccountPrimaryStream || main.resourceActivity.AdmissionToken == bound {
		t.Fatal("reconnect failed to replace retired primary")
	}
}

func TestFreshAdmissionDrivesCinematicLoadWithoutRestarting(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, selection := range []DirectorSelection{towerActivity, venusIshtarActivity, moonDarkBeyondActivity, marsExclusionZoneActivity} {
		t.Run(string(rune(selection.ActivityHash%26+'a')), func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			token := [8]byte{7: 9}
			join := SelectedAccountJoin{ServiceToken: 9, Identity: SelectedAccountJoinIdentity{CharacterKey: 55}}
			body, err := join.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			req := NewSelectedAccountRequest(token, SAJoinRequest, body, 0)
			s := &Session{role: "activity", outbound: make(chan outboundBatch, 8)}
			s.conn = &missionLevelWriteConn{}
			s.crypto = newSessionCryptoFromPlaintext(sessionPlaintext())
			s.cryptoReady = true
			var emitted []SelectedAccountResponse
			go func() {
				for {
					select {
					case <-ctx.Done():
						return
					case batch := <-s.outbound:
						decodeErr := s.writeMessages(batch.messages)
						for _, message := range batch.messages {
							response, err := ParseSelectedAccountResponse(message.payload)
							if err != nil {
								decodeErr = err
								break
							}
							emitted = append(emitted, response)
						}
						if batch.done != nil {
							batch.done <- decodeErr
						}
					}
				}
			}()
			rows, err := s.admitSelectedAccountCore(ctx, req, selection)
			if err != nil {
				t.Fatal(err)
			}
			m, ok := decodeTowerMembership(rows[len(rows)-1].Body)
			if !ok {
				t.Fatal("membership missing")
			}
			initial, err := ParseMembershipLoadState(m.Load)
			if err != nil {
				t.Fatal(err)
			}
			cinematic := selection == moonDarkBeyondActivity || selection == marsExclusionZoneActivity
			if !cinematic {
				if initial.GoalPhase != 0 || initial.Goal.Index != -1 {
					t.Fatal("idle activity forced into cinematic load")
				}
				return
			}
			if initial.GoalPhase != 2 || initial.Goal.Index != s.selectedCore.Definition.InitialInsertion || initial.Goal.Hash != s.selectedCore.Definition.InitialSpawnHash {
				t.Fatalf("missing authored load: %+v", initial)
			}
			if _, err := s.publishSelectedAccountCore(req); err != nil {
				t.Fatal(err)
			}
			send := func(phase int8, reference WorldLoadReference, want int8) {
				t.Helper()
				previousPhase := s.selectedCore.Load.GoalPhase
				emitted = nil
				var w SchemaBitWriter
				w.WriteBit(true)
				writeWorldDelta(&w, worldAuthority{SliceTransitionState: (WorldSliceTransitionState{Phase: phase, Reference: reference, StartTick: 791}).Marshal()})
				handled, err := s.handleSelectedAccountCore(ctx, NewSelectedAccountRequest(token, SAClientAuthoritativeDataUpdate, w.Bytes(), 0))
				if err != nil || !handled {
					t.Fatal("load acknowledgment", err)
				}
				if s.selectedCore.Load.GoalPhase != previousPhase {
					t.Fatal("client report applied load before coordinator publication")
				}
				if err := s.flushSelectedAccountPublication(ctx, s.selectedCore); err != nil {
					t.Fatal(err)
				}
				if s.selectedCore.Load.GoalPhase != want {
					t.Fatalf("goal phase=%d want%d", s.selectedCore.Load.GoalPhase, want)
				}
				if previousPhase != want {
					var published bool
					for _, response := range emitted {
						if response.RowKind != SAReplicateMembership {
							continue
						}
						membership, ok := decodeTowerMembership(response.Body)
						if !ok {
							t.Fatal("invalid membership")
						}
						if membership.Members == nil {
							continue
						}
						load, err := ParseMembershipLoadState(membership.Load)
						if err != nil || load.GoalPhase != want {
							t.Fatalf("published load phase: %+v, %v", load, err)
						}
						published = true
					}
					if !published {
						t.Fatal("load change had no membership publication")
					}
				}
			}
			wrong := initial.Goal
			wrong.Hash++
			send(3, wrong, 2)
			send(0, initial.Goal, 2)
			send(3, initial.Goal, 3)
			send(3, initial.Goal, 3)
			send(0, initial.Goal, 0)
			send(3, initial.Goal, 0)
			if _, err := s.publishSelectedAccountCore(req); err != nil {
				t.Fatal(err)
			}
			if _, err := s.admitSelectedAccountCore(ctx, req, selection); err != nil {
				t.Fatal(err)
			}
			if s.selectedCore.Load.GoalPhase != 0 {
				t.Fatal("refresh/rejoin restarted completed load")
			}
		})
	}
}

func TestAuxiliaryScenesUseAmbientCatalogAndOwnedPlayer(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, selection := range []DirectorSelection{moonDarkBeyondActivity, marsExclusionZoneActivity, venusIshtarActivity, moonPatrolActivity, venusPatrolActivity, marsPatrolActivity} {
		t.Run(destinationCatalog(selection), func(t *testing.T) {
			token := [8]byte{7: 9}
			join := SelectedAccountJoin{ServiceToken: 9, Identity: SelectedAccountJoinIdentity{CharacterKey: 77, ConnectionIdentity: 200}}
			body, err := join.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			req := NewSelectedAccountRequest(token, SAJoinRequest, body, 0)
			s := &Session{role: "activity", resourceJoinRole: SelectedAccountCurrentWorldStream}
			if _, err := s.admitSelectedAccountCore(context.Background(), req, selection); err != nil {
				t.Fatal(err)
			}
			if hasPublicEncounters(s.selectedCore.Catalog) {
				_, owner := admittedPublicWorldForTest(t, selection)
				s.selectedCore.PublicWorld = owner.selectedCore.PublicWorld
			}
			rows, err := s.publishSelectedAccountCore(req)
			if err != nil || len(rows) != 3 {
				t.Fatal("auxiliary loaded before current-world reference", err)
			}
			scenes, err := loadPackageScenes()
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, scene := range scenes[s.selectedCore.Catalog] {
				if _, err := scene.sensorNamed("eaaf16e2", "players[0]", 12); err != nil {
					continue
				}
				s.towerBubble.current = &bubbleReference{Index: scene.MapBubble<<3 | scene.StateIndex}
				s.selectedCore.Membership.Slots[0].Authority = &worldAuthority{Current: &worldReference{
					bubbleReference: *s.towerBubble.current,
					Peer:            &worldPeer{Owner: s.selectedCore.Join.ServiceToken},
				}}
				rows, err = s.destinationCoreSensorSnapshot(req)
				if err != nil || len(rows) != 1 {
					t.Fatalf("owned auxiliary snapshot: rows=%d err=%v", len(rows), err)
				}
				records, err := readInitialSensorRecords(rows[0].Body)
				if err != nil {
					t.Fatal(err)
				}
				for key := range records {
					if key.Key == 0x4786c0e0 {
						t.Fatal("primary activity registry leaked to auxiliary")
					}
				}
				player, err := parsePlayerSensorRecord(records[StorySensorKey{0xeaaf16e2, 12, 0}])
				if err != nil || player.Authority == nil || player.Authority.CharacterKey != 77 {
					t.Fatal("ambient player missing", err)
				}
				found = true
				break
			}
			if !found {
				t.Fatal("no authored public world")
			}
		})
	}
}
