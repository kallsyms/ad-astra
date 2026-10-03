package bap

import (
	"context"
	"encoding/binary"
	"reflect"
	"testing"
	"testing/synctest"
	"time"
)

func TestGeneratedTowerAdmissionOwnsIdentityAndLifetime(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, key := range []uint64{19, 700000004} {
		t.Run(string(rune(key%26+'a')), func(t *testing.T) {
			token := [8]byte{0, 0, 0, 0, 0, 0, 0, 7}
			join := SelectedAccountJoin{ServiceToken: 7, CorrelationID: 12, Identity: SelectedAccountJoinIdentity{AccountKey: key + 2, CharacterKey: key, ConnectionIdentity: key + 3, HardwareID: [8]byte{1, 2, 3}}}
			if key%2 == 1 {
				join.Profile.ClientTag = new([128]byte)
				copy(join.Profile.ClientTag[:], "another live profile")
			}
			body, err := join.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			req := NewSelectedAccountRequest(token, SAJoinRequest, body, 0)
			s := &Session{role: "activity"}
			rows, err := s.admitSelectedAccountCore(context.Background(), req, towerActivity)
			if err != nil {
				t.Fatal(err)
			}
			result, err := ParseSelectedAccountJoinResult(rows[0].Body)
			if err != nil {
				t.Fatal(err)
			}
			if result.Join.Identity != join.Identity || result.Join.CorrelationID != 12 {
				t.Fatal("admission leaked another identity")
			}
			m, ok := decodeTowerMembership(rows[3].Body)
			if !ok {
				t.Fatal("invalid generated membership")
			}
			id, err := ParseSelectedAccountJoinIdentity(m.Slots[0].Identity)
			if err != nil || id != join.Identity {
				t.Fatal("membership identity mismatch", err)
			}
			count := 0
			for bit := 0; bit < entityMaskBytes*8; bit++ {
				if bitAt(rows[2].Body, bit) != 0 {
					count++
				}
			}
			if count != initialPlayerEntityGrant {
				t.Fatal("incorrect owned allocation", count)
			}
			published, err := s.publishSelectedAccountCore(NewSelectedAccountRequest(token, SASendClientHeartbeat, nil, 0))
			if err != nil {
				t.Fatal(err)
			}
			global, err := ParseGlobalActivityState(published[0].Body)
			if err != nil {
				t.Fatal(err)
			}
			if global.ActiveActivityIndex != 1 || global.WorldServerTime < uint64(time.Now().Add(-time.Minute).Unix()) {
				t.Fatal("world snapshot has wrong selection or captured time")
			}
			if len(global.Variables) != 1 {
				t.Fatal("unowned character progression appeared in generated snapshot")
			}
			again, err := s.publishSelectedAccountCore(req)
			if err != nil || len(again) != 0 {
				t.Fatal("duplicate report restarted world publication", err)
			}
			s.towerBubble.epoch = 11
			owners := s.towerBubble.sensorOwners
			repeat, err := s.admitSelectedAccountCore(context.Background(), req, towerActivity)
			if err != nil {
				t.Fatal(err)
			}
			if len(repeat) != 2 || s.towerBubble.sensorOwners != owners {
				t.Fatal("repeated join reset live ownership or reallocated entities")
			}
			result, err = ParseSelectedAccountJoinResult(repeat[0].Body)
			if err != nil || result.ReplicationEpoch != 11 {
				t.Fatal("repeat join lost current epoch", err)
			}
			join.Identity.CharacterKey++
			req.Body, err = join.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.admitSelectedAccountCore(context.Background(), req, towerActivity); err == nil {
				t.Fatal("admitted another character onto existing stream")
			}
		})
	}
}

func TestGlobalActivityVariablesAndWorldRoleAreIndependent(t *testing.T) {
	d, err := activityGlobalDefinition(venusIshtarActivity)
	if err != nil {
		t.Fatal(err)
	}
	yes, no := true, false
	a, err := d.State(ActivityGlobalInputs{Role: SelectedAccountPrimaryStream, InstanceTime: time.Now(), CharacterGlobals: CharacterActivityGlobals{Unknown42CF25B4: &yes, Unknown039C3505: &no}})
	if err != nil {
		t.Fatal(err)
	}
	b, err := d.State(ActivityGlobalInputs{Role: SelectedAccountTargetWorldStream, InstanceTime: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Variables) != 4 || len(b.Variables) != 0 || a.ResourceChecksum == b.ResourceChecksum {
		t.Fatal("activity role or character inputs were conflated")
	}
	a.Variables[2].Value.Boolean = false
	if !yes {
		t.Fatal("global snapshot mutated owned input")
	}
}

func TestTowerRefreshRetainsObservedPlayerWithoutReset(t *testing.T) {
	t.Chdir(t.TempDir())
	token := [8]byte{7: 9}
	join := SelectedAccountJoin{ServiceToken: 9, Identity: SelectedAccountJoinIdentity{AccountKey: 11, CharacterKey: 22, ConnectionIdentity: 33}}
	body, err := join.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	s := &Session{role: "activity"}
	req := NewSelectedAccountRequest(token, SAJoinRequest, body, 0)
	if _, err := s.admitSelectedAccountCore(context.Background(), req, towerActivity); err != nil {
		t.Fatal(err)
	}
	if _, err := s.publishSelectedAccountCore(req); err != nil {
		t.Fatal(err)
	}
	live := initialPlayerSensorState(0)
	live.Core.ContentOrdinal = 3
	live.Level = 17
	var w SchemaBitWriter
	w.WriteUint(0, 10)
	w.WriteBit(true)
	w.WriteUint(0x40aebf90, 32)
	w.WriteUint(13, 7)
	w.WriteUint(32772, 16)
	w.WriteBit(true)
	if err := live.write(&w); err != nil {
		t.Fatal(err)
	}
	w.WriteUint(17, 32)
	w.WriteBit(false)
	req = NewSelectedAccountRequest(token, SAKind06, w.Bytes(), 0)
	rows, err := s.towerCoreSensorFeedback(req)
	if err != nil || len(rows) != 1 {
		t.Fatal("live player report not applied", err)
	}
	duplicate, err := s.towerCoreSensorFeedback(req)
	if err != nil || len(duplicate) != 0 {
		t.Fatal("repeated player observation emitted another authority change", err)
	}
	refreshed, err := s.towerCoreSensorSnapshot(req)
	if err != nil || len(refreshed) != 1 {
		t.Fatal(err)
	}
	records, err := parseSensorInitializationRecords(refreshed[0].Body)
	if err != nil {
		t.Fatal(err)
	}
	if bitAt(refreshed[0].Body, 41) != 0 {
		t.Fatal("refresh restarted sensor stream")
	}
	found := false
	for _, record := range records.Records {
		if record.Key != (StorySensorKey{0x40aebf90, 12, 4}) {
			continue
		}
		state, err := parsePlayerSensorRecord(record.initialSensorRecord)
		if err != nil {
			t.Fatal(err)
		}
		if state.Reset || state.Sense != nil || state.Authority.CharacterKey != 22 || state.Authority.Core.ContentOrdinal != 3 || state.Authority.Level != 17 {
			t.Fatal("refresh lost live player state or reset observation")
		}
		found = true
	}
	if !found {
		t.Fatal("refresh omitted admitted player")
	}
}

func TestOwnedTowerTelemetryAndDepartureDoNotReplay(t *testing.T) {
	t.Chdir(t.TempDir())
	ctx := context.Background()
	s := &Session{role: "activity", selectedCoreOwned: true,
		selectedCore: &selectedAccountCore{Membership: towerMembership{Revision: 5}}}
	// No associated main remains: this also covers an old stream after the
	// Director has moved to another destination. Its ownership stays latched.
	request := func(kind SelectedAccountKind, body []byte) error {
		t.Helper()
		handled, err := s.handleSelectedAccountCore(ctx, NewSelectedAccountRequest([8]byte{}, kind, body, 0))
		if !handled {
			t.Fatal("owned request escaped into legacy fixture dispatch", kind)
		}
		return err
	}
	for range 2 {
		if err := request(SARefreshInspirations, []byte{0x80, 0, 0, 0}); err != nil {
			t.Fatal(err)
		}
	}
	if s.selectedCore.InspirationRefresh == nil || *s.selectedCore.InspirationRefresh != 0 || s.selectedCore.Published {
		t.Fatal("refresh invented an activity transition")
	}
	if err := request(SARefreshInspirations, []byte{0x80}); err == nil {
		t.Fatal("accepted truncated refresh")
	}
	for _, revision := range []uint32{4, 2, 9, 4} {
		body := make([]byte, 4)
		binary.BigEndian.PutUint32(body, revision)
		if err := request(SAMembershipAcknowledgement, body); err != nil {
			t.Fatal(err)
		}
	}
	if s.selectedCore.MembershipAcknowledged != 4 || s.selectedCore.Membership.Revision != 5 {
		t.Fatal("stale or future acknowledgement changed owned revision")
	}
	if err := request(SAHighWater, make([]byte, 36)); err != nil {
		t.Fatal(err)
	}
	if s.selectedCore.HighWater == nil || s.selectedCore.Published {
		t.Fatal("telemetry advanced activity")
	}
	if err := request(SAHighWater, make([]byte, 35)); err == nil {
		t.Fatal("accepted truncated telemetry")
	}
	if err := request(SAPeerLeaveRequest, (SelectedAccountPeerLeaveBody{}).Marshal()); err != nil {
		t.Fatal(err)
	}
	if s.selectedCore != nil || s.resourceJoin != nil || !s.selectedCoreOwned {
		t.Fatal("departure did not retire owned state")
	}
	if err := request(SASendClientHeartbeat, nil); err == nil {
		t.Fatal("heartbeat recreated departed world")
	}
	if err := request(SAHighWater, make([]byte, 36)); err == nil {
		t.Fatal("departed telemetry accepted")
	}
	if err := request(SelectedAccountKind(0x7f), nil); err == nil {
		t.Fatal("departed unknown request accepted")
	}
	if s.selectedCore != nil {
		t.Fatal("late telemetry recreated departed world")
	}
}

func TestSharedTowerRefreshUsesCurrentMembersAndSenses(t *testing.T) {
	t.Chdir(t.TempDir())
	join := SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{CharacterKey: 9876}}
	a := &towerInstance{state: initialSelectedAccountMembership(join)}
	live := initialPlayerSensorState(0)
	live.Core.ContentOrdinal = 8
	live.Level = 29
	a.playerSense[0] = &towerPlayerSense{State: live, Sequence: 44}
	scene, err := towerCurrentSensorSnapshot(24, [20]uint64{})
	if err != nil {
		t.Fatal(err)
	}
	scene, err = a.playerScene(scene, -1)
	if err != nil {
		t.Fatal(err)
	}
	b := towerBubbleState{sensorEpoch: 9, sensorSequence: 100, generated: true}
	row := b.sensorResponse([8]byte{}, scene)
	if row.Body[0] != 9 || b.sensorEpoch != 9 || b.sensorSequence != 101 || bitAt(row.Body, 41) != 0 {
		t.Fatal("refresh changed epoch or restarted stream")
	}
	records, err := parseSensorInitializationRecords(row.Body)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, record := range records.Records {
		if record.Key == (StorySensorKey{0x40aebf90, 12, 4}) {
			state, err := parsePlayerSensorRecord(record.initialSensorRecord)
			if err != nil {
				t.Fatal(err)
			}
			if state.Reset || state.Sense != nil || state.Authority.CharacterKey != 9876 || state.Authority.Core.ContentOrdinal != 8 || state.Authority.Level != 29 {
				t.Fatal("shared refresh reset or replaced current player")
			}
			found = true
		}
	}
	if !found {
		t.Fatal("shared refresh omitted current player")
	}
}

// A new client scene has a fresh native sensor registry even if admission
// published a snapshot while its assets were still loading.
func TestInitialSceneCommitStartsStreamOnce(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, selection := range []DirectorSelection{towerActivity, moonDarkBeyondActivity, marsExclusionZoneActivity, venusIshtarActivity, guardianActivity, cityArrivalActivity, restorationActivity, darkWithinActivity, warmindActivity, devilsLairActivity, cosmodromePatrolActivity} {
		t.Run(destinationCatalog(selection), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				for _, coalesced := range []bool{false, true} {
					ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
					t.Cleanup(cancel)
					s := &Session{role: "activity", conn: &missionLevelWriteConn{}, outbound: make(chan outboundBatch, 8)}
					s.crypto, s.cryptoReady = newSessionCryptoFromPlaintext(sessionPlaintext()), true
					published := make(chan []outboundMessage, 8)
					go func() {
						for {
							select {
							case <-ctx.Done():
								return
							case batch := <-s.outbound:
								err := s.writeMessages(batch.messages)
								published <- batch.messages
								if batch.done != nil {
									batch.done <- err
								}
							}
						}
					}()
					for _, character := range []uint64{22, 22, 73} {
						token := [8]byte{7: 9}
						join := SelectedAccountJoin{ServiceToken: 9, Identity: SelectedAccountJoinIdentity{AccountKey: 11, CharacterKey: character, ConnectionIdentity: 33}}
						body, err := join.Marshal()
						if err != nil {
							t.Fatal(err)
						}
						req := NewSelectedAccountRequest(token, SAJoinRequest, body, 0)
						if _, err := s.admitSelectedAccountCore(ctx, req, selection); err != nil {
							t.Fatal(err)
						}
						if _, err := s.publishSelectedAccountCore(req); err != nil {
							t.Fatal(err)
						}
						var retainedBoard ActivityScoreboard
						if s.selectedCore.Catalog != "" {
							observed := initialPlayerSensorState(character)
							observed.Core.ContentOrdinal, observed.Level = 7, 31
							playerKey := StorySensorKey{0x4786c0e0, 12, 5}
							s.selectedCore.Senses = map[StorySensorKey]StorySenseRecord{playerKey: {Sensor: playerKey, PlayerState: &observed, Sequence: 81}}
							rewards := []missionRewardItem{{State: BuildRuntimeItemState(RuntimeItemState{Key: 99, RawKind: 1}), Quantity: 2, Kind: 1}}
							statistics := []*float32{resourcePointer(float32(17))}
							retainedBoard = ActivityScoreboard{Players: resourcePointer([]ActivityScoreboardPlayer{{CharacterKey: &character, Statistics: &statistics, Rewards: &rewards}})}
							if s.selectedCore.MissionAuthority == nil {
								s.selectedCore.MissionAuthority = map[StorySensorKey]missionSensorState{}
							}
							s.selectedCore.MissionAuthority[StorySensorKey{0x4786c0e0, 15, 0}] = retainedBoard
						}
						index := s.selectedCore.Definition.InitialInsertion
						current := &worldReference{bubbleReference: bubbleReference{Ordinal: index, Hash: s.selectedCore.Definition.InitialSpawnHash, Index: index, Kind: 0, Mode: 1}}
						delta := worldAuthority{Current: current, State: resourcePointer(int8(0))}
						if coalesced {
							delta.Requested = &worldReference{bubbleReference: bubbleReference{Ordinal: -1, Hash: EmptyDefinitionHash, Index: -1}}
							delta.Flags = resourcePointer(byte(1))
						}
						type sceneCommit struct {
							name   string
							delta  worldAuthority
							starts int
						}
						commits := []sceneCommit{{"initial", delta, 1}, {"duplicate", delta, 0}}
						if s.selectedCore.Catalog != "" {
							cleared := &worldReference{bubbleReference: bubbleReference{Ordinal: -1, Hash: EmptyDefinitionHash, Index: -1}}
							commits = append(commits,
								sceneCommit{"omitted-current", worldAuthority{State: resourcePointer(int8(0))}, 0},
								sceneCommit{"retire", worldAuthority{Current: cleared, Requested: current}, 0},
								sceneCommit{"retired-sparse", worldAuthority{State: resourcePointer(int8(0))}, 0},
								sceneCommit{"recommit-same-scene", delta, 1},
								sceneCommit{"duplicate-recommit", delta, 0},
							)
						}
						for _, commit := range commits {
							if s.selectedCore.Catalog != "" && (commit.name == "initial" || commit.name == "retire") {
								// Retail Moon releases an empty entity set before clearing
								// Current. It never requests an entity purge for that set.
								body := make([]byte, 1+entityMaskBytes)
								body[0] = 1
								ok, err := s.handleSelectedAccountCore(ctx, NewSelectedAccountRequest(token, 0x20, body, 0))
								if !ok || err != nil {
									t.Fatal("empty release was not accepted", err)
								}
								// A matching owned source withdraws immediately even with no
								// entities. Unmatched admission reports remain silent.
								select {
								case messages := <-published:
									for _, message := range messages {
										row, err := ParseSelectedAccountResponse(message.payload)
										if err != nil || row.RowKind != SASensorAuthUpdate && row.RowKind != SAReplicateMembership {
											t.Fatal("empty abdication emitted an entity claim or unexpected response", err)
										}
										if row.RowKind == SASensorAuthUpdate && row.Body[1]&0x80 == 0 {
											t.Fatal("empty abdication initialized a scene before Current")
										}
									}
								default:
								}

							}
							var w SchemaBitWriter
							w.WriteBit(true)
							writeWorldDelta(&w, commit.delta)
							handled, err := s.handleSelectedAccountCore(ctx, NewSelectedAccountRequest(token, SAClientAuthoritativeDataUpdate, w.Bytes(), 0))
							if !handled || err != nil {
								t.Fatal("committed scene was not handled", err)
							}
							// Flush pending normal rows explicitly; stream lifetime does not
							// depend on whether a C15 required an urgent membership row.
							if err := s.flushSelectedAccountPublication(ctx, s.selectedCore); err != nil {
								t.Fatal(err)
							}
							var messages []outboundMessage
							for len(published) > 0 {
								messages = append(messages, (<-published)...)
							}
							starts := 0
							for _, message := range messages {
								if message.msgID != 9 {
									continue
								}
								row, err := ParseSelectedAccountResponse(message.payload)
								if err != nil {
									t.Fatal(err)
								}
								if row.RowKind == 0x17 || row.RowKind == 0x18 {
									t.Fatal("empty entity release started an entity handoff")
								}
								if row.RowKind != SASensorAuthUpdate || len(row.Body) < 6 || bitAt(row.Body, 41) == 0 {
									continue
								}
								starts++
								records, err := readInitialSensorRecords(row.Body)
								if err != nil {
									t.Fatal(err)
								}
								playerKey := StorySensorKey{0x40aebf90, 12, 4}
								if s.selectedCore.Catalog != "" {
									playerKey = StorySensorKey{0x4786c0e0, 12, 5}
								}
								player, err := parsePlayerSensorRecord(records[playerKey])
								if err != nil || player.Authority == nil || player.Authority.CharacterKey != character {
									t.Fatal("new scene lost its admitted player", err)
								}
								if s.selectedCore.Catalog != "" {
									scene, err := destinationPackageScene(s.selectedCore.Catalog, index)
									if err != nil {
										t.Fatal(err)
									}
									for _, definition := range scene.Sensors {
										key, _ := definition.sensorKey()
										if record, present := records[key]; present && definition.AuthSchema != nil && bitAt(record.Data, 0) == 0 {
											t.Fatalf("new manager cannot initialize authority %v", key)
										}
									}
									if !player.Reset || player.Sense != nil || player.Authority.Level != 31 || player.Authority.Core.ContentOrdinal != 7 {
										t.Fatal("new manager lacks current player authority or overwrites observations")
									}
									board, _, err := parseActivityScoreboard(records[StorySensorKey{0x4786c0e0, 15, 0}])
									if err != nil || !reflect.DeepEqual(board, retainedBoard) {
										t.Fatal("commit lost statistics or committed rewards", err)
									}
								}
							}
							if commit.name == "retire" {
								// Ownership traffic remains accepted after the scene is cleared.
								body := make([]byte, 1+entityMaskBytes)
								body[0] = 1
								ok, err := s.handleSelectedAccountCore(ctx, NewSelectedAccountRequest(token, 0x20, body, 0))
								if !ok || err != nil {
									t.Fatal("scene retirement rejected entity ownership", err)
								}
							}
							if starts != commit.starts {
								t.Fatalf("scene %s emitted %d stream starts, want %d", commit.name, starts, commit.starts)
							}
						}
						if s.selectedCore.Catalog != "" {
							rows, err := s.destinationCoreSensorSnapshot(req)
							if err != nil || len(rows) != 1 || bitAt(rows[0].Body, 41) != 0 {
								t.Fatal("active refresh restarted stream", err)
							}
							records, err := readInitialSensorRecords(rows[0].Body)
							if err != nil {
								t.Fatal(err)
							}
							board, reset, err := parseActivityScoreboard(records[StorySensorKey{0x4786c0e0, 15, 0}])
							if err != nil || reset || !reflect.DeepEqual(board, retainedBoard) {
								t.Fatal("refresh lost statistics or rewards", err)
							}
						}
						s.retireSelectedAccountCore()
					}
					cancel()
				}

			})
		})
	}
}
