package bap

import (
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func checkpointAuxiliaryPackets(t *testing.T) (leave, drain, reload SelectedAccountRequest) {
	t.Helper()
	data, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261009-checkpoint-release/will-auxiliary-reload-control.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Packets []struct {
			Connection int                 `json:"connection"`
			Direction  string              `json:"direction"`
			Kind       SelectedAccountKind `json:"kind"`
			Body       string              `json:"schema_body_hex"`
		} `json:"packets"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	for _, packet := range fixture.Packets {
		if packet.Connection != 2 || packet.Direction != "client_to_server" {
			continue
		}
		body, err := hex.DecodeString(packet.Body)
		if err != nil {
			t.Fatal(err)
		}
		request := NewSelectedAccountRequest([8]byte{7: 11}, packet.Kind, body, 0)
		request, err = ParseSelectedAccountEnvelope(request.Marshal())
		if err != nil {
			t.Fatal(err)
		}
		switch packet.Kind {
		case SAPeerLeaveRequest:
			leave = request
		case 0x20:
			drain = request
		case SAClientAuthoritativeDataUpdate:
			reload = request
		}
	}
	if leave.Kind != SAPeerLeaveRequest || drain.Kind != 0x20 || reload.Kind != SAClientAuthoritativeDataUpdate {
		t.Fatal("missing independently captured C0e/C20/C15 sequence")
	}
	return leave, drain, reload
}

func checkpointAuxiliaryMembershipBeforeLeave(t *testing.T) towerMembership {
	t.Helper()
	data, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261009-checkpoint-release/will-auxiliary-recipient-reset.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Packets []struct {
			Connection int                 `json:"connection"`
			Direction  string              `json:"direction"`
			Kind       SelectedAccountKind `json:"kind"`
			Body       string              `json:"schema_body_hex"`
		} `json:"packets"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	var membership towerMembership
	foundLeave := false
	for _, packet := range fixture.Packets {
		if packet.Connection != 2 {
			continue
		}
		if packet.Direction == "client_to_server" && packet.Kind == SAPeerLeaveRequest {
			foundLeave = true
			break
		}
		if packet.Direction != "server_to_client" || packet.Kind != SAReplicateMembership {
			continue
		}
		body, err := hex.DecodeString(packet.Body)
		if err != nil {
			t.Fatal(err)
		}
		delta, ok := decodeTowerMembership(body)
		if !ok {
			t.Fatal("invalid independent preleave membership")
		}
		mergeTowerMembership(&membership, delta)
	}
	if !foundLeave || membership.Revision != 13 {
		t.Fatal("missing independently captured preleave ledger")
	}
	for _, mask := range membership.Counters {
		if mask == nil || *mask != 1 {
			t.Fatal("native preleave connected/reserved/recipient mask is not1")
		}
	}
	return membership
}

func mergeCheckpointMembershipRows(t *testing.T, membership *towerMembership, rows []SelectedAccountResponse) {
	t.Helper()
	for _, row := range rows {
		if row.RowKind != SAReplicateMembership {
			continue
		}
		delta, ok := decodeTowerMembership(row.Body)
		if !ok {
			t.Fatal("invalid encoded checkpoint membership")
		}
		mergeTowerMembership(membership, delta)
	}
}

func checkpointAuxiliaryTrial(t *testing.T) (*activityInstance, *Session, *Session, *Session) {
	t.Helper()
	selection := installedStrikeActivities[300].Selection
	registry := NewRegistry()
	main := newPeerPublicationSession(t, registry, nil, "checkpoint-auxiliary")
	_, err := main.resourceActivity.selectActivity(selection)
	if err != nil {
		t.Fatal(err)
	}
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "owner", game.Definition{Activity: "will-of-crota", Source: `(function(ctx){ctx.on("seed",function(){ctx.state.scene="terrestrial";ctx.state.sceneEpoch=2;ctx.state.interrupted=true;});})`}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.Dispatch(t.Context(), game.Event{ID: "seed", Type: "seed"}); err != nil {
		t.Fatal(err)
	}
	a := &activityInstance{selection: selection, kind: "will-of-crota", game: runtime}
	main.activity = a
	primary, _ := admitGeneratedMissionForTest(t, main, "primary", selection)
	auxiliary, _ := admitGeneratedMissionForTest(t, main, "current-world", selection)
	primary.activity, primary.restorationSocket = a, 1
	auxiliary.activity, auxiliary.restorationSocket = a, 2
	auxiliary.outbound = make(chan outboundBatch, 8)
	auxiliary.lifetime = t.Context()
	t.Cleanup(func() {
		auxiliary.mu.Lock()
		auxiliary.stopSensorIdle()
		if auxiliary.selectedCore != nil {
			auxiliary.selectedCore.Publication.stop()
		}
		auxiliary.mu.Unlock()
	})
	a.sockets[0], a.sockets[1] = primary, auxiliary
	for index, session := range []*Session{primary, auxiliary} {
		token := [8]byte{7: byte(10 + index)}
		join := *session.resourceJoin
		join.ServiceToken = uint64(10 + index)
		session.serviceToken, session.resourceJoin = token, &join
		session.selectedCore.Join = join
		session.selectedCore.Published = true
		lease := main.activityServiceLeases[session.id]
		lease.Token = token
		main.activityServiceLeases[session.id] = lease
	}
	current := bubbleReference{Ordinal: 72, Index: 72, Hash: EmptyDefinitionHash}
	auxiliary.selectedCore.AuxiliaryScene = &worldReference{bubbleReference: current}
	auxiliary.towerBubble.current = &current
	auxiliary.towerBubble.epoch, auxiliary.towerBubble.sensorEpoch = 4, 3
	auxiliary.towerBubble.sensorOwner = 17
	auxiliary.towerBubble.sensorOwners[9] = bubbleSensorOwner{enabled: true, owner: 17, generation: 2}
	primary.towerBubble.epoch = 8
	c := &a.checkpoint
	c.serial = 42
	c.state = &sceneCheckpoint{scene: "terrestrial", sceneEpoch: 2, oldEpoch: 5, epoch: 6, current: worldReference{bubbleReference: current}, step: 1}
	c.verifySolo = func() bool { return true }
	t.Cleanup(func() { a.mu.Lock(); c.cancel(); a.mu.Unlock() })
	return a, main, primary, auxiliary
}

// Exercise actual generated serving and publication completion, not only helper
// preconditions. Each request uses the same authenticated test service lease.
func runCheckpointAuxiliaryRequest(t *testing.T, session *Session, request SelectedAccountRequest) []SelectedAccountResponse {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	session.conn = &storyPartialWriteConn{}
	session.cryptoReady, session.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
	done := make(chan error, 1)
	go func() { done <- session.handleGeneratedStory(ctx, request) }()
	var rows []SelectedAccountResponse
	for {
		select {
		case batch := <-session.outbound:
			rows = append(rows, feedbackBatchRows(t, batch)...)
			if err := finishStoryBatch(session, batch); err != nil {
				t.Fatal(err)
			}
		case err := <-done:
			if err != nil {
				t.Fatal(err)
			}
			return rows
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
}

// A replication timer can enqueue before Current's coupled scene response.
// Service every write until the handler returns, as the real writer does; the
// first queued batch is not necessarily the one the handler is waiting for.
func failCheckpointCurrentRequest(t *testing.T, session *Session, request SelectedAccountRequest) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	session.conn = &storyPartialWriteConn{fail: true}
	done := make(chan error, 1)
	go func() { done <- session.handleGeneratedStory(ctx, request) }()
	writes := 0
	for {
		select {
		case batch := <-session.outbound:
			session.mu.Lock()
			withdrawn := session.selectedCore.PeerWithdrawn
			session.mu.Unlock()
			if !withdrawn {
				t.Fatal("prepared Current admitted gameplay before its write")
			}
			writes++
			if err := finishStoryBatch(session, batch); !errors.Is(err, io.ErrClosedPipe) && !errors.Is(err, net.ErrClosed) {
				t.Fatal("expected Current transport failure", err)
			}
		case err := <-done:
			if writes == 0 || !errors.Is(err, io.ErrClosedPipe) && !errors.Is(err, net.ErrClosed) {
				t.Fatal("expected failed Current publication", err)
			}
			return
		case <-ctx.Done():
			t.Fatal("failed Current handler did not finish", ctx.Err())
		}
	}
}

func checkpointPrimaryAcquired(a *activityInstance, primary *Session) {
	c := &a.checkpoint
	c.state.step = 3
	c.release.Seen20 = true
	c.sourceOwner = 23
	primary.towerBubble.sensorEpoch = c.state.epoch
	primary.towerBubble.sensorOwners[9] = bubbleSensorOwner{enabled: true, owner: 23, generation: 2}
}

func TestCheckpointAuxiliaryNativePeerLeaveReloadSameTransport(t *testing.T) {
	a, main, primary, auxiliary := checkpointAuxiliaryTrial(t)
	leave, drain, reload := checkpointAuxiliaryPackets(t)
	old := auxiliary.selectedCore
	// The independent native preleave stream has connected/reserved/recipient
	// masks1/1/1. Scene-only withdrawal must not send the destructive1→0 view
	// transition captured from the failed build.
	nativeMembership := checkpointAuxiliaryMembershipBeforeLeave(t)
	for index, mask := range nativeMembership.Counters {
		old.Membership.Counters[index] = resourcePointer(*mask)
	}
	old.Membership.Slots[0].Authority.Identity[0] = 3
	old.Membership.Slots[0].Authority.Identity[3] = old.Join.ServiceToken
	manager := cloneMembershipDelta(old.Membership)
	old.Allocated = [entityMaskBytes]byte{0: 0xa0} // Independently reserve slots0 and2.
	old.Senses = map[StorySensorKey]StorySenseRecord{{0xfeedabcd, 1, 0}: {}}
	old.MissionAuthority = map[StorySensorKey]missionSensorState{{0xfeedabcd, 4, 0}: ObjectInitialState{Enabled: true}}
	join, lease := auxiliary.resourceJoin, main.activityServiceLeases[auxiliary.id]
	rows := runCheckpointAuxiliaryRequest(t, auxiliary, leave)
	fresh := auxiliary.selectedCore
	if fresh == nil || fresh == old || !fresh.PeerWithdrawn || auxiliary.resourceJoin != join || main.activityServiceLeases[auxiliary.id] != lease {
		t.Fatal("peer leave changed authentication or retained the old peer core")
	}
	if len(fresh.Senses) != 0 || len(fresh.MissionAuthority) != 0 || fresh.ClientSceneInitialized || auxiliary.towerBubble.sensorOwners[9].enabled {
		t.Fatal("withdrawal retained old peer gameplay")
	}
	if len(rows) != 2 || rows[0].RowKind != SASensorAuthUpdate || rows[1].RowKind != SAReplicateMembership {
		t.Fatal("withdrawal omitted source/membership publication")
	}
	withdrawn, ok := decodeTowerMembership(rows[1].Body)
	if !ok {
		t.Fatal("invalid encoded withdrawal membership")
	}
	mergeTowerMembership(&nativeMembership, withdrawn)
	for index, mask := range manager.Counters {
		if withdrawn.Counters[index] == nil || *withdrawn.Counters[index] != *mask || *fresh.Membership.Counters[index] != *mask || *nativeMembership.Counters[index] != *mask {
			t.Fatal("scene withdrawal retired the authenticated manager/view mask")
		}
	}
	if !reflect.DeepEqual(manager.Owner, fresh.Membership.Owner) || !reflect.DeepEqual(manager.Slots[0].Identity, fresh.Membership.Slots[0].Identity) ||
		!reflect.DeepEqual(manager.Slots[0].Authority.Identity, fresh.Membership.Slots[0].Authority.Identity) {
		t.Fatal("scene withdrawal changed admitted identity/profile bindings")
	}
	if fresh.Membership.Slots[0].Authority.Current.Index != -1 || fresh.Membership.Slots[0].Authority.Requested.Index != -1 {
		t.Fatal("retained manager still claims a scene")
	}
	for _, member := range fresh.Membership.Members {
		if member.Index != -1 || member.Group != -1 {
			t.Fatal("withdrawal retained a bubble member")
		}
	}
	state, wire := *a.checkpoint.state, primary.towerBubble
	if rows := runCheckpointAuxiliaryRequest(t, auxiliary, drain); len(rows) != 0 {
		t.Fatal("empty drain manufactured output")
	}
	if !reflect.DeepEqual(*a.checkpoint.state, state) || !reflect.DeepEqual(primary.towerBubble, wire) {
		t.Fatal("auxiliary drain altered primary release")
	}
	// Another independent native run acknowledged the withdrawn membership
	// before sending C15. This is authenticated revision bookkeeping, not a
	// sensed event or an admission of the new peer.
	ack := checkpointAuxiliaryCapturedAcknowledgement(t, auxiliary.serviceToken)
	if rows := runCheckpointAuxiliaryRequest(t, auxiliary, ack); len(rows) != 0 || !fresh.PeerWithdrawn {
		t.Fatal("membership acknowledgement published gameplay")
	}
	// A descriptive Requested is blocked until the primary's owned publication
	// has acquired its new source. It never restores gameplay by itself.
	if rows := runCheckpointAuxiliaryRequest(t, auxiliary, reload); len(rows) != 0 || !fresh.PeerWithdrawn {
		t.Fatal("pre-acquisition Requested admitted a peer")
	}
	checkpointPrimaryAcquired(a, primary)
	rows = runCheckpointAuxiliaryRequest(t, auxiliary, reload)
	mergeCheckpointMembershipRows(t, &nativeMembership, rows)
	if len(rows) == 0 || !fresh.PeerWithdrawn || fresh.ClientSceneInitialized || auxiliary.towerBubble.sensorOwners[9].enabled {
		t.Fatal("Requested did not preload separately from gameplay admission")
	}
	for _, row := range rows {
		if row.RowKind == 4 {
			t.Fatal("reload synthesized C03 authentication")
		}
	}
	authority, ok := decodeWorldAuthority(reload.Body)
	if !ok || authority.Requested == nil {
		t.Fatal("invalid independent reload fixture")
	}
	var body SchemaBitWriter
	body.WriteBit(true)
	writeWorldDelta(&body, worldAuthority{Current: authority.Requested, Requested: &worldReference{bubbleReference: bubbleReference{Index: -1, Ordinal: -1, Hash: EmptyDefinitionHash}}, State: resourcePointer(int8(5))})
	current := NewSelectedAccountRequest(auxiliary.serviceToken, SAClientAuthoritativeDataUpdate, body.Bytes(), 0)
	rows = runCheckpointAuxiliaryRequest(t, auxiliary, current)
	mergeCheckpointMembershipRows(t, &nativeMembership, rows)
	if fresh.PeerWithdrawn || !fresh.ClientSceneInitialized || !auxiliary.towerBubble.sensorOwners[9].enabled || len(a.checkpoint.auxiliaryReloads) != 0 {
		t.Fatal("owned committed Current did not restore new peer generation")
	}
	if auxiliary.resourceJoin != join || auxiliary.selectedCore != fresh {
		t.Fatal("reload replaced its authentication")
	}
	if auxiliary.towerBubble.sensorOwners[9].generation != 3 || fresh.MissionAuthority[StorySensorKey{0xfeedabcd, 4, 0}] != nil {
		t.Fatal("reload resurrected retired controller authority")
	}
	for index, mask := range manager.Counters {
		if nativeMembership.Counters[index] == nil || *nativeMembership.Counters[index] != *mask {
			t.Fatal("encoded withdraw/rejoin changed an admitted manager mask")
		}
	}
	if nativeMembership.Slots[0].Authority.Current == nil || nativeMembership.Slots[0].Authority.Current.Index != 72 {
		t.Fatal("encoded rejoin did not restore the independently requested Current")
	}
	// The manager's allocation reservations survive peer withdrawal. C13 must
	// allocate the first unreserved slot1, not regrant either slot0 or slot2.
	var allocation [4]byte
	binary.BigEndian.PutUint32(allocation[:], uint32(1)^0x80000000)
	grants := runCheckpointAuxiliaryRequest(t, auxiliary, NewSelectedAccountRequest(auxiliary.serviceToken, 0x13, allocation[:], 0))
	if len(grants) != 1 || grants[0].RowKind != 0 || len(grants[0].Body) != entityMaskBytes || grants[0].Body[0] != 0x40 {
		t.Fatal("same manager regranted a retained entity reservation")
	}
	for _, value := range grants[0].Body[1:] {
		if value != 0 {
			t.Fatal("C13 allocated unrelated slots")
		}
	}
	if fresh.Allocated[0] != 0xe0 {
		t.Fatal("new reservation did not join retained manager ledger")
	}
	// Old callbacks and timers cannot schedule the retired peer after reload.
	old.Publication.leaving = false
	old.Publication.pending.membership = resourcePointer(initialSelectedAccountMembership(old.Join))
	auxiliary.mu.Lock()
	auxiliary.scheduleSelectedAccountPublication(t.Context(), old)
	auxiliary.mu.Unlock()

	if old.Publication.timer != nil {
		t.Fatal("retired peer publication was scheduled")
	}
	beforeMembership, beforeWire := fresh.Membership, auxiliary.towerBubble
	stalePrepared := &selectedAccountPreparedPublication{finished: make(chan struct{})}
	stale := &selectedAccountPublicationReceipt{ctx: t.Context(), core: old, generation: auxiliary.resourceJoinGeneration, prepared: stalePrepared, finished: stalePrepared.finished, entryOnly: true}
	auxiliary.commitSelectedAccountPublication(stale)
	if !reflect.DeepEqual(fresh.Membership, beforeMembership) || !reflect.DeepEqual(auxiliary.towerBubble, beforeWire) || fresh.Publication.timer != nil {
		t.Fatal("old queued callback resurrected retired peer state")
	}

}

func TestCheckpointAuxiliaryWithdrawalPreservesRecipientLedger(t *testing.T) {
	for _, recipients := range []uint32{0, 0x81} {
		t.Run(fmt.Sprintf("recipients_%x", recipients), func(t *testing.T) {
			_, _, _, auxiliary := checkpointAuxiliaryTrial(t)
			leave, _, _ := checkpointAuxiliaryPackets(t)
			old := auxiliary.selectedCore
			old.Membership.Counters = [3]*uint32{resourcePointer(uint32(0x81)), resourcePointer(uint32(0x81)), resourcePointer(recipients)}
			before := cloneMembershipDelta(old.Membership)
			rows := runCheckpointAuxiliaryRequest(t, auxiliary, leave)
			fresh := auxiliary.selectedCore
			membership := cloneMembershipDelta(before)
			mergeCheckpointMembershipRows(t, &membership, rows)
			for index, mask := range before.Counters {
				if *membership.Counters[index] != *mask || fresh.Membership.Counters[index] == old.Membership.Counters[index] {
					t.Fatal("withdrawal changed or aliased the manager reservation/view ledger")
				}
			}
			if !reflect.DeepEqual(before.Owner, membership.Owner) || !reflect.DeepEqual(before.Slots[0].Identity, membership.Slots[0].Identity) ||
				!reflect.DeepEqual(before.Slots[0].Authority.Identity, membership.Slots[0].Authority.Identity) {
				t.Fatal("encoded withdrawal changed admitted manager identity")
			}
		})
	}
}

func TestCheckpointAuxiliaryWithdrawalRejectsLostMembership(t *testing.T) {
	for _, ambiguous := range []bool{false, true} {
		t.Run(fmt.Sprintf("ambiguous_%t", ambiguous), func(t *testing.T) {
			_, _, _, auxiliary := checkpointAuxiliaryTrial(t)
			core := auxiliary.selectedCore
			proof := auxiliary.prepareCheckpointAuxiliaryReload(t.Context(), core)
			if proof == nil {
				t.Fatal("missing owned checkpoint proof")
			}
			if ambiguous {
				core.Membership.Slots[1] = core.Membership.Slots[0]
				core.Membership.Counters[0] = resourcePointer(uint32(3))
			} else {
				core.Membership.Slots[0].Identity = nil
			}
			wire := auxiliary.towerBubble
			if err := auxiliary.withdrawCheckpointAuxiliaryPeer(t.Context(), proof); err == nil {
				t.Fatal("unowned membership authorized peer withdrawal")
			}
			if auxiliary.selectedCore != core || !reflect.DeepEqual(wire, auxiliary.towerBubble) || core.PeerWithdrawn {
				t.Fatal("rejected withdrawal changed peer authority")
			}
		})
	}
}

func checkpointAuxiliaryCapturedAcknowledgement(t *testing.T, token [8]byte) SelectedAccountRequest {
	t.Helper()
	data, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261009-checkpoint-release/will-auxiliary-membership-ack.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Packets []struct {
			Connection int                 `json:"connection"`
			Direction  string              `json:"direction"`
			Kind       SelectedAccountKind `json:"kind"`
			Body       string              `json:"schema_body_hex"`
		} `json:"packets"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	for _, packet := range fixture.Packets {
		if packet.Connection == 2 && packet.Direction == "client_to_server" && packet.Kind == SAMembershipAcknowledgement {
			body, err := hex.DecodeString(packet.Body)
			if err != nil || len(body) != 4 || binary.BigEndian.Uint32(body) != 15 {
				t.Fatal("invalid independent membership acknowledgement", err)
			}
			return NewSelectedAccountRequest(token, packet.Kind, body, 0)
		}
	}
	t.Fatal("missing independently captured auxiliary C24")
	return SelectedAccountRequest{}
}

func TestWithdrawnPeerAuthenticatedControlHandlers(t *testing.T) {
	// This covers every existing generated-core bookkeeping handler, including
	// retransmitted admission and manager allocation. Publication-bearing polls
	// remain valid control but cannot publish a retired scene or drain gameplay.
	for _, canceled := range []bool{false, true} {
		for _, kind := range []SelectedAccountKind{
			SAJoinRequest, SAActivityClientKeepaliveRequest, SAActivityClientRequestRefresh,
			SAClientIdentityUpdate, SAMembershipAcknowledgement, SASendClientHeartbeat,
			SARefreshInspirations, SAHighWater, SAConnectivityFailure,
			SAReportLagSwitch, SAConnectionQualityReport, 0x13,
		} {
			t.Run(fmt.Sprintf("kind_%02x/canceled_%t", kind, canceled), func(t *testing.T) {
				a, main, primary, auxiliary := checkpointAuxiliaryTrial(t)
				leave, _, _ := checkpointAuxiliaryPackets(t)
				runCheckpointAuxiliaryRequest(t, auxiliary, leave)
				if canceled {
					a.checkpoint.cancel()
				}
				core := auxiliary.selectedCore
				var body []byte
				switch kind {
				case SAJoinRequest:
					var err error
					body, err = core.Join.Marshal()
					if err != nil {
						t.Fatal(err)
					}
				case SAClientIdentityUpdate:
					body = core.Join.Identity.Marshal()
				case SAMembershipAcknowledgement:
					body = binary.BigEndian.AppendUint32(nil, core.Membership.Revision)
				case SAActivityClientRequestRefresh:
					body = binary.BigEndian.AppendUint32(nil, core.Membership.Revision)
					body = binary.BigEndian.AppendUint32(body, uint32(9)^0x80000000)
				case SASendClientHeartbeat:
					body = []byte{0} // Native optional telemetry absent.
				case SARefreshInspirations:
					body = binary.BigEndian.AppendUint32(nil, 0x80000000)
				case SAHighWater:
					body = make([]byte, 36)
				case 0x13:
					body = binary.BigEndian.AppendUint32(nil, uint32(1)^0x80000000)
				}
				before := a.game.Snapshot()
				wire := primary.towerBubble
				join, lease := auxiliary.resourceJoin, main.activityServiceLeases[auxiliary.id]
				rows := runCheckpointAuxiliaryRequest(t, auxiliary, NewSelectedAccountRequest(auxiliary.serviceToken, kind, body, 0))
				if auxiliary.selectedCore != core || auxiliary.resourceJoin != join || main.activityServiceLeases[auxiliary.id] != lease {
					t.Fatal("control replaced authentication or the withdrawn peer")
				}
				if !core.PeerWithdrawn || core.ClientSceneInitialized || auxiliary.towerBubble.sensorOwners[9].enabled || auxiliary.sensorIdle != nil || core.Publication.timer != nil {
					t.Fatal("control restored scene authority, startup or idle publication")
				}
				if !reflect.DeepEqual(before, a.game.Snapshot()) || !reflect.DeepEqual(wire, primary.towerBubble) {
					t.Fatal("authenticated control reached mission input or checkpoint authority")
				}
				for _, row := range rows {
					if row.RowKind != 0 && row.RowKind != 4 && row.RowKind != SAReplicateMembership {
						t.Fatalf("control published gameplay row %02x", row.RowKind)
					}
				}
				if kind == SAMembershipAcknowledgement && core.MembershipAcknowledged != core.Membership.Revision {
					t.Fatal("authenticated acknowledgement lost its revision")
				}
			})
		}
	}
}

func TestWithdrawnPeerControlValidationAndGameplayRejection(t *testing.T) {
	for _, kind := range []SelectedAccountKind{
		SAKind06, SAIncident, SAMembershipAcknowledgement, SAClientIdentityUpdate,
		SASendClientHeartbeat, SAActivityClientRequestRefresh, SAHighWater,
		SARefreshInspirations, 0x13, SARequestPeerReservation, SAReleasePeerReservation,
		0x19, 0x1a, 0x7f,
	} {
		t.Run(fmt.Sprintf("kind_%02x", kind), func(t *testing.T) {
			a, _, primary, auxiliary := checkpointAuxiliaryTrial(t)
			leave, _, _ := checkpointAuxiliaryPackets(t)
			runCheckpointAuxiliaryRequest(t, auxiliary, leave)
			before, wire := a.game.Snapshot(), primary.towerBubble
			request := NewSelectedAccountRequest(auxiliary.serviceToken, kind, nil, 0)
			if err := auxiliary.handleGeneratedStory(t.Context(), request); err == nil {
				t.Fatal("malformed, unknown or gameplay request admitted")
			}
			if !reflect.DeepEqual(before, a.game.Snapshot()) || !reflect.DeepEqual(wire, primary.towerBubble) || auxiliary.sensorIdle != nil || !auxiliary.selectedCore.PeerWithdrawn {
				t.Fatal("rejected control mutated gameplay")
			}
		})
	}
	for _, staleLease := range []bool{false, true} {
		t.Run(fmt.Sprintf("foreign_ack/stale_lease_%t", staleLease), func(t *testing.T) {
			_, main, _, auxiliary := checkpointAuxiliaryTrial(t)
			leave, _, _ := checkpointAuxiliaryPackets(t)
			runCheckpointAuxiliaryRequest(t, auxiliary, leave)
			ack := checkpointAuxiliaryCapturedAcknowledgement(t, auxiliary.serviceToken)
			if staleLease {
				main.resourceActivity.Generation++
			} else {
				ack.ServiceToken[7]++
			}
			if err := auxiliary.handleGeneratedStory(t.Context(), ack); err == nil {
				t.Fatal("foreign acknowledgement bypassed ordinary authentication")
			}
		})
	}
}

func TestCheckpointAuxiliaryReloadRejectsGameplayAndForeignOwners(t *testing.T) {
	for _, name := range []string{"nonempty", "foreign_source", "truncated", "foreign_token", "sensor", "incident", "serial", "generation", "primary_core", "selection", "lease_role", "lease_session", "source", "peer"} {
		t.Run(name, func(t *testing.T) {
			a, main, primary, auxiliary := checkpointAuxiliaryTrial(t)
			leave, drain, reload := checkpointAuxiliaryPackets(t)
			runCheckpointAuxiliaryRequest(t, auxiliary, leave)
			checkpointPrimaryAcquired(a, primary)
			request := drain
			switch name {
			case "nonempty":
				request.Body[1] = 1
			case "foreign_source":
				request.Body[0] = 0
			case "truncated":
				request.Body = request.Body[:len(request.Body)-1]
			case "foreign_token":
				request.ServiceToken[7]++
			case "sensor":
				request.Kind = SAKind06
			case "incident":
				request.Kind = SAIncident
			case "serial":
				a.checkpoint.serial++
			case "generation":
				auxiliary.resourceJoinGeneration++
			case "primary_core":
				copy := *primary.selectedCore
				primary.selectedCore = &copy
			case "selection":
				main.resourceActivity.Generation++
			case "lease_role":
				lease := main.activityServiceLeases[auxiliary.id]
				lease.Role = SelectedAccountTargetWorldStream
				main.activityServiceLeases[auxiliary.id] = lease
			case "lease_session":
				lease := main.activityServiceLeases[auxiliary.id]
				lease.Session = primary
				main.activityServiceLeases[auxiliary.id] = lease
			case "source", "peer":
				authority, _ := decodeWorldAuthority(reload.Body)
				if name == "source" {
					authority.Requested.Index = 88
				} else {
					authority.Requested.Peer = &worldPeer{Owner: 99}
				}
				var body SchemaBitWriter
				body.WriteBit(true)
				writeWorldDelta(&body, authority)
				request = NewSelectedAccountRequest(auxiliary.serviceToken, SAClientAuthoritativeDataUpdate, body.Bytes(), 0)
			}
			wire := primary.towerBubble
			if err := auxiliary.handleGeneratedStory(t.Context(), request); err == nil {
				t.Fatal("foreign or gameplay input admitted a withdrawn peer")
			}
			if !auxiliary.selectedCore.PeerWithdrawn || !reflect.DeepEqual(primary.towerBubble, wire) {
				t.Fatal("rejected input changed source authority")
			}
			auxiliary.closed.Store(true)
			auxiliary.cancelMissionCheckpoint()
			if a.checkpoint.state != nil {
				t.Fatal("real auxiliary loss did not cancel checkpoint")
			}
		})
	}
}

func TestCheckpointFailedPeerLeaveDoesNotReplaceState(t *testing.T) {
	a, _, _, auxiliary := checkpointAuxiliaryTrial(t)
	leave, _, _ := checkpointAuxiliaryPackets(t)
	core := auxiliary.selectedCore
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	core.Publication.ctx = ctx
	core.Publication.pending.globals = []SelectedAccountResponse{NewSelectedAccountResponse(auxiliary.serviceToken, 2, []byte{1})}
	auxiliary.conn = &storyPartialWriteConn{fail: true}
	auxiliary.cryptoReady, auxiliary.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
	done := make(chan error, 1)
	go func() { done <- auxiliary.handleGeneratedStory(ctx, leave) }()
	batch := nextStoryBatch(t, ctx, auxiliary)
	if err := finishStoryBatch(auxiliary, batch); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := awaitLeaveResult(t, ctx, done); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if auxiliary.selectedCore != core || len(a.checkpoint.auxiliaryReloads) != 0 {
		t.Fatal("failed old publication installed a replacement peer")
	}
	auxiliary.closed.Store(true)
	auxiliary.cancelMissionCheckpoint()
	if a.checkpoint.state != nil {
		t.Fatal("failed leave suppressed ownership-loss cancellation")
	}
}

func TestCheckpointAuxiliaryWithdrawalRetriesFrozenPublication(t *testing.T) {
	a, _, _, auxiliary := checkpointAuxiliaryTrial(t)
	leave, _, _ := checkpointAuxiliaryPackets(t)
	auxiliary.conn = &storyPartialWriteConn{fail: true}
	auxiliary.cryptoReady, auxiliary.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
	done := make(chan error, 1)
	go func() { done <- auxiliary.handleGeneratedStory(t.Context(), leave) }()
	first := nextStoryBatch(t, t.Context(), auxiliary)
	rows := feedbackBatchRows(t, first)
	if err := finishStoryBatch(auxiliary, first); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := awaitLeaveResult(t, t.Context(), done); err == nil {
		t.Fatal("failed withdrawal was reported as committed")
	}
	fresh, wire := auxiliary.selectedCore, auxiliary.towerBubble
	proof := a.checkpoint.auxiliaryReloads[auxiliary]
	if proof.withdrawal.written || proof.withdrawal.enqueued || !fresh.PeerWithdrawn {
		t.Fatal("failed withdrawal admitted peer")
	}
	auxiliary.conn = &storyPartialWriteConn{}
	go func() { done <- auxiliary.handleGeneratedStory(t.Context(), leave) }()
	retry := nextStoryBatch(t, t.Context(), auxiliary)
	retried := feedbackBatchRows(t, retry)
	if len(retried) != len(rows) {
		t.Fatal("changed withdrawal row count")
	}
	for i, row := range rows {
		if row.RowKind != retried[i].RowKind || !reflect.DeepEqual(row.Body, retried[i].Body) {
			t.Fatal("retry changed frozen withdrawal")
		}
	}
	if err := finishStoryBatch(auxiliary, retry); err != nil {
		t.Fatal(err)
	}
	if err := awaitLeaveResult(t, t.Context(), done); err != nil {
		t.Fatal(err)
	}
	if auxiliary.selectedCore != fresh || !proof.withdrawal.written || auxiliary.towerBubble.sensorSequence != wire.sensorSequence || auxiliary.towerBubble.sensorOwners != wire.sensorOwners {
		t.Fatal("retry replaced peer or reserved a new source/clock")
	}
}

func TestCheckpointAuxiliaryCanceledWaiterCannotUndoCompletedWithdrawal(t *testing.T) {
	a, _, _, auxiliary := checkpointAuxiliaryTrial(t)
	leave, drain, _ := checkpointAuxiliaryPackets(t)
	auxiliary.conn = &storyPartialWriteConn{}
	auxiliary.cryptoReady, auxiliary.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- auxiliary.handleGeneratedStory(ctx, leave) }()
	batch := nextStoryBatch(t, t.Context(), auxiliary)
	cancel()
	if err := awaitLeaveResult(t, t.Context(), done); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	fresh := auxiliary.selectedCore
	if err := finishStoryBatch(auxiliary, batch); err != nil {
		t.Fatal(err)
	}
	if err := auxiliary.handleGeneratedStory(t.Context(), drain); err != nil {
		t.Fatal(err)
	}
	if auxiliary.selectedCore != fresh || !a.checkpoint.auxiliaryReloads[auxiliary].withdrawal.written || auxiliary.sensorIdle != nil {
		t.Fatal("writer completion lost withdrawal or restored idle")
	}
}

func TestCheckpointCanceledReloadDoesNotAdmitGameplay(t *testing.T) {
	for _, kind := range []SelectedAccountKind{SAKind06, SAIncident, SAClientAuthoritativeDataUpdate} {
		t.Run(fmt.Sprint(kind), func(t *testing.T) {
			a, _, _, auxiliary := checkpointAuxiliaryTrial(t)
			leave, _, reload := checkpointAuxiliaryPackets(t)
			runCheckpointAuxiliaryRequest(t, auxiliary, leave)
			a.mu.Lock()
			a.checkpoint.cancel()
			a.mu.Unlock()
			reload.Kind = kind
			if err := auxiliary.handleGeneratedStory(t.Context(), reload); err == nil {
				t.Fatal("canceled operation admitted a withdrawn peer")
			}
			if !auxiliary.selectedCore.PeerWithdrawn || auxiliary.sensorIdle != nil {
				t.Fatal("cancel restored old peer gameplay")
			}
		})
	}
}

func TestCheckpointAuxiliaryFailedCurrentDoesNotAdmitGameplay(t *testing.T) {
	a, _, primary, auxiliary := checkpointAuxiliaryTrial(t)
	leave, drain, reload := checkpointAuxiliaryPackets(t)
	runCheckpointAuxiliaryRequest(t, auxiliary, leave)
	runCheckpointAuxiliaryRequest(t, auxiliary, drain)
	checkpointPrimaryAcquired(a, primary)
	runCheckpointAuxiliaryRequest(t, auxiliary, reload)
	authority, _ := decodeWorldAuthority(reload.Body)
	var body SchemaBitWriter
	body.WriteBit(true)
	writeWorldDelta(&body, worldAuthority{Current: authority.Requested, State: resourcePointer(int8(5))})
	request := NewSelectedAccountRequest(auxiliary.serviceToken, SAClientAuthoritativeDataUpdate, body.Bytes(), 0)
	failCheckpointCurrentRequest(t, auxiliary, request)
	if !auxiliary.selectedCore.PeerWithdrawn || auxiliary.sensorIdle != nil {
		t.Fatal("failed Current publication admitted gameplay")
	}
	request.Kind = SAKind06
	if err := auxiliary.handleGeneratedStory(t.Context(), request); err == nil {
		t.Fatal("failed source publication admitted sensors")
	}
	auxiliary.closed.Store(true)
	auxiliary.cancelMissionCheckpoint()
	if a.checkpoint.state != nil {
		t.Fatal("failed reload transport loss retained checkpoint")
	}
}
