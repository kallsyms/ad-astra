package bap

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

func TestActivityReconnectReusesOnlyClosedAdmission(t *testing.T) {
	for _, test := range []struct {
		name                               string
		live, changed, stale, unregistered bool
		gatekeeperDefeated                 bool
	}{
		{name: "closed"},
		{name: "gatekeeper_defeated", gatekeeperDefeated: true},
		{name: "live", live: true},
		{name: "changed_connection", changed: true},
		{name: "retired_selection", stale: true},
		{name: "closed_unregistered", unregistered: true},
		{name: "live_unregistered", live: true, unregistered: true},
		{name: "changed_unregistered", changed: true, unregistered: true},
		{name: "retired_unregistered", stale: true, unregistered: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			main := newPeerPublicationSession(t, NewRegistry(), nil, test.name)
			_, _ = main.resourceActivity.selectActivity(crotasEndActivity)
			mission := &activityInstance{kind: "crotas-end", id: "raid-reconnect"}
			main.activity = mission
			previous, request := admitGeneratedMissionForTest(t, main, "previous", crotasEndActivity)
			if err := previous.attachGeneratedMission(mission.kind); err != nil {
				t.Fatal(err)
			}
			previous.closed.Store(!test.live)
			previous.selectedCore.Published = true
			key := StorySensorKey{crotasEndAbyssRegistry, 4, 62}
			previous.selectedCore.retainMissionSensorState(key, ObjectInitialState{Enabled: true})
			// AF reproduced a defeated Swordbearer returning on reconnect:
			// its old desired population survived even though policy remembered
			// the kill. Retain the actual encounter publications before teardown.
			scene, err := destinationPackageScene("crotas-end", 32)
			if err != nil {
				t.Fatal(err)
			}
			commands := append(crotasEndBridgeOpening(), crotasEndBridgeGatekeeper()...)
			if test.gatekeeperDefeated {
				commands = append(commands, crotasEndBridgeGatekeeperCleared()...)
			}
			for _, command := range commands {
				def, err := scene.sensorNamed("94b164df", command.Name, command.Family)
				if err != nil {
					t.Fatal(err)
				}
				key, err := def.sensorKey()
				if err != nil {
					t.Fatal(err)
				}
				if _, _, err := previous.selectedCore.applyMissionSensorCommand(key, command.State, command.Restart, 100); err != nil {
					t.Fatal(err)
				}
			}
			seed := previous.selectedCore.MissionSeed
			if test.changed {
				join := *previous.resourceJoin
				join.Identity.ConnectionIdentity++
				body, err := join.Marshal()
				if err != nil {
					t.Fatal(err)
				}
				request = NewSelectedAccountRequest(request.ServiceToken, SAJoinRequest, body, 0)
			}
			if test.stale {
				_, _ = main.resourceActivity.selectActivity(towerActivity)
			}
			if test.unregistered {
				// Real transport teardown unregisters the socket and removes
				// its service lease before retail sends the replacement C03.
				main.server.Registry.unregister(previous.id)
				if _, exists := main.activityServiceLeases[previous.id]; exists {
					t.Fatal("teardown did not remove the old transport lease")
				}
			}
			replacement := &Session{id: "replacement", role: "activity", server: main.server,
				authenticatedAccountID: main.authenticatedAccountID}
			main.server.Registry.register(replacement)
			// Retail repeats C03 directly: no service-select request and no new token.
			err = replacement.observeResourceJoin(t.Context(), request.Marshal())
			if test.live || test.changed || test.stale {
				if err == nil || mission.sockets[0] != previous {
					t.Fatal("invalid reconnect changed admission", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, err := replacement.admitSelectedAccountCore(t.Context(), request, crotasEndActivity); err != nil {
				t.Fatal(err)
			}
			if err := replacement.attachGeneratedMission(mission.kind); err != nil {
				t.Fatal(err)
			}
			core := replacement.selectedCore
			if mission.sockets[0] != replacement || !core.ResumedMission || core.MissionSeed != seed {
				t.Fatal("reconnect did not retain the mission")
			}
			if core.Story.PlayerReadmission {
				t.Fatal("replacement skipped the opening of a mission that never started")
			}
			state, ok := core.MissionAuthority[key].(ObjectInitialState)
			if !ok || !state.Enabled {
				t.Fatal("reconnect lost generated bridge state")
			}
			gatekeeperDemand := int16(1)
			if test.gatekeeperDefeated {
				gatekeeperDemand = 0
			}
			for index, wanted := range map[int]int16{8: 0, 9: gatekeeperDemand} {
				squad := core.MissionAuthority[StorySensorKey{crotasEndBridgeRegistry, 1, index}].(SquadSensorState)
				if squad.DesiredMemberCounts == nil || len(*squad.DesiredMemberCounts) != 1 || (*squad.DesiredMemberCounts)[0] != wanted {
					t.Fatalf("reconnect changed defeated/live raid squad%d: %+v", index, squad)
				}
			}
			if err := previous.validateActivityServiceLease(*previous.resourceJoin); err == nil {
				t.Fatal("old transport retained its lease")
			}
		})
	}
}

// AE's real transport replacement sends C03, identity and keepalives, but no
// C25. Admission must publish the retained scene without waiting for one.
func TestMissionReconnectPublishesWithoutWorldHeartbeat(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		main := newPeerPublicationSession(t, NewRegistry(), nil, "reconnect-baseline")
		_, _ = main.resourceActivity.selectActivity(crotasEndActivity)
		mission := &activityInstance{kind: "crotas-end", id: "reconnect-baseline"}
		main.activity = mission
		previous, request := admitGeneratedMissionForTest(t, main, "old", crotasEndActivity)
		if err := previous.attachGeneratedMission(mission.kind); err != nil {
			t.Fatal(err)
		}
		previous.selectedCore.Published = true
		previous.towerBubble.current = &bubbleReference{Index: 0, Hash: 0xc22b3fee}
		previous.selectedCore.Story.Ready, previous.selectedCore.Story.Started = true, true
		playerKey := previous.selectedCore.primaryPlayerSensorKey()
		player := initialPlayerSensorState(previous.selectedCore.Join.Identity.CharacterKey)
		player.Core = PlayerCore{ContentOrdinal: 0, DefinitionHash: EmptyDefinitionHash, Unknown08: true, Unknown09: true}
		player.Unknown44 = 1
		previous.selectedCore.MissionAuthority[playerKey] = missionPlayerState{player}
		lifetimeKey := previous.selectedCore.lifetimeSensorKey()
		lifetime := crotasEndPhaseLifetime(1)
		previous.selectedCore.MissionAuthority[lifetimeKey] = lifetime
		// AG rejoined after three native checkpoint retries. Current arrived,
		// but the scene stayed black because its new stream rewound epoch3 to0.
		previous.towerBubble.sensorEpoch = 3
		previous.towerBubble.epoch = 3
		previous.selectedCore.Load = MembershipLoadState{Epoch: 3, Unknown04: 9000,
			Goal: WorldLoadReference{Unknown00: 1, Index: 0, Hash: EmptyDefinitionHash}}
		previous.towerBubble.sensorOwners[0] = bubbleSensorOwner{generation: 4}
		previous.closed.Store(true)
		main.server.Registry.unregister(previous.id)
		replacement := &Session{id: "new", role: "activity", server: main.server,
			authenticatedAccountID: main.authenticatedAccountID,
			outbound:               make(chan outboundBatch, 8), conn: &missionLevelWriteConn{},
			crypto: newSessionCryptoFromPlaintext(sessionPlaintext()), cryptoReady: true}
		main.server.Registry.register(replacement)
		defer replacement.retireSelectedAccountCore()
		if err := replacement.observeResourceJoin(ctx, request.Marshal()); err != nil {
			t.Fatal(err)
		}
		done := make(chan error, 1)
		go func() {
			_, err := replacement.handleSelectedAccountCore(ctx, request)
			done <- err
		}()
		admission := nextStoryBatch(t, ctx, replacement)
		loadRequested := false
		for _, row := range feedbackBatchRows(t, admission) {
			if row.RowKind == SAReplicateMembership {
				membership, ok := decodeTowerMembership(row.Body)
				load, err := ParseMembershipLoadState(membership.Load)
				if !ok || err != nil || load.GoalPhase != 2 || load.Goal.Index != 0 || load.Epoch != 3 || load.Unknown04 != 9000 {
					t.Fatal("replacement did not request loading in the retained checkpoint", load, err)
				}
				loadRequested = true
			}
			if row.RowKind == SASensorAuthUpdate {
				parsed, err := parseSensorInitializationRecords(row.Body)
				if err != nil || parsed.Header.Epoch != 3 {
					t.Fatal("replacement admission rewound the checkpoint sensor epoch", err)
				}
			}
		}
		if !loadRequested {
			t.Fatal("replacement omitted its load request")
		}
		if err := finishStoryBatch(replacement, admission); err != nil {
			t.Fatal(err)
		}
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		replacement.mu.Lock()
		initial := replacement.selectedCore.Publication.initial
		replacement.mu.Unlock()
		if !initial {
			t.Fatal("reconnecting primary waits for a C25 that retail does not send")
		}
		time.Sleep(selectedAccountPublicationInterval)
		baseline := nextStoryBatch(t, ctx, replacement)
		rows := feedbackBatchRows(t, baseline)
		if len(rows) < 4 || rows[0].RowKind != SAGlobalActivityState || rows[1].RowKind != 2 ||
			rows[2].RowKind != SASensorAuthUpdate || rows[3].RowKind != SASensorAuthUpdate {
			t.Fatal("reconnect omitted globals, world or retained-scene baseline")
		}
		replacement.mu.Lock()
		resumedScene := replacement.selectedCore.ResumedScene
		replacement.mu.Unlock()
		if resumedScene != 0 {
			t.Fatal("reconnect returned to the entrance instead of the current scene")
		}
		ownership := readSensorHeader(newBubbleReader(rows[2].Body))
		if ownership.Epoch != 3 || ownership.Ownership == nil || ownership.Ownership.State == nil {
			t.Fatal("reconnect lost checkpoint ownership lifetime")
		}
		generation := ownership.Ownership.State.Slots[0].Generation
		if generation == nil || *generation != 4 {
			t.Fatal("reconnect rewound a reacquired map generation")
		}
		scene, err := parseSensorInitializationRecords(rows[3].Body)
		if err != nil || scene.Header.Epoch != 3 || len(scene.Records) == 0 {
			t.Fatal("replacement scene omitted initialization in the retained epoch", err)
		}
		if err := finishStoryBatch(replacement, baseline); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		core := replacement.selectedCore
		if core.Story.Ready || core.Story.Started {
			t.Fatal("replacement reused the retired player's readiness")
		}
		replacement.towerBubble.current = &bubbleReference{Index: 0, Hash: 0xc22b3fee}
		// Native003adf8c requests a local avatar on the3→0 completion.
		// A copied idle goal skips this after a restricted-respawn checkpoint.
		for _, phase := range []int8{3, 0} {
			var w SchemaBitWriter
			w.WriteBit(true)
			writeWorldDelta(&w, worldAuthority{
				Current:              &worldReference{bubbleReference: bubbleReference{Index: 0, Hash: 0xc22b3fee}},
				SliceTransitionState: (WorldSliceTransitionState{Phase: phase, Reference: core.Load.Goal, StartTick: 9300}).Marshal(),
			})
			loadReport := NewSelectedAccountRequest(request.ServiceToken, SAClientAuthoritativeDataUpdate, w.Bytes(), 0)
			go func() {
				_, err := replacement.handleSelectedAccountCore(ctx, loadReport)
				if err == nil {
					err = replacement.flushSelectedAccountPublication(ctx, core)
				}
				done <- err
			}()
			published := false
		loadCompletion:
			for {
				select {
				case batch := <-replacement.outbound:
					for _, row := range feedbackBatchRows(t, batch) {
						if row.RowKind == SAReplicateMembership {
							membership, ok := decodeTowerMembership(row.Body)
							load, err := ParseMembershipLoadState(membership.Load)
							published = published || ok && err == nil && load.GoalPhase == phase
						}
					}
					if err := finishStoryBatch(replacement, batch); err != nil {
						t.Fatal(err)
					}
				case err := <-done:
					if err != nil {
						t.Fatal(err)
					}
					break loadCompletion
				}
			}
			if !published || core.Load.GoalPhase != phase {
				t.Fatal("replacement did not acknowledge load completion", phase)
			}
		}
		// A later-scene reconnect must acknowledge the new player without
		// replaying entrance objectives, restarting the lifetime or waiting for
		// the original insertion point (Hellmouth16).
		feedback := startupPlayerSensorRequest(t, request, playerKey, 0, 1, true, true)
		// The native manager copies the retained S05 load epoch into C06.
		// An epoch0 report belongs to the retired pre-reset life.
		writeMSBUintBits(feedback.Body, 1, 8, 3)
		go func() {
			_, err := replacement.handleSelectedAccountCore(ctx, feedback)
			if err == nil {
				err = mission.advanceRetainedStoryStartup(ctx, replacement, core)
			}
			done <- err
		}()
		var ack outboundBatch
		select {
		case ack = <-replacement.outbound:
		case err := <-done:
			t.Fatalf("readmission returned without player acknowledgment: %v", err)
		}
		found := false
		for _, row := range feedbackBatchRows(t, ack) {
			if row.RowKind != SASensorAuthUpdate {
				continue
			}
			parsed, err := parseSensorInitializationRecords(row.Body)
			if err != nil {
				t.Fatal(err)
			}
			for _, record := range parsed.Records {
				if record.Key != playerKey {
					t.Fatalf("player readmission changed encounter sensor %+v", record.Key)
				}
				player, err := parsePlayerSensorRecord(record.initialSensorRecord)
				if err != nil || player.Authority == nil || !player.Authority.Core.Started() || player.Authority.Unknown44 != 1 || player.Sense != nil {
					t.Fatal("replacement did not acknowledge fresh player readiness", err)
				}
				found = true
			}
		}
		if !found {
			t.Fatal("replacement omitted player acknowledgement")
		}
		if err := finishStoryBatch(replacement, ack); err != nil {
			t.Fatal(err)
		}
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		if !core.Story.Started || core.MissionAuthority[lifetimeKey].(ActivityLifetimeState).PhaseIndex != lifetime.PhaseIndex {
			t.Fatal("readmission did not preserve the running encounter")
		}
	})
}
