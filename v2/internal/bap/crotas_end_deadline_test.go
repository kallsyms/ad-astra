package bap

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The private raid opens only the primary service. A real plate activated the
// defense in X, but waiting for Warmind's role4 stalled its first deadline.
func TestCrotasDefensePublishesWithOnlyPrimaryStream(t *testing.T) {
	t.Parallel()
	for _, failure := range []string{"none", "dispatch", "publication", "retired"} {
		t.Run(failure, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				main := newPeerPublicationSession(t, NewRegistry(), nil, "deadline-"+failure)
				store := &raidDeadlineFailureStore{Store: main.server.Store}
				g, err := game.OpenDefinition(ctx, "raid", "owner", game.CrotasEndDefinition(false), store)
				if err != nil {
					t.Fatal(err)
				}
				for _, kind := range []string{"activity.created", "activity.ready", "raid.entrance.activated", "raid.entrance.descended", "raid.abyss.entered"} {
					if err := g.Dispatch(ctx, game.Event{ID: kind, Type: kind}); err != nil {
						t.Fatal(err)
					}
				}
				if err := g.Dispatch(ctx, game.Event{ID: "plate", Type: "raid.abyss.plate", Data: map[string]any{"atUnixMilli": time.Now().UnixMilli()}}); err != nil {
					t.Fatal(err)
				}
				// Earlier publications have already reached the client in this scenario.
				if err := g.Drain(ctx, func(game.Command) error { return nil }); err != nil {
					t.Fatal(err)
				}
				a := &activityInstance{kind: "crotas-end", game: g}
				s := &Session{selectedCore: &selectedAccountCore{Catalog: "crotas-end"}, selectedCoreOwned: true,
					activity: a, restorationSocket: 1, outbound: make(chan outboundBatch, 1),
					conn: &missionLevelWriteConn{}, crypto: newSessionCryptoFromPlaintext(sessionPlaintext()), cryptoReady: true}
				a.sockets[0] = s
				var delivered []SelectedAccountResponse
				var deliveryMu sync.Mutex
				responses := func() []SelectedAccountResponse {
					deliveryMu.Lock()
					defer deliveryMu.Unlock()
					return slices.Clone(delivered)
				}
				publicationFailed := false
				go func() {
					for {
						select {
						case <-ctx.Done():
							return
						case batch := <-s.outbound:
							if !publicationFailed && (failure == "publication" || failure == "retired") {
								publicationFailed = true
								batch.done <- errors.New("injected publication failure")
								continue
							}
							err := s.writeMessages(batch.messages)
							for _, message := range batch.messages {
								row, parseErr := ParseSelectedAccountResponse(message.payload)
								if parseErr != nil {
									err = parseErr
									break
								}
								deliveryMu.Lock()
								delivered = append(delivered, row)
								deliveryMu.Unlock()
							}
							batch.done <- err
						}
					}
				}()
				store.failDispatch = failure == "dispatch"
				a.mu.Lock()
				a.scheduleCrotasEndDeadline(ctx)
				a.mu.Unlock()
				time.Sleep(20 * time.Second)
				synctest.Wait()
				if failure == "retired" {
					a.mu.Lock()
					a.retired = true
					a.cancelMissionDeadline()
					a.mu.Unlock()
					time.Sleep(time.Minute)
					synctest.Wait()
					if len(responses()) != 0 || g.Snapshot().State["abyssFinale"].(map[string]any)["stage"] != float64(1) {
						t.Fatal("retired activity delivered or advanced its failed deadline")
					}
					return
				}
				if failure != "none" {
					if len(responses()) != 0 {
						t.Fatal("failure injection did not stop delivery")
					}
					time.Sleep(time.Second)
					synctest.Wait()
				}
				if store.elapsedCommits.Load() != 1 {
					t.Fatalf("deadline committed %d times", store.elapsedCommits.Load())
				}
				if len(responses()) != 1 {
					t.Fatalf("single-stream defense published %d responses", len(responses()))
				}
				stream, _, _, _ := admissionStreamForTest(t, responses()[0].Body)
				if len(stream.Records) != 1 || stream.Records[0].Key != (StorySensorKey{0xf72adf7f, 4, 57}) {
					t.Fatal("deadline did not raise the next authored bridge segment")
				}
				s.closed.Store(true)
				time.Sleep(20 * time.Second)
				synctest.Wait()
				if g.Snapshot().State["abyssFinale"].(map[string]any)["stage"] != float64(1) || len(responses()) != 1 {
					t.Fatal("defense advanced after its primary stream closed")
				}
			})
		})
	}
}

// Inject only the elapsed event, leaving opening and durable outbox commits real.
type raidDeadlineFailureStore struct {
	game.Store
	failDispatch   bool
	elapsedCommits atomic.Int32
}

func (s *raidDeadlineFailureStore) CommitGameState(ctx context.Context, id string, revision uint64, state, event []byte, processed ...string) error {
	var input game.Event
	if err := json.Unmarshal(event, &input); err != nil {
		return err
	}
	elapsed := input.Type == "raid.abyss.elapsed"
	if elapsed && s.failDispatch {
		s.failDispatch = false
		return errors.New("injected deadline commit failure")
	}
	if err := s.Store.CommitGameState(ctx, id, revision, state, event, processed...); err != nil {
		return err
	}
	if elapsed {
		s.elapsedCommits.Add(1)
	}
	return nil
}
