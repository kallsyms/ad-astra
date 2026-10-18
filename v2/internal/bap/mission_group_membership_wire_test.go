package bap

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"sync"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

type missionMembershipCaptureConn struct {
	storyPartialWriteConn
	mu               sync.Mutex
	key, nonce       []byte
	entered, release chan struct{}
	fail             bool
	failObjectEpoch  *byte // Optional typed constructor halfwrite; read/set only under mu.
	memberships      []towerMembership
	responses        []SelectedAccountResponse
}

func (c *missionMembershipCaptureConn) Write(data []byte) (int, error) {
	c.mu.Lock()
	failObject := false
	reader := bytes.NewReader(data)
	for reader.Len() != 0 {
		frame, err := ReadFrame(reader, defaultMaxBody)
		if err != nil {
			c.mu.Unlock()
			return 0, err
		}
		plain, err := bapwire.OpenClientFrame(c.key, c.nonce, frame.Body[:bapGCMTagSize], frame.Body[bapGCMTagSize:])
		if err != nil {
			c.mu.Unlock()
			return 0, err
		}
		message, err := ParsePlaintext(plain)
		if err != nil {
			c.mu.Unlock()
			return 0, err
		}
		response, err := ParseSelectedAccountResponse(message.Payload)
		if err != nil {
			c.mu.Unlock()
			return 0, err
		}
		c.responses = append(c.responses, response)
		if c.failObjectEpoch != nil && response.RowKind == SASensorAuthUpdate && len(response.Body) >= 2 && response.Body[1]&0x80 == 0 {
			parsed, err := parseSensorInitializationRecords(response.Body)
			if err != nil {
				c.mu.Unlock()
				return 0, err
			}
			if parsed.Header.Epoch == *c.failObjectEpoch {
				for _, record := range parsed.Records {
					failObject = failObject || record.Key.Variant == 4
				}
			}
		}
		if response.RowKind != SAReplicateMembership {
			continue
		}
		membership, ok := decodeTowerMembership(response.Body)
		if !ok {
			c.mu.Unlock()
			return 0, fmt.Errorf("invalid written membership")
		}
		c.memberships = append(c.memberships, membership)
	}
	entered, release := c.entered, c.release
	c.entered, c.release = nil, nil
	fail := c.fail || failObject
	c.mu.Unlock()
	if entered != nil {
		close(entered)
		<-release
	}
	if fail {
		return len(data) / 2, io.ErrClosedPipe
	}
	return len(data), nil
}

func missionMembershipWireTrial(t *testing.T) (*missionGroup, *missionReplicationRoom, *Session, *missionMembershipCaptureConn) {
	t.Helper()
	g, room, host, guest := sharedMissionWorldForTest(t)
	g.publishingMembership = true // Keep this trial's explicit writes deterministic.
	host.selectedCoreOwned = true
	host.selectedCore.Membership = cloneMembershipDelta(room.state)
	host.selectedCore.Membership.Revision = 99 // Prepared logical work is not a write receipt.
	host.selectedCore.MembershipWireRevision = 1
	conn := &missionMembershipCaptureConn{key: bytes.Clone(host.crypto.key), nonce: bytes.Clone(host.crypto.txNonce)}
	host.conn = conn
	t.Cleanup(func() { host.closed.Store(true); guest.closed.Store(true) })
	return g, room, host, conn
}

func missionMembershipAck(t *testing.T, host *Session, revision uint32) {
	t.Helper()
	body := make([]byte, 4)
	binary.BigEndian.PutUint32(body, revision)
	_, err := host.handleSelectedAccountCore(t.Context(), NewSelectedAccountRequest(host.serviceToken, SAMembershipAcknowledgement, body, 0))
	if err != nil {
		t.Fatal(err)
	}
}

func TestMissionGroupMembershipWriterOrdersHeldOwnAndNewPeerState(t *testing.T) {
	for _, test := range []struct {
		name     string
		revision uint32
	}{{"older", 4}, {"equal", 0}} {
		t.Run(test.name, func(t *testing.T) {
			testMissionGroupMembershipWriterOrder(t, test.revision)
		})
	}
}

func testMissionGroupMembershipWriterOrder(t *testing.T, ownRevision uint32) {
	g, room, host, conn := missionMembershipWireTrial(t)
	first := towerMembership{Revision: 3, Groups: 1}
	first.Slots[0].Authority = &worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Index: 56, Ordinal: 56}}}
	entered, release := make(chan struct{}), make(chan struct{})
	conn.entered, conn.release = entered, release
	written := make(chan error, 1)
	go func() {
		written <- host.writeMessages(selectedAccountResponseBatch([]SelectedAccountResponse{NewSelectedAccountResponse(host.serviceToken, SAReplicateMembership, first.marshal())}))
	}()
	var once sync.Once
	t.Cleanup(func() { once.Do(func() { close(release) }) })
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("writer never reached held transport")
	}
	missionMembershipAck(t, host, 99)
	missionMembershipAck(t, host, 3)
	if host.selectedCore.MembershipAcknowledged != 0 {
		t.Fatal("an unwritten prepared revision was acknowledged")
	}
	g.mu.Lock()
	room.state.Revision = 20
	room.state.Slots[1].Authority.Current = &worldReference{bubbleReference: bubbleReference{Index: 48, Ordinal: 48}}
	g.mu.Unlock()
	once.Do(func() { close(release) })
	if err := <-written; err != nil {
		t.Fatal(err)
	}
	missionMembershipAck(t, host, 3)
	if host.selectedCore.MembershipAcknowledged != 3 {
		t.Fatal("whole-write revision was not eligible for acknowledgement")
	}
	stale := NewSelectedAccountResponse(host.serviceToken, SAReplicateMembership, towerMembership{Revision: 2, Groups: 1}.marshal())
	stale.missionMembershipForwarded = true
	stale.missionMembershipOrigin = missionMembershipPeerSnapshot
	if err := host.writeMessages(selectedAccountResponseBatch([]SelectedAccountResponse{stale})); err != nil {
		t.Fatal(err)
	}
	if ownRevision == 0 {
		conn.mu.Lock()
		ownRevision = conn.memberships[len(conn.memberships)-1].Revision
		conn.mu.Unlock()
	}
	load := MembershipLoadState{GoalPhase: 2, Goal: WorldLoadReference{Index: 64, Hash: EmptyDefinitionHash}}
	// This own command was prepared at the same logical revision as the
	// independently written peer snapshot. Equal serial is not equal content.
	older := towerMembership{Revision: ownRevision, Groups: 1, Members: make([]bubbleMember, 40), Load: load.Marshal()}
	older.Slots[0].Authority = &worldAuthority{Requested: &worldReference{bubbleReference: bubbleReference{Index: 64, Ordinal: 64}}}
	prepared := &selectedAccountPreparedPublication{cityLoad: &cityLoadPublication{revision: ownRevision, load: load}}
	receipt := &selectedAccountPublicationReceipt{core: host.selectedCore, prepared: prepared, generation: host.resourceJoinGeneration, entryOnly: true, ctx: t.Context()}
	row := NewSelectedAccountResponse(host.serviceToken, SAReplicateMembership, older.marshal())
	row.selectedPublication = receipt
	if err := host.writeMessages(selectedAccountResponseBatch([]SelectedAccountResponse{row})); err != nil {
		t.Fatal(err)
	}
	conn.mu.Lock()
	defer conn.mu.Unlock()
	if len(conn.memberships) != 3 {
		t.Fatal("missing transport evidence", len(conn.memberships))
	}
	for i := 1; i < len(conn.memberships); i++ {
		if conn.memberships[i].Revision <= conn.memberships[i-1].Revision {
			t.Fatal("membership wire serial regressed", conn.memberships[i-1].Revision, conn.memberships[i].Revision)
		}
	}
	peer := conn.memberships[1]
	if peer.Slots[0].Authority != nil || peer.Slots[1].Authority.Current.Index != 48 {
		t.Fatal("stale forwarded snapshot replaced newer peer state or local authority")
	}
	actual := conn.memberships[2]
	if actual.Slots[0].Authority.Requested.Index != 64 || !bytes.Equal(actual.Load, older.Load) {
		t.Fatal("serial rebasing changed frozen own authority/load")
	}
	if receipt.writtenCityLoad().revision != actual.Revision || prepared.cityLoad.revision != ownRevision {
		t.Fatal("written serial was not associated with the exact load receipt")
	}
}

func TestMissionGroupFailedMembershipWriteCannotAcknowledgeOrCommitLoad(t *testing.T) {
	_, _, host, conn := missionMembershipWireTrial(t)
	conn.fail = true
	prepared := &selectedAccountPreparedPublication{cityLoad: &cityLoadPublication{revision: 5}}
	receipt := &selectedAccountPublicationReceipt{core: host.selectedCore, prepared: prepared, ctx: t.Context()}
	row := NewSelectedAccountResponse(host.serviceToken, SAReplicateMembership, towerMembership{Revision: 5, Groups: 1}.marshal())
	row.selectedPublication = receipt
	if err := host.writeMessages(selectedAccountResponseBatch([]SelectedAccountResponse{row})); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("partial transport write did not fail", err)
	}
	missionMembershipAck(t, host, 5)
	if host.selectedCore.MembershipWireRevision != 1 || host.selectedCore.MembershipAcknowledged != 0 || receipt.wireMembershipRevision != 0 {
		t.Fatal("failed transport consumed a membership/load receipt")
	}
}
