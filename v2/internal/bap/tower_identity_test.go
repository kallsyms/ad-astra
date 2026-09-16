package bap

import (
	"bytes"
	"context"
	"testing"
	"time"
)

func TestTowerIdentityUpdateTracksNonceAndRejectsOtherPlayers(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	fixture, ok, err := LoadSelectedAccountBurstFixture(SAFixtureTowerSoloSetup)
	if !ok || err != nil {
		t.Fatal(ok, err)
	}
	req, err := ParseSelectedAccountRequest(fixture.CapturedRequestPayload)
	if err != nil {
		t.Fatal(err)
	}
	_, data, _ := selectedAccountSchemaBody(req)
	identity := append([]byte(nil), data[12:52]...)
	peer := &Session{outbound: make(chan outboundBatch, 1)}
	peer.sharedTowerMain = peer
	peer.noteSelectedAccountSetup(fixture.CapturedRequestPayload, fixture.CapturedRequestPayload)
	reserved := uint32(1)
	a := &towerInstance{streams: map[*Session]int{peer: 0}, members: map[*Session]bool{peer: true}}
	a.state.Counters[1] = &reserved
	a.state.Slots[0].Identity = append([]byte(nil), identity...)
	a.state.Slots[0].Authority = &worldAuthority{Identity: map[int]uint64{6: 0x80000002}}
	identity[39] ^= 1
	done := make(chan error, 1)
	go func() { done <- peer.updateTowerIdentity(ctx, a, identity) }()
	select {
	case err := <-done:
		t.Fatalf("identity update returned without publication: %v", err)
	case batch := <-peer.outbound:
		row, err := ParseSelectedAccountResponse(batch.messages[0].payload)
		if err != nil {
			t.Fatal(err)
		}
		m, ok := decodeTowerMembership(row.Body)
		if !ok || !bytes.Equal(m.Slots[0].Identity, identity) || m.Slots[0].Authority != nil {
			t.Fatal("missing isolated identity delta")
		}
		batch.done <- nil
	case <-ctx.Done():
		t.Fatal("missing identity publication")
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if a.state.Slots[0].Authority.Identity[6] != 0x80000002 {
		t.Fatal("lost authoritative state")
	}
	if err := peer.updateTowerIdentity(ctx, a, identity); err != nil || len(peer.outbound) != 0 {
		t.Fatal("duplicate identity publication", err)
	}
	forged := append([]byte(nil), identity...)
	forged[24] ^= 1
	if err := peer.updateTowerIdentity(ctx, a, forged); err == nil {
		t.Fatal("accepted another character")
	}
	// A delayed old-stream update cannot overwrite a replacement connection.
	replacement := &Session{}
	delete(a.streams, peer)
	a.streams[replacement] = 0
	identity[39] ^= 2
	if err := peer.updateTowerIdentity(ctx, a, identity); err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(a.state.Slots[0].Identity, identity) {
		t.Fatal("old stream changed replacement nonce")
	}
	// Once the reservation is released, late packets are harmless as well.
	delete(a.streams, replacement)
	reserved = 0
	if err := peer.updateTowerIdentity(ctx, a, identity); err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(a.state.Slots[0].Identity, identity) {
		t.Fatal("late packet resurrected a reservation")
	}
}
