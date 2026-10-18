package bap

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"
	"time"
)

type queenClaimPacket struct {
	Frame, Connection          int
	Kind                       uint32
	BodyHex                    string `json:"body_hex"`
	BodySHA                    string `json:"body_sha256"`
	CurrentOwner, RequestOwner int
}

func queenClaimPackets(t *testing.T) []queenClaimPacket {
	t.Helper()
	raw, err := os.ReadFile("testdata/queen-checkpoint-old-claim.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Source  string `json:"source_prefix_sha256"`
		Records []struct {
			queenClaimPacket
			CurrentRole int `json:"current_peer_owner_role"`
			RequestRole int `json:"requested_peer_owner_role"`
		}
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Source != "80d4101b2e46cf0e835581fbe8e2e632b13edb78c4844de25d8e83deae173ef8" || len(fixture.Records) != 16 {
		t.Fatal("Queen12 full reset-prefix provenance changed")
	}
	packets := make([]queenClaimPacket, len(fixture.Records))
	for index, record := range fixture.Records {
		packets[index] = record.queenClaimPacket
		packets[index].CurrentOwner, packets[index].RequestOwner = record.CurrentRole, record.RequestRole
	}
	return packets
}

func (packet queenClaimPacket) request(t *testing.T, sources map[int]*Session) SelectedAccountRequest {
	t.Helper()
	body, err := hex.DecodeString(packet.BodyHex)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(body)) != packet.BodySHA {
		t.Fatal("Queen12 reset body changed", packet.Frame, err)
	}
	if packet.CurrentOwner != 0 || packet.RequestOwner != 0 {
		authority, ok := decodeWorldAuthority(body)
		if !ok {
			t.Fatal("sanitized peer context lost its typed authority")
		}
		for _, reference := range []struct {
			value *worldReference
			role  int
		}{{authority.Current, packet.CurrentOwner}, {authority.Requested, packet.RequestOwner}} {
			if reference.role != 0 {
				if reference.value == nil || reference.value.Peer == nil || reference.value.Peer.Owner != 0 || sources[reference.role] == nil {
					t.Fatal("fixture peer-role projection changed")
				}
				reference.value.Peer.Owner = sources[reference.role].selectedCore.Join.ServiceToken
			}
		}
		var writer SchemaBitWriter
		writer.WriteBit(true)
		writeWorldDelta(&writer, authority)
		body = writer.Bytes()
	}
	return NewSelectedAccountRequest(sources[packet.Connection].serviceToken, SelectedAccountKind(packet.Kind), body, 0)
}

func queenClaimPrefixUntil(t *testing.T, lastFrame int) playerLifecycleTrial {
	t.Helper()
	trial, contextSource := queenSourceReleaseTrial(t, true)
	before := trial.activity.game.Snapshot()
	sources := map[int]*Session{1: trial.primary, 2: contextSource, 3: trial.world}
	for _, packet := range queenClaimPackets(t) {
		if packet.Frame > lastFrame {
			break
		}
		request := packet.request(t, sources)
		err := sources[packet.Connection].handleSelectedAccount(sources[packet.Connection].lifetime, Plaintext{Payload: request.Marshal()})
		if packet.Connection == 2 && packet.Frame == 1374 {
			if contextSource.selectedCore != nil || trial.activity.checkpoint.auxiliaryReloads[contextSource].activity != nil {
				t.Fatal("context224 borrowed source32 authority")
			}
			continue // Actual ordinary departure may reject its trailing release.
		}
		if err != nil {
			t.Fatal("actual outer reset control failed", packet.Frame, err)
		}
		if packet.Frame == 1387 {
			proof := trial.activity.checkpoint.auxiliaryReloads[trial.world]
			if proof.requested == nil || proof.requested.applied {
				t.Fatal("coalesced Requested demand was lost or applied before acquisition")
			}
			projected, ok := decodeWorldAuthority(proof.requested.request.Body)
			if !ok || projected.Current != nil || projected.Requested == nil || trial.world.selectedCore.PhaseScenes.observed || trial.world.selectedCore.ClientSceneInitialized {
				t.Fatal("preload projection buffered or admitted the received old Current")
			}
		}
		if packet.Frame == 1391 {
			claim := trial.activity.checkpoint.auxiliaryReloads[trial.world].claim
			if claim == nil || claim.contributions[0].claim.Epoch != 1 || claim.entityEpoch != 1 || claim.contributions[0].claim.UnknownKind != 4 || claim.contributions[0].prepared == nil || !claim.contributions[0].prepared.written || trial.world.towerBubble.epoch != 2 {
				t.Fatal("actual old first-claim acknowledgement lacked its whole S18 receipt")
			}
			if len(claim.contributions[0].prepared.rows) != 1 || claim.contributions[0].prepared.rows[0].RowKind != 0x18 || claim.contributions[0].prepared.rows[0].Body[0]>>5 != 5 {
				t.Fatal("old claim completion published more than the matching S18")
			}
			assertQueenClaimAcknowledgement(t, claim)
		}
	}
	if !reflect.DeepEqual(before, trial.activity.game.Snapshot()) {
		t.Fatal("descriptive reset controls changed durable mission state before genuine readiness")
	}
	return trial
}

func assertQueenClaimAcknowledgement(t *testing.T, claim *checkpointAuxiliaryClaim) {
	t.Helper()
	if claim == nil || claim.contributions[0].acknowledgement == nil || claim.contributions[0].prepared == nil || !claim.contributions[0].prepared.written || len(claim.contributions[0].prepared.rows) != 1 {
		t.Fatal("missing whole-written old-claim acknowledgement")
	}
	reader := newBubbleReader(claim.contributions[0].prepared.rows[0].Body)
	kind, epoch := byte(reader.u(3)), byte(reader.u(8))
	var mask [entityMaskBytes]byte
	for index := range mask {
		mask[index] = byte(reader.u(8))
	}
	if !reader.padding() || kind != claim.contributions[0].acknowledgement.UnknownKind || epoch != claim.entityEpoch+1 || mask != claim.contributions[0].acknowledgement.Entities {
		t.Fatal("delivered S18 changed its kind/entity epoch/acknowledged mask")
	}
}

func queenClaimFrameRequest(t *testing.T, trial playerLifecycleTrial, frame int) SelectedAccountRequest {
	t.Helper()
	for _, packet := range queenClaimPackets(t) {
		if packet.Frame == frame {
			return packet.request(t, map[int]*Session{1: trial.primary, 3: trial.world})
		}
	}
	t.Fatal("missing original frame", frame)
	return SelectedAccountRequest{}
}

func queenClaimPrimaryTail(t *testing.T, trial playerLifecycleTrial) {
	t.Helper()
	for _, packet := range queenClaimPackets(t) {
		if packet.Connection != 1 || packet.Frame <= 1387 {
			continue
		}
		request := queenClaimFrameRequest(t, trial, packet.Frame)
		err := trial.primary.handleSelectedAccount(trial.primary.lifetime, Plaintext{Payload: request.Marshal()})
		if err != nil && packet.Frame < 1408 {
			t.Fatal("primary failed before acquisition/follow-up publication", packet.Frame, err)
		}
	}
	if trial.activity.checkpoint.state == nil || trial.activity.checkpoint.state.step != 3 || trial.activity.checkpoint.pending != nil {
		t.Fatal("actual primary tail did not whole-acquire independently")
	}
}

func TestCheckpointQueenClaimFullOuterPrefixAndNoInventedReadiness(t *testing.T) {
	trial := queenClaimPrefixUntil(t, 1422)
	proof := trial.activity.checkpoint.auxiliaryReloads[trial.world]
	if proof.requested == nil || proof.requested.prepared == nil || !proof.requested.prepared.written || !proof.requested.applied {
		t.Fatal("actual primary whole acquisition did not continue one-shot preload")
	}
	if trial.activity.checkpoint.state == nil || trial.activity.checkpoint.state.step != 3 ||
		trial.world.selectedCore.ClientSceneInitialized || !trial.world.selectedCore.PeerWithdrawn || trial.world.selectedCore.PhaseScenes.observed || trial.world.towerBubble.sensorOwners[4].enabled {
		t.Fatal("old claim/Requested demand fabricated final Current or source admission")
	}
	if len(trial.events(t, "strike.checkpoint.retry")) != 0 || trial.activity.game.Snapshot().State["interrupted"] != true {
		t.Fatal("descriptive tail invented fresh player readiness or retry")
	}
}

func TestCheckpointQueenClaimFailedS18RetriesBeforeAcquisition(t *testing.T) {
	for _, withRequested := range []bool{false, true} {
		t.Run(fmt.Sprint(withRequested), func(t *testing.T) {
			last := 1383
			if withRequested {
				last = 1387
			}
			trial := queenClaimPrefixUntil(t, last)
			claim := trial.activity.checkpoint.auxiliaryReloads[trial.world].claim
			fault := &checkpointAuxiliaryFaultConn{}
			fault.fail.Store(true)
			trial.world.conn = fault
			request := queenClaimFrameRequest(t, trial, 1391)
			err := trial.world.handleSelectedAccount(trial.world.lifetime, Plaintext{Payload: request.Marshal()})
			if err == nil || fault.failures.Load() == 0 || claim.contributions[0].acknowledgement == nil || claim.contributions[0].prepared == nil || claim.contributions[0].prepared.written || trial.world.towerBubble.epoch != 1 {
				t.Fatal("failed S18 acquired a receipt/counter or lost one-shot acknowledgement", err)
			}
			prepared := claim.contributions[0].prepared
			fault.fail.Store(false)
			runQueenAuxiliaryAccountRequest(t, trial.primary, NewSelectedAccountRequest(trial.primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
			if claim.contributions[0].prepared != prepared || !prepared.written || trial.world.towerBubble.epoch != 2 || trial.activity.checkpoint.state.step >= 3 {
				t.Fatal("ordinary traffic failed to retry the same S18 before acquisition")
			}
			assertQueenClaimAcknowledgement(t, claim)
			runQueenAuxiliaryAccountRequest(t, trial.world, request)
			if claim.contributions[0].prepared != prepared || trial.world.towerBubble.epoch != 2 {
				t.Fatal("duplicate purge advanced its counter or replaced its receipt")
			}
		})
	}
}

func TestCheckpointQueenClaimRetainedBeforePriorPublicationFailure(t *testing.T) {
	for _, prior := range []string{"withdrawal", "acquired_preload"} {
		t.Run(prior, func(t *testing.T) {
			last := 1387
			if prior == "withdrawal" {
				last = 1378
			}
			trial := queenClaimPrefixUntil(t, last)
			if prior == "withdrawal" {
				queenClaimDrainBeforeLeave(t, trial.world)
			}
			fault := &checkpointAuxiliaryFaultConn{}
			fault.fail.Store(true)
			trial.world.conn = fault
			if prior == "withdrawal" {
				request := queenClaimFrameRequest(t, trial, 1383)
				if err := trial.world.handleSelectedAccount(trial.world.lifetime, Plaintext{Payload: request.Marshal()}); err == nil {
					t.Fatal("withdrawal fault did not reach the actual writer")
				}
			} else {
				queenClaimPrimaryTail(t, trial)
			}
			proof := trial.activity.checkpoint.auxiliaryReloads[trial.world]
			claim := proof.claim
			if claim == nil || fault.failures.Load() == 0 {
				t.Fatal("fixture lacks a delivered old claim and failed prior publication")
			}
			request := queenClaimFrameRequest(t, trial, 1391)
			if err := trial.world.handleSelectedAccount(trial.world.lifetime, Plaintext{Payload: request.Marshal()}); err == nil || claim.contributions[0].acknowledgement == nil || claim.contributions[0].prepared != nil {
				t.Fatal("one-shot purge was lost before the prior publication could finish", err)
			}
			fault.fail.Store(false)
			runQueenAuxiliaryAccountRequest(t, trial.primary, NewSelectedAccountRequest(trial.primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
			assertQueenClaimAcknowledgement(t, claim)
			if trial.world.towerBubble.epoch != 2 || !trial.world.selectedCore.PeerWithdrawn || trial.world.selectedCore.ClientSceneInitialized {
				t.Fatal("draining old obligations granted fresh scene authority")
			}
			if prior == "acquired_preload" && (proof.requested == nil || proof.requested.prepared == nil || !proof.requested.prepared.written) {
				t.Fatal("old claim acknowledgement overwrote its independent preload receipt")
			}
		})
	}
}

// Finish already accepted replication before targeting the new withdrawal
// receipt with a fault. An earlier failed publication must not be mistaken for
// a successfully created checkpoint peer withdrawal.
func queenClaimDrainBeforeLeave(t *testing.T, source *Session) {
	t.Helper()
	for attempts := 0; attempts < 8; attempts++ {
		source.mu.Lock()
		publication := &source.selectedCore.Publication
		due := publication.prepared != nil || publication.pending.membership != nil || len(publication.pending.globals) != 0 || publication.entry || publication.startup
		source.mu.Unlock()
		if !due {
			break
		}
		if err := source.flushSelectedAccountPublication(source.lifetime, source.selectedCore); err != nil {
			t.Fatal(err)
		}
	}
	source.mu.Lock()
	source.stopSensorIdle()
	source.selectedCore.Publication.stopScheduling()
	source.mu.Unlock()
}

func TestCheckpointQueenClaimIndependentAcquisitionAndAckOrdering(t *testing.T) {
	for _, order := range []string{"acquire_before_context", "acquire_before_ack"} {
		t.Run(order, func(t *testing.T) {
			last := 1383
			if order == "acquire_before_ack" {
				last = 1387
			}
			trial := queenClaimPrefixUntil(t, last)
			before := trial.activity.game.Snapshot()
			queenClaimPrimaryTail(t, trial)
			if last == 1383 {
				runQueenAuxiliaryAccountRequest(t, trial.world, queenClaimFrameRequest(t, trial, 1387))
			}
			proof := trial.activity.checkpoint.auxiliaryReloads[trial.world]
			if proof.claim.retired.Load() || proof.requested == nil || proof.core.ClientSceneInitialized || proof.core.PhaseScenes.observed {
				t.Fatal("independent primary acquisition consumed old Current or dropped old claim")
			}
			runQueenAuxiliaryAccountRequest(t, trial.world, queenClaimFrameRequest(t, trial, 1391))
			assertQueenClaimAcknowledgement(t, proof.claim)
			if proof.requested.prepared == nil || !proof.requested.prepared.written || !reflect.DeepEqual(before, trial.activity.game.Snapshot()) {
				t.Fatal("one-shot ack/preload did not converge without new Current/F12")
			}
			// This is a new valid protocol observation after both whole receipts,
			// not an assumed resend or a captured fresh row from Queen12.
			runQueenAuxiliaryAccountRequest(t, trial.world, queenClaimFrameRequest(t, trial, 1387))
			if !proof.claim.retired.Load() || proof.core.PeerWithdrawn || !proof.core.ClientSceneInitialized || trial.world.activity != nil || trial.world.restorationSocket != 0 {
				t.Fatal("genuinely later Current stayed trapped behind completed old obligations")
			}
			if !reflect.DeepEqual(before, trial.activity.game.Snapshot()) || len(trial.events(t, "strike.checkpoint.retry")) != 0 {
				t.Fatal("auxiliary Current invented primary reset completion/readiness")
			}
		})
	}
}

func TestCheckpointQueenClaimRejectsForeignOrChangedAcknowledgement(t *testing.T) {
	for _, change := range []string{"kind", "empty", "outside", "changed_duplicate"} {
		t.Run(change, func(t *testing.T) {
			trial := queenClaimPrefixUntil(t, 1387)
			claim := trial.activity.checkpoint.auxiliaryReloads[trial.world].claim
			request := queenClaimFrameRequest(t, trial, 1391)
			purge, err := parseEntityAuthorityPurge(request.Body)
			if err != nil {
				t.Fatal(err)
			}
			if change == "changed_duplicate" {
				runQueenAuxiliaryAccountRequest(t, trial.world, request)
			}
			switch change {
			case "kind":
				purge.UnknownKind ^= 1
			case "empty":
				purge.Entities = [entityMaskBytes]byte{}
			case "outside":
				for index := range purge.Entities {
					if claim.contributions[0].claim.Entities[index] != 0xff {
						purge.Entities[index] |= ^claim.contributions[0].claim.Entities[index]
						break
					}
				}
			case "changed_duplicate":
				for index, bits := range purge.Entities {
					if bits != 0 {
						purge.Entities[index] = bits & (bits - 1)
						break
					}
				}
			}
			var writer SchemaBitWriter
			writer.WriteUint(uint64(purge.UnknownKind), 3)
			for _, bits := range purge.Entities {
				writer.WriteUint(uint64(bits), 8)
			}
			request.Body = writer.Bytes()
			before := trial.world.towerBubble.epoch
			if err := trial.world.handleSelectedAccount(trial.world.lifetime, Plaintext{Payload: request.Marshal()}); err == nil {
				t.Fatal("foreign/changed purge acquired scoped acknowledgement")
			}
			if trial.world.towerBubble.epoch != before || change != "changed_duplicate" && (claim.contributions[0].prepared != nil || claim.contributions[0].acknowledgement != nil) {
				t.Fatal("rejected purge changed old obligation or entity counter")
			}
		})
	}
}

func TestCheckpointQueenClaimCoalescedProjectionRejectsLifecycleOrForeignScope(t *testing.T) {
	for _, change := range []string{"current_hash", "requested_hash", "peer", "state2", "state5", "other_flags", "reset", "goal"} {
		t.Run(change, func(t *testing.T) {
			trial := queenClaimPrefixUntil(t, 1383)
			request := queenClaimFrameRequest(t, trial, 1387)
			authority, ok := decodeWorldAuthority(request.Body)
			if !ok {
				t.Fatal("missing exact coalesced control")
			}
			switch change {
			case "current_hash":
				authority.Current.Hash++
			case "requested_hash":
				authority.Requested.Hash++
			case "peer":
				authority.Current.Peer = &worldPeer{Owner: 123}
			case "state2":
				authority.State = resourcePointer(int8(2))
			case "state5":
				authority.State = resourcePointer(int8(5))
			case "other_flags":
				authority.OtherFlags = resourcePointer(byte(1))
			case "reset":
				authority.ResetState = make([]byte, 6)
			case "goal":
				authority.SliceTransitionState = make([]byte, 11)
			}
			var writer SchemaBitWriter
			writer.WriteBit(true)
			writeWorldDelta(&writer, authority)
			request.Body = writer.Bytes()
			if err := trial.world.handleSelectedAccount(trial.world.lifetime, Plaintext{Payload: request.Marshal()}); err == nil {
				t.Fatal("foreign/lifecycle-bearing coalesced control acquired preload intent")
			}
			proof := trial.activity.checkpoint.auxiliaryReloads[trial.world]
			if proof.requested != nil || proof.claim.contributions[0].acknowledgement != nil || proof.core.ClientSceneInitialized || proof.core.PhaseScenes.observed {
				t.Fatal("rejected projection consumed Current or altered old claim")
			}
		})
	}
}

// This constructor uses the same C03/Current admission as the captured topology,
// with a manually serviced source writer. It never swaps a live writer/queue.
// The source's captured release prefix creates the old claim through production.
func queenClaimManualSourceTrial(t *testing.T) playerLifecycleTrial {
	t.Helper()
	trial, contextSource := queenSourceReleaseTrial(t, false)
	join := trial.world.selectedCore.Join
	// Replace the original public source before the operation begins. The
	// ordinary claim registry must never have two live owners for source32.
	trial.world.closed.Store(true)
	trial.world.retireSelectedAccountCore()
	source := &Session{id: t.Name() + "-manual-claim", role: "activity", server: trial.main.server,
		authenticatedAccountID: trial.main.authenticatedAccountID, lifetime: t.Context(), outbound: make(chan outboundBatch, 8),
		conn: &storyPartialWriteConn{}, cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	trial.main.server.Registry.register(source)
	if err := source.issueActivityServiceLease(nil); err != nil {
		t.Fatal(err)
	}
	join.ServiceToken = binary.BigEndian.Uint64(source.serviceToken[:])
	join.Identity.ConnectionIdentity += 100
	body, err := join.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	request := NewSelectedAccountRequest(source.serviceToken, SAJoinRequest, body, 0)
	if err := source.observeResourceJoin(t.Context(), request.Marshal()); err != nil {
		t.Fatal(err)
	}
	queenClaimServeManual(t, source, request)
	queenClaimServeManual(t, source, NewSelectedAccountRequest(source.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	current := worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Ordinal: 32, Index: 32, Hash: 0xee9a1f90, Kind: 1},
		Peer: &worldPeer{Role: 2, Owner: join.ServiceToken}}, Requested: &worldReference{bubbleReference: bubbleReference{Ordinal: 224, Index: 224, Hash: EmptyDefinitionHash, Kind: 1},
		Peer: &worldPeer{Role: 2, Owner: contextSource.selectedCore.Join.ServiceToken}}}
	var writer SchemaBitWriter
	writer.WriteBit(true)
	writeWorldDelta(&writer, current)
	queenClaimServeManual(t, source, NewSelectedAccountRequest(source.serviceToken, SAClientAuthoritativeDataUpdate, writer.Bytes(), 0))
	runQueenAuxiliaryAccountRequest(t, trial.primary, NewSelectedAccountRequest(trial.primary.serviceToken, SAClientAuthoritativeDataUpdate, writer.Bytes(), 0))
	trial.world = source
	trial.sense(t, "2506")
	trial.death(t, source)
	trial.stopCountdown(t)
	runPostResetCheckpointAction(t, trial.primary, func() error {
		trial.activity.mu.Lock()
		defer trial.activity.mu.Unlock()
		return trial.activity.checkpoint.beginNow(t.Context(), trial.activity, trial.primary)
	})
	for _, frame := range []int{1372, 1378, 1383, 1387} {
		queenClaimServeManual(t, source, queenClaimFrameRequest(t, trial, frame))
	}
	proof := trial.activity.checkpoint.auxiliaryReloads[source]
	if proof.claim == nil || proof.claim.contributions[0].claim.Epoch != 1 || proof.requested == nil || !proof.core.PeerWithdrawn {
		t.Fatal("manual writer fixture lacks real whole-written first claim and scoped withdrawal")
	}
	t.Cleanup(func() { source.retireSelectedAccountCore() })
	return trial
}

func queenClaimServeManual(t *testing.T, source *Session, request SelectedAccountRequest) {
	t.Helper()
	ctx, cancel := context.WithCancel(source.lifetime)
	// Coordinator receipts can retain their request context after it returns.
	// Keep that owner live for the entire trial, as the serving loop does.
	t.Cleanup(cancel)
	wait, cancelWait := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancelWait()
	done := make(chan error, 1)
	go func() { done <- source.handleSelectedAccount(ctx, Plaintext{Payload: request.Marshal()}) }()
	for {
		select {
		case batch := <-source.outbound:
			err := source.writeMessages(batch.messages)
			if batch.done != nil {
				batch.done <- err
			}
			if err != nil {
				cancel()
				t.Fatal(err)
			}
		case err := <-done:
			if err != nil {
				t.Fatal(err)
			}
			return
		case <-wait.Done():
			cancel()
			t.Fatal("manual source handler missed its existing request deadline")
		}
	}
}

func TestCheckpointQueenClaimQueuedWriterRejectsRetiredOwnership(t *testing.T) {
	for _, change := range []string{"valid_busy_activity", "cancel", "source_core", "primary_core", "source_lease", "source_occurrence", "source_epoch"} {
		t.Run(change, func(t *testing.T) {
			trial := queenClaimManualSourceTrial(t)
			before := trial.activity.game.Snapshot()
			proof := trial.activity.checkpoint.auxiliaryReloads[trial.world]
			request := queenClaimFrameRequest(t, trial, 1391)
			done := make(chan error, 1)
			callContext, cancelCall := context.WithCancel(trial.world.lifetime)
			defer cancelCall()
			go func() {
				done <- trial.world.handleSelectedAccount(callContext, Plaintext{Payload: request.Marshal()})
			}()
			var held outboundBatch
			select {
			case held = <-trial.world.outbound:
			case err := <-done:
				t.Fatal("ack returned before its actual frozen batch", err)
			case <-time.After(10 * time.Second):
				t.Fatal("ack did not queue its actual S18")
			}
			claim := proof.claim
			if claim.contributions[0].prepared == nil || claim.contributions[0].prepared.written || !claim.contributions[0].prepared.enqueued {
				t.Fatal("not holding an uncommitted S18 receipt")
			}
			connection := &checkpointAuxiliaryFaultConn{}
			trial.world.conn = connection
			waiterFinished := false
			switch change {
			case "valid_busy_activity":
				// The C1a handler itself owns a.mu while waiting for this write.
				if trial.activity.mu.TryLock() {
					trial.activity.mu.Unlock()
					t.Fatal("test failed to hold the actual operation lock")
				}
			case "cancel":
				// The caller can stop waiting without owning the queued write.
				// Then retire the operation under its actual owner lock.
				cancelCall()
				select {
				case <-done:
					waiterFinished = true
				case <-time.After(10 * time.Second):
					t.Fatal("canceled S18 waiter retained the operation lock")
				}
				trial.activity.mu.Lock()
				trial.activity.checkpoint.cancel()
				trial.activity.mu.Unlock()
			case "source_core":
				trial.world.mu.Lock()
				copy := *trial.world.selectedCore
				trial.world.selectedCore = &copy
				trial.world.mu.Unlock()
			case "primary_core":
				trial.primary.mu.Lock()
				copy := *trial.primary.selectedCore
				trial.primary.selectedCore = &copy
				trial.primary.mu.Unlock()
			case "source_lease":
				trial.main.mu.Lock()
				lease := trial.main.activityServiceLeases[trial.world.id]
				lease.Token[0] ^= 1
				trial.main.activityServiceLeases[trial.world.id] = lease
				trial.main.mu.Unlock()
			case "source_occurrence":
				trial.world.mu.Lock()
				trial.world.selectedCore.PhaseScenes.occurrence++
				trial.world.mu.Unlock()
			case "source_epoch":
				trial.world.mu.Lock()
				trial.world.restorationWire().sensorEpoch++
				trial.world.mu.Unlock()
			}
			writerContext, cancelWriter := context.WithCancel(t.Context())
			writerDone := make(chan struct{})
			trial.world.outbound <- held
			go func() { defer close(writerDone); trial.world.writer(writerContext) }()
			select {
			case err := <-held.done:
				if change == "valid_busy_activity" {
					if err != nil || connection.writes.Load() != 1 || !claim.contributions[0].prepared.written {
						t.Fatal("valid S18 needed the busy activity lock", err)
					}
				} else if err == nil || connection.writes.Load() != 0 || claim.contributions[0].prepared.written {
					t.Fatal("retired S18 wrote stale bytes or committed its receipt", err)
				}
			case <-time.After(10 * time.Second):
				cancelWriter()
				t.Fatal("actual writer failed to resolve held S18")
			}
			cancelWriter()
			<-writerDone
			if !waiterFinished {
				select {
				case err := <-done:
					if change == "valid_busy_activity" && err != nil {
						t.Fatal(err)
					}
				case <-time.After(10 * time.Second):
					t.Fatal("old S18 waiter did not finish")
				}
			}
			wantEpoch := byte(1)
			if change == "valid_busy_activity" {
				wantEpoch = 2
			}
			if !reflect.DeepEqual(before, trial.activity.game.Snapshot()) || trial.world.restorationWire().epoch != wantEpoch {
				t.Fatal("S18 scope handling changed mission or committed a rejected entity epoch")
			}
		})
	}
}

func TestCheckpointQueenClaimRejectsStaleOperation(t *testing.T) {
	for _, change := range []string{"cancel", "primary_core", "source_lease", "source_epoch", "source_occurrence", "entity_epoch"} {
		t.Run(change, func(t *testing.T) {
			trial := queenClaimPrefixUntil(t, 1387)
			claim := trial.activity.checkpoint.auxiliaryReloads[trial.world].claim
			before := trial.activity.game.Snapshot()
			switch change {
			case "cancel":
				trial.activity.mu.Lock()
				trial.activity.checkpoint.cancel()
				trial.activity.mu.Unlock()
			case "primary_core":
				trial.primary.mu.Lock()
				copy := *trial.primary.selectedCore
				trial.primary.selectedCore = &copy
				trial.primary.mu.Unlock()
			case "source_lease":
				trial.main.mu.Lock()
				lease := trial.main.activityServiceLeases[trial.world.id]
				lease.Generation++
				trial.main.activityServiceLeases[trial.world.id] = lease
				trial.main.mu.Unlock()
			case "source_epoch":
				trial.world.mu.Lock()
				trial.world.restorationWire().sensorEpoch++
				trial.world.mu.Unlock()
			case "source_occurrence":
				trial.world.mu.Lock()
				trial.world.selectedCore.PhaseScenes.occurrence++
				trial.world.mu.Unlock()
			case "entity_epoch":
				trial.world.mu.Lock()
				trial.world.restorationWire().epoch++
				trial.world.mu.Unlock()
			}
			request := queenClaimFrameRequest(t, trial, 1391)
			if err := trial.world.handleSelectedAccount(trial.world.lifetime, Plaintext{Payload: request.Marshal()}); err == nil {
				t.Fatal("stale operation accepted old claim completion")
			}
			if claim.contributions[0].prepared != nil || trial.world.selectedCore.ClientSceneInitialized || !reflect.DeepEqual(before, trial.activity.game.Snapshot()) {
				t.Fatal("stale purge acquired output/admission or changed mission state")
			}
		})
	}
}

func TestCheckpointQueenClaimOrdinaryClaimProvenanceAndPurgeRemainIndependent(t *testing.T) {
	trial, _ := queenSourceReleaseTrial(t, false)
	for _, frame := range []int{1372, 1378} {
		runQueenAuxiliaryAccountRequest(t, trial.world, queenClaimFrameRequest(t, trial, frame))
	}
	request := queenClaimFrameRequest(t, trial, 1391)
	purge, err := parseEntityAuthorityPurge(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	lineage := trial.world.towerBubble.entityReleases[4]
	if lineage == nil || lineage.pendingClaim == nil || *lineage.pendingClaim != purge.Entities || lineage.pendingClaimEpoch != 1 || lineage.pendingClaimKind != 4 || trial.activity.checkpoint.auxiliaryReloads[trial.world].claim != nil {
		t.Fatal("ordinary first-claim metadata changed its original epoch/kind/mask or acquired checkpoint permission")
	}
	// A later contribution retains the first claim only; normal C1a still
	// uses the existing entity handler and clears its ordinary pending claim.
	runQueenAuxiliaryAccountRequest(t, trial.world, request)
	if trial.world.towerBubble.epoch != 2 || trial.world.towerBubble.entityReleases[4].pendingClaim != nil || !trial.world.towerBubble.purgeReceived || len(trial.activity.checkpoint.auxiliaryReloads) != 0 {
		t.Fatal("provenance metadata changed ordinary claim retirement or publication")
	}
}

func TestCheckpointQueenClaimProjectionRequiresWithdrawnProof(t *testing.T) {
	trial, _ := queenSourceReleaseTrial(t, false)
	core := trial.world.selectedCore
	request := queenClaimFrameRequest(t, trial, 1387)
	runQueenAuxiliaryAccountRequest(t, trial.world, request)
	if len(trial.activity.checkpoint.auxiliaryReloads) != 0 || core.PeerWithdrawn || !core.ClientSceneInitialized || !core.PhaseScenes.observed {
		t.Fatal("ordinary Current/Requested report acquired checkpoint retention instead of ordinary admission")
	}
}

func TestCheckpointQueenClaimNativeEnvelopeMaskDoesNotAuthorizeOrReject(t *testing.T) {
	trial := queenClaimPrefixUntil(t, 1387)
	request := queenClaimFrameRequest(t, trial, 1391)
	request.UnknownHeader = 3 // Native sender bits are independent of the claim.
	runQueenAuxiliaryAccountRequest(t, trial.world, request)
	proof := trial.activity.checkpoint.auxiliaryReloads[trial.world]
	assertQueenClaimAcknowledgement(t, proof.claim)
	before := trial.world.towerBubble.epoch
	runQueenAuxiliaryAccountRequest(t, trial.world, request)
	if trial.world.towerBubble.epoch != before {
		t.Fatal("duplicate native envelope mask repeated the old purge")
	}
}
