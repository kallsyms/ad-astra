//go:build offlineaudit

package bap

import (
	"bytes"
	"context"
	"encoding/binary"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The preceding preparation supplies the service identity and proves flag=false.
// Declared selection and existing catalog policy supply the remaining tuple.
// Actual readiness is followed by a declared legitimate mission-completion
// event. Combat, awards, clocks and the other resource fields are not restored
// from the comparison target. The target is opened only after generation.
func TestOfflineActivityCompletionFromPreparedResource(t *testing.T) {
	cases := []struct {
		name, kind, source  string
		selection           DirectorSelection
		prep, ready, target int
		wholeChild          bool
	}{
		{"guardian-hardware", "guardian-intro", guardianSource, guardianActivity, 520, 529, 3369, false},
		{"restoration", "restoration", restorationFixtureSource, restorationActivity, 1943, 1969, 5341, false},
		{"dark", "dark-within", restorationFixtureSource, darkWithinActivity, 44778, 44804, 51408, false},
		{"warmind", "warmind", restorationFixtureSource, warmindActivity, 54904, 54927, 60772, false},
	}
	if path := os.Getenv("D1_GUARDIAN_P_CAPTURE"); path != "" {
		cases = append(cases, struct {
			name, kind, source  string
			selection           DirectorSelection
			prep, ready, target int
			wholeChild          bool
		}{"guardian-P", "guardian-intro", path, guardianActivity, 88, 94, 4137, true})
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
			defer cancel()
			prior := loadFixtureBAPFrameForTest(t, test.source, MsgResourceList, test.prep)
			priorBody := activityFieldChildForAudit(t, prior.Payload)
			fields, err := scanSelectedSchemaState(newBubbleReader(priorBody), SchemaSelectedCharacter, -1, 0, true)
			if err != nil || !fields[6].Present || fields[6].Children[5].Value != 0 {
				t.Fatal("preceding preparation is not incomplete", err)
			}
			var token [8]byte
			binary.BigEndian.PutUint64(token[:], fields[6].Children[4].Value)
			ready := loadFixtureBAPFrameForTest(t, test.source, MsgGeneratedRequest, test.ready)
			main := newPeerPublicationSession(t, NewRegistry(), nil, test.name)
			_, _ = main.resourceActivity.selectActivity(test.selection)
			main.activityServiceEntropy = bytes.NewReader(token[:])
			account, character, err := main.accountProjectionState(ctx)
			if err != nil {
				t.Fatal(err)
			}
			a := &activityInstance{id: test.name, owner: account.ID + "/" + character.ID, kind: test.kind, startedAt: time.Now().Add(-time.Minute)}
			a.game, err = game.OpenDefinition(ctx, a.id, a.owner, game.Definition{Activity: a.kind, Source: `(function(ctx){ctx.on("activity.created",function(){ctx.state.postgameControllerPhase="complete";});})`}, main.server.Store)
			if err != nil {
				t.Fatal(err)
			}
			if err := a.game.Dispatch(ctx, game.Event{ID: "created", Type: "activity.created"}); err != nil {
				t.Fatal(err)
			}
			main.activity = a
			primary, _ := admitGeneratedMissionForTest(t, main, "primary", test.selection)
			if err := primary.attachGeneratedMission(a.kind); err != nil {
				t.Fatal(err)
			}
			prepareMissionResourcesForTest(t, main, primary, a.kind)
			publishInitialMissionLevelForTest(t, main, account, character)
			for _, slot := range []int{3, 5} {
				if err := main.server.Store.InitializeRewardProgression(ctx, character.ID, db.RewardProgression{EntryCount: 37, Slot: slot}); err != nil {
					t.Fatal(err)
				}
			}
			var mu sync.Mutex
			var published []outboundMessage
			var workers sync.WaitGroup
			for _, session := range []*Session{main, primary} {
				session.outbound = make(chan outboundBatch, 16)
				session.conn = &storyPartialWriteConn{}
				session.cryptoReady = true
				session.crypto = newSessionCryptoFromPlaintext(sessionPlaintext())
				workers.Add(1)
				go func(s *Session) {
					defer workers.Done()
					for {
						select {
						case batch := <-s.outbound:
							err := s.writeMessages(batch.messages)
							if err == nil && s == main {
								mu.Lock()
								published = append(published, batch.messages...)
								mu.Unlock()
							}
							if batch.done != nil {
								batch.done <- err
							}
						case <-ctx.Done():
							return
						}
					}
				}(session)
			}
			defer func() { cancel(); workers.Wait(); primary.stopSensorIdle() }()
			if err := main.handleGenerated(ctx, Plaintext{Payload: ready.Payload, Context: ready.Context}); err != nil {
				t.Fatal(err)
			}
			main.mu.Lock()
			premature := main.resourceActivity.Activity.Activated
			main.mu.Unlock()
			if premature {
				t.Fatal("actual captured readiness consumed completion edge")
			}
			if err := a.completeMission(ctx); err != nil {
				t.Fatal(err)
			}
			mu.Lock()
			messages := append([]outboundMessage(nil), published...)
			mu.Unlock()
			var got []byte
			for _, message := range messages {
				if message.activityCompletion != nil {
					if body := activityFieldChildForAudit(t, message.payload); body != nil {
						got = body
					}
				}
			}
			if got == nil {
				t.Fatal("completion did not write an activity tuple")
			}
			// This is the first access to the comparison target.
			target := loadFixtureBAPFrameForTest(t, test.source, MsgResourceList, test.target)
			want := activityFieldChildForAudit(t, target.Payload)
			if test.wholeChild {
				if !bytes.Equal(got, want) {
					t.Fatalf("whole selected status differs: got%x want%x", got, want)
				}
			} else {
				gotSpans, err := selectedFieldSpans(got)
				if err != nil {
					t.Fatal(err)
				}
				wantSpans, err := selectedFieldSpans(want)
				if err != nil {
					t.Fatal(err)
				}
				var g, w SchemaBitWriter
				copySchemaBits(&g, got, gotSpans[6].Start+1, gotSpans[6].End)
				copySchemaBits(&w, want, wantSpans[6].Start+1, wantSpans[6].End)
				if !bytes.Equal(g.Bytes(), w.Bytes()) || gotSpans[6].End-gotSpans[6].Start != 162 || wantSpans[6].End-wantSpans[6].Start != 162 {
					t.Fatal("complete161-bit activity tuple differs")
				}
			}
			t.Logf("prior%d ready%d declared completion -> target%d:161-bit field exact; whole child=%v", test.prep, test.ready, test.target, test.wholeChild)
		})
	}
}

func activityFieldChildForAudit(t *testing.T, payload []byte) []byte {
	t.Helper()
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		t.Fatal(err)
	}
	for _, parent := range list.Parents {
		for _, child := range parent.Children {
			if child.Token != BAP7BTokenSelectedActivity {
				continue
			}
			spans, err := selectedFieldSpans(child.Body)
			if err != nil {
				t.Fatal(err)
			}
			if spans[6].Present {
				return child.Body
			}
		}
	}
	return nil
}
