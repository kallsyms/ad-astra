package bap

import (
	"context"
	"encoding/binary"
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
	if err := session.issueActivityServiceLease(); err != nil {
		t.Fatal(err)
	}
	token := session.currentServiceToken()
	join := SelectedAccountJoin{ServiceToken: binary.BigEndian.Uint64(token[:]), Identity: SelectedAccountJoinIdentity{AccountKey: accountKey, CharacterKey: characterKey, ConnectionIdentity: 1234}}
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
	if _, err := session.admitSelectedAccountCore(ctx, req, selection); err != nil {
		t.Fatal(err)
	}
	return session, req
}

func TestGeneratedMissionsBindOnlyCurrentPrimaryLease(t *testing.T) {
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
			primary.closed.Store(true)
			replacement, replacementReq := admitGeneratedMissionForTest(t, main, "replacement", test.selection)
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
	main.outbound = make(chan outboundBatch, 8)
	go func() {
		for {
			select {
			case batch := <-main.outbound:
				if batch.done != nil {
					batch.done <- nil
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	primary, _ := admitGeneratedMissionForTest(t, main, "city-primary", cityArrivalActivity)
	if err := primary.attachGeneratedMission("city-arrival"); err != nil {
		t.Fatal(err)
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
