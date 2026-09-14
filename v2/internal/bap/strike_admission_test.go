package bap

import (
	"bytes"
	"context"
	"encoding/binary"
	"testing"
	"time"
)

func strikeAdmissionFixture(t *testing.T) *strikeAdmissionState {
	t.Helper()
	a := &strikeAdmissionState{}
	f := loadSelectedAccountBurstFixtureForTest(t, "strike-setup")
	for _, r := range f.Responses {
		a.bootstrap(r)
	}
	if a.membership.Groups != 1 || a.membership.Revision != 2 {
		t.Fatal("unexpected captured initial membership")
	}
	return a
}

func strikeTestIdentity(n byte) []byte {
	id := bytes.Repeat([]byte{n}, 40)
	return id
}

func strikeReservationBytes(generation uint32, ids ...[]byte) []byte {
	var w SchemaBitWriter
	w.WriteUint(uint64(generation), 32)
	w.WriteUint(uint64(len(ids)), 5)
	for _, id := range ids {
		writeOpaqueBits(&w, id, 320)
	}
	return w.Bytes()
}

func TestStrikeReservationGenerationCapacityAndAtomicity(t *testing.T) {
	a := strikeAdmissionFixture(t)
	data := strikeReservationBytes(1, strikeTestIdentity(1), strikeTestIdentity(2))
	m, send, err := a.reserve(data)
	if err != nil || !send || *m.Counters[1] != 7 || m.Groups != 1 || m.Revision != 3 {
		t.Fatalf("generation 1 reservation: %+v %v %v", m, send, err)
	}
	if *a.membership.Counters[0] != 1 || *a.membership.Counters[2] != 0 {
		t.Fatal("reservation fabricated connected/replication recipients")
	}
	if _, send, err = a.reserve(data); err != nil || !send || *a.membership.Counters[1] != 7 {
		t.Fatal("duplicate reservation changed slots", err)
	}
	before := a.membership.marshal()
	if _, send, err = a.reserve(strikeReservationBytes(a.membership.Revision, strikeTestIdentity(3))); send || err != nil {
		t.Fatal("treated update revision as group generation")
	}
	if _, _, err = a.reserve(strikeReservationBytes(1, strikeTestIdentity(3))); err == nil {
		t.Fatal("exceeded three-player capacity")
	}
	if !bytes.Equal(before, a.membership.marshal()) {
		t.Fatal("rejected reservation mutated state")
	}
	a = strikeAdmissionFixture(t)
	before = a.membership.marshal()
	if _, _, err = a.reserve(strikeReservationBytes(1, strikeTestIdentity(1), strikeTestIdentity(2), strikeTestIdentity(3))); err == nil || a.reserved[1] != nil || !bytes.Equal(before, a.membership.marshal()) {
		t.Fatal("partial reservation committed before batch capacity check")
	}
	collision := strikeTestIdentity(1)
	collision[16]++
	if _, _, err = a.reserve(strikeReservationBytes(1, strikeTestIdentity(1), collision)); err == nil || a.reserved[1] != nil {
		t.Fatal("native MAC lookup would conflate different accounts")
	}
	for _, bad := range [][]byte{nil, {0, 0, 0, 1, 0}, strikeReservationBytes(1, make([]byte, 40))} {
		if _, _, err = a.reserve(bad); err == nil {
			t.Fatalf("accepted invalid reservation %x", bad)
		}
	}
}

func TestStrikeLiveMembershipSurvivesBootstrapAndMapsAcks(t *testing.T) {
	a := strikeAdmissionFixture(t)
	a.reserve(strikeReservationBytes(1, strikeTestIdentity(1)))
	// The failed live pair sent these identity field shapes in its 171-byte
	// C15 immediately after C0c. Values here are deterministic test identities.
	d := worldAuthority{Identity: map[int]uint64{0: 3, 2: 42, 3: 43, 5: 44, 6: 0x80000001, 7: 0x80000002}, IdentityArrays: map[int][]byte{1: bytes.Repeat([]byte{0x81}, 128), 8: bytes.Repeat([]byte{2}, 8)}}
	mergeWorldAuthority(&a.identity, d)
	m := towerMembership{}
	m.Slots[0].Authority = &d
	a.delta(m)
	if got := a.bootstrapAck(a.membership.Revision); got != 2 {
		t.Fatalf("live-only delta became a bootstrap acknowledgement: %d", got)
	}
	for _, name := range []string{"strike-heartbeat-2", "strike-authority-2", "strike-authority-3", "strike-authority-4", "strike-admission-peer", "strike-peer-confirm", "strike-handoff"} {
		f := loadSelectedAccountBurstFixtureForTest(t, name)
		for _, row := range f.Responses {
			if row.RowKind != SAReplicateMembership {
				continue
			}
			original := append([]byte(nil), row.Body...)
			captured, _ := decodeTowerMembership(row.Body)
			previous := a.membership.Revision
			out := a.bootstrap(row)
			live, ok := decodeTowerMembership(out.Body)
			if !ok || live.Revision <= previous || a.bootstrapAck(live.Revision) != captured.Revision {
				t.Fatal(name, "membership revision/ack mapping")
			}
			if *live.Counters[1]&2 == 0 || !bytes.Equal(live.Slots[1].Identity, strikeTestIdentity(1)) || live.Slots[0].Authority.Identity[7] != 0x80000002 {
				t.Fatal(name, "captured row erased live reservation or peer revision")
			}
			if !bytes.Equal(original, row.Body) {
				t.Fatal(name, "mutated shared fixture")
			}
		}
	}
	if a.bootstrapAck(a.membership.Revision+1) != 0 {
		t.Fatal("accepted future acknowledgement")
	}
}

func TestStrikeReservationReleaseAllowsNativeCacheReuse(t *testing.T) {
	a := strikeAdmissionFixture(t)
	a.reserve(strikeReservationBytes(1, strikeTestIdentity(1)))
	data := make([]byte, 16)
	binary.BigEndian.PutUint32(data, 1)
	copy(data[8:], strikeTestIdentity(1)[:8])
	m, send, err := a.release(data)
	if err != nil || !send || *m.Counters[1] != 1 || a.reserved[1] != nil {
		t.Fatal("release did not clear reservation", err)
	}
	if _, send, err = a.reserve(strikeReservationBytes(1, strikeTestIdentity(2))); err != nil || !send || !bytes.Equal(a.reserved[1], strikeTestIdentity(2)) {
		t.Fatal("released slot not reused", err)
	}
	// Once admitted, C0d cannot silently release a still-connected participant.
	connected := uint32(3)
	a.membership.Counters[0] = &connected
	copy(data[8:], strikeTestIdentity(2)[:8])
	if _, send, err = a.release(data); err != nil || send {
		t.Fatal("released connected slot", err)
	}
}

func strikeSchemaRequest(kind SelectedAccountKind, data []byte) SelectedAccountRequest {
	b := append(make([]byte, 4), data...)
	var trailer [4]byte
	copy(trailer[:], b[len(b)-4:])
	return NewSelectedAccountRequest([8]byte{1, 2, 3}, kind, b[:len(b)-4], trailer)
}

func TestStrikeAdmissionDispatchAndStreamIsolation(t *testing.T) {
	a := &activityInstance{kind: "devils-lair"}
	a.strikeAdmission[0] = *strikeAdmissionFixture(t)
	s := &Session{server: &Server{ExperimentalStrikePeers: true}, activity: a, restorationSocket: 1, restorationSelected: true, restorationProfileBound: true, outbound: make(chan outboundBatch, 1)}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	request := func(req SelectedAccountRequest) towerMembership {
		t.Helper()
		done := make(chan error, 1)
		go func() {
			done <- s.handleRestorationSelectedAccount(ctx, Plaintext{Context: 6, Payload: req.Marshal()}, req, 1)
		}()
		var batch outboundBatch
		select {
		case batch = <-s.outbound:
		case err := <-done:
			t.Fatalf("admission emitted no response: %v", err)
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
		batch.done <- nil
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		resp, err := ParseSelectedAccountResponse(batch.messages[0].payload)
		if err != nil || resp.RowKind != SAReplicateMembership || resp.ServiceToken != req.ServiceToken {
			t.Fatal("reservation response envelope", err)
		}
		m, ok := decodeTowerMembership(resp.Body)
		if !ok {
			t.Fatal("membership decode")
		}
		return m
	}
	m := request(strikeSchemaRequest(SARequestPeerReservation, strikeReservationBytes(1, strikeTestIdentity(1))))
	if *m.Counters[1] != 3 || a.strikeAdmission[1].membership.Revision != 0 {
		t.Fatal("private reservation corrupted public stream")
	}
	d := worldAuthority{Identity: map[int]uint64{0: 3, 2: 42, 3: 43, 5: 44, 6: 0x80000001, 7: 0x80000002}, IdentityArrays: map[int][]byte{1: make([]byte, 128), 8: make([]byte, 8)}}
	var w SchemaBitWriter
	w.WriteBit(true)
	writeWorldDelta(&w, d)
	if len(w.Bytes()) != 171 {
		t.Fatal("lost observed 171-byte identity-only shape", len(w.Bytes()))
	}
	m = request(strikeSchemaRequest(SAClientAuthoritativeDataUpdate, w.Bytes()))
	if m.Slots[0].Authority.Identity[7] != 0x80000002 || *a.strikeAdmission[0].membership.Counters[1] != 3 {
		t.Fatal("identity report lost reservation")
	}
	s.server.ExperimentalStrikePeers = false
	if s.strikeAdmission() != nil {
		t.Fatal("experimental adapter affected default solo mode")
	}
}

func TestStrikeLiveAckCannotSkipBootstrapPhase(t *testing.T) {
	a := &activityInstance{kind: "devils-lair"}
	a.strikeAdmission[0] = *strikeAdmissionFixture(t)
	a.strikeAdmission[0].membership.Revision = 9
	a.strikeAdmission[0].bootstrapAcks = map[uint32]uint32{9: 7}
	s := &Session{server: &Server{ExperimentalStrikePeers: true}, activity: a,
		restorationSocket: 1, restorationSelected: true, restorationProfileBound: true,
		restorationSent: map[string]bool{"restoration-setup": true, "strike-admission-peer": true},
		outbound:        make(chan outboundBatch, 1)}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	data := make([]byte, 4)
	binary.BigEndian.PutUint32(data, 9)
	req := strikeSchemaRequest(SAMembershipAcknowledgement, data)
	done := make(chan error, 1)
	go func() { done <- s.handleRestorationSelectedAccount(ctx, Plaintext{Payload: req.Marshal()}, req, 1) }()
	select {
	case batch := <-s.outbound:
		batch.done <- nil
	case err := <-done:
		t.Fatalf("live ack did not release captured phase 7: %v", err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if !s.restorationSent["restoration-member-7"] || s.restorationSent["restoration-member-9"] {
		t.Fatal("extra reservation updates skipped the peer publication phase")
	}
}
