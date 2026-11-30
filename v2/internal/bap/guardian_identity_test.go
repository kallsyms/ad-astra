package bap

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

func TestAuthenticatedAccountSnapshotAdvancesResourceSequence(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "sequence.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	account, err := store.ResolveRPCNAccount(ctx, "test-issuer", "test-user", "test")
	if err != nil {
		t.Fatal(err)
	}
	scoped, err := store.WithAccount(ctx, account.ID)
	if err != nil {
		t.Fatal(err)
	}
	key, _ := parseHexUint64(account.ParentKeyHex)
	s := &Session{server: &Server{Store: scoped}, nextResourceSequence: 0x37}
	for _, p := range []ResourceParent{{Type: 4, Key: key, Sequence: 0x3f}, {Type: 4, Key: 0x4000000000000001, Sequence: 0x100}, {Type: 3, Key: key, Sequence: 0x100}} {
		payload, err := (ResourceList{Parents: []ResourceParent{p}}).MarshalPayload()
		if err != nil {
			t.Fatal(err)
		}
		s.observeOutboundResourcePayload(ctx, payload)
	}
	if s.nextResourceSequence != 0x40 {
		t.Fatalf("next account sequence = %x", s.nextResourceSequence)
	}
}
