package bap

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func admitGeneratedMissionForTest(t *testing.T, main *Session, id string, selection DirectorSelection, connections ...uint64) (*Session, SelectedAccountRequest) {
	t.Helper()
	ctx := context.Background()
	account, character, err := main.accountProjectionState(ctx)
	if err != nil {
		t.Fatal(err)
	}
	accountKey, _ := parseHexUint64(account.ParentKeyHex)
	characterKey, _ := parseHexUint64(character.RuntimeKeyHex)
	session := &Session{id: id, role: "activity", server: main.server, authenticatedAccountID: main.authenticatedAccountID}
	main.server.Registry.register(session)
	if err := session.issueActivityServiceLease(nil); err != nil {
		t.Fatal(err)
	}
	token := session.currentServiceToken()
	join := SelectedAccountJoin{ServiceToken: binary.BigEndian.Uint64(token[:]), Identity: SelectedAccountJoinIdentity{AccountKey: accountKey, CharacterKey: characterKey, HardwareID: [8]byte{1, 2, 3, 4, 5, 6, 7, 8}, ConnectionIdentity: 1234}}
	if len(connections) > 0 {
		join.Identity.ConnectionIdentity = connections[0]
	}
	body, err := join.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	req := NewSelectedAccountRequest(token, SAJoinRequest, body, 0)
	if err := session.observeResourceJoin(ctx, req.Marshal()); err != nil {
		t.Fatal(err)
	}
	rows, err := session.admitSelectedAccountCore(ctx, req, selection)
	if err != nil {
		t.Fatal(err)
	}
	host, err := ParseSelectedAccountJoinResult(rows[0].Body)
	if err != nil {
		t.Fatal(err)
	}
	_, _, sequence, _ := admissionStreamForTest(t, rows[1].Body)
	if sequence != uint32(host.ClockAnchorTicks)+1 {
		t.Fatalf("admission clock anchor %d does not precede first sensor tick %d", host.ClockAnchorTicks, sequence)
	}
	return session, req
}

func TestGeneratedMissionsBindOnlyCurrentPrimaryLease(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		kind      string
		selection DirectorSelection
	}{{"guardian-intro", guardianActivity}, {"city-arrival", cityArrivalActivity}, {"restoration", restorationActivity}, {"dark-within", darkWithinActivity}, {"warmind", warmindActivity}, {"devils-lair", devilsLairActivity}} {
		t.Run(test.kind, func(t *testing.T) {
			main := newPeerPublicationSession(t, NewRegistry(), nil, test.kind)
			_, _ = main.resourceActivity.selectActivity(test.selection)
			mission := &activityInstance{kind: test.kind, id: test.kind + "-first"}
			main.activity = mission
			primary, req := admitGeneratedMissionForTest(t, main, "primary", test.selection)
			if err := primary.attachGeneratedMission(test.kind); err != nil {
				t.Fatal(err)
			}
			if err := primary.attachGeneratedMission(test.kind); err != nil {
				t.Fatal("duplicate admission", err)
			}
			aux, _ := admitGeneratedMissionForTest(t, main, "ambient", test.selection)
			if err := aux.attachGeneratedMission(test.kind); err == nil {
				t.Fatal("auxiliary claimed command socket")
			}
			if mission.sockets[0] != primary || aux.activity != nil {
				t.Fatal("primary mission ownership changed")
			}
			primary.selectedCore.Published = true
			primary.restorationSent = map[string]bool{"guardian-effect/weapon-granted": true}
			board, err := missionScoreboard(primary.selectedCore.Join.Identity.CharacterKey, missionStats{Kills: 9}, true)
			if err != nil {
				t.Fatal(err)
			}
			if primary.selectedCore.MissionAuthority == nil {
				primary.selectedCore.MissionAuthority = map[StorySensorKey]missionSensorState{}
			}
			primary.selectedCore.MissionAuthority[StorySensorKey{0x4786c0e0, 15, 0}] = board
			seed := primary.selectedCore.MissionSeed
			primary.towerBubble.sensorSequence = 500
			if city := primary.selectedCore.City; city != nil {
				city.StartAcknowledged = true
			}
			primary.closed.Store(true)
			replacement, replacementReq := admitGeneratedMissionForTest(t, main, "replacement", test.selection)
			if city := replacement.selectedCore.City; city != nil && city.StartAcknowledged {
				t.Fatal("replacement inherited old manager fly-in acknowledgement")
			}
			if err := replacement.attachGeneratedMission(test.kind); err != nil {
				t.Fatal(err)
			}
			if !replacement.selectedCore.ResumedMission || replacement.selectedCore.MissionSeed != seed || replacement.towerBubble.sensorSequence < 500 || !replacement.restorationSent["guardian-effect/weapon-granted"] {
				t.Fatalf("replacement discarded mission state: resumed=%v seed=%x/%x clock=%d effects=%v", replacement.selectedCore.ResumedMission, replacement.selectedCore.MissionSeed, seed, replacement.towerBubble.sensorSequence, replacement.restorationSent)
			}
			if _, err := replacement.publishSelectedAccountCore(replacementReq); err != nil {
				t.Fatal(err)
			}
			retained := replacement.selectedCore.MissionAuthority[StorySensorKey{0x4786c0e0, 15, 0}].(ActivityScoreboard)
			if *(*(*retained.Players)[0].Statistics)[0] != 9 {
				t.Fatal("replacement lost combat counters")
			}
			if _, err := replacement.admitSelectedAccountCore(context.Background(), replacementReq, test.selection); err != nil {
				t.Fatal("repeated replacement join", err)
			}
			if err := primary.validateActivityServiceLease(*primary.resourceJoin); err == nil {
				t.Fatal("former owner retained mutation lease")
			}
			if mission.sockets[0] != replacement {
				t.Fatal("replacement did not take command socket")
			}
			_, _ = main.resourceActivity.selectActivity(towerActivity)
			main.activity = nil
			mission.retired = true
			if err := primary.attachGeneratedMission(test.kind); err == nil {
				t.Fatal("retired primary rebound")
			}
			if unlock, err := primary.lockDestinationAdmission(req); err == nil {
				unlock()
				t.Fatal("old lease accepted after Tower selection")
			}
			if primary.missionInstance() != mission {
				t.Fatal("old socket lost its own retired instance")
			}
			_, _ = main.resourceActivity.selectActivity(test.selection)
			freshMission := &activityInstance{kind: test.kind, id: test.kind + "-second"}
			main.activity = freshMission
			fresh, _ := admitGeneratedMissionForTest(t, main, "fresh", test.selection)
			if err := fresh.attachGeneratedMission(test.kind); err != nil {
				t.Fatal(err)
			}
			if freshMission.sockets[0] != fresh || primary.activity == fresh.activity {
				t.Fatal("overlapping leases shared mission instance")
			}
		})
	}
}

func TestCityCompletionPersistsOnceAcrossTowerHandoff(t *testing.T) {
	t.Parallel()
	for _, late := range []bool{false, true} {
		name := "failed-write"
		if late {
			name = "late-write"
		}
		t.Run(name, func(t *testing.T) { testCityCompletionHandoff(t, late) })
	}
}

func testCityCompletionHandoff(t *testing.T, late bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, "city-persistence")
	account, character, err := main.accountProjectionState(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = main.resourceActivity.selectActivity(cityArrivalActivity)
	mission := &activityInstance{kind: "city-arrival", id: "city-persistence", owner: account.ID + "/" + character.ID}
	main.activity = mission
	mission.game, err = game.Open(ctx, mission.id, mission.owner, mission.kind, `(function(ctx) {})`, main.server.Store)
	if err != nil {
		t.Fatal(err)
	}
	if err := mission.game.Dispatch(ctx, game.Event{ID: "created", Type: "activity.created"}); err != nil {
		t.Fatal(err)
	}
	var failRefresh atomic.Bool
	failRefresh.Store(!late)
	main.outbound = make(chan outboundBatch, 8)
	connection := &storyPartialWriteConn{}
	blocked := &startupBlockedConn{entered: make(chan struct{}), release: make(chan struct{})}
	var release sync.Once
	main.conn = connection
	if late {
		main.conn = blocked
	}
	main.cryptoReady, main.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
	written := make(chan error, 8)
	published := make(chan outboundBatch, 8)
	writerDone := make(chan struct{})
	go func() {
		defer close(writerDone)
		for {
			select {
			case batch := <-main.outbound:
				connection.fail = failRefresh.Swap(false)
				err := main.writeMessages(batch.messages)
				if err == nil {
					published <- batch
				}
				written <- err
				if batch.done != nil {
					batch.done <- err
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	defer func() {
		release.Do(func() { close(blocked.release) })
		cancel()
		<-writerDone
	}()
	primary, req := admitGeneratedMissionForTest(t, main, "city-primary", cityArrivalActivity)
	if err := primary.attachGeneratedMission("city-arrival"); err != nil {
		t.Fatal(err)
	}
	prepareMissionResourcesForTest(t, main, primary, "city-arrival")
	if _, err := primary.publishSelectedAccountCore(req); err != nil {
		t.Fatal(err)
	}
	core := primary.selectedCore
	citySecondScenePrior(t, core)
	core.City.CompletionPublished = false
	core.Load.GoalPhase = 0
	core.Membership.Load = core.Load.Marshal()
	core.Membership.Revision++
	core.noteCityLoadPublished(&cityLoadPublication{revision: core.Membership.Revision, load: core.Load})
	primary.outbound = make(chan outboundBatch, 8)
	primary.conn = &storyPartialWriteConn{}
	primary.cryptoReady, primary.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
	ack := cityAcknowledgement(req, core.City.loadRevision)
	if late {
		waiting, cancelWait := context.WithCancel(ctx)
		done := make(chan error, 1)
		go func() { done <- primary.handleSelectedAccount(waiting, Plaintext{Payload: ack.Marshal()}) }()
		select {
		case <-blocked.entered:
		case <-ctx.Done():
			t.Fatal("completion write did not start")
		}
		cancelWait()
		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Fatal("expected canceled completion waiter", err)
		}
		main.mu.Lock()
		early := main.resourceActivity.Activity.Activated
		main.mu.Unlock()
		release.Do(func() { close(blocked.release) })
		if err := <-written; err != nil || early {
			t.Fatal("late completion receipt boundary", err, early)
		}
	} else {
		if err := primary.handleSelectedAccount(ctx, Plaintext{Payload: ack.Marshal()}); !errors.Is(err, io.ErrClosedPipe) {
			t.Fatal("expected character-refresh write failure", err)
		}
		<-written
	}
	main.mu.Lock()
	activated := main.resourceActivity.Activity.Activated
	main.mu.Unlock()
	if activated != late {
		t.Fatal("City completion edge did not follow the exact whole write")
	}
	if !core.City.completionPending || core.City.CompletionPublished || len(primary.outbound) != 0 || core.MissionAuthority[core.City.Keys[1]].(CinematicSensorState).Revision != cinematicInitialRevision {
		t.Fatal("failed history refresh released movie or discarded intent")
	}
	firstReceipt, found, err := main.server.Store.ActivityAwardReceipt(ctx, mission.id, "city-arrival", character.ID)
	if err != nil || !found {
		t.Fatal("award not committed before failed refresh", err)
	}
	// Ordinary traffic retries the retained obligation without another C24.
	ordinary := NewSelectedAccountRequest(req.ServiceToken, SARefreshInspirations, []byte{0x80, 0, 0, 0}, 0)
	done := make(chan error, 1)
	go func() { done <- primary.handleSelectedAccount(ctx, Plaintext{Payload: ordinary.Marshal()}) }()
	movie := nextStoryBatch(t, ctx, primary)
	if err := finishStoryBatch(primary, movie); err != nil {
		t.Fatal(err)
	}
	if err := waitStartupDelivery(t, ctx, done); err != nil {
		t.Fatal(err)
	}
	if core.City.completionPending || !core.City.CompletionPublished || core.MissionAuthority[core.City.Keys[1]].(CinematicSensorState).Revision != cinematicStartRevision {
		t.Fatal("history retry did not release retained movie")
	}
	main.mu.Lock()
	activated = main.resourceActivity.Activity.Activated
	main.mu.Unlock()
	if !activated {
		t.Fatal("successful history retry did not publish the City successor edge")
	}
	// Decode the actual successfully written resource, independently of its
	// receipt's retained flag. History-only output previously passed this test.
	batch := <-published
	foundEdge := false
	for _, message := range batch.messages {
		if message.msgID != MsgResourceList {
			continue
		}
		list, err := ParseResourceListPayload(message.payload)
		if err != nil {
			t.Fatal(err)
		}
		for _, parent := range list.Parents {
			for _, child := range parent.Children {
				if child.Token != BAP7BTokenSelectedActivity {
					continue
				}
				fields, err := scanSelectedSchemaState(newBubbleReader(child.Body), SchemaSelectedCharacter, -1, 0, true)
				if err != nil {
					t.Fatal(err)
				}
				if fields[6].Present {
					activity := fields[6].Children
					if activity[0].Value != 0x8000+162 || activity[4].Value != core.Join.ServiceToken || activity[5].Value != 1 {
						t.Fatal("written completion did not bind the admitted City activity")
					}
					foundEdge = true
				}
			}
		}
	}
	if !foundEdge {
		t.Fatal("written City refresh omitted the activity successor edge")
	}
	for range 2 {
		if err := primary.completeCityArrival(ctx); err != nil {
			t.Fatal(err)
		}
	}
	receipt, found, err := main.server.Store.ActivityAwardReceipt(ctx, mission.id, "city-arrival", character.ID)
	if err != nil || !found || len(receipt.CompletedHistory) != 1 || receipt.CompletedHistory[0] != 41 || len(receipt.Items) != 0 {
		t.Fatalf("City award %+v %v", receipt, err)
	}
	if receipt.CompletedAtUnixMilli != firstReceipt.CompletedAtUnixMilli {
		t.Fatal("retry duplicated City award")
	}
	_, _ = main.resourceActivity.selectActivity(towerActivity)
	main.activity = nil
	mission.retired = true
	if err := primary.attachGeneratedMission("city-arrival"); err == nil {
		t.Fatal("old City connection claimed Tower")
	}
	tower, _ := admitGeneratedMissionForTest(t, main, "tower", towerActivity)
	if tower.selectedCore.City != nil || tower.selectedCore.Guardian != nil || tower.selectedCore.Definition.ActivityIndex != 1 {
		t.Fatal("Tower inherited completed cinematic mission")
	}
	again, found, err := main.server.Store.ActivityAwardReceipt(ctx, mission.id, "city-arrival", character.ID)
	if err != nil || !found || again.CompletedAtUnixMilli != receipt.CompletedAtUnixMilli {
		t.Fatal("Tower handoff changed City receipt", err)
	}
}
