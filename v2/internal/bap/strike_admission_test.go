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
		if r.RowKind == SAReplicateMembership {
			m, ok := decodeTowerMembership(r.Body)
			if !ok {
				t.Fatal("membership")
			}
			mergeTowerMembership(&a.membership, m)
		}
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
	return requestFromHistoricalCaptureParts([8]byte{1, 2, 3}, kind, b[:len(b)-4], trailer)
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
			_, err := s.handleGeneratedStrikeControl(ctx, req)
			done <- err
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
