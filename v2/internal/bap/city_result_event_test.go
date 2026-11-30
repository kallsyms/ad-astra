package bap

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"
	"time"
)

func TestCityResultReplacementRetainsOccurrence(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, "city-result-replacement")
	_, _ = main.resourceActivity.selectActivity(cityArrivalActivity)
	a := &activityInstance{kind: "city-arrival", id: "city-result-replacement"}
	main.activity = a
	old, req := admitGeneratedMissionForTest(t, main, "old", cityArrivalActivity)
	if err := old.attachGeneratedMission(a.kind); err != nil {
		t.Fatal(err)
	}
	initial, err := old.publishSelectedAccountCore(req)
	if err != nil {
		t.Fatal(err)
	}
	old.conn = &storyPartialWriteConn{}
	old.cryptoReady, old.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
	if err := old.writeMessages(selectedAccountResponseBatch(initial)); err != nil {
		t.Fatal(err)
	}
	core := old.selectedCore
	citySecondScenePrior(t, core)
	// The earlier Goal3 application is already delivered; this operation owns
	// only the subsequent actual idle report and result companion.
	core.Load.GoalPhase = 3
	core.Membership.Load = core.Load.Marshal()
	old.outbound = make(chan outboundBatch, 8)
	if _, err := old.handleSelectedAccountCore(ctx, startupLoadRequest(req, 0, core.Load.Goal)); err != nil {
		t.Fatal(err)
	}
	if _, err := old.queuePreparedSelectedAccountPublication(ctx, core, nil); err != nil {
		t.Fatal(err)
	}
	batch := nextStoryBatch(t, ctx, old)
	var frozen []byte
	for _, row := range feedbackBatchRows(t, batch) {
		if row.RowKind == SAIncident {
			frozen = bytes.Clone(row.Body)
		}
	}
	if frozen == nil {
		t.Fatal("result event missing")
	}
	old.conn = &storyPartialWriteConn{fail: true}
	if err := finishStoryBatch(old, batch); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	old.closed.Store(true)
	old.mu.Lock()
	core.Publication.stopScheduling()
	old.mu.Unlock()
	next, nextReq := admitGeneratedMissionForTest(t, main, "replacement", cityArrivalActivity, core.Join.Identity.ConnectionIdentity+1)
	core = next.selectedCore
	if core.Load.GoalPhase != 3 || !core.Publication.loadPending() {
		t.Fatal("failed result lost load recovery floor")
	}
	next.outbound = make(chan outboundBatch, 8)
	next.conn = &storyPartialWriteConn{}
	next.cryptoReady, next.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
	baseline, err := next.publishSelectedAccountCore(nextReq)
	if err != nil {
		t.Fatal(err)
	}
	if err := next.writeMessages(selectedAccountResponseBatch(baseline)); err != nil {
		t.Fatal(err)
	}
	if _, err := next.queuePreparedSelectedAccountPublication(ctx, core, nil); err != nil {
		t.Fatal(err)
	}
	batch = nextStoryBatch(t, ctx, next)
	seen := false
	for _, row := range feedbackBatchRows(t, batch) {
		if row.RowKind == SAIncident {
			seen = true
			if !bytes.Equal(row.Body, frozen) {
				t.Fatal("replacement rewrote occurrence identity/serial")
			}
		}
	}
	if !seen {
		t.Fatal("replacement dropped result event")
	}
	if err := finishStoryBatch(next, batch); err != nil {
		t.Fatal(err)
	}
	if core.Publication.loadPending() || !core.ActivityEvents.written["city/arrival-result"] || len(core.ActivityEvents.pending) != 0 {
		t.Fatal("replacement result did not commit with its load")
	}
	next.mu.Lock()
	core.Publication.stopScheduling()
	next.mu.Unlock()
}
