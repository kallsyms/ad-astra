package bap

import (
	"context"
	"io"
	"testing"
	"time"
)

func TestRoomEpochFanoutSurvivesInitiatorCancellation(t *testing.T) {
	t.Parallel()
	for _, failFirst := range []bool{false, true} {
		t.Run(map[bool]string{false: "cancel", true: "cancel-and-recipient-failure"}[failFirst], func(t *testing.T) {
			room, host, guest := sharedCrossingRoom(t)
			host.conn, guest.conn = nil, nil // Receipts below emulate the transport directly.
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			native := map[*Session]byte{host: 0, guest: 0}
			var failed *Session
			advance := func(cancelFirst bool) {
				t.Helper()
				done := make(chan error, 1)
				go func() { done <- room.advanceEpoch(ctx) }()
				received := 0
				for {
					var peer *Session
					var batch outboundBatch
					select {
					case batch = <-host.outbound:
						peer = host
					case batch = <-guest.outbound:
						peer = guest
					case err := <-done:
						if err != nil {
							t.Fatal(err)
						}
						want := 2
						if failed != nil && !cancelFirst {
							want = 1
						}
						if received != want {
							t.Fatalf("epoch delivered to %d peers, want %d", received, want)
						}
						return
					case <-time.After(5 * time.Second):
						t.Fatal("epoch fanout stopped after source cancellation")
					}
					row, err := ParseSelectedAccountResponse(batch.messages[0].payload)
					if err != nil || row.RowKind != 0x2a || len(row.Body) != 2 {
						t.Fatal("invalid barrier", err)
					}
					if received == 0 && cancelFirst {
						cancel()
					}
					received++
					// A write receipt, not enqueue/observation, owns the server's epoch.
					if peer.towerBubble.epoch != native[peer] {
						t.Fatal("epoch committed before write receipt")
					}
					if failFirst && cancelFirst && received == 1 {
						failed = peer
						batch.done <- io.ErrClosedPipe
						continue
					}
					if row.Body[0] != native[peer]+1 {
						t.Fatalf("survivor epoch skipped %d -> %d", native[peer], row.Body[0])
					}
					native[peer] = row.Body[0]
					batch.done <- nil
				}
			}
			advance(true)
			if failed != nil {
				if _, active := room.streams[failed]; active {
					t.Fatal("ambiguous recipient remained admitted")
				}
				if failed.towerBubble.epoch != native[failed] {
					t.Fatal("failed receipt committed epoch")
				}
			}
			// The original context remains canceled. Surviving peers must still
			// receive the following room epoch exactly once, including after promotion.
			advance(false)
			for peer := range room.streams {
				if peer.towerBubble.epoch != native[peer] || native[peer] != 2 {
					t.Fatal("survivor state diverged from acknowledged epochs")
				}
			}
		})
	}
}
