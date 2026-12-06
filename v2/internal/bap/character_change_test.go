package bap

import (
	"bytes"
	"context"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

func TestChangeCharacterInvalidatesOwnedCachesWithoutDeletingInventory(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "state.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	created, err := store.CreateCharacter(ctx, db.CreateCharacterInput{Class: "warlock", Race: "awoken", Gender: "feminine"})
	if err != nil {
		t.Fatal(err)
	}
	c := created.Character
	if err := store.SelectCharacter(ctx, c.ID); err != nil {
		t.Fatal(err)
	}
	before, err := store.ItemsForCharacter(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	s := &Session{id: "change-test", role: "main", server: &Server{Store: store}, outbound: make(chan outboundBatch, 1)}
	s.pendingDirectorStatus20, s.pendingDirector0068 = true, true
	s.pendingDirectorStatus20Context, s.pendingDirector0068Context = 40, 41
	if _, err := s.resourceActivity.selectActivity(towerActivity); err != nil {
		t.Fatal(err)
	}
	generation := s.resourceActivity.Generation
	if err := s.handleGenerated(ctx, Plaintext{ID: MsgGeneratedRequest, Context: 46, Payload: []byte{1, 0xf9, 0}}); err != nil {
		t.Fatal(err)
	}
	if s.pendingDirectorStatus20 || s.pendingDirector0068 || s.pendingDirectorStatus20Context != 0 || s.pendingDirector0068Context != 0 {
		t.Fatal("previous character left a pending Director reply")
	}
	if s.resourceActivity.Generation != generation || !s.resourceActivity.CharacterDeselected ||
		s.resourceActivity.Selection != (DirectorSelection{}) || s.resourceActivity.Prepared || s.resourceActivity.AdmissionToken != 0 {
		t.Fatal("character deselection reset its lease generation or retained admission")
	}
	if activity, _ := s.currentResourceActivity(); activity.ActivityIndex != -1 || activity.Unknown02 != -1 {
		t.Fatal("deselected character retained an activity projection")
	}
	batch := <-s.outbound
	if len(batch.messages) != 4 {
		t.Fatal("missing invalidation/completion")
	}
	var last uint32
	for n, msg := range batch.messages[:3] {
		list, err := ParseResourceListPayload(msg.payload)
		if err != nil {
			t.Fatal(err)
		}
		p := list.Parents[0]
		if p.Type != uint32(n*2) || p.Children[0].Key != mustHexKey(t, c.RuntimeKeyHex) || len(p.Children[0].Body) != 0 {
			t.Fatal("wrong selected cache invalidation")
		}
		account := p.Children[len(p.Children)-1]
		want := make([]byte, 9)
		want[0] = 0x40
		if n == 2 {
			want = make([]byte, 12)
			want[0] = 0x10
			if len(p.Children) != len(before)+2 {
				t.Fatalf("invalidated %d resources for %d items", len(p.Children), len(before))
			}
			for _, ch := range p.Children[1 : len(p.Children)-1] {
				if ch.Token != runtimeItemChildToken || len(ch.Body) != 0 {
					t.Fatal("projection resurrected a tombstone")
				}
			}
		}
		if !bytes.Equal(account.Body, want) {
			t.Fatalf("selection clear differs from hardware: %x", account.Body)
		}
		last = p.Sequence
	}
	if !bytes.Equal(batch.messages[3].payload, NewGeneratedStatus(GeneratedTokenChangeCharacter, last<<4).Marshal()) {
		t.Fatal("incorrect completion fence")
	}
	after, err := store.ItemsForCharacter(ctx, c.ID)
	if err != nil || len(after) != len(before) {
		t.Fatal("changing character deleted owned inventory", err)
	}
	if err := s.selectCharacterByRuntimeKey(ctx, 0x200000000000dead); err == nil {
		t.Fatal("stale selector silently selected a different character")
	}
	if _, err := s.resourceActivity.selectActivity(towerActivity); err != nil ||
		s.resourceActivity.Generation != generation+1 || s.resourceActivity.CharacterDeselected {
		t.Fatal("new Director selection reused its departed generation", err)
	}
}
