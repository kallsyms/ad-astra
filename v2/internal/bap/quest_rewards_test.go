package bap

import (
	"bytes"
	"context"
	"encoding/hex"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestQuestVendorRequestCaptureAndBounds(t *testing.T) {
	for _, tc := range []struct {
		hex  string
		want QuestVendorRequest
	}{{"038889802380007fffffff00", QuestVendorRequest{9, 35, 0, -1}}, {"038896800180008000004400", QuestVendorRequest{22, 1, 0, 68}}} {
		p, _ := hex.DecodeString(tc.hex)
		got, ok := ParseQuestVendorRequest(p)
		if !ok || got != tc.want {
			t.Fatalf("%x: %+v %v", p, got, ok)
		}
		for n := 0; n < len(p); n++ {
			if _, ok := ParseQuestVendorRequest(p[:n]); ok {
				t.Fatal("accepted truncation")
			}
		}
		p[len(p)-1] = 1
		if _, ok := ParseQuestVendorRequest(p); ok {
			t.Fatal("accepted trailing bits")
		}
	}
}

func TestNativeQuestRewardPublishesStateThenAcknowledges(t *testing.T) {
	ctx := context.Background()
	store, e := db.Open(ctx, filepath.Join(t.TempDir(), "quest.sqlite"), "tower-solo-gold")
	if e != nil {
		t.Fatal(e)
	}
	defer store.Close()
	a, c, _ := store.SelectedAccount(ctx)
	key := "60000019f10098b2"
	d, _ := investment.APIItemByRawKind(39090)
	if _, e = store.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: a.ID, CharacterID: c.ID, RuntimeKeyHex: key, RawBAPKind: 39090, PublicHash: int64(d.Hash), Bucket: "quest", Container: "inventory"}); e != nil {
		t.Fatal(e)
	}
	server := &Server{Store: store}
	session := &Session{id: "quest-test", role: "main", server: server, outbound: make(chan outboundBatch, 2)}
	// Eris / Dark Below final turn-in / first action / native Murmur sale16.
	payload, _ := hex.DecodeString("03889e800780008000001000")
	for i := 0; i < 2; i++ {
		if e = session.handleQuestVendorReward(ctx, Plaintext{Payload: payload, Context: 17}); e != nil {
			t.Fatal(e)
		}
		batch := <-session.outbound
		if len(batch.messages) != 2 || batch.messages[0].msgID != MsgResourceList {
			t.Fatalf("batch %+v", batch)
		}
		if !bytes.Equal(batch.messages[1].payload, NewGeneratedStatus(GeneratedTokenQuestProgression, 0).Marshal()) {
			t.Fatal("missing success")
		}
		if (batch.messages[0].bountyClaimKey != 0) != (i == 0) {
			t.Fatal("duplicate/missing tombstone")
		}
		projected, e := ProjectPersistedQuestProgress(ctx, store, c.ID, batch.messages[0].payload)
		if e != nil {
			t.Fatal(e)
		}
		twice, e := ProjectPersistedQuestProgress(ctx, store, c.ID, projected)
		if e != nil || !bytes.Equal(projected, twice) {
			t.Fatal("unstable replay filter", e)
		}
	}
	claims, e := store.ListQuestRewardClaims(ctx, c.ID)
	if e != nil || len(claims) != 1 || len(claims[0].GrantedItems) != 1 {
		t.Fatal(claims, e)
	}
	item, e := store.ItemByRuntimeKey(ctx, claims[0].GrantedItems[0])
	if e != nil || item.PublicHash != 2609120348 || item.PowerLevel != 14 {
		t.Fatal(item, e)
	}
}
