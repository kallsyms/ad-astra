package bap

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type startupRetryStore struct {
	game.Store
	failDispatch   bool
	dispatched     atomic.Bool
	openingCommits int
}

func (s *startupRetryStore) CommitGameState(ctx context.Context, id string, revision uint64, state, event []byte, processed ...string) error {
	var input game.Event
	if err := json.Unmarshal(event, &input); err != nil {
		return err
	}
	if input.ID == "opening-ready" && s.failDispatch {
		s.failDispatch = false
		return errors.New("injected opening dispatch failure")
	}
	if err := s.Store.CommitGameState(ctx, id, revision, state, event, processed...); err != nil {
		return err
	}
	if input.ID == "opening-ready" {
		s.openingCommits++
		s.dispatched.Store(true)
	}
	return nil
}

func TestStoryStartupRetriesObservedDemandOnOrdinaryTraffic(t *testing.T) {
	t.Parallel()
	for _, failure := range []string{"projection", "dispatch", "outbox"} {
		t.Run(failure, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			main := newPeerPublicationSession(t, NewRegistry(), nil, "startup-retry-"+failure)
			_, _ = main.resourceActivity.selectActivity(darkWithinActivity)
			store := &startupRetryStore{Store: main.server.Store, failDispatch: failure == "dispatch"}
			runtime, err := game.Open(ctx, "startup-retry-"+failure, "owner", "dark-within", game.DarkWithinScript, store)
			if err != nil {
				t.Fatal(err)
			}
			a := &activityInstance{kind: "dark-within", id: "startup-retry-" + failure, game: runtime}
			main.activity = a
			s, join := admitGeneratedMissionForTest(t, main, "primary", darkWithinActivity)
			if err := s.attachGeneratedMission(a.kind); err != nil {
				t.Fatal(err)
			}
			if _, err := s.publishSelectedAccountCore(join); err != nil {
				t.Fatal(err)
			}
			s.towerBubble.current = &bubbleReference{Index: s.selectedCore.Definition.InitialInsertion}
			conn := &storyPartialWriteConn{}
			s.conn, s.cryptoReady = conn, true
			s.crypto = newSessionCryptoFromPlaintext(sessionPlaintext())
			s.outbound = make(chan outboundBatch, 8)
			var mu sync.Mutex
			var written []outboundBatch
			writerDone := make(chan struct{})
			go func() {
				defer close(writerDone)
				failed := false
				for {
					select {
					case <-ctx.Done():
						return
					case batch := <-s.outbound:
						conn.fail = !failed && (failure == "projection" || failure == "outbox" && store.dispatched.Load())
						err := s.writeMessages(batch.messages)
						if conn.fail {
							failed = true
						}
						if err == nil {
							mu.Lock()
							written = append(written, batch)
							mu.Unlock()
						}
						if batch.done != nil {
							batch.done <- err
						}
					}
				}
			}()
			t.Cleanup(func() { cancel(); <-writerDone })
			ordinary := SelectedAccountRequest{Kind: SARefreshInspirations, ServiceToken: join.ServiceToken, Body: []byte{0x80, 0, 0, 0}}
			if err := s.handleGeneratedStory(ctx, ordinary); err != nil {
				t.Fatal(err)
			}
			mu.Lock()
			before := len(written)
			mu.Unlock()
			if before != 0 || s.selectedCore.Story.Started || runtime.Snapshot().Seen["opening-ready"] {
				t.Fatal("ordinary traffic started a never-ready mission")
			}
			feedback := startupPlayerRequest(t, join, s.selectedCore.Definition.InitialInsertion>>3, 1, true, true)
			if err := s.handleGeneratedStory(ctx, feedback); err == nil {
				t.Fatal("startup failure was not exercised")
			}
			if s.selectedCore.Story.Started {
				t.Fatal("failed startup was latched complete")
			}
			if failure == "projection" && s.selectedCore.Story.Ready {
				t.Fatal("projection failure did not precede Ready latch")
			}
			if failure == "outbox" && (!runtime.Snapshot().Seen["opening-ready"] || len(runtime.Snapshot().Pending) == 0) {
				t.Fatal("outbox failure did not retain successful dispatch")
			}
			if err := s.handleGeneratedStory(ctx, ordinary); err != nil {
				t.Fatal(err)
			}
			if !s.selectedCore.Story.Started || !runtime.Snapshot().Seen["opening-ready"] || len(runtime.Snapshot().Pending) != 0 || store.openingCommits != 1 {
				t.Fatal("ordinary traffic did not finish startup exactly once")
			}
			mu.Lock()
			completed := append([]outboundBatch(nil), written...)
			mu.Unlock()
			playing := 0
			for _, batch := range completed {
				for _, row := range feedbackBatchRows(t, batch) {
					if row.RowKind != SASensorAuthUpdate {
						continue
					}
					parsed, err := parseSensorInitializationRecords(row.Body)
					if err != nil {
						t.Fatal(err)
					}
					for _, record := range parsed.Records {
						if record.Key != (StorySensorKey{0x4786c0e0, 16, 3}) {
							continue
						}
						life, err := readActivityLifetimeRecord(record.initialSensorRecord)
						if err != nil {
							t.Fatal(err)
						}
						if life.Phase == ActivityLifetimePlaying {
							playing++
						}
					}
				}
			}
			if playing != 1 {
				t.Fatalf("successful Playing publications = %d, want 1", playing)
			}
			if err := s.handleGeneratedStory(ctx, ordinary); err != nil {
				t.Fatal(err)
			}
			mu.Lock()
			after := len(written)
			mu.Unlock()
			if after != len(completed) || store.openingCommits != 1 {
				t.Fatal("ordinary retry duplicated startup output or dispatch")
			}
		})
	}
}
