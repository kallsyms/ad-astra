package bap

import (
	"context"
	"encoding/binary"
	"errors"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

func TestRecipientCancellationReleasesForeignPublisher(t *testing.T) {
	lifetime, cancel := context.WithCancel(t.Context())
	defer cancel()
	s := &Session{lifetime: lifetime, outbound: make(chan outboundBatch, 1)}
	s.outbound <- outboundBatch{}
	result := make(chan error, 1)
	go func() {
		result <- s.enqueue(t.Context(), outboundMessage{frameKind: FrameKindClear, msgID: MsgKeepaliveStatus})
	}()
	deadline := time.Now().Add(time.Second)
	for s.outboundMu.TryLock() {
		s.outboundMu.Unlock()
		if time.Now().After(deadline) {
			t.Fatal("publisher never reached full queue")
		}
		time.Sleep(time.Millisecond)
	}
	cancel()
	select {
	case err := <-result:
		if !errors.Is(err, net.ErrClosed) {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("foreign publisher ignored recipient cancellation")
	}
	s.outboundMu.Lock()
	close(s.outbound)
	s.outboundMu.Unlock()
}

func TestRecipientCancellationReleasesReceiptWaiter(t *testing.T) {
	lifetime, cancel := context.WithCancel(t.Context())
	defer cancel()
	s := &Session{lifetime: lifetime, outbound: make(chan outboundBatch, 1)}
	result := make(chan error, 1)
	go func() {
		result <- s.enqueueBatchAndWait(t.Context(), []outboundMessage{{frameKind: FrameKindClear, msgID: MsgKeepaliveStatus}})
	}()
	<-s.outbound // Writer accepted the batch but never acknowledges it.
	cancel()
	select {
	case err := <-result:
		if !errors.Is(err, net.ErrClosed) {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("receipt wait survived recipient")
	}
}

func TestLoginRejectsOversizedHeaderWithoutWaitingForBody(t *testing.T) {
	server, client := net.Pipe()
	defer server.Close()
	defer client.Close()
	result := make(chan error, 1)
	go func() {
		_, _, err := (&Server{Store: &db.Store{}}).authenticateConnection(t.Context(), server)
		result <- err
	}()
	var header [6]byte
	header[0], header[1] = 1, FrameKindClear
	binary.BigEndian.PutUint32(header[2:], defaultMaxBody)
	if _, err := client.Write(header[:]); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-result:
		if err == nil {
			t.Fatal("oversized login accepted")
		}
	case <-time.After(time.Second):
		t.Fatal("waiting for oversized body")
	}
}

func TestTraceRetirementClosesHandleAndKeepsOtherConnections(t *testing.T) {
	tracer, err := NewFrameTracer(filepath.Join(t.TempDir(), "trace.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	defer tracer.Close()
	old := tracer.RecordConnection("old", "server")
	live := tracer.RecordConnection("live", "server")
	file := tracer.connFiles[old]
	if err := tracer.RetireConnection(old); err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write([]byte("closed")); !errors.Is(err, os.ErrClosed) {
		t.Fatal("retired trace still open", err)
	}
	if len(tracer.connFiles) != 1 || tracer.connFiles[live] == nil {
		t.Fatal("retirement closed unrelated trace")
	}
	tracer.RecordFrame(live, "server_to_client", int(FrameKindClear), MsgKeepaliveStatus, 0, nil)
	if err := tracer.Close(); err != nil {
		t.Fatal(err)
	}
	if tracer.RecordConnection("late", "server") != -1 {
		t.Fatal("closed tracer reopened a connection")
	}
}
