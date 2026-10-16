package bap

import (
	"bytes"
	"testing"
	"time"
)

func missionEpochAdmissionRows(t *testing.T, stream *Session, epoch byte) []SelectedAccountResponse {
	t.Helper()
	result, err := stream.selectedAccountHostState(epoch, 93).JoinResult(stream.selectedCore.Join)
	if err != nil {
		t.Fatal(err)
	}
	body, err := result.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	sensors, err := marshalSensorStream(SensorStreamHeader{Epoch: epoch, Sequence: 93}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return []SelectedAccountResponse{{RowKind: 4, Body: body}, {RowKind: SASensorAuthUpdate, Body: sensors}}
}

func TestMissionGroupJoinWriterOrdersBaselineAgainstEpochReservation(t *testing.T) {
	for _, crossingFirst := range []bool{false, true} {
		name := "baseline-first"
		if crossingFirst {
			name = "crossing-first"
		}
		t.Run(name, func(t *testing.T) {
			g, room, host, guest := sharedMissionWorldForTest(t)
			delete(room.epochReady, guest)
			room.entityEpoch = resourcePointer(byte(5))
			conn := &missionMembershipCaptureConn{key: bytes.Clone(guest.crypto.key), nonce: bytes.Clone(guest.crypto.txNonce)}
			guest.conn = conn
			rows := missionEpochAdmissionRows(t, guest, 0)
			if crossingFirst {
				g.mu.Lock()
				*room.entityEpoch = 6
				participants := g.missionEpochParticipantsLocked(room, host)
				g.mu.Unlock()
				if len(participants) != 0 {
					t.Fatal("unwritten guest baseline received an already reserved next-only barrier")
				}
				if err := guest.writeMessages(selectedAccountResponseBatch(rows)); err != nil {
					t.Fatal(err)
				}
			} else {
				conn.entered, conn.release = make(chan struct{}), make(chan struct{})
				entered, release := conn.entered, conn.release
				done := make(chan error, 1)
				go func() { done <- guest.writeMessages(selectedAccountResponseBatch(rows)) }()
				select {
				case <-entered:
				case <-time.After(time.Second):
					t.Fatal("admission writer did not reach the transport")
				}
				g.mu.Lock()
				*room.entityEpoch = 6
				participants := g.missionEpochParticipantsLocked(room, host)
				g.mu.Unlock()
				close(release)
				if err := <-done; err != nil {
					t.Fatal(err)
				}
				if len(participants) != 1 || participants[0].stream != guest || participants[0].core != guest.selectedCore {
					t.Fatal("active baseline writer was omitted from its following epoch barrier")
				}
				barrier := SelectedAccountResponse{RowKind: 0x2a, Body: (EntityReplicationEpoch{Epoch: 6}).marshal(), missionMembershipForwarded: true}
				if err := guest.writeMessages(selectedAccountResponseBatch([]SelectedAccountResponse{barrier})); err != nil {
					t.Fatal(err)
				}
			}
			conn.mu.Lock()
			written := append([]SelectedAccountResponse(nil), conn.responses...)
			conn.mu.Unlock()
			result, err := ParseSelectedAccountJoinResult(written[0].Body)
			if err != nil {
				t.Fatal(err)
			}
			want := byte(5)
			if crossingFirst {
				want = 6
			}
			// The sensor-stream epoch is independent of entity replication.
			// Advancing S04 must preserve the stream's original S05 baseline.
			if result.ReplicationEpoch != want || written[1].Body[0] != 0 || guest.towerBubble.sensorEpoch != 0 || guest.towerBubble.epoch != 6 {
				t.Fatalf("entity baseline ordering or independent sensor lifetime changed: join=%d sensor=%d retained=%d", result.ReplicationEpoch, written[1].Body[0], guest.towerBubble.epoch)
			}
			// A retransmitted join observes this manager's last written epoch,
			// even when a later room epoch has been reserved but not delivered.
			g.mu.Lock()
			*room.entityEpoch = 7
			g.mu.Unlock()
			if err := guest.writeMessages(selectedAccountResponseBatch(missionEpochAdmissionRows(t, guest, 0))); err != nil {
				t.Fatal(err)
			}
			conn.mu.Lock()
			last := conn.responses[len(conn.responses)-2]
			conn.mu.Unlock()
			repeated, err := ParseSelectedAccountJoinResult(last.Body)
			if err != nil || repeated.ReplicationEpoch != 6 {
				t.Fatal("retransmitted C03 bypassed the local written epoch with a reserved future epoch")
			}
		})
	}
}

func TestMissionGroupFailedJoinWriterDoesNotCommitEpochEligibility(t *testing.T) {
	g, room, _, guest := sharedMissionWorldForTest(t)
	delete(room.epochReady, guest)
	room.entityEpoch = resourcePointer(byte(5))
	guest.conn = &missionMembershipCaptureConn{key: bytes.Clone(guest.crypto.key), nonce: bytes.Clone(guest.crypto.txNonce), fail: true}
	if err := guest.writeMessages(selectedAccountResponseBatch(missionEpochAdmissionRows(t, guest, 0))); err == nil {
		t.Fatal("partial admission write succeeded")
	}
	g.mu.Lock()
	ready := room.epochReady[guest]
	g.mu.Unlock()
	if ready != nil || guest.towerBubble.epoch != 0 {
		t.Fatal("partial admission write committed the guest epoch baseline")
	}
}
