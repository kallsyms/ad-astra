package bap

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestGuardianOwnedDeathCleanupCannotPublishDeparture(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, "guardian-death")
	_, _ = main.resourceActivity.selectActivity(guardianActivity)
	account, character, err := main.accountProjectionState(ctx)
	if err != nil {
		t.Fatal(err)
	}
	a := &activityInstance{kind: "guardian-intro", id: "guardian-death", owner: account.ID + "/" + character.ID}
	a.game, err = game.Open(ctx, a.id, a.owner, a.kind, game.GuardianScript, main.server.Store)
	if err != nil {
		t.Fatal(err)
	}
	main.activity = a
	s, join := admitGeneratedMissionForTest(t, main, "guardian-death-primary", guardianActivity)
	if err := s.attachGeneratedMission(a.kind); err != nil {
		t.Fatal(err)
	}
	if _, err := s.publishSelectedAccountCore(join); err != nil {
		t.Fatal(err)
	}
	if _, err := s.selectedCore.destinationSensorSnapshot(104, true); err != nil {
		t.Fatal(err)
	}
	s.towerBubble.current = &bubbleReference{Index: 104, Ordinal: 104, Hash: EmptyDefinitionHash, Kind: 1}
	s.selectedCore.Globals.InsertionPoint = 104
	prepareMissionResourcesForTest(t, main, s, "guardian-intro")
	s.restorationSent = map[string]bool{"guardian-gameplay-current": true}
	publishInitialMissionLevelForTest(t, main, account, character)
	writerDone := make(chan error, 2)
	for _, session := range []*Session{main, s} {
		session.outbound = make(chan outboundBatch, 8)
		session.conn = &storyPartialWriteConn{}
		session.cryptoReady = true
		session.crypto = newSessionCryptoFromPlaintext(sessionPlaintext())
		go func() {
			for {
				select {
				case <-ctx.Done():
					writerDone <- nil
					return
				case batch := <-session.outbound:
					if err := finishStoryBatch(session, batch); err != nil {
						writerDone <- err
						return
					}
				}
			}
		}()
	}
	defer func() {
		cancel()
		for range 2 {
			if err := <-writerDone; err != nil {
				t.Error(err)
			}
		}
		s.mu.Lock()
		s.stopSensorIdle()
		s.mu.Unlock()
	}()
	// The earlier owned boss-volume cue is the declared preceding mission state.
	if err := a.game.Dispatch(ctx, game.Event{ID: "earlier-boss", Type: "guardian.boss.started"}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("testdata/guardian-death-cleanup.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Rows []struct {
			Frame int
			Kind  SelectedAccountKind
			Body  string `json:"body_hex"`
		}
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	for _, row := range fixture.Rows {
		body, err := hex.DecodeString(row.Body)
		if err != nil {
			t.Fatal(err)
		}
		if row.Kind == SAIncident {
			in, err := DecodeStoryIncident(body)
			if err != nil || len(in.Arguments) != 0 {
				t.Fatalf("frame%d incident: %v", row.Frame, err)
			}
			// Rebind the independently captured subject, leaving tags, serial,
			// victim and every sensed state unchanged.
			ownerBit := 5 + len(in.Events)*12 + 1 + 9 + 35
			writeMSBUintBits(body, ownerBit, 64, s.selectedCore.Join.Identity.CharacterKey)
		}
		req := NewSelectedAccountRequest(join.ServiceToken, row.Kind, body, 0)
		if err := s.guardianActivityInput(ctx, req); err != nil {
			t.Fatalf("frame%d: %v", row.Frame, err)
		}
	}
	state := a.game.Snapshot().State
	if state["phase"] != "dock_combat" || state["encounterInterrupted"] != true {
		t.Fatalf("death cleanup completed encounter: %+v", state)
	}
	if s.restorationSent["guardian-effect/ship-ready"] || !a.gameplayCompletedAt.IsZero() {
		t.Fatal("death cleanup published departure or committed mission completion")
	}
	stats := state["stats"].(map[string]any)
	if stats["kills"] != float64(1) || stats["deaths"] != float64(1) {
		t.Fatalf("owned combat reports were lost: %+v", stats)
	}
}
