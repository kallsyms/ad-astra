package worldhost

import (
	"context"
	"testing"

	"github.com/kallsyms/ad-astra/internal/worldwire"
)

func TestOwnerRetireGuardsNilAndReleasesLockBeforeCancel(t *testing.T) {
	// Zero-value and detached owners must not panic.
	var nilOwner *Owner
	nilOwner.Retire()
	(&Owner{}).Retire()
	ctx, cancel := context.WithCancel(context.Background())
	detached := &Owner{Context: ctx, cancel: cancel}
	detached.Retire()
	if ctx.Err() == nil {
		t.Fatal("detached owner context was not canceled")
	}

	dir := NewDirectory(worldwire.SockAddr{IP: [4]byte{127, 0, 0, 1}, PortLE: 3074})
	owner, err := dir.NewOwner()
	if err != nil {
		t.Fatal(err)
	}
	id := owner.Identity.Record.SecurityID
	prefix := [4]byte(id[:4])

	callbackDone := make(chan struct{})
	context.AfterFunc(owner.Context, func() {
		// Acquiring dir.mu.RLock() inside the cancellation callback would
		// deadlock if Retire() still held dir.mu.Lock() across o.cancel().
		if dir.Lookup(id) != nil {
			t.Error("retired owner still visible in Lookup during cancel callback")
		}
		if dir.LookupProbe(prefix) != nil {
			t.Error("retired owner still visible in LookupProbe during cancel callback")
		}
		close(callbackDone)
	})

	owner.Retire()
	<-callbackDone
	// Second Retire must be idempotent.
	owner.Retire()
}

func TestNewOwnerAvoidsProbePrefixCollision(t *testing.T) {
	endpoint := worldwire.SockAddr{IP: [4]byte{127, 0, 0, 1}, PortLE: 3074}
	dir := NewDirectory(endpoint)

	first, err := dir.NewOwner()
	if err != nil {
		t.Fatal(err)
	}
	defer first.Retire()
	collidingPrefix := [4]byte(first.Identity.Record.SecurityID[:4])

	attempts := 0
	dir.newIdentity = func(ep worldwire.SockAddr) (*Identity, error) {
		attempts++
		id, err := NewIdentity(ep)
		if err != nil {
			return nil, err
		}
		if attempts <= 2 {
			copy(id.Record.SecurityID[:4], collidingPrefix[:])
		} else {
			id.Record.SecurityID[0] = collidingPrefix[0] ^ 0xff
		}
		return id, nil
	}

	second, err := dir.NewOwner()
	if err != nil {
		t.Fatalf("NewOwner failed to retry past collision: %v", err)
	}
	defer second.Retire()
	if attempts != 3 {
		t.Fatalf("attempts = %d, want 3", attempts)
	}
	if dir.LookupProbe(collidingPrefix) != first {
		t.Fatal("first owner probe lookup became ambiguous")
	}
	if dir.LookupProbe([4]byte(second.Identity.Record.SecurityID[:4])) != second {
		t.Fatal("second owner probe lookup failed")
	}

	// Exhausting all attempts on permanent collisions returns an error.
	dir.newIdentity = func(ep worldwire.SockAddr) (*Identity, error) {
		id, err := NewIdentity(ep)
		if err != nil {
			return nil, err
		}
		copy(id.Record.SecurityID[:4], collidingPrefix[:])
		return id, nil
	}
	if _, err := dir.NewOwner(); err == nil {
		t.Fatal("expected error when probe prefix always collides")
	}
}
