package bap

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"
	"testing/synctest"
	"time"
)

func TestActivityEntryWaitsForPublishedSplitBinding(t *testing.T) {
	t.Parallel()
	for _, tokenFirst := range []bool{false, true} {
		name := "kind_first"
		if tokenFirst {
			name = "token_first"
		}
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
				defer cancel()
				main := newPeerPublicationSession(t, NewRegistry(), nil, name)
				_, _ = main.resourceActivity.selectActivity(guardianActivity)
				a := &activityInstance{kind: "guardian-intro", id: name}
				main.activity = a
				s, req := admitGeneratedMissionForTest(t, main, "entry", guardianActivity)
				if err := s.attachGeneratedMission(a.kind); err != nil {
					t.Fatal(err)
				}
				s.conn = &storyPartialWriteConn{}
				s.cryptoReady, s.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
				initial, err := s.publishSelectedAccountCore(req)
				if err != nil {
					t.Fatal(err)
				}
				if err := s.writeMessages(selectedAccountResponseBatch(initial)); err != nil {
					t.Fatal(err)
				}
				s.outbound = make(chan outboundBatch, 8)
				core := s.selectedCore
				defer func() { s.mu.Lock(); core.Publication.stopScheduling(); s.mu.Unlock() }()
				sendField := func(field int, value uint64) {
					var body SchemaBitWriter
					body.WriteBit(true)
					writeWorldDelta(&body, worldAuthority{Identity: map[int]uint64{field: value}})
					input := NewSelectedAccountRequest(req.ServiceToken, SAClientAuthoritativeDataUpdate, body.Bytes(), 0)
					if _, err := s.handleSelectedAccountCore(ctx, input); err != nil {
						t.Fatal(err)
					}
				}
				first, second := 0, 3
				if tokenFirst {
					first, second = second, first
				}
				values := map[int]uint64{0: 3, 3: core.Join.ServiceToken}
				sendField(first, values[first])
				if _, err := s.queuePreparedSelectedAccountPublication(ctx, core, nil); err != nil {
					t.Fatal(err)
				}
				firstBatch := nextStoryBatch(t, ctx, s)
				// A newer observed tuple cannot change the already-enqueued receipt.
				sendField(second, values[second])
				s.conn = &storyPartialWriteConn{fail: true}
				if err := finishStoryBatch(s, firstBatch); !errors.Is(err, io.ErrClosedPipe) {
					t.Fatal(err)
				}
				if core.entryBinding != (activityEntryBinding{}) || core.PlayerEntry != nil && core.PlayerEntry.eligible {
					t.Fatal("failed first field gained published eligibility")
				}
				s.conn = &storyPartialWriteConn{}
				if _, err := s.queuePreparedSelectedAccountPublication(ctx, core, nil); err != nil {
					t.Fatal(err)
				}
				retry := nextStoryBatch(t, ctx, s)
				if err := finishStoryBatch(s, retry); err != nil {
					t.Fatal(err)
				}
				if core.PlayerEntry != nil && core.PlayerEntry.eligible {
					t.Fatal("first receipt borrowed newer observed field")
				}
				if _, err := s.queuePreparedSelectedAccountPublication(ctx, core, nil); err != nil {
					t.Fatal(err)
				}
				secondBatch := nextStoryBatch(t, ctx, s)
				if err := finishStoryBatch(s, secondBatch); err != nil {
					t.Fatal(err)
				}
				if core.PlayerEntry == nil || !core.PlayerEntry.eligible {
					t.Fatal("split published tuple did not release entry")
				}
				if _, err := s.queuePreparedSelectedAccountPublication(ctx, core, nil); err != nil {
					t.Fatal(err)
				}
				eventBatch := nextStoryBatch(t, ctx, s)
				rows := feedbackBatchRows(t, eventBatch)
				if len(rows) != 1 || rows[0].RowKind != SAIncident {
					t.Fatal("entry is not a singleton event")
				}
				event, err := DecodeStoryIncident(rows[0].Body)
				if err != nil {
					t.Fatal(err)
				}
				payload, err := DecodeActivityPlayerIncident(event.Payload)
				if err != nil {
					t.Fatal(err)
				}
				if payload.Player.CharacterKey != core.Join.Identity.CharacterKey || payload.ActivityHash != guardianActivity.ActivityHash || payload.Header.Subject.Key != core.MissionSeed {
					t.Fatal("entry lost live admitted identity")
				}
				s.conn = &storyPartialWriteConn{fail: true}
				if err := finishStoryBatch(s, eventBatch); !errors.Is(err, io.ErrClosedPipe) {
					t.Fatal(err)
				}
				if core.PlayerEntry.published {
					t.Fatal("failed entry committed")
				}
				s.conn = &storyPartialWriteConn{}
				if _, err := s.queuePreparedSelectedAccountPublication(ctx, core, nil); err != nil {
					t.Fatal(err)
				}
				retry = nextStoryBatch(t, ctx, s)
				retryRows := feedbackBatchRows(t, retry)
				if len(retryRows) != 1 || !bytes.Equal(retryRows[0].Body, rows[0].Body) {
					t.Fatal("entry retry changed frozen body/serial")
				}
				if err := finishStoryBatch(s, retry); err != nil {
					t.Fatal(err)
				}
				if !core.PlayerEntry.published || core.Publication.entry {
					t.Fatal("entry receipt did not finish occurrence")
				}
			})
		})
	}
}

func TestImmediateActivityEntryRequiresSuccessfulBindingWrites(t *testing.T) {
	t.Parallel()
	for _, sample := range []struct {
		name      string
		selection DirectorSelection
	}{{"tower", towerActivity}, {"strike", devilsLairActivity}} {
		t.Run(sample.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
				defer cancel()
				main := newPeerPublicationSession(t, NewRegistry(), nil, sample.name)
				_, _ = main.resourceActivity.selectActivity(sample.selection)
				if sample.selection == devilsLairActivity {
					main.activity = &activityInstance{kind: "devils-lair", id: sample.name}
				}
				s, req := admitGeneratedMissionForTest(t, main, "entry", sample.selection)
				if sample.selection == devilsLairActivity {
					if err := s.attachGeneratedMission("devils-lair"); err != nil {
						t.Fatal(err)
					}
				}
				s.conn = &storyPartialWriteConn{}
				s.cryptoReady, s.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
				initial, err := s.publishSelectedAccountCore(req)
				if err != nil {
					t.Fatal(err)
				}
				if err := s.writeMessages(selectedAccountResponseBatch(initial)); err != nil {
					t.Fatal(err)
				}
				s.outbound = make(chan outboundBatch, 8)
				core := s.selectedCore
				defer func() { s.mu.Lock(); core.Publication.stopScheduling(); s.mu.Unlock() }()
				sendField := func(field int, value uint64, fail, cancelWait bool) {
					var body SchemaBitWriter
					body.WriteBit(true)
					writeWorldDelta(&body, worldAuthority{Identity: map[int]uint64{field: value}})
					input := NewSelectedAccountRequest(req.ServiceToken, SAClientAuthoritativeDataUpdate, body.Bytes(), 0)
					requestCtx, cancelRequest := ctx, func() {}
					if cancelWait {
						requestCtx, cancelRequest = context.WithCancel(ctx)
					}
					defer cancelRequest()
					done := make(chan error, 1)
					go func() { _, err := s.handleSelectedAccountCore(requestCtx, input); done <- err }()
					batch := nextStoryBatch(t, ctx, s)
					if cancelWait {
						cancelRequest()
						select {
						case err := <-done:
							if !errors.Is(err, context.Canceled) {
								t.Fatal("waiter did not cancel", err)
							}
						case <-ctx.Done():
							t.Fatal(ctx.Err())
						}
					}
					s.conn = &storyPartialWriteConn{fail: fail}
					writeErr := finishStoryBatch(s, batch)
					if fail != errors.Is(writeErr, io.ErrClosedPipe) {
						t.Fatal("unexpected writer outcome", writeErr)
					}
					if cancelWait {
						return
					}
					select {
					case err := <-done:
						if fail != errors.Is(err, io.ErrClosedPipe) {
							t.Fatal("unexpected handler outcome", err)
						}
					case <-ctx.Done():
						t.Fatal(ctx.Err())
					}
				}
				sendField(0, 3, true, false)
				sendField(3, core.Join.ServiceToken, false, false)
				if core.PlayerEntry == nil || core.PlayerEntry.eligible || core.entryBinding.authorityKind != 0 {
					t.Fatal("successful token publication borrowed the failed kind field")
				}
				sendField(0, 3, false, true)
				if !core.PlayerEntry.eligible {
					t.Fatal("two successful immediate binding fields did not release entry")
				}
				if _, err := s.queuePreparedSelectedAccountPublication(ctx, core, nil); err != nil {
					t.Fatal(err)
				}
				batch := nextStoryBatch(t, ctx, s)
				rows := feedbackBatchRows(t, batch)
				if len(rows) != 1 || rows[0].RowKind != SAIncident {
					t.Fatal("entry did not use the shared singleton publication")
				}
				if err := finishStoryBatch(s, batch); err != nil {
					t.Fatal(err)
				}
				if !core.PlayerEntry.published {
					t.Fatal("entry whole-write receipt was lost")
				}
			})
		})
	}
}
