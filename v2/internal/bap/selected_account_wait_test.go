package bap

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"
)

// A queued response whose writer never acknowledges it must not hold the
// caller once the connection lifetime ends; only a context deadline did.
func TestSelectedAccountWaitReturnsWhenConnectionCloses(t *testing.T) {
	t.Parallel()
	lifetime, closeConnection := context.WithCancel(context.Background())
	s := &Session{lifetime: lifetime, outbound: make(chan outboundBatch, 1)}
	done := make(chan error, 1)
	go func() {
		done <- s.enqueueSelectedAccountResponsesAndWait(context.Background(), []SelectedAccountResponse{{RowKind: SAReplicateMembership}}, false)
	}()
	select {
	case <-s.outbound: // queued; no writer will acknowledge it
	case <-time.After(2 * time.Second):
		t.Fatal("response was not queued")
	}
	closeConnection()
	select {
	case err := <-done:
		if !errors.Is(err, net.ErrClosed) {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("waiter outlived its connection")
	}
}
