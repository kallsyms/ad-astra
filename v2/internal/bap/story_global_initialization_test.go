package bap

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

func TestStoryAdmissionOwnsPrivateGlobals(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		kind      string
		selection DirectorSelection
		index     int32
	}{
		{"restoration", restorationActivity, 104}, {"dark-within", darkWithinActivity, 64}, {"warmind", warmindActivity, 88}, {"cosmodrome-patrol", cosmodromePatrolActivity, 104},
	} {
		t.Run(test.kind, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
				defer cancel()
				main := newPeerPublicationSession(t, NewRegistry(), nil, test.kind)
				_, _ = main.resourceActivity.selectActivity(test.selection)
				main.activity = &activityInstance{kind: test.kind, id: test.kind}
				s, join := admitGeneratedMissionForTest(t, main, "primary", test.selection)
				if err := s.attachGeneratedMission(test.kind); err != nil {
					t.Fatal(err)
				}
				core := s.selectedCore
				defer func() { s.mu.Lock(); core.Publication.stopScheduling(); s.mu.Unlock() }()
				s.conn = &storyPartialWriteConn{}
				s.cryptoReady, s.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
				main.resourceActivity.prepare(s.resourceJoinGeneration, s.resourceJoin.ServiceToken)
				s.outbound = make(chan outboundBatch, 8)
				rows := drivePhaseSceneInput(t, ctx, s, NewSelectedAccountRequest(join.ServiceToken, SASendClientHeartbeat, []byte{0}, 0))
				timerKey := StorySensorKey{0xbdf3e29c, 17, 30}
				filterKey := StorySensorKey{0x51f665ba, 33, 30}
				check := func(rows []SelectedAccountResponse, running bool, sample int32) {
					t.Helper()
					found := map[StorySensorKey]bool{}
					for _, row := range rows {
						if row.RowKind != SASensorAuthUpdate {
							continue
						}
						stream, _, _, _ := admissionStreamForTest(t, row.Body)
						for _, r := range stream.Records {
							switch r.Key {
							case timerKey:
								timer, err := readActivityTimerRecord(initialSensorRecord{r.Data, r.Bits})
								if err != nil || timer.Running != running || (sample >= 0 && timer.SampleTick != sample) {
									t.Fatal("private countdown lost admission state", timer, err)
								}
								if running && (timer.MaxElapsedTicks != 300 || timer.RemainingTicks != 300 || timer.Rate != 1) {
									t.Fatal("wrong initial countdown", timer)
								}
								found[r.Key] = true
							case StorySensorKey{0x6071a5f0, 17, 17}, StorySensorKey{0xbdf3e29c, 17, 26}:
								timer, err := readActivityTimerRecord(initialSensorRecord{r.Data, r.Bits})
								if err != nil || timer != inactiveActivityTimer() {
									t.Fatal("inactive timer started", timer, err)
								}
								found[r.Key] = true
							case filterKey:
								found[r.Key] = true
							}
						}
					}
					if len(found) != 4 {
						t.Fatal("missing admission globals", found)
					}
				}
				check(rows, true, -1)
				filter, ok := core.MissionAuthority[filterKey].(ObjectFilterState)
				if !ok || len(filter.Predicates) != 1 || filter.Predicates[0] != (HashFilterPredicate{Hash: 0x4dc4ee04}) {
					t.Fatal("wrong authored interaction filter", filter)
				}
				core.MissionAuthority[timerKey] = missionTimerState{ActivityTimerState{SampleTick: 901, Rate: 1}}
				core.MissionAuthority[filterKey] = ObjectFilterState{}
				refresh, err := s.destinationCoreSensorSnapshot(join)
				if err != nil {
					t.Fatal(err)
				}
				check(refresh, false, 901)
				var body SchemaBitWriter
				body.WriteBit(true)
				writeWorldDelta(&body, worldAuthority{Current: &worldReference{bubbleReference: phaseSceneReferenceForTest(t, core.Catalog, test.index)}})
				check(drivePhaseSceneInput(t, ctx, s, NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, body.Bytes(), 0)), false, 901)
				if len(core.MissionAuthority[filterKey].(ObjectFilterState).Predicates) != 0 {
					t.Fatal("scene entry reset changed filter")
				}

			})
		})
	}
}

func TestPrivateGlobalCollectorRequiresAuthoredOwnership(t *testing.T) {
	t.Parallel()
	private, public := false, true
	def := SensorInitialDefinition{Key: "12345678", Variant: 17, Index: 1, Global: true, ResourceGroups: []uint8{1}}
	scenes := []packageSceneDefinition{{StateHash: "private", Public: &private, Sensors: []SensorInitialDefinition{def}}, {StateHash: "public", Public: &public, Sensors: []SensorInitialDefinition{{Key: "87654321", Variant: 17, Index: 2, Global: true, ResourceGroups: []uint8{1}}}}}
	defs, err := storyPrivateGlobalDefinitions(scenes)
	if err != nil || len(defs) != 1 {
		t.Fatal(defs, err)
	}
	if !defs[StorySensorKey{0x12345678, 17, 1}].Global || defs[StorySensorKey{0x12345678, 17, 1}].ResourceGroups[0] != 1 {
		t.Fatal("collector rewrote source scope")
	}
	conflict := scenes[0]
	conflict.Sensors = append([]SensorInitialDefinition(nil), conflict.Sensors...)
	conflict.Sensors[0].Name = "conflicting"
	if _, err := storyPrivateGlobalDefinitions(append(scenes, conflict)); err == nil {
		t.Fatal("conflicting private definitions accepted")
	}
	for _, catalog := range []string{"guardian", "devils-lair", "tower", "venus"} {
		if storyPrivateGlobalCatalog(catalog) {
			t.Fatal("unrelated activity acquired story initialization", catalog)
		}
	}
	scenes[1].Public = nil
	if _, err := storyPrivateGlobalDefinitions(scenes); err == nil {
		t.Fatal("missing public metadata treated as private")
	}
}

func TestStoryCompanionDoesNotPublishPrivateGlobals(t *testing.T) {
	t.Parallel()
	for _, selection := range []DirectorSelection{restorationActivity, darkWithinActivity, warmindActivity} {
		t.Run(destinationCatalog(selection), func(t *testing.T) {
			_, world := admittedPublicWorldForTest(t, selection)
			core := world.selectedCore
			if core.Role == SelectedAccountPrimaryStream {
				t.Fatal("expected companion admission")
			}
			ref := phaseSceneReferenceForTest(t, core.Catalog, 56)
			world.towerBubble.current = &ref
			core.Membership.Slots[0].Authority = &worldAuthority{Current: &worldReference{bubbleReference: ref, Peer: &worldPeer{Owner: core.Join.ServiceToken}}}
			if err := world.claimPublicScene(core, 56); err != nil {
				t.Fatal(err)
			}
			rows, err := world.publishSelectedAccountCore(NewSelectedAccountRequest(world.serviceToken, SASendClientHeartbeat, nil, 0))
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, row := range rows {
				if row.RowKind != SASensorAuthUpdate {
					continue
				}
				found = true
				stream, _, _, _ := admissionStreamForTest(t, row.Body)
				for _, r := range stream.Records {
					if r.Key == (StorySensorKey{0x51f665ba, 33, 30}) || r.Key == (StorySensorKey{0x6071a5f0, 17, 17}) || r.Key == (StorySensorKey{0xbdf3e29c, 17, 26}) || r.Key == (StorySensorKey{0xbdf3e29c, 17, 30}) {
						t.Fatal("companion published primary global", r.Key)
					}
				}
			}
			if !found {
				t.Fatal("companion published no world scene")
			}
		})
	}
}
