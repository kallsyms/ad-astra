package bap

import (
	"bytes"
	"context"
	"testing"
	"time"
)

func TestMothyardsDestinationScenesAreIsolated(t *testing.T) {
	for role, size := range map[int]int{1: 4054, 2: 4310, 3: 32489} {
		setup := loadSelectedAccountBurstFixtureForTest(t, mothyardsSourceSetup(role))
		s := &Session{activity: &activityInstance{}, restorationSocket: role}
		s.noteSelectedAccountSetup(setup.CapturedRequestPayload, setup.CapturedRequestPayload)
		s.restorationWire().global = []byte{1}
		scene, err := s.mothyardsScene()
		if err != nil {
			t.Fatal(err)
		}
		if role != 1 && len(scene) != size || scene[1]&0x80 != 0 {
			t.Fatalf("role %d scene length %d, want %d", role, len(scene), size)
		}
	}
}

func TestMothyardsLiveMasksAndPurge(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	s := &Session{server: &Server{}, outbound: make(chan outboundBatch, 4), activity: &activityInstance{}, restorationSocket: 2, restorationSent: map[string]bool{"mothyards-secondary-prepare": true}}
	s.mothyardsHandoff.current = &worldReference{bubbleReference: bubbleReference{Ordinal: 56, Index: 56, Hash: 0x2ea8fb98, Kind: 1}}
	s.mothyardsHandoff.requested = &worldReference{bubbleReference: bubbleReference{Ordinal: 48, Index: 48, Hash: 0xa9276ae3, Kind: 1}}
	b := s.restorationWire()
	b.epoch = 40
	b.sensorOwner = 12345
	b.sensorSequence = 900
	b.sensorOwners[7] = bubbleSensorOwner{enabled: true, owner: 12345, generation: 8}
	send := func(kind SelectedAccountKind, data []byte, responds bool) []SelectedAccountResponse {
		t.Helper()
		req := SelectedAccountRequest{Kind: kind, Body: append([]byte{0, 0, 0, 0}, data[:len(data)-4]...)}
		copy(req.Trailer[:], data[len(data)-4:])
		done := make(chan error, 1)
		go func() { _, err := s.handleMothyardsHandoff(ctx, req, 1, 1); done <- err }()
		var rows []SelectedAccountResponse
		if responds {
			select {
			case batch := <-s.outbound:
				for _, m := range batch.messages {
					r, err := ParseSelectedAccountResponse(m.payload)
					if err != nil {
						t.Fatal(err)
					}
					rows = append(rows, r)
				}
				batch.done <- nil
			case <-ctx.Done():
				t.Fatal("missing authority response")
			}
		}
		select {
		case err := <-done:
			if err != nil {
				t.Fatal(err)
			}
		case <-ctx.Done():
			t.Fatal("handler did not finish")
		}
		return rows
	}
	release := make([]byte, entityMaskBytes+1)
	release[1] = 0x12
	release[1510] = 0x80
	send(0x20, release, false)
	abandon := make([]byte, entityMaskBytes+2)
	abandon[1] = 0x40
	abandon[100] = 0xff
	rows := send(0x19, abandon, true)
	if len(rows) != 3 || rows[0].RowKind != 5 || rows[1].RowKind != 0xb || rows[2].RowKind != 0x17 {
		t.Fatal("withdrawal must precede membership and live claim")
	}
	claim := rows[2].Body
	if claim[0] != 41 || claim[1] != 0x52 || claim[100] != 0xff || claim[1510] != 0x80 || claim[len(claim)-1] != 0xa0 {
		t.Fatal("claim did not use live union and epoch")
	}
	ref := *s.mothyardsHandoff.current
	ref.Ordinal = -1
	expected := towerBubbleState{revision: 0}
	if !bytes.Equal(rows[1].Body, expected.membership(bubbleDelta{Current: &ref.bubbleReference}, false)) {
		t.Fatal("withdrawal changed live Restoration reference")
	}
	send(0x19, abandon, false)
	var w SchemaBitWriter
	w.WriteUint(5, 3)
	mask := make([]byte, entityMaskBytes)
	mask[0] = 0xa5
	mask[999] = 7
	for _, v := range mask {
		w.WriteUint(uint64(v), 8)
	}
	rows = send(0x1a, w.Bytes(), true)
	if len(rows) != 1 || rows[0].RowKind != 0x18 {
		t.Fatal("premature scene before destination authority")
	}
	r := newBubbleReader(rows[0].Body)
	if r.u(3) != 5 || r.u(8) != 42 {
		t.Fatal("purge kind/epoch mismatch")
	}
	for _, v := range mask {
		if r.u(8) != uint64(v) {
			t.Fatal("purge mask was not preserved")
		}
	}
	if !r.padding() {
		t.Fatal("purge padding")
	}
	send(0x1a, w.Bytes(), false)
}
