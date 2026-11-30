package bap

import (
	"context"
	"encoding/binary"
	"testing"
	"time"
)

func TestTowerRecoveryClaimsOnlyUnownedAllocatedSlots(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	host := &Session{outbound: make(chan outboundBatch, 1)}
	host.sharedTowerMain = host
	host.towerBubble.epoch = 4
	a := &towerInstance{world: host, streams: map[*Session]int{host: 1}, members: map[*Session]bool{host: true}, recovery: &towerRecovery{query: 7, waiting: map[*Session]bool{host: true}}}
	setBit(a.allocated[:], 0, 1)
	setBit(a.allocated[:], 1, 1)
	report := make([]byte, entityMaskBytes+4)
	binary.BigEndian.PutUint32(report, 7^0x80000000)
	setBit(report[4:], 0, 1)
	done := make(chan error, 1)
	go func() { _, err := host.handleTowerRecovery(ctx, a, 0x1f, report); done <- err }()
	select {
	case batch := <-host.outbound:
		row, err := ParseSelectedAccountResponse(batch.messages[0].payload)
		if err != nil {
			t.Fatal(err)
		}
		if row.RowKind != 0x17 || len(row.Body) != 1538 || row.Body[0] != 5 || row.Body[1537] != 0xa0 {
			t.Fatalf("invalid claim header/tail")
		}
		for bit := 0; bit < entityMaskBytes*8; bit++ {
			if (bitAt(row.Body[1:1537], bit) != 0) != (bit == 1) {
				t.Fatalf("unexpected claim at bit %d", bit)
			}
		}
		batch.done <- nil
	case <-ctx.Done():
		t.Fatal("claim not published")
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if a.recovery != nil {
		t.Fatal("completed recovery retained")
	}
	// Recovery transfers unused-slot return rights only for its actual claim.
	returned := a.entityOwners[host]
	if bitAt(returned[:], 1) != 1 || bitAt(returned[:], 0) != 0 {
		t.Fatal("recovery did not transfer exactly the claimed allocation")
	}
	if handled, err := host.updateSharedTower(ctx, a, NewSelectedAccountRequest(host.serviceToken, SAFreeEntityIndices, returned[:], 0)); !handled || err != nil {
		t.Fatal("recovered unused slots could not be returned", handled, err)
	}
	if bitAt(a.allocated[:], 1) != 0 || bitAt(a.allocated[:], 0) != 1 {
		t.Fatal("return freed retained native ownership")
	}
	// A delayed duplicate must not issue another claim or advance the epoch.
	if handled, err := host.handleTowerRecovery(ctx, a, 0x1f, report); !handled || err != nil {
		t.Fatal(handled, err)
	}
	if len(host.outbound) != 0 || host.towerBubble.epoch != 5 {
		t.Fatal("duplicate authority report changed state")
	}
}

func TestTowerRecoveryWaitsForAllSurvivors(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	host := &Session{outbound: make(chan outboundBatch, 1)}
	host.sharedTowerMain = host
	peer := &Session{outbound: make(chan outboundBatch, 1)}
	peer.sharedTowerMain = peer
	a := &towerInstance{world: host, streams: map[*Session]int{host: 1, peer: 2}, members: map[*Session]bool{host: true, peer: true}, recovery: &towerRecovery{query: 9, waiting: map[*Session]bool{host: true, peer: true}}}
	for _, bit := range []int{0, 1, 2} {
		setBit(a.allocated[:], bit, 1)
	}
	report := func(bit int) []byte {
		b := make([]byte, entityMaskBytes+4)
		binary.BigEndian.PutUint32(b, 0x80000009)
		setBit(b[4:], bit, 1)
		return b
	}
	if _, err := host.handleTowerRecovery(ctx, a, 0x1f, report(0)); err != nil {
		t.Fatal(err)
	}
	if len(host.outbound) != 0 || a.recovery == nil {
		t.Fatal("claimed before all surviving owners reported")
	}
	// A duplicate cannot replace the first survivor's accepted ownership report.
	if _, err := host.handleTowerRecovery(ctx, a, 0x1f, report(2)); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { _, err := peer.handleTowerRecovery(ctx, a, 0x1f, report(1)); done <- err }()
	select {
	case batch := <-peer.outbound:
		row, err := ParseSelectedAccountResponse(batch.messages[0].payload)
		if err != nil || row.RowKind != 0x2a || len(row.Body) != 2 || row.Body[0] != 1 {
			t.Fatalf("missing survivor epoch-only barrier: %+v %v", row, err)
		}
		batch.done <- nil
	case <-ctx.Done():
		t.Fatal("survivor epoch barrier not published")
	}

	select {
	case batch := <-host.outbound:
		row, err := ParseSelectedAccountResponse(batch.messages[0].payload)
		if err != nil {
			t.Fatal(err)
		}
		if row.RowKind != 0x17 {
			t.Fatal("expected claim")
		}
		for bit := 0; bit < entityMaskBytes*8; bit++ {
			if (bitAt(row.Body[1:1537], bit) != 0) != (bit == 2) {
				t.Fatalf("claimed surviving ownership at bit%d", bit)
			}
		}
		batch.done <- nil
	case <-ctx.Done():
		t.Fatal("claim not published after all reports")
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
