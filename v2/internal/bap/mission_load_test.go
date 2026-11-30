package bap

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestCrotasExitLoadSurvivesPartialWriteWithoutRepeatedTravel(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, "raid-exit-load")
	_, _ = main.resourceActivity.selectActivity(crotasEndActivity)
	a := &activityInstance{kind: "crotas-end", id: "raid-exit-load"}
	main.activity = a
	s, request := admitGeneratedMissionForTest(t, main, "primary", crotasEndActivity)
	if err := s.attachGeneratedMission(a.kind); err != nil {
		t.Fatal(err)
	}
	if _, err := s.publishSelectedAccountCore(request); err != nil {
		t.Fatal(err)
	}
	s.towerBubble.current = &bubbleReference{Index: 0, Hash: 0xc22b3fee}
	s.conn, s.cryptoReady, s.crypto = &storyPartialWriteConn{fail: true}, true, newSessionCryptoFromPlaintext(sessionPlaintext())
	s.outbound = make(chan outboundBatch, 1)
	command := game.Command{ID: "real-exit-contact", Type: "encounter.activate", Objective: "bridge-travel"}
	done := make(chan error, 1)
	go func() { done <- a.projectCrotasEnd(ctx, command) }()
	failed := nextStoryBatch(t, ctx, s)
	first := feedbackBatchRows(t, failed)
	if len(first) != 2 || first[0].RowKind != SAGlobalActivityState || first[1].RowKind != SAReplicateMembership {
		t.Fatal("phase exit did not publish a complete requested-load pair")
	}
	membership, ok := decodeTowerMembership(first[1].Body)
	if !ok {
		t.Fatal("invalid membership publication")
	}
	load, err := ParseMembershipLoadState(membership.Load)
	if err != nil || load.GoalPhase != 2 || load.Goal.Index != 32 || load.Goal.Hash != EmptyDefinitionHash {
		t.Fatalf("exit did not request the Lens slice: %+v %v", load, err)
	}
	if err := finishStoryBatch(s, failed); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := waitStartupDelivery(t, ctx, done); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if !s.selectedCore.MissionPublishing || len(a.storyPending) != 1 || s.towerBubble.current.Index != 0 {
		t.Fatal("failed load lost its retry or fabricated client arrival")
	}
	s.conn = &storyPartialWriteConn{}
	go func() { done <- a.projectCrotasEnd(ctx, command) }()
	retried := nextStoryBatch(t, ctx, s)
	rows := feedbackBatchRows(t, retried)
	if len(rows) != len(first) {
		t.Fatal("retry changed the load transaction")
	}
	for index := range first {
		if !bytes.Equal(first[index].Body, rows[index].Body) || first[index].Context != rows[index].Context {
			t.Fatal("partial-write retry regenerated load bytes or framing")
		}
	}
	if err := finishStoryBatch(s, retried); err != nil {
		t.Fatal(err)
	}
	if err := waitStartupDelivery(t, ctx, done); err != nil {
		t.Fatal(err)
	}
	if err := a.projectCrotasEnd(ctx, command); err != nil {
		t.Fatal(err)
	}
	if len(s.outbound) != 0 || len(a.storyPending) != 0 || s.selectedCore.MissionPublishing {
		t.Fatal("completed travel repeated or retained publication ownership")
	}
}
