package bap

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

// Overlapping main sessions for one account (for example a reconnect before
// the old stream retires) may lack a cached compact page. Such a cache miss
// must fall through to the session that has the page instead of keeping the
// live-compact locks held for the next candidate.
func TestPublicCompactPageSkipsSameAccountCacheMisses(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	root, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "peers.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	account, err := root.ResolveShadNetAccount(ctx, "rpcn", "remote", "Remote")
	if err != nil {
		t.Fatal(err)
	}
	view, err := root.WithAccount(ctx, account.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := view.CreateCharacter(ctx, db.CreateCharacterInput{Class: "titan"}); err != nil {
		t.Fatal(err)
	}
	key, err := parseHexUint64(account.ParentKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	page, err := (ResourceList{Parents: []ResourceParent{{Type: ResourceParentCompactActivity, Key: key, Flags: 1, Sequence: 3,
		Children: []ResourceChild{{Token: BAP7BTokenCompactActivity, Key: 33, Body: []byte{0}}}}}}).MarshalPayload()
	if err != nil {
		t.Fatal(err)
	}
	gate := make([]byte, 9)
	gate[0] = byte(ResourceParentCompactActivity)
	for i := range 8 {
		registry := NewRegistry()
		caller := &Session{id: "caller", role: "main", server: &Server{Store: root, Registry: registry, SharedTower: true}, outbound: make(chan outboundBatch, 1)}
		registry.register(caller)
		for stale := range 4 {
			registry.register(&Session{id: fmt.Sprintf("stale-%d", stale), role: "main", server: &Server{Store: view, Registry: registry, SharedTower: true}})
		}
		current := &Session{id: "current", role: "main", server: &Server{Store: view, Registry: registry, SharedTower: true}}
		if err := current.observePublicResources(page); err != nil {
			t.Fatal(err)
		}
		registry.register(current)
		for shift := range 8 {
			gate[1+shift] = byte(key >> (56 - 8*shift))
		}
		done := make(chan error, 1)
		go func() {
			handled, err := caller.sendPublicPeerResources(ctx, Plaintext{Payload: gate})
			if err == nil && !handled {
				err = fmt.Errorf("cached page was not served")
			}
			done <- err
		}()
		select {
		case batch := <-caller.outbound:
			batch.done <- nil
		case <-time.After(2 * time.Second):
			t.Fatalf("attempt %d: subscription stalled behind a same-account cache miss", i)
		}
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
}
