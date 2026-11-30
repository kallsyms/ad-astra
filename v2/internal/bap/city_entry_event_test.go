package bap

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"
	"time"
)

func TestCityEntryRequiresMemberReceiptAndRetriesFrozenEvent(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, "city-entry")
	_, _ = main.resourceActivity.selectActivity(cityArrivalActivity)
	a := &activityInstance{kind: "city-arrival", id: "city-entry"}
	main.activity = a
	s, req := admitGeneratedMissionForTest(t, main, "old", cityArrivalActivity)
	if err := s.attachGeneratedMission(a.kind); err != nil {
		t.Fatal(err)
	}
	initial, err := s.publishSelectedAccountCore(req)
	if err != nil {
		t.Fatal(err)
	}
	s.conn = &storyPartialWriteConn{}
	s.cryptoReady, s.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
	if err := s.writeMessages(selectedAccountResponseBatch(initial)); err != nil {
		t.Fatal(err)
	}
	s.outbound = make(chan outboundBatch, 8)
	core := s.selectedCore
	// Real C15 profile data binds this private host's service identity. Its
	// sparse update is queued independently of the later entry publication.
	authority := worldAuthority{Identity: map[int]uint64{0: 3, 3: core.Join.ServiceToken, 5: core.Join.Identity.ConnectionIdentity}}
	var body SchemaBitWriter
	body.WriteBit(true)
	writeWorldDelta(&body, authority)
	input := NewSelectedAccountRequest(req.ServiceToken, SAClientAuthoritativeDataUpdate, body.Bytes(), 0)
	if _, err := s.handleSelectedAccountCore(ctx, input); err != nil {
		t.Fatal(err)
	}
	if _, err := s.queuePreparedSelectedAccountPublication(ctx, core, nil); err != nil {
		t.Fatal(err)
	}
	member := nextStoryBatch(t, ctx, s)
	if core.PlayerEntry == nil || core.PlayerEntry.eligible || core.ActivityEvents.initialized {
		t.Fatal("entry was eligible before member receipt")
	}
	s.conn = &storyPartialWriteConn{fail: true}
	if err := finishStoryBatch(s, member); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if core.PlayerEntry.eligible {
		t.Fatal("failed membership released entry")
	}
	s.closed.Store(true)
	s.mu.Lock()
	core.Publication.stopScheduling()
	s.mu.Unlock()
	replacement, nextReq := admitGeneratedMissionForTest(t, main, "replacement", cityArrivalActivity)
	core = replacement.selectedCore
	replacement.outbound = make(chan outboundBatch, 8)
	replacement.conn = &storyPartialWriteConn{}
	replacement.cryptoReady, replacement.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
	baseline, err := replacement.publishSelectedAccountCore(nextReq)
	if err != nil {
		t.Fatal(err)
	}
	if err := replacement.writeMessages(selectedAccountResponseBatch(baseline)); err != nil {
		t.Fatal(err)
	}
	if core.PlayerEntry.eligible {
		t.Fatal("incomplete replacement C03 profile released old entry")
	}
	// The new manager must establish its own service binding. Its successful
	// membership receipt releases the retained logical entry occurrence.
	authority.Identity[3] = core.Join.ServiceToken
	authority.Identity[5] = core.Join.Identity.ConnectionIdentity
	body = SchemaBitWriter{}
	body.WriteBit(true)
	writeWorldDelta(&body, authority)
	input = NewSelectedAccountRequest(nextReq.ServiceToken, SAClientAuthoritativeDataUpdate, body.Bytes(), 0)
	if _, err := replacement.handleSelectedAccountCore(ctx, input); err != nil {
		t.Fatal(err)
	}
	if _, err := replacement.queuePreparedSelectedAccountPublication(ctx, core, nil); err != nil {
		t.Fatal(err)
	}
	member = nextStoryBatch(t, ctx, replacement)
	if err := finishStoryBatch(replacement, member); err != nil {
		t.Fatal(err)
	}
	if !core.PlayerEntry.eligible {
		t.Fatal("fresh member receipt lost entry")
	}
	done := make(chan error, 1)
	go func() { done <- replacement.resumeStartupAfterLoad(ctx, core) }()
	event := nextStoryBatch(t, ctx, replacement)
	rows := feedbackBatchRows(t, event)
	if len(rows) != 1 || rows[0].RowKind != SAIncident {
		t.Fatal("entry not a separate event stage")
	}
	frozen := bytes.Clone(rows[0].Body)
	replacement.conn = &storyPartialWriteConn{fail: true}
	if err := finishStoryBatch(replacement, event); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := waitStartupDelivery(t, ctx, done); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if core.PlayerEntry.published {
		t.Fatal("failed event committed")
	}
	// A second replacement occurs after membership succeeded but the event
	// failed. Eligibility belongs to the manager and must be established again.
	replacement.closed.Store(true)
	replacement.mu.Lock()
	core.Publication.stopScheduling()
	replacement.mu.Unlock()
	replacement, nextReq = admitGeneratedMissionForTest(t, main, "after-event-failure", cityArrivalActivity)
	core = replacement.selectedCore
	replacement.outbound = make(chan outboundBatch, 8)
	replacement.conn = &storyPartialWriteConn{}
	replacement.cryptoReady, replacement.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
	baseline, err = replacement.publishSelectedAccountCore(nextReq)
	if err != nil {
		t.Fatal(err)
	}
	if err := replacement.writeMessages(selectedAccountResponseBatch(baseline)); err != nil {
		t.Fatal(err)
	}
	if core.PlayerEntry.eligible {
		t.Fatal("replacement inherited old manager entry eligibility")
	}
	if err := replacement.resumePendingMissionPublications(ctx); err != nil {
		t.Fatal(err)
	}
	if len(replacement.outbound) != 0 {
		t.Fatal("pending event overtook replacement profile binding")
	}
	authority.Identity[3] = core.Join.ServiceToken
	authority.Identity[5] = core.Join.Identity.ConnectionIdentity
	body = SchemaBitWriter{}
	body.WriteBit(true)
	writeWorldDelta(&body, authority)
	input = NewSelectedAccountRequest(nextReq.ServiceToken, SAClientAuthoritativeDataUpdate, body.Bytes(), 0)
	if _, err := replacement.handleSelectedAccountCore(ctx, input); err != nil {
		t.Fatal(err)
	}
	if _, err := replacement.queuePreparedSelectedAccountPublication(ctx, core, nil); err != nil {
		t.Fatal(err)
	}
	if err := finishStoryBatch(replacement, nextStoryBatch(t, ctx, replacement)); err != nil {
		t.Fatal(err)
	}
	replacement.conn = &storyPartialWriteConn{}
	refresh := NewSelectedAccountRequest(nextReq.ServiceToken, SARefreshInspirations, []byte{0x80, 0, 0, 0}, 0)
	go func() { done <- replacement.handleSelectedAccount(ctx, Plaintext{Payload: refresh.Marshal()}) }()
	event = nextStoryBatch(t, ctx, replacement)
	rows = feedbackBatchRows(t, event)
	if len(rows) != 1 || !bytes.Equal(rows[0].Body, frozen) {
		t.Fatal("retry changed frozen event")
	}
	if err := finishStoryBatch(replacement, event); err != nil {
		t.Fatal(err)
	}
	if err := waitStartupDelivery(t, ctx, done); err != nil {
		t.Fatal(err)
	}
	if !core.PlayerEntry.published {
		t.Fatal("entry receipt did not commit")
	}
	if err := replacement.resumeStartupAfterLoad(ctx, core); err != nil {
		t.Fatal(err)
	}
	if len(replacement.outbound) != 0 {
		t.Fatal("entry duplicated after receipt")
	}
	replacement.mu.Lock()
	core.Publication.stopScheduling()
	replacement.mu.Unlock()
}
