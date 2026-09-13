package bap

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"testing"
	"time"
)

func TestShoreReferencePhases(t *testing.T) {
	for name, count := range map[string]int{
		"shore-primary-preload": 3, "shore-source-preload": 3,
		"shore-primary-empty-peer": 3, "shore-source-empty-peer": 4,
		"shore-primary-ready": 3, "shore-source-ready": 3,
		"shore-primary-peer": 3, "shore-source-peer": 3,
		"shore-primary-authorize": 3, "shore-source-authorize": 3, "shore-source-member": 4,
		"shore-host-setup": 7, "shore-host-state": 1, "shore-host-authorize": 3,
		"shore-host-member-3": 3, "shore-host-member-4": 1,
	} {
		f := loadSelectedAccountBurstFixtureForTest(t, name)
		if len(f.Responses) != count {
			t.Errorf("%s responses=%d want%d", name, len(f.Responses), count)
		}
	}
	for role, size := range map[int]int{1: 0, 3: 6144, 4: 38519} {
		s := &Session{activity: &activityInstance{}, restorationSocket: role}
		setup := loadSelectedAccountBurstFixtureForTest(t, shoreSourceSetup(role))
		s.noteSelectedAccountSetup(setup.CapturedRequestPayload, setup.CapturedRequestPayload)
		s.restorationWire().global = []byte{1}
		body, err := s.shoreScene()
		if err != nil {
			t.Fatal(err)
		}
		if len(body) != size {
			t.Fatalf("role%d scene%d want%d", role, len(body), size)
		}
	}
}

func TestShorePreloadAndStateDeltaAreScoped(t *testing.T) {
	f := loadSelectedAccountBurstFixtureForTest(t, "shore-primary-preload")
	req, _ := ParseSelectedAccountRequest(f.CapturedRequestPayload)
	s := &Session{restorationSocket: 1}
	if name, _ := s.shorePhase(req, 1); name != "" {
		t.Fatal("preload before Mothyards entry")
	}
	s.mothyardsHandoff.crossed = true
	if name, pre := s.shorePhase(req, 1); name != "shore-primary-preload" || pre != "" {
		t.Fatal(name, pre)
	}
	f = loadSelectedAccountBurstFixtureForTest(t, "shore-primary-empty-peer")
	p := append([]byte(nil), f.CapturedRequestPayload...)
	// Use the actual state-only schema emitted by RPCS3 at live frame6105.
	// Start from a captured readiness-only request; retain its framing.
	ready := loadSelectedAccountBurstFixtureForTest(t, "shore-primary-ready")
	p = append([]byte(nil), ready.CapturedRequestPayload...)
	p[len(p)-1] = 0x60 // state2 in the final three-bit field (a160)
	delta, _ := ParseSelectedAccountRequest(p)
	if name, pre := s.shorePhase(delta, 2); name != "shore-primary-empty-peer" || pre != "shore-primary-preload" {
		t.Fatalf("delta: %s/%s %x", name, pre, p[21:])
	}
	p = append([]byte(nil), loadSelectedAccountBurstFixtureForTest(t, "shore-primary-preload").CapturedRequestPayload...)
	writeMSBUintBits(p[21:], 5, 10, 90)
	other, _ := ParseSelectedAccountRequest(p)
	s.shorePhase(other, 3)
	if name, _ := s.shorePhase(delta, 4); name != "" {
		t.Fatal("another requested area reused shore state")
	}
}

func TestShoreRequestedReferenceDeltaStartsPreload(t *testing.T) {
	// Live run L frame748, preserved in shore-request-reference-delta.json.
	p, err := hex.DecodeString("0000f1376a2dc72801000000150000001700000000a8b30c611fc9000000b128020000000000000000010300")
	if err != nil {
		t.Fatal(err)
	}
	req, err := ParseSelectedAccountRequest(p)
	if err != nil {
		t.Fatal(err)
	}
	for role, prefix := range map[int]string{1: "shore-primary-", 3: "shore-source-"} {
		s := &Session{restorationSocket: role}
		if name, _ := s.shorePhase(req, 1); name != "" {
			t.Fatal("unscoped preload", name)
		}
		s.mothyardsHandoff.crossed = true
		if name, pre := s.shorePhase(req, 2); name != prefix+"preload" || pre != "" {
			t.Fatal(name, pre)
		}
		// The next live M request changes the empty peer to role1, again
		// omitting the unchanged state (frame654).
		emptyPayload, _ := hex.DecodeString("0000f1376a2dc72801000000150000001600000000a8b30c611fc9000000b1280400000000000000000000")
		emptyReq, err := ParseSelectedAccountRequest(emptyPayload)
		if err != nil {
			t.Fatal(err)
		}
		if name, pre := s.shorePhase(emptyReq, 3); name != prefix+"empty-peer" || pre != prefix+"preload" {
			t.Fatal(name, pre)
		}
	}
}

func TestShoreSourceRequiresPeerAndMappedAck(t *testing.T) {
	f := loadSelectedAccountBurstFixtureForTest(t, "shore-source-peer")
	peer, _ := ParseSelectedAccountRequest(f.CapturedRequestPayload)
	// Construct the acknowledgement from another captured four-byte ack.
	f = loadSelectedAccountBurstFixtureForTest(t, "shore-source-member")
	p := append([]byte(nil), f.CapturedRequestPayload...)
	binary.BigEndian.PutUint32(p[21:], 99)
	ack, _ := ParseSelectedAccountRequest(p)
	for _, order := range [][2]SelectedAccountRequest{{peer, ack}, {ack, peer}} {
		s := &Session{restorationSocket: 3, restorationSent: map[string]bool{}, shorePreparation: shorePreparationState{requested: true, revisions: map[uint32]uint32{15: 99}}}
		s.mothyardsHandoff.crossed = true
		if name, _ := s.shorePhase(order[0], 1); name != "" {
			t.Fatal("peer before both inputs", name)
		}
		if name, pre := s.shorePhase(order[1], 2); name != "shore-source-peer" || pre != "shore-source-ready" {
			t.Fatal(name, pre)
		}
	}
}

func TestShoreRetainsLiveDescriptorAndRevision(t *testing.T) {
	f := loadSelectedAccountBurstFixtureForTest(t, "shore-primary-preload")
	setup := loadSelectedAccountBurstFixtureForTest(t, "restoration-setup")
	s := &Session{activity: &activityInstance{}, restorationSocket: 1}
	s.noteSelectedAccountSetup(setup.CapturedRequestPayload, setup.CapturedRequestPayload)
	global := []byte{0x12, 0x34, 0x56}
	s.restorationWire().global = global
	s.restorationWire().revision = 80
	rows, err := s.rewriteShoreResponses(f.ResponsesForLiveRequest(f.CapturedRequestPayload))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(rows[1].Body, global) || readMSBUintBits(rows[0].Body, 1, 32) != 81 {
		t.Fatal("descriptor or revision changed incorrectly")
	}
	if readMSBUintBits(f.Responses[0].Body, 1, 32) == 81 {
		t.Fatal("fixture mutation")
	}
}

func TestShoreFourthHostRequiresPreparedLaunch(t *testing.T) {
	r := NewRegistry()
	server := &Server{Registry: r}
	a := &activityInstance{}
	main := &Session{id: "main", role: "main", activity: a, server: server}
	r.register(main)
	primary := &Session{restorationSent: map[string]bool{}}
	a.sockets[0], a.sockets[1], a.sockets[2] = primary, &Session{}, &Session{}
	host := &Session{role: "activity", server: server}
	if _, _, err := host.attachStoryInstance(); err == nil {
		t.Fatal("unprepared fourth host admitted")
	}
	primary.restorationSent["shore-primary-ready"] = true
	primary.shorePreparation.requested = true
	if err := host.bindRestorationProfile(); err != nil {
		t.Fatal(err)
	}
	if host.restorationSocket != 4 || host.serviceSelectLocator() != shoreServiceLocator || host.missionInstance() != a {
		t.Fatal("incorrect fourth host binding")
	}
	extra := &Session{role: "activity", server: server}
	if _, _, err := extra.attachStoryInstance(); err == nil {
		t.Fatal("unscoped fifth host admitted")
	}
}

func TestShoreLiveMasksAndPurge(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	s := &Session{server: &Server{}, outbound: make(chan outboundBatch, 4), activity: &activityInstance{}, restorationSocket: 3, restorationSent: map[string]bool{"shore-source-ready": true}}
	s.shoreHandoff.current = &worldReference{bubbleReference: bubbleReference{Ordinal: 48, Index: 48, Hash: 0xa9276ae3, Kind: 1}}
	s.shoreHandoff.requested = &worldReference{bubbleReference: bubbleReference{Ordinal: 88, Index: 88, Hash: 0x86308fe4, Kind: 1}}
	b := s.restorationWire()
	b.epoch = 40
	b.sensorOwner = 12345
	b.sensorSequence = 900
	b.sensorOwners[6] = bubbleSensorOwner{enabled: true, owner: 12345, generation: 8}
	send := func(kind SelectedAccountKind, data []byte, responds bool) []SelectedAccountResponse {
		t.Helper()
		req := SelectedAccountRequest{Kind: kind, Body: append([]byte{0, 0, 0, 0}, data[:len(data)-4]...)}
		copy(req.Trailer[:], data[len(data)-4:])
		done := make(chan error, 1)
		go func() { _, err := s.handleShoreHandoff(ctx, req, 1, 1); done <- err }()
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
	ref := *s.shoreHandoff.current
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

func TestShoreHostInitialStateIncludesPeer(t *testing.T) {
	p, _ := hex.DecodeString("0000f1376a2dc72c01000000150000017900000000e7c6f2e9dfb0b9b1b1b2b0b2b6dfb2b1b5b1b5b7dfb0b0b0b0b0b1c0f0f3b3c0d5f3e5f2c0b1b6c5c6b7b4c3b9b3c4c1c18080808080808080808080808080808080808080808080808080808080808080808080808080808080808080808080808080808080808080808080808080808080808080808080808080808080808080b317fb6b377d4087c0003c4dda8b71ca20001e26ed45b8e570000000000000000c0000000e000000062ddee9927b540001863524ed5c70000006128069c833f6cd9c4226a1981500212081801fe01fe000001fe01fe0000d704c614c2122ddee9927b54060000000001606f425701dee7a3c56073055a4acc1a0000000000000000000000000000000000000001e26ed45b8e5716618c23f920000016250093aa2445d3713bf7b9f02a00424103003fc03fc000003fc03fc0001ae098c2984245bbdd324f6a80c000000000323d92bf2b6f732a3689ee3a960ae7570000000000000000000000000000000000000000000000000000206c0")
	req, err := ParseSelectedAccountRequest(p)
	if err != nil {
		t.Fatal(err)
	}
	data := p[21:]
	d, ok := decodeWorldAuthority(data)
	if !ok || len(d.IdentityArrays[1]) != 128 || len(d.IdentityArrays[8]) != 8 || d.Current == nil || d.Current.Index != 48 || !shoreReference(d.Requested) || d.Requested.Peer == nil || d.Requested.Peer.Role != 1 || d.Requested.Peer.Owner != 0 {
		t.Fatalf("initial state: %+v valid=%v", d, ok)
	}
	var w SchemaBitWriter
	w.WriteBit(true)
	writeWorldDelta(&w, d)
	if !bytes.Equal(w.Bytes(), data) {
		t.Fatal("initial identity roundtrip")
	}
	for n := 0; n < len(data); n++ {
		if _, ok := decodeWorldAuthority(data[:n]); ok {
			t.Fatalf("accepted truncation%d", n)
		}
	}
	if _, ok := decodeWorldAuthority(append(append([]byte(nil), data...), 1)); ok {
		t.Fatal("accepted extra tail")
	}
	s := &Session{restorationSocket: 4}
	if name, pre := s.shorePhase(req, 3); name != "shore-host-state" || pre != "shore-host-setup" {
		t.Fatal(name, pre)
	}
}

func TestShoreAbdicationWithoutAbandonment(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	s := &Session{server: &Server{}, outbound: make(chan outboundBatch, 4), activity: &activityInstance{}, restorationSocket: 3, restorationSent: map[string]bool{"shore-source-ready": true}}
	s.shoreHandoff.current = &worldReference{bubbleReference: bubbleReference{Ordinal: 48, Index: 48, Hash: 0xa9276ae3, Kind: 1}}
	s.shoreHandoff.requested = &worldReference{bubbleReference: bubbleReference{Ordinal: 88, Index: 88, Hash: 0x86308fe4, Kind: 1}}
	s.restorationWire().epoch = 40
	data := make([]byte, entityMaskBytes+1)
	data[1] = 0x95
	data[1100] = 0x42
	req := SelectedAccountRequest{Kind: 0x20, Body: append([]byte{0, 0, 0, 0}, data[:len(data)-4]...)}
	copy(req.Trailer[:], data[len(data)-4:])
	s.activity.mu.Lock()
	handled, err := s.handleShoreHandoff(ctx, req, 1, 7)
	s.activity.mu.Unlock()
	if err != nil || !handled {
		t.Fatal(handled, err)
	}
	select {
	case batch := <-s.outbound:
		if len(batch.messages) != 3 {
			t.Fatal("withdraw/membership/claim", len(batch.messages))
		}
		claim, err := ParseSelectedAccountResponse(batch.messages[2].payload)
		if err != nil || claim.RowKind != 0x17 || len(claim.Body) != 1538 || claim.Body[0] != 41 || claim.Body[1537] != 0xa0 || !bytes.Equal(claim.Body[1:1537], data[1:]) {
			t.Fatal("incorrect abdication-only claim", err)
		}
		batch.done <- nil
	case <-ctx.Done():
		t.Fatal("abdication alone never claimed")
	}
	// Explicit second flush cannot claim twice or advance the epoch again.
	if err := s.flushShoreRelease(ctx, req, 1, 7); err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	epoch := s.restorationWire().epoch
	s.mu.Unlock()
	if epoch != 41 {
		t.Fatal("duplicate claim", epoch)
	}
}
