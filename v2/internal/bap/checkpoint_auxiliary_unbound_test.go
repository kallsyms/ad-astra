package bap

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"reflect"
	"sync/atomic"
	"testing"
	"time"
)

type queenAuxiliaryPacket struct {
	Connection int
	Frame      int
	Kind       string
	BodyHex    string `json:"body_hex"`
	BodySHA256 string `json:"body_sha256"`
}

func queenAuxiliaryPackets(t *testing.T) map[int]queenAuxiliaryPacket {
	t.Helper()
	raw, err := os.ReadFile("testdata/queen-checkpoint-auxiliary-reentry.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Source  string `json:"source_prefix_sha256"`
		Records []queenAuxiliaryPacket
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Source != "efd5a8f11c887a704acc2b4e47bb6aa83558e5a1d8426edcc2bc17b909d0c959" || len(fixture.Records) != 7 {
		t.Fatal("Queen auxiliary capture provenance changed")
	}
	packets := make(map[int]queenAuxiliaryPacket)
	for _, packet := range fixture.Records {
		packets[packet.Frame] = packet
	}
	return packets
}

func (packet queenAuxiliaryPacket) request(t *testing.T, s *Session) SelectedAccountRequest {
	t.Helper()
	body, err := hex.DecodeString(packet.BodyHex)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(body)) != packet.BodySHA256 {
		t.Fatal("Queen auxiliary body changed", packet.Frame, err)
	}
	var kind uint32
	if _, err := fmt.Sscanf(packet.Kind, "%x", &kind); err != nil {
		t.Fatal(err)
	}
	return NewSelectedAccountRequest(s.serviceToken, SelectedAccountKind(kind), body, 0)
}

// Publication belongs to the connection context. A short-lived test-call
// context would cancel the fresh manager coordinator before its next request.
func runQueenAuxiliaryAccountRequest(t *testing.T, source *Session, request SelectedAccountRequest) {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- source.handleSelectedAccount(source.lifetime, Plaintext{Payload: request.Marshal()}) }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("ordinary selected-account request did not finish")
	}
}

func queenAuxiliaryCurrent(t *testing.T, s *Session, reference *worldReference) {
	t.Helper()
	// The original Current peer profile is private. Project only its exact
	// typed scene tuple through ordinary admission; no native body is rebound.
	var writer SchemaBitWriter
	writer.WriteBit(true)
	writeWorldDelta(&writer, worldAuthority{Current: &worldReference{bubbleReference: reference.bubbleReference}})
	runQueenAuxiliaryAccountRequest(t, s, NewSelectedAccountRequest(s.serviceToken, SAClientAuthoritativeDataUpdate, writer.Bytes(), 0))
}

func queenUnboundCheckpointTrial(t *testing.T) playerLifecycleTrial {
	trial, _ := queenUnboundCheckpointTrialCount(t, 1)
	return trial
}

func queenUnboundCheckpointTrialCount(t *testing.T, count int) (playerLifecycleTrial, []*Session) {
	t.Helper()
	// Match normal admission: resolve one-time package metadata before the
	// existing per-request deadline (also used by checkpointWipeSession).
	if _, err := loadPackageScenes(); err != nil {
		t.Fatal(err)
	}
	trial := queenPlayerLifecycleTrial(t)
	packet := queenAuxiliaryPackets(t)[1986]
	authority, ok := decodeWorldAuthority(packet.request(t, trial.world).Body)
	if !ok || authority.Current != nil || authority.Requested == nil || authority.Requested.Index != 32 ||
		authority.Requested.Hash != 0xee9a1f90 || authority.Flags == nil || *authority.Flags != 6 {
		t.Fatal("captured source lost its exact same-slice preload")
	}
	queenAuxiliaryCurrent(t, trial.primary, authority.Requested)
	queenAuxiliaryCurrent(t, trial.world, authority.Requested)
	sources := []*Session{trial.world}
	for len(sources) < count {
		world, _ := admitTriggerReporter(t, trial.main, fmt.Sprintf("%s-world%d", t.Name(), len(sources)), uint64(902+len(sources)))
		runQueenAuxiliaryAccountRequest(t, world, NewSelectedAccountRequest(world.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
		public := &worldReference{bubbleReference: bubbleReference{Ordinal: 224, Index: 224, Hash: EmptyDefinitionHash, Kind: 1}}
		queenAuxiliaryCurrent(t, world, public)
		// Original conn2 owns224 while conn3 owns32. Describing foreign
		// Current32 must not turn conn2 into a second simulation owner32.
		var context SchemaBitWriter
		context.WriteBit(true)
		writeWorldDelta(&context, worldAuthority{
			Current:   &worldReference{bubbleReference: authority.Requested.bubbleReference, Peer: &worldPeer{Role: 2, Owner: trial.world.selectedCore.Join.ServiceToken}},
			Requested: &worldReference{bubbleReference: public.bubbleReference, Peer: &worldPeer{Role: 2, Owner: world.selectedCore.Join.ServiceToken}},
		})
		runQueenAuxiliaryAccountRequest(t, world, NewSelectedAccountRequest(world.serviceToken, SAClientAuthoritativeDataUpdate, context.Bytes(), 0))
		sources = append(sources, world)
	}
	trial.sense(t, "2506")
	trial.death(t, trial.world)
	trial.stopCountdown(t)
	runPostResetCheckpointAction(t, trial.primary, func() error {
		trial.activity.mu.Lock()
		defer trial.activity.mu.Unlock()
		return trial.activity.checkpoint.beginNow(t.Context(), trial.activity, trial.primary)
	})
	if trial.activity.checkpoint.state == nil || trial.activity.checkpoint.state.step != 1 || trial.world.activity != nil || trial.world.restorationSocket != 0 {
		t.Fatal("real unbound Queen death did not begin its owned checkpoint")
	}
	return trial, sources
}

// These are unchanged original primary C15/C20 schema bodies. Their independent
// reset/slice ticks establish this test operation normally; no fresh Current,
// Goal0, player state or eventual recovery is fabricated by this prefix.
func queenAuxiliaryPrimaryAcquisition(t *testing.T, trial playerLifecycleTrial) {
	t.Helper()
	if err := queenAuxiliaryPrimaryAcquisitionResult(t, trial); err != nil {
		t.Fatal(err)
	}
}

func queenAuxiliaryPrimaryAcquisitionResult(t *testing.T, trial playerLifecycleTrial) error {
	t.Helper()
	var firstError error
	for _, packet := range queenCheckpointPackets(t) {
		body, err := hex.DecodeString(packet.BodyHex)
		if err != nil {
			t.Fatal(err)
		}
		var kind uint32
		if _, err := fmt.Sscanf(packet.Kind, "0x%x", &kind); err != nil {
			t.Fatal(err)
		}
		request := NewSelectedAccountRequest(trial.primary.serviceToken, SelectedAccountKind(kind), body, 0)
		if err := trial.primary.handleSelectedAccount(t.Context(), Plaintext{Payload: request.Marshal()}); err != nil {
			if packet.Frame < 1634 {
				t.Fatal("primary failed before auxiliary continuation", packet.Frame, err)
			}
			if firstError == nil {
				firstError = err
			}
		}
	}
	if trial.activity.checkpoint.state == nil || trial.activity.checkpoint.state.step != 3 || trial.activity.checkpoint.pending != nil {
		t.Fatal("actual sparse primary prefix did not complete exactly its acquisition")
	}
	return firstError
}

func TestCheckpointQueenUnboundOwnerReloadKeepsContextSourceSeparate(t *testing.T) {
	trial, sources := queenUnboundCheckpointTrialCount(t, 2)
	packets := queenAuxiliaryPackets(t)
	before := trial.activity.game.Snapshot()
	contextSource := sources[1]
	if contextSource.selectedCore.AuxiliaryScene == nil || contextSource.selectedCore.AuxiliaryScene.Index != 224 || contextSource.towerBubble.current.Index != 32 {
		t.Fatal("fixture lost the native foreign-current/owned-target split")
	}
	contextCore := contextSource.selectedCore
	runQueenAuxiliaryAccountRequest(t, contextSource, packets[1973].request(t, contextSource))
	runQueenAuxiliaryAccountRequest(t, contextSource, packets[1977].request(t, contextSource))
	receipt := contextSource.selectedDeparture
	if receipt == nil || receipt.core != contextCore || receipt.owner != trial.main || contextSource.resourceJoin != nil || contextSource.selectedCore != nil {
		t.Fatal("context source did not complete its own ordinary leave")
	}
	request := packets[1989].request(t, contextSource)
	descriptive, ok := decodeWorldAuthority(request.Body)
	if !ok || descriptive.Current != nil || descriptive.Requested == nil || descriptive.Requested.Index != 32 ||
		descriptive.Flags == nil || *descriptive.Flags != 6 || descriptive.Requested.Peer == nil ||
		descriptive.Requested.Peer.Role != 0 || descriptive.Requested.Peer.Owner != 0 || len(descriptive.Requested.Peer.Record) != 0 {
		t.Fatal("captured context tail gained fresh authority")
	}
	beforeTail := contextSource.Snapshot()
	membership, allocated := cloneMembershipDelta(contextCore.Membership), contextCore.Allocated
	trial.main.mu.Lock()
	lease := trial.main.activityServiceLeases[contextSource.id]
	trial.main.mu.Unlock()
	// This exact post-leave cache snapshot is valid inert feedback. Its
	// foreign Current history still cannot grant another source's reset.
	if err := contextSource.handleSelectedAccount(contextSource.lifetime, Plaintext{Payload: request.Marshal()}); err != nil {
		t.Fatal("descriptive context tail rejected after completed leave", err)
	}
	trial.main.mu.Lock()
	leaseUnchanged := trial.main.activityServiceLeases[contextSource.id] == lease
	trial.main.mu.Unlock()
	_, retained := trial.activity.checkpoint.auxiliaryReloads[contextSource]
	publication := &contextCore.Publication
	if contextSource.selectedCore != nil || contextSource.resourceJoin != nil || contextSource.selectedDeparture != receipt ||
		contextSource.activity != nil || contextSource.restorationSocket != 0 || retained || !leaseUnchanged ||
		!reflect.DeepEqual(beforeTail, contextSource.Snapshot()) || len(contextSource.outbound) != 0 ||
		contextCore.Allocated != allocated || !reflect.DeepEqual(contextCore.Membership, membership) ||
		publication.timer != nil || publication.continuation != nil || publication.prepared != nil {
		t.Fatal("foreign Current borrowed another manager's source checkpoint authority")
	}
	for _, source := range sources[:1] {
		leave, requested := 1985, 1986
		runQueenAuxiliaryAccountRequest(t, source, packets[leave].request(t, source))
		request := packets[requested].request(t, source)
		authority, ok := decodeWorldAuthority(request.Body)
		if !ok || authority.Current != nil || authority.Requested == nil || authority.Requested.Index != 32 || authority.Requested.Hash != 0xee9a1f90 || len(authority.ResetState) != 0 || len(authority.SliceTransitionState) != 0 {
			t.Fatal("original reentry gained Current/reset/slice completion", requested)
		}
		runQueenAuxiliaryAccountRequest(t, source, request)
		runQueenAuxiliaryAccountRequest(t, source, request)
		pending := trial.activity.checkpoint.auxiliaryReloads[source].requested
		if pending == nil || pending.applied || pending.prepared != nil || source.selectedCore.ClientSceneInitialized || !source.selectedCore.PeerWithdrawn {
			t.Fatal("one-shot Requested was lost or admitted before primary acquisition")
		}
		request.Body[0] ^= 1
		if bytes.Equal(request.Body, pending.request.Body) {
			t.Fatal("retained request aliases its incoming byte slice")
		}
	}
	queenAuxiliaryPrimaryAcquisition(t, trial)
	for _, source := range sources[:1] {
		pending := trial.activity.checkpoint.auxiliaryReloads[source].requested
		if pending == nil || pending.prepared == nil || !pending.prepared.written || !pending.applied {
			t.Fatal("one-shot intent required a native resend after primary whole write")
		}
		core := source.selectedCore
		group, found := core.localMembershipGroup()
		if !found || core.Membership.Slots[group].Authority.Requested == nil || core.Membership.Slots[group].Authority.Requested.Index != 32 ||
			core.ClientSceneInitialized || !core.PeerWithdrawn || source.activity != nil || source.restorationSocket != 0 || source.towerBubble.sensorOwners[4].enabled {
			t.Fatal("preload lost its target or manufactured source/mission authority")
		}
		revision := core.Membership.Revision
		requested := 1986
		runQueenAuxiliaryAccountRequest(t, source, packets[requested].request(t, source))
		if core.Membership.Revision != revision || trial.activity.checkpoint.auxiliaryReloads[source].requested != pending {
			t.Fatal("duplicate after whole preload reapplied or lost its served receipt")
		}
	}
	if !reflect.DeepEqual(before, trial.activity.game.Snapshot()) || len(trial.events(t, "strike.checkpoint.retry")) != 0 {
		t.Fatal("descriptive auxiliary preload bypassed primary completion/fresh-player gates")
	}
}

func TestCheckpointAuxiliaryResumeDoesNotWaitForUnrelatedActivityPublisher(t *testing.T) {
	trial := queenUnboundCheckpointTrial(t)
	trial.activity.mu.Lock()
	done := make(chan error, 1)
	go func() { done <- trial.primary.resumePendingMissionPublications(context.Background()) }()
	select {
	case err := <-done:
		trial.activity.mu.Unlock()
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		trial.activity.mu.Unlock()
		<-done
		t.Fatal("ordinary resume blocked behind an unrelated activity publisher")
	}
}

func queenAuxiliaryRetain(t *testing.T, trial playerLifecycleTrial) *checkpointAuxiliaryRequested {
	t.Helper()
	packets := queenAuxiliaryPackets(t)
	runQueenAuxiliaryAccountRequest(t, trial.world, packets[1973].request(t, trial.world))
	runQueenAuxiliaryAccountRequest(t, trial.world, packets[1989].request(t, trial.world))
	pending := trial.activity.checkpoint.auxiliaryReloads[trial.world].requested
	if pending == nil {
		t.Fatal("missing captured one-shot request")
	}
	return pending
}

type checkpointAuxiliaryFaultConn struct {
	net.Conn
	fail     atomic.Bool
	failures atomic.Uint32
	writes   atomic.Uint32
	closes   atomic.Uint32
}

func (c *checkpointAuxiliaryFaultConn) Write(body []byte) (int, error) {
	c.writes.Add(1)
	if c.fail.Load() {
		c.failures.Add(1)
		return len(body) / 2, io.ErrClosedPipe
	}
	return len(body), nil
}

// This one source uses the same production constructor/handlers but a manually
// serviced writer, so the test can hold an actual frozen outbound batch before
// running Session.writer. No live queue or goroutine is replaced underneath it.
func queenManualAuxiliaryTrial(t *testing.T) playerLifecycleTrial {
	t.Helper()
	if _, err := loadPackageScenes(); err != nil {
		t.Fatal(err)
	}
	trial := queenPlayerLifecycleTrial(t)
	packets := queenAuxiliaryPackets(t)
	runQueenAuxiliaryAccountRequest(t, trial.world, packets[1985].request(t, trial.world))
	source := &Session{id: t.Name() + "-manual", role: "activity", server: trial.main.server,
		authenticatedAccountID: trial.main.authenticatedAccountID, lifetime: t.Context(), outbound: make(chan outboundBatch, 8),
		conn: &storyPartialWriteConn{}, cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	trial.main.server.Registry.register(source)
	if err := source.issueActivityServiceLease(nil); err != nil {
		t.Fatal(err)
	}
	account, character, err := trial.main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	accountKey, err := parseHexUint64(account.ParentKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	characterKey, err := parseHexUint64(character.RuntimeKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	token := source.currentServiceToken()
	join := SelectedAccountJoin{ServiceToken: binary.BigEndian.Uint64(token[:]), Identity: SelectedAccountJoinIdentity{
		AccountKey: accountKey, CharacterKey: characterKey, HardwareID: [8]byte{1, 2, 3, 4, 5, 6, 7, 8}, ConnectionIdentity: 903}}
	body, err := join.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	request := NewSelectedAccountRequest(token, SAJoinRequest, body, 0)
	if err := source.observeResourceJoin(t.Context(), request.Marshal()); err != nil {
		t.Fatal(err)
	}
	runCheckpointExpiryRequest(t, source, request)
	runCheckpointExpiryRequest(t, source, NewSelectedAccountRequest(token, SASendClientHeartbeat, []byte{0}, 0))
	authority, ok := decodeWorldAuthority(packets[1986].request(t, source).Body)
	if !ok || authority.Requested == nil {
		t.Fatal("missing independent target tuple")
	}
	queenAuxiliaryCurrent(t, trial.primary, authority.Requested)
	var current SchemaBitWriter
	current.WriteBit(true)
	writeWorldDelta(&current, worldAuthority{Current: &worldReference{bubbleReference: authority.Requested.bubbleReference}})
	runCheckpointExpiryRequest(t, source, NewSelectedAccountRequest(token, SAClientAuthoritativeDataUpdate, current.Bytes(), 0))
	trial.world = source
	trial.sense(t, "2506")
	trial.death(t, source)
	trial.stopCountdown(t)
	runPostResetCheckpointAction(t, trial.primary, func() error {
		trial.activity.mu.Lock()
		defer trial.activity.mu.Unlock()
		return trial.activity.checkpoint.beginNow(t.Context(), trial.activity, trial.primary)
	})
	runCheckpointExpiryRequest(t, source, packets[1985].request(t, source))
	if err := source.handleSelectedAccount(source.lifetime, Plaintext{Payload: packets[1986].request(t, source).Marshal()}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { source.retireSelectedAccountCore() })
	return trial
}

func TestCheckpointUnboundQueuedPreloadUsesActualWriterOwnershipGuards(t *testing.T) {
	for _, change := range []string{"valid_busy_activity", "cancel", "source_replacement", "primary_replacement"} {
		t.Run(change, func(t *testing.T) {
			trial := queenManualAuxiliaryTrial(t)
			primaryDone := make(chan error, 1)
			go func() {
				for _, packet := range queenCheckpointPackets(t) {
					if packet.Frame > 1634 {
						break
					}
					body, err := hex.DecodeString(packet.BodyHex)
					if err != nil {
						primaryDone <- err
						return
					}
					var kind uint32
					if _, err := fmt.Sscanf(packet.Kind, "0x%x", &kind); err != nil {
						primaryDone <- err
						return
					}
					request := NewSelectedAccountRequest(trial.primary.serviceToken, SelectedAccountKind(kind), body, 0)
					if err := trial.primary.handleSelectedAccount(trial.primary.lifetime, Plaintext{Payload: request.Marshal()}); err != nil {
						primaryDone <- err
						return
					}
				}
				primaryDone <- nil
			}()
			var held outboundBatch
			select {
			case held = <-trial.world.outbound:
			case err := <-primaryDone:
				t.Fatal("primary returned without queued preload", err)
			case <-time.After(10 * time.Second):
				t.Fatal("missing frozen auxiliary preload")
			}
			pending := trial.activity.checkpoint.auxiliaryReloads[trial.world].requested
			if pending == nil || pending.prepared == nil || !pending.prepared.enqueued || pending.prepared.written {
				t.Fatal("test did not hold the actual uncommitted preload receipt")
			}
			connection := &checkpointAuxiliaryFaultConn{}
			trial.world.conn = connection
			switch change {
			case "valid_busy_activity":
				trial.activity.mu.Lock()
			case "cancel":
				trial.activity.mu.Lock()
				trial.activity.checkpoint.cancel()
				trial.activity.mu.Unlock()
			case "source_replacement":
				trial.world.mu.Lock()
				copy := *trial.world.selectedCore
				trial.world.selectedCore = &copy
				trial.world.mu.Unlock()
			case "primary_replacement":
				trial.primary.mu.Lock()
				copy := *trial.primary.selectedCore
				trial.primary.selectedCore = &copy
				trial.primary.mu.Unlock()
			}
			writerContext, cancelWriter := context.WithCancel(t.Context())
			writerDone := make(chan struct{})
			trial.world.outbound <- held
			go func() { defer close(writerDone); trial.world.writer(writerContext) }()
			select {
			case err := <-held.done:
				if change == "valid_busy_activity" {
					trial.activity.mu.Unlock()
					if err != nil || connection.writes.Load() != 1 || !pending.prepared.written {
						t.Fatal("valid write depended on acquiring the busy activity lock", err)
					}
				} else if err == nil || connection.writes.Load() != 0 || pending.prepared.written {
					t.Fatal("retired queued preload wrote stale bytes or acquired a receipt", err)
				}
			case <-time.After(10 * time.Second):
				if change == "valid_busy_activity" {
					trial.activity.mu.Unlock()
				}
				cancelWriter()
				t.Fatal("actual writer did not resolve the held preload")
			}
			cancelWriter()
			<-writerDone
			select {
			case err := <-primaryDone:
				if change == "valid_busy_activity" && err != nil {
					t.Fatal(err)
				}
			case <-time.After(10 * time.Second):
				t.Fatal("primary did not finish its original preload waiter")
			}
		})
	}
}

func (c *checkpointAuxiliaryFaultConn) SetWriteDeadline(time.Time) error { return nil }
func (c *checkpointAuxiliaryFaultConn) Close() error {
	c.closes.Add(1)
	return nil
}

func queenAuxiliaryFailPreload(t *testing.T) (playerLifecycleTrial, *checkpointAuxiliaryRequested, *checkpointAuxiliaryFaultConn) {
	t.Helper()
	trial := queenUnboundCheckpointTrial(t)
	pending := queenAuxiliaryRetain(t, trial)
	// Supply this manager's independent source-release fence before primary
	// acquisition; it cannot itself admit a scene or play the retained intent.
	runQueenAuxiliaryAccountRequest(t, trial.world, queenAuxiliaryPackets(t)[1977].request(t, trial.world))
	// C0e's whole receipt has drained the old writer, publication timer and
	// sensor idle. This withdrawn manager has no other writer demand here.
	connection := &checkpointAuxiliaryFaultConn{}
	connection.fail.Store(true)
	trial.world.conn = connection
	if err := queenAuxiliaryPrimaryAcquisitionResult(t, trial); err == nil || connection.failures.Load() == 0 {
		t.Fatal("expected retained auxiliary half-write failure", err)
	}
	if pending.prepared == nil || pending.prepared.written || !pending.applied || trial.world.selectedCore.ClientSceneInitialized || !trial.world.selectedCore.PeerWithdrawn {
		t.Fatal("failed auxiliary preload acquired a write or scene receipt")
	}
	return trial, pending, connection
}

func TestCheckpointQueenUnboundRequestedPartialWriteRetriesOneFrozenPublication(t *testing.T) {
	trial, pending, connection := queenAuxiliaryFailPreload(t)
	core := trial.world.selectedCore
	revision := core.Membership.Revision
	rows := clonePublicationRows(pending.prepared.rows)
	connection.fail.Store(false)
	if err := trial.primary.resumePendingMissionPublications(t.Context()); err != nil {
		t.Fatal(err)
	}
	if !pending.prepared.written || core.Membership.Revision != revision || !reflect.DeepEqual(rows, pending.prepared.rows) {
		t.Fatal("ordinary continuation reapplied Requested or changed frozen payloads")
	}
	if core.ClientSceneInitialized || !core.PeerWithdrawn || trial.activity.checkpoint.state.step != 3 || len(trial.events(t, "strike.checkpoint.retry")) != 0 {
		t.Fatal("auxiliary whole write bypassed actual Current/fresh player")
	}
}

func TestCheckpointQueenUnboundRequestedRetiresOnCancelOrChangedOwner(t *testing.T) {
	for _, change := range []string{"cancel", "primary_core", "primary_lease", "source_lease", "source_epoch", "source_core", "scene_epoch", "current_reference", "selection"} {
		t.Run(change, func(t *testing.T) {
			trial, pending, connection := queenAuxiliaryFailPreload(t)
			core := trial.world.selectedCore
			prepared := pending.prepared
			before := trial.activity.game.Snapshot()
			trial.activity.mu.Lock()
			switch change {
			case "cancel":
				trial.activity.checkpoint.cancel()
			case "primary_core":
				copy := *trial.primary.selectedCore
				trial.primary.selectedCore = &copy
			case "primary_lease":
				lease := trial.main.activityServiceLeases[trial.primary.id]
				lease.Generation++
				trial.main.activityServiceLeases[trial.primary.id] = lease
			case "source_lease":
				lease := trial.main.activityServiceLeases[trial.world.id]
				lease.Token[0] ^= 1
				trial.main.activityServiceLeases[trial.world.id] = lease
			case "source_epoch":
				trial.world.towerBubble.sensorEpoch++
			case "source_core":
				copy := *core
				trial.world.selectedCore = &copy
			case "scene_epoch":
				trial.activity.checkpoint.state.sceneEpoch++
			case "current_reference":
				trial.activity.checkpoint.state.current.Hash++
			case "selection":
				trial.main.resourceActivity.Selection = towerActivity
			}
			trial.activity.mu.Unlock()
			connection.fail.Store(false)
			if err := trial.primary.resumePendingMissionPublications(t.Context()); err != nil {
				t.Fatal(err)
			}
			trial.world.commitSelectedAccountPublication(&selectedAccountPublicationReceipt{
				ctx: t.Context(), core: core, generation: trial.world.resourceJoinGeneration, prepared: prepared, finished: prepared.finished,
			})
			if !pending.retired.Load() || prepared.written || trial.world.selectedCore.ClientSceneInitialized || !trial.world.selectedCore.PeerWithdrawn || !reflect.DeepEqual(before, trial.activity.game.Snapshot()) {
				t.Fatal("changed operation or old queued receipt resurrected a failed auxiliary preload")
			}
		})
	}
}

func TestCheckpointQueenUnboundActualCurrentSupersedesFailedRequested(t *testing.T) {
	trial, pending, connection := queenAuxiliaryFailPreload(t)
	core := trial.world.selectedCore
	prepared := pending.prepared
	connection.fail.Store(false)
	proof := trial.activity.checkpoint.auxiliaryReloads[trial.world]
	var body SchemaBitWriter
	body.WriteBit(true)
	writeWorldDelta(&body, worldAuthority{
		Current:   &worldReference{bubbleReference: proof.current},
		Requested: &worldReference{bubbleReference: bubbleReference{Ordinal: -1, Index: -1, Hash: EmptyDefinitionHash}},
		State:     resourcePointer(int8(5)),
	})
	runQueenAuxiliaryAccountRequest(t, trial.world, NewSelectedAccountRequest(trial.world.serviceToken, SAClientAuthoritativeDataUpdate, body.Bytes(), 0))
	if !pending.retired.Load() || core.PeerWithdrawn || !core.ClientSceneInitialized || trial.world.activity != nil || trial.world.restorationSocket != 0 || len(trial.activity.checkpoint.auxiliaryReloads) != 0 {
		t.Fatalf("actual Current did not restore only ambient admission: retired=%t withdrawn=%t initialized=%t socket=%d activity=%t proofs=%d source=%+v current=%+v prepared=%t", pending.retired.Load(), core.PeerWithdrawn, core.ClientSceneInitialized, trial.world.restorationSocket, trial.world.activity != nil, len(trial.activity.checkpoint.auxiliaryReloads), trial.world.towerBubble.sensorOwners[4], trial.world.towerBubble.current, core.Publication.prepared != nil)
	}
	before := cloneMembershipDelta(core.Membership)
	trial.world.commitSelectedAccountPublication(&selectedAccountPublicationReceipt{ctx: t.Context(), core: core,
		generation: trial.world.resourceJoinGeneration, prepared: prepared, finished: prepared.finished})
	if err := trial.primary.resumePendingMissionPublications(t.Context()); err != nil {
		t.Fatal(err)
	}
	if prepared.written || !reflect.DeepEqual(before, core.Membership) || trial.activity.checkpoint.state.step != 3 {
		t.Fatal("old intent rewound new Current or completed the primary checkpoint")
	}
}

func TestCheckpointUnboundAuxiliaryRequiresExactActiveAdmission(t *testing.T) {
	for _, change := range []string{"no_checkpoint", "primary_replacement", "source_role", "source_token", "source_generation", "source_lease", "source_account", "source_character", "source_catalog", "unpublished", "uninitialized", "unowned_core", "pending_load", "current_hash", "scene_hash", "closed_source"} {
		t.Run(change, func(t *testing.T) {
			trial := queenUnboundCheckpointTrial(t)
			source, core := trial.world, trial.world.selectedCore
			switch change {
			case "no_checkpoint":
				trial.activity.mu.Lock()
				trial.activity.checkpoint.cancel()
				trial.activity.mu.Unlock()
			case "primary_replacement":
				copy := *trial.primary.selectedCore
				trial.primary.selectedCore = &copy
			case "source_role":
				source.resourceJoinRole = SelectedAccountPrimaryStream
			case "source_token":
				source.serviceToken[0] ^= 1
			case "source_generation":
				source.resourceJoinGeneration++
			case "source_lease":
				delete(trial.main.activityServiceLeases, source.id)
			case "source_account":
				core.Join.Identity.AccountKey++
			case "source_character":
				core.Join.Identity.CharacterKey++
			case "source_catalog":
				core.Catalog = "mars_world"
			case "unpublished":
				core.Published = false
			case "uninitialized":
				core.ClientSceneInitialized = false
			case "unowned_core":
				source.selectedCoreOwned = false
			case "pending_load":
				core.Load.GoalPhase = 2
			case "current_hash":
				copy := *source.towerBubble.current
				copy.Hash++
				source.towerBubble.current = &copy
			case "scene_hash":
				core.AuxiliaryScene.Hash++
			case "closed_source":
				source.closed.Store(true)
			}
			if proof := source.prepareCheckpointAuxiliaryReload(t.Context(), core); proof != nil {
				t.Fatal("unowned/uncommitted source obtained checkpoint continuation", change)
			}
			if source.selectedCore != core || core.PeerWithdrawn || len(trial.activity.checkpoint.auxiliaryReloads) != 0 {
				t.Fatal("rejected preparation changed peer admission")
			}
		})
	}
}

func TestCheckpointUnboundActualCurrentRejectsSameIndexForeignReference(t *testing.T) {
	trial := queenUnboundCheckpointTrial(t)
	queenAuxiliaryRetain(t, trial)
	queenAuxiliaryPrimaryAcquisition(t, trial)
	core := trial.world.selectedCore
	proof := trial.activity.checkpoint.auxiliaryReloads[trial.world]
	current := proof.current
	current.Hash++
	var body SchemaBitWriter
	body.WriteBit(true)
	writeWorldDelta(&body, worldAuthority{Current: &worldReference{bubbleReference: current}, State: resourcePointer(int8(5))})
	request := NewSelectedAccountRequest(trial.world.serviceToken, SAClientAuthoritativeDataUpdate, body.Bytes(), 0)
	if err := trial.world.handleSelectedAccount(trial.world.lifetime, Plaintext{Payload: request.Marshal()}); err == nil {
		t.Fatal("same index with a foreign source hash restored gameplay")
	}
	if core.ClientSceneInitialized || !core.PeerWithdrawn || trial.world.activity != nil || trial.world.restorationSocket != 0 {
		t.Fatal("foreign Current changed unbound ownership")
	}
}

func TestCheckpointUnboundRequestedDoesNotRetainLifecycleControls(t *testing.T) {
	for _, field := range []string{"state", "reset", "goal", "other_flags"} {
		t.Run(field, func(t *testing.T) {
			trial := queenUnboundCheckpointTrial(t)
			packets := queenAuxiliaryPackets(t)
			runQueenAuxiliaryAccountRequest(t, trial.world, packets[1985].request(t, trial.world))
			delta, ok := decodeWorldAuthority(packets[1986].request(t, trial.world).Body)
			if !ok {
				t.Fatal("captured intent did not decode")
			}
			proof := trial.activity.checkpoint.auxiliaryReloads[trial.world]
			switch field {
			case "state":
				delta.State = resourcePointer(int8(5))
			case "reset":
				delta.ResetState = checkpointExtra(4, 123)
			case "goal":
				delta.SliceTransitionState = checkpointGoal(0, worldReference{bubbleReference: proof.current}, 321)
			case "other_flags":
				delta.OtherFlags = resourcePointer(byte(1))
			}
			var body SchemaBitWriter
			body.WriteBit(true)
			writeWorldDelta(&body, delta)
			request := NewSelectedAccountRequest(trial.world.serviceToken, SAClientAuthoritativeDataUpdate, body.Bytes(), 0)
			if err := trial.world.handleSelectedAccount(trial.world.lifetime, Plaintext{Payload: request.Marshal()}); err == nil {
				t.Fatal("lifecycle-bearing control acquired retained preload permission")
			}
			if trial.activity.checkpoint.auxiliaryReloads[trial.world].requested != nil || trial.world.selectedCore.ClientSceneInitialized {
				t.Fatal("unsupported lifecycle input was buffered or admitted")
			}
		})
	}
}

func TestCheckpointUnboundOrdinaryDepartureDoesNotRetainAuthentication(t *testing.T) {
	trial := queenUnboundCheckpointTrial(t)
	trial.activity.mu.Lock()
	trial.activity.checkpoint.cancel()
	trial.activity.mu.Unlock()
	before := trial.activity.game.Snapshot()
	packets := queenAuxiliaryPackets(t)
	runQueenAuxiliaryAccountRequest(t, trial.world, packets[1985].request(t, trial.world))
	if trial.world.selectedCore != nil || trial.world.resourceJoin != nil || trial.world.activity != nil || trial.world.restorationSocket != 0 {
		t.Fatal("ordinary unbound departure acquired checkpoint authentication retention")
	}
	for _, frame := range []int{1985, 1986} {
		if err := trial.world.handleSelectedAccount(trial.world.lifetime, Plaintext{Payload: packets[frame].request(t, trial.world).Marshal()}); err == nil {
			t.Fatal("duplicate leave or unsolicited Requested revived a retired ordinary service")
		}
	}
	if !reflect.DeepEqual(before, trial.activity.game.Snapshot()) {
		t.Fatal("ordinary leave changed encounter state")
	}
}

func TestCheckpointUnboundSingleRequestedSurvivesFailedWithdrawal(t *testing.T) {
	trial := queenUnboundCheckpointTrial(t)
	packets := queenAuxiliaryPackets(t)
	// Drain ordinary pre-leave replication successfully first. The injected
	// failure below targets the new frozen checkpoint withdrawal, not an old
	// admission row whose failure correctly prevents withdrawal altogether.
	for attempts := 0; attempts < 8; attempts++ {
		trial.world.mu.Lock()
		publication := &trial.world.selectedCore.Publication
		due := publication.prepared != nil || publication.pending.membership != nil || len(publication.pending.globals) != 0 || publication.entry || publication.startup
		trial.world.mu.Unlock()
		if !due {
			break
		}
		if err := trial.world.flushSelectedAccountPublication(trial.world.lifetime, trial.world.selectedCore); err != nil {
			t.Fatal(err)
		}
	}
	trial.world.mu.Lock()
	trial.world.stopSensorIdle()
	trial.world.selectedCore.Publication.stopScheduling()
	trial.world.mu.Unlock()
	connection := trial.world.conn.(*storyPartialWriteConn)
	connection.closed.Store(true)
	leave := packets[1985].request(t, trial.world)
	if err := trial.world.handleSelectedAccount(trial.world.lifetime, Plaintext{Payload: leave.Marshal()}); err == nil {
		t.Fatal("withdrawal unexpectedly committed through a failing writer")
	}
	proof := trial.activity.checkpoint.auxiliaryReloads[trial.world]
	if proof.withdrawal == nil || proof.withdrawal.written {
		t.Fatal("failed withdrawal lost its frozen receipt")
	}
	rows := clonePublicationRows(proof.withdrawal.rows)
	requested := packets[1986].request(t, trial.world)
	runQueenAuxiliaryAccountRequest(t, trial.world, requested)
	if trial.activity.checkpoint.auxiliaryReloads[trial.world].requested == nil || proof.withdrawal.written {
		t.Fatal("only native Requested was lost behind a failing withdrawal")
	}
	connection.closed.Store(false)
	queenAuxiliaryPrimaryAcquisition(t, trial)
	proof = trial.activity.checkpoint.auxiliaryReloads[trial.world]
	if !proof.withdrawal.written || !reflect.DeepEqual(rows, proof.withdrawal.rows) || proof.requested == nil ||
		proof.requested.prepared == nil || !proof.requested.prepared.written || trial.world.selectedCore.ClientSceneInitialized {
		t.Fatal("ordinary continuation did not finish exact withdrawal then intent without a resend")
	}
}

// Both original body shapes are applied to the same-source test admission.
// This is codec/control compatibility, not a claim that native conn2 owned32.
func TestCheckpointQueenUnboundAuxiliaryCapturedDeparture(t *testing.T) {
	for _, connection := range []int{2, 3} {
		t.Run(fmt.Sprint(connection), func(t *testing.T) {
			trial := queenUnboundCheckpointTrial(t)
			packets := queenAuxiliaryPackets(t)
			leaveFrame, reloadFrame := 1973, 1989
			if connection == 3 {
				leaveFrame, reloadFrame = 1985, 1986
			}
			core, join := trial.world.selectedCore, trial.world.resourceJoin
			lease := trial.main.activityServiceLeases[trial.world.id]
			before := trial.activity.game.Snapshot()
			runQueenAuxiliaryAccountRequest(t, trial.world, packets[leaveFrame].request(t, trial.world))
			err := trial.world.handleSelectedAccount(t.Context(), Plaintext{Payload: packets[reloadFrame].request(t, trial.world).Marshal()})
			if trial.world.selectedCore == nil || trial.world.resourceJoin != join || trial.main.activityServiceLeases[trial.world.id] != lease || err != nil {
				t.Fatalf("captured same-slice reentry lost its authenticated manager: coreRetired=%t joinRetired=%t err=%v", trial.world.selectedCore == nil, trial.world.resourceJoin == nil, err)
			}
			if trial.world.selectedCore == core || !trial.world.selectedCore.PeerWithdrawn || trial.world.activity != nil || trial.world.restorationSocket != 0 {
				t.Fatal("checkpoint peer withdrawal retained old gameplay or acquired an authored role")
			}
			if trial.activity.game.Snapshot().Revision != before.Revision || len(trial.events(t, "strike.checkpoint.retry")) != 0 {
				t.Fatal("auxiliary intent changed earned state before primary reacquisition")
			}
		})
	}
}
