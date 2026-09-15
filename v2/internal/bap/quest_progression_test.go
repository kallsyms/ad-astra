package bap

import (
	"bytes"
	"context"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

func TestBuildQuestProgressionCharacterStateBundleRewritesSequence(t *testing.T) {
	payload, list, err := BuildQuestProgressionCharacterStateBundle(QuestProgressionInitial975BTo98B4, 0x23)
	if err != nil {
		t.Fatal(err)
	}
	if len(payload) != 87 {
		t.Fatalf("p0 payload len = %d, want 87", len(payload))
	}
	if list.ParentCount() != 1 || list.ChildCount() != 1 {
		t.Fatalf("p0 resource counts = parents %d children %d, want 1/1", list.ParentCount(), list.ChildCount())
	}
	parent := list.Parents[0]
	if parent.Type != 0 || parent.Key != defaultAccountParentKey || parent.Sequence != 0x23 {
		t.Fatalf("p0 parent = %+v", parent)
	}
	child := parent.Children[0]
	if child.Token != BAP7BTokenCharacterState || child.Key != selectedCharacterResourceKey || len(child.Body) != 46 {
		t.Fatalf("p0 child = token 0x%x key 0x%x len %d", child.Token, child.Key, len(child.Body))
	}
}

func TestBuildQuestProgressionBundleRewritesSequence(t *testing.T) {
	payload, list, err := BuildQuestProgressionBundle(QuestProgressionInitial975BTo98B4, 0x107)
	if err != nil {
		t.Fatal(err)
	}
	if len(payload) != 5630 {
		t.Fatalf("payload len = %d, want 5630", len(payload))
	}
	if list.ParentCount() != 1 || list.ChildCount() != 7 {
		t.Fatalf("resource counts = parents %d children %d, want 1/7", list.ParentCount(), list.ChildCount())
	}
	parent := list.Parents[0]
	if parent.Type != 4 || parent.Key != defaultAccountParentKey || parent.Sequence != 0x107 {
		t.Fatalf("parent = %+v", parent)
	}
	want := []struct {
		token uint32
		key   uint64
		len   int
	}{
		{BAP7BTokenRuntimeItem, 0x60000019d4579597, 0},
		{BAP7BTokenRuntimeItem, 0x60000019d45798ec, 0},
		{BAP7BTokenRuntimeItem, 0x60000019d42416a9, 15},
		{BAP7BTokenRuntimeItem, 0x60000019d5b18090, 155},
		{BAP7BTokenRuntimeItem, 0x60000019d5b1808f, 155},
		{BAP7BTokenAccountContainer, defaultAccountParentKey, 324},
		{BAP7BTokenSelectedActivity, 0x200000000ef35ec8, 4844},
	}
	for i, wantChild := range want {
		child := parent.Children[i]
		if child.Token != wantChild.token || child.Key != wantChild.key || len(child.Body) != wantChild.len {
			t.Fatalf("child %d = token 0x%x key 0x%x len %d, want token 0x%x key 0x%x len %d",
				i, child.Token, child.Key, len(child.Body), wantChild.token, wantChild.key, wantChild.len)
		}
	}
	if got := readMSBUintBits(parent.Children[4].Body, itemKindBitOffset, itemKindBitWidth); got != 0x98b4 {
		t.Fatalf("new quest item kind = 0x%04x, want 0x98b4", got)
	}
}

func TestZavalaQuestNormalTurnIn(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "state.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	s := &Session{server: &Server{Store: store}, outbound: make(chan outboundBatch, 1), generatedTokenCounts: make(map[uint16]int)}
	request := Plaintext{ID: MsgGeneratedRequest, Context: 99, Payload: questProgressionZavalaRestorationRequestPayload}
	// A fresh Titan has not earned this turn-in. No quest resources may be sent.
	if err := s.handleGenerated(ctx, request); err != nil {
		t.Fatal(err)
	}
	if batch := <-s.outbound; len(batch.messages) != 1 || batch.messages[0].msgID != MsgGeneratedResponse {
		t.Fatal("unearned turn-in sent resources")
	}
	if err := s.handleGenerated(ctx, Plaintext{ID: MsgGeneratedRequest, Context: 85, Payload: questProgressionInitial975BTo98B4RequestPayload}); err != nil {
		t.Fatal(err)
	}
	<-s.outbound
	if err := s.handleGenerated(ctx, request); err != nil {
		t.Fatal(err)
	}
	batch := <-s.outbound
	if len(batch.messages) != 1 || !bytes.Equal(batch.messages[0].payload, NewGeneratedStatus(GeneratedTokenQuestProgression, 1).Marshal()) {
		t.Fatal("unverified legacy quest sequence must not advance")
	}
}
