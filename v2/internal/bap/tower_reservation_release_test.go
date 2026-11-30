package bap

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func towerReleaseRequestBody(generation, revision uint32, identity []byte) []byte {
	body := make([]byte, 16)
	binary.BigEndian.PutUint32(body, generation)
	binary.BigEndian.PutUint32(body[4:], revision)
	copy(body[8:], identity[:8])
	return body
}

func TestTowerDeferredReservationReleaseFollowsActualDeparture(t *testing.T) {
	t.Parallel()
	room, host, guest := sharedCrossingRoom(t)
	room.state.Revision = 17
	room.reservationRevision[1] = 10
	identity := append([]byte(nil), room.state.Slots[1].Identity...)
	release := towerReleaseRequestBody(room.state.Groups, 17, identity)
	for attempt := 0; attempt < 2; attempt++ {
		output, err := sharedCrossingRequest(t, host, host, guest, SAReleasePeerReservation, release, false)
		if err != nil {
			t.Fatal(err)
		}
		if len(output) != 0 || *room.state.Counters[0] != 3 || *room.state.Counters[1] != 3 || len(room.streams) != 2 {
			t.Fatal("host release evicted a still-connected admission")
		}
	}
	guest.closeTowerGeneration()
	output, err := sharedCrossingRequest(t, host, host, guest, SAActivityClientKeepaliveRequest, []byte{0}, false)
	if err != nil {
		t.Fatal(err)
	}
	invalidation, query, reusable := -1, -1, -1
	for i, publication := range output {
		for _, row := range publication.rows {
			if row.RowKind == 0x1b {
				query = i
			}
			if row.RowKind != SAReplicateMembership {
				continue
			}
			delta, ok := decodeTowerMembership(row.Body)
			if !ok {
				t.Fatal("invalid membership")
			}
			if delta.Slots[1].DisconnectReason != nil && *delta.Slots[1].DisconnectReason == towerDisconnectRemoved {
				invalidation = i
				if delta.Counters[1] == nil || *delta.Counters[1]&2 == 0 {
					t.Fatal("invalidation collapsed the native reservation lifetime")
				}
			}
			if delta.Counters[1] != nil && *delta.Counters[1]&2 == 0 {
				reusable = i
				if !bytes.Equal(delta.Slots[1].Identity, make([]byte, 40)) || delta.Slots[1].Authority == nil || delta.Slots[1].Authority.Identity[6] != 0x80000000 {
					t.Fatal("release did not publish native reusable slot")
				}
			}
		}
	}
	if invalidation < 0 || query <= invalidation || reusable <= query || *room.state.Counters[1] != 1 {
		t.Fatalf("departure/recovery/release order %d/%d/%d", invalidation, query, reusable)
	}
	// A fresh reservation for the same MAC has a new session identity and a
	// higher advertised revision. The old release must not cancel it.
	identity[8] = 99
	identity[31] = 77
	var w SchemaBitWriter
	w.WriteUint(uint64(room.state.Groups), 32)
	w.WriteUint(1, 5)
	for _, b := range identity {
		w.WriteUint(uint64(b), 8)
	}
	if _, err := sharedCrossingRequest(t, host, host, guest, SARequestPeerReservation, w.Bytes(), false); err != nil {
		t.Fatal(err)
	}
	revision := room.state.Revision
	if _, err := sharedCrossingRequest(t, host, host, guest, SAReleasePeerReservation, release, false); err != nil {
		t.Fatal(err)
	}
	if *room.state.Counters[1] != 3 || room.state.Revision != revision || !bytes.Equal(room.state.Slots[1].Identity, identity) {
		t.Fatal("stale release cleared a replacement reservation")
	}
}

func TestTowerReservationReleaseAfterDepartureAndStaleGeneration(t *testing.T) {
	t.Parallel()
	room, host, guest := sharedCrossingRoom(t)
	room.state.Revision = 17
	room.reservationRevision[1] = 10
	identity := append([]byte(nil), room.state.Slots[1].Identity...)
	guest.closeTowerGeneration()
	if _, err := sharedCrossingRequest(t, host, host, guest, SAActivityClientKeepaliveRequest, []byte{0}, false); err != nil {
		t.Fatal(err)
	}
	if *room.state.Counters[1] != 3 {
		t.Fatal("departure without C0d released native cache entry")
	}
	for _, body := range [][]byte{
		towerReleaseRequestBody(room.state.Groups+1, room.state.Revision, identity),
		towerReleaseRequestBody(room.state.Groups, 9, identity),
		towerReleaseRequestBody(room.state.Groups, room.state.Revision+1, identity),
	} {
		if _, err := sharedCrossingRequest(t, host, host, guest, SAReleasePeerReservation, body, false); err != nil {
			t.Fatal(err)
		}
		if *room.state.Counters[1] != 3 {
			t.Fatal("unobserved/stale reservation lifetime released")
		}
	}
	body := towerReleaseRequestBody(room.state.Groups, room.state.Revision, identity)
	if _, err := sharedCrossingRequest(t, host, host, guest, SAReleasePeerReservation, body, false); err != nil {
		t.Fatal(err)
	}
	if *room.state.Counters[1] != 1 {
		t.Fatal("valid post-departure release ignored")
	}
	if output, err := sharedCrossingRequest(t, host, host, guest, SAReleasePeerReservation, body, false); err != nil || len(output) != 0 {
		t.Fatal("duplicate release was not silent", err)
	}
}
