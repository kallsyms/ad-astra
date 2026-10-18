package bap

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"
	"time"
)

func queenMultipleClaimPackets(t *testing.T) map[int]queenClaimPacket {
	t.Helper()
	raw, err := os.ReadFile("testdata/queen-checkpoint-multiple-claims.json")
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
		Reset    []int `json:"reset_request_frames"`
		Ordinary []int `json:"ordinary_request_frames"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Source != "2c6826ccafcd56fd628946efde689f0ec37cbed035c29d723e7eb255d18af2cb" || len(fixture.Records) != 23 || len(fixture.Reset) != 19 || !reflect.DeepEqual(fixture.Ordinary, []int{807, 811, 842, 845}) {
		t.Fatal("Queen13 full reset/ordinary oracle fixture provenance changed")
	}
	out := make(map[int]queenClaimPacket)
	for _, record := range fixture.Records {
		packet := record.queenClaimPacket
		packet.CurrentOwner, packet.RequestOwner = record.CurrentRole, record.RequestRole
		out[packet.Frame] = packet
	}
	return out
}

var queenMultipleClaimResetFrames = []int{1430, 1432, 1433, 1436, 1440, 1443, 1447, 1451, 1453, 1454, 1455, 1459, 1460, 1461, 1470, 1473, 1481, 1483, 1488}

func queenMultipleClaimPrefixUntil(t *testing.T, last int) playerLifecycleTrial {
	t.Helper()
	trial, contextSource := queenSourceReleaseTrial(t, true)
	before := trial.activity.game.Snapshot()
	packets := queenMultipleClaimPackets(t)
	sources := map[int]*Session{1: trial.primary, 2: contextSource, 3: trial.world}
	for _, frame := range queenMultipleClaimResetFrames {
		if frame > last {
			break
		}
		packet := packets[frame]
		request := packet.request(t, sources)
		err := sources[packet.Connection].handleSelectedAccount(sources[packet.Connection].lifetime, Plaintext{Payload: request.Marshal()})
		if packet.Connection == 2 && (frame == 1433 || frame == 1454) {
			if contextSource.selectedCore != nil || trial.activity.checkpoint.auxiliaryReloads[contextSource].activity != nil {
				t.Fatal("ordinary224 manager borrowed source32 reload scope")
			}
			continue // Preserve ordinary departed-tail rejection, not retargeting.
		}
		if err != nil {
			t.Fatal("actual Queen13 lifecycle prefix failed", frame, err)
		}
		if frame == 1451 || frame == 1453 {
			claim := trial.activity.checkpoint.auxiliaryReloads[trial.world].claim
			index := 0
			if frame == 1453 {
				index = 1
			}
			assertQueenContributionAcknowledgement(t, claim.contributions[index])
			if trial.world.towerBubble.epoch != byte(index+2) || !trial.world.towerBubble.purgeReceived {
				t.Fatal("separate old acknowledgement changed counter or reopened first barrier")
			}
		}
	}
	if !reflect.DeepEqual(before, trial.activity.game.Snapshot()) {
		t.Fatal("descriptive Queen13 reset controls mutated durable mission state")
	}
	return trial
}

func queenMultipleClaimRequest(t *testing.T, trial playerLifecycleTrial, frame int) SelectedAccountRequest {
	t.Helper()
	packet := queenMultipleClaimPackets(t)[frame]
	return packet.request(t, map[int]*Session{1: trial.primary, 3: trial.world})
}

func assertQueenContributionAcknowledgement(t *testing.T, contribution *checkpointAuxiliaryClaimContribution) {
	t.Helper()
	if contribution == nil || contribution.acknowledgement == nil || contribution.prepared == nil || !contribution.prepared.written || len(contribution.prepared.rows) != 1 || contribution.prepared.rows[0].RowKind != 0x18 {
		t.Fatal("missing exact whole S18 contribution receipt")
	}
	reader := newBubbleReader(contribution.prepared.rows[0].Body)
	kind, epoch := byte(reader.u(3)), byte(reader.u(8))
	var mask [entityMaskBytes]byte
	for index := range mask {
		mask[index] = byte(reader.u(8))
	}
	if !reader.padding() || kind != contribution.acknowledgement.UnknownKind || epoch != contribution.ackEpoch || mask != contribution.acknowledgement.Entities {
		t.Fatal("S18 changed kind/current acknowledgement epoch/mask")
	}
}

func TestCheckpointQueenMultipleClaimsFullNativePrefix(t *testing.T) {
	trial := queenMultipleClaimPrefixUntil(t, 1488)
	proof := trial.activity.checkpoint.auxiliaryReloads[trial.world]
	if proof.claim == nil || len(proof.claim.contributions) != 2 || proof.claim.contributions[0].claim.Epoch != 1 || proof.claim.contributions[1].claim.Epoch != 1 || proof.claim.contributions[0].ackEpoch != 2 || proof.claim.contributions[1].ackEpoch != 3 {
		t.Fatal("distinct whole-written contributions lost their independent emitted/current epochs")
	}
	if proof.requested == nil || proof.requested.prepared == nil || !proof.requested.prepared.written || trial.activity.checkpoint.state.step != 3 || trial.activity.checkpoint.pending != nil {
		t.Fatal("second acknowledgement lost native one-shot preload after actual primary acquisition")
	}
	if proof.core.ClientSceneInitialized || !proof.core.PeerWithdrawn || proof.core.PhaseScenes.observed || trial.world.towerBubble.sensorOwners[4].enabled || len(trial.events(t, "strike.checkpoint.retry")) != 0 {
		t.Fatal("claim completion fabricated Current, readiness, sensor authority or retry")
	}
}

func TestCheckpointQueenMultipleClaimsOrdinaryNativeOracle(t *testing.T) {
	trial, source := queenSourceReleaseTrial(t, false)
	packets := queenMultipleClaimPackets(t)
	for _, frame := range []int{807, 811, 842, 845} {
		request := packets[frame].request(t, map[int]*Session{2: source})
		runQueenAuxiliaryAccountRequest(t, source, request)
		if frame == 842 && (source.towerBubble.epoch != 2 || !source.towerBubble.purgeReceived) {
			t.Fatal("ordinary first acknowledgement did not establish existing first readiness")
		}
	}
	if source.towerBubble.epoch != 3 || len(trial.activity.checkpoint.auxiliaryReloads) != 0 {
		t.Fatal("same-run ordinary second acknowledgement did not advance independently")
	}
}

func queenContributionPurgeRequest(t *testing.T, source *Session, claim EntityAuthorityClaim) SelectedAccountRequest {
	t.Helper()
	var writer SchemaBitWriter
	writer.WriteUint(uint64(claim.UnknownKind+1), 3)
	for _, bits := range claim.Entities {
		writer.WriteUint(uint64(bits), 8)
	}
	return NewSelectedAccountRequest(source.serviceToken, 0x1a, writer.Bytes(), 0)
}

func TestCheckpointQueenMultipleClaimsIndependentAckOrderAndSubset(t *testing.T) {
	for _, order := range []string{"first_then_second", "second_then_first", "first_subset"} {
		t.Run(order, func(t *testing.T) {
			trial := queenMultipleClaimPrefixUntil(t, 1447)
			claim := trial.activity.checkpoint.auxiliaryReloads[trial.world].claim
			indices := []int{0, 1}
			if order == "second_then_first" {
				indices = []int{1, 0}
			}
			for at, index := range indices {
				request := queenMultipleClaimRequest(t, trial, []int{1451, 1453}[index])
				if order == "first_subset" && index == 0 {
					contribution := claim.contributions[0].claim
					for offset, bits := range contribution.Entities {
						if bits != 0 {
							contribution.Entities[offset] = bits & (bits - 1)
							break
						}
					}
					request = queenContributionPurgeRequest(t, trial.world, contribution)
				}
				runQueenAuxiliaryAccountRequest(t, trial.world, request)
				assertQueenContributionAcknowledgement(t, claim.contributions[index])
				if trial.world.towerBubble.epoch != byte(at+2) || trial.world.towerBubble.purgeReceived != (index == 0 || at == 1) {
					t.Fatal("ACK order enlarged/reopened first barrier or replayed emitted epoch")
				}
				prepared := claim.contributions[index].prepared
				runQueenAuxiliaryAccountRequest(t, trial.world, request)
				if prepared != claim.contributions[index].prepared || trial.world.towerBubble.epoch != byte(at+2) {
					t.Fatal("completed duplicate replaced pending receipt or advanced counter")
				}
			}
		})
	}
}

func TestCheckpointQueenMultipleClaimsFailedSecondAckAndCompletedDuplicate(t *testing.T) {
	for _, beforeWithdrawal := range []bool{false, true} {
		t.Run(fmt.Sprint(beforeWithdrawal), func(t *testing.T) {
			var trial playerLifecycleTrial
			if beforeWithdrawal {
				trial = queenMultipleClaimPrefixUntil(t, 1440)
				runQueenAuxiliaryAccountRequest(t, trial.world, queenMultipleClaimRequest(t, trial, 1451))
				runQueenAuxiliaryAccountRequest(t, trial.world, queenMultipleClaimRequest(t, trial, 1443))
				runQueenAuxiliaryAccountRequest(t, trial.world, queenMultipleClaimRequest(t, trial, 1447))
			} else {
				trial = queenMultipleClaimPrefixUntil(t, 1451)
			}
			proof := trial.activity.checkpoint.auxiliaryReloads[trial.world]
			fault := &checkpointAuxiliaryFaultConn{}
			fault.fail.Store(true)
			trial.world.conn = fault
			request := queenMultipleClaimRequest(t, trial, 1453)
			if err := trial.world.handleSelectedAccount(trial.world.lifetime, Plaintext{Payload: request.Marshal()}); err == nil || fault.failures.Load() == 0 {
				t.Fatal("second S18 fault did not reach actual writer", err)
			}
			second := proof.claim.contributions[1]
			// The first ACK is whole-written either before or after C0e; its
			// earned readiness survives without a new S18 on second failure.
			if second.acknowledgement == nil || second.prepared == nil || second.prepared.written || trial.world.towerBubble.epoch != 2 ||
				!proof.claim.firstAcknowledged() || !trial.world.towerBubble.purgeReceived {
				t.Fatal("failed second ACK lost fact, advanced counter or reopened first barrier")
			}
			frozen := second.prepared
			first := queenMultipleClaimRequest(t, trial, 1451)
			if err := trial.world.handleSelectedAccount(trial.world.lifetime, Plaintext{Payload: first.Marshal()}); err == nil {
				t.Fatal("duplicate unexpectedly bypassed failed pending second publication")
			}
			if second.prepared != frozen || trial.world.towerBubble.epoch != 2 {
				t.Fatal("first duplicate replaced pending second receipt")
			}
			fault.fail.Store(false)
			for _, frame := range []int{1455, 1459, 1460, 1461, 1470, 1473, 1481, 1483, 1488} {
				runQueenAuxiliaryAccountRequest(t, trial.primary, queenMultipleClaimRequest(t, trial, frame))
			}
			assertQueenContributionAcknowledgement(t, second)
			if second.prepared != frozen || trial.world.towerBubble.epoch != 3 || proof.requested.prepared == nil || !proof.requested.prepared.written || proof.core.ClientSceneInitialized || len(trial.events(t, "strike.checkpoint.retry")) != 0 {
				t.Fatal("ordinary continuation lost frozen second ACK/preload or fabricated final readiness")
			}
		})
	}
}

func TestCheckpointQueenMultipleClaimsFirstAckBeforeWithdrawal(t *testing.T) {
	trial := queenMultipleClaimPrefixUntil(t, 1440)
	first := queenMultipleClaimRequest(t, trial, 1451)
	runQueenAuxiliaryAccountRequest(t, trial.world, first)
	if trial.world.towerBubble.epoch != 2 || !trial.world.towerBubble.purgeReceived {
		t.Fatal("ordinary first purge did not complete before C0e")
	}
	runQueenAuxiliaryAccountRequest(t, trial.world, queenMultipleClaimRequest(t, trial, 1443))
	runQueenAuxiliaryAccountRequest(t, trial.world, queenMultipleClaimRequest(t, trial, 1447))
	claim := trial.activity.checkpoint.auxiliaryReloads[trial.world].claim
	if claim.firstPending || !claim.contributions[0].completedBeforeWithdrawal || claim.contributions[1].completedBeforeWithdrawal || !claim.firstAcknowledged() {
		t.Fatal("C0e lost prior completed identity or reopened first barrier")
	}
	runQueenAuxiliaryAccountRequest(t, trial.world, first)
	if trial.world.towerBubble.epoch != 2 || claim.contributions[0].prepared != nil {
		t.Fatal("old completed duplicate acquired another S18/counter")
	}
	runQueenAuxiliaryAccountRequest(t, trial.world, queenMultipleClaimRequest(t, trial, 1453))
	assertQueenContributionAcknowledgement(t, claim.contributions[1])
	if trial.world.towerBubble.epoch != 3 || !trial.world.towerBubble.purgeReceived {
		t.Fatal("later contribution failed after prior first-claim completion")
	}
}

func TestCheckpointQueenMultipleClaimsRejectUnbackedUnion(t *testing.T) {
	trial := queenMultipleClaimPrefixUntil(t, 1447)
	claim := trial.activity.checkpoint.auxiliaryReloads[trial.world].claim
	union := claim.contributions[0].claim
	for index, bits := range claim.contributions[1].claim.Entities {
		union.Entities[index] |= bits
	}
	request := queenContributionPurgeRequest(t, trial.world, union)
	if err := trial.world.handleSelectedAccount(trial.world.lifetime, Plaintext{Payload: request.Marshal()}); err == nil {
		t.Fatal("union borrowed authority from separate original contributions")
	}
	if claim.hasAcknowledgement() || trial.world.towerBubble.epoch != 1 {
		t.Fatal("unbacked union changed old obligations")
	}
}

func TestCheckpointQueenMultipleClaimsFailedContributionIsNotDelivered(t *testing.T) {
	for _, frame := range []int{1436, 1440} {
		t.Run(fmt.Sprint(frame), func(t *testing.T) {
			last := 1433
			if frame == 1440 {
				last = 1436
			}
			trial := queenMultipleClaimPrefixUntil(t, last)
			before := cloneEntityReleases(trial.world.towerBubble.entityReleases)
			beforeEpoch := trial.world.towerBubble.epoch
			fault := &checkpointAuxiliaryFaultConn{}
			fault.fail.Store(true)
			trial.world.conn = fault
			request := queenMultipleClaimRequest(t, trial, frame)
			if err := trial.world.handleSelectedAccount(trial.world.lifetime, Plaintext{Payload: request.Marshal()}); err == nil || fault.failures.Load() == 0 {
				t.Fatal("contribution fault did not reach actual whole-write boundary", err)
			}
			if trial.world.towerBubble.epoch != beforeEpoch || len(before) != len(trial.world.towerBubble.entityReleases) {
				t.Fatal("failed contribution committed counter/history")
			}
			for slot, release := range before {
				if current := trial.world.towerBubble.entityReleases[slot]; current == nil || !sameEntityAuthorityRelease(release, current) {
					t.Fatal("tentative contribution mutated old history")
				}
			}
		})
	}
}

func TestCheckpointQueenMultipleClaimsSecondQueuedReceiptRetiresWithOperation(t *testing.T) {
	for _, change := range []string{"valid", "cancel", "source_replacement", "source_lease", "source_occurrence"} {
		t.Run(change, func(t *testing.T) {
			trial := queenClaimManualSourceTrial(t)
			proof := trial.activity.checkpoint.auxiliaryReloads[trial.world]
			// This writer fixture derives its second mask from its actual S17
			// receipt. Exact Queen13 bodies are independently replayed above.
			queenClaimServeManual(t, trial.world, queenClaimFrameRequest(t, trial, 1391))
			second := proof.claim.contributions[1]
			request := queenContributionPurgeRequest(t, trial.world, second.claim)
			ctx, cancel := context.WithCancel(trial.world.lifetime)
			defer cancel()
			done := make(chan error, 1)
			go func() { done <- trial.world.handleSelectedAccount(ctx, Plaintext{Payload: request.Marshal()}) }()
			var held outboundBatch
			select {
			case held = <-trial.world.outbound:
			case err := <-done:
				t.Fatal("second ACK returned without queued receipt", err)
			case <-time.After(10 * time.Second):
				t.Fatal("no queued second S18")
			}
			if second.prepared == nil || second.prepared.written || !second.prepared.enqueued || trial.world.towerBubble.epoch != 2 {
				t.Fatal("test did not hold uncommitted second receipt")
			}
			connection := &checkpointAuxiliaryFaultConn{}
			trial.world.conn = connection
			finished := false
			switch change {
			case "cancel":
				cancel()
				select {
				case <-done:
					finished = true
				case <-time.After(10 * time.Second):
					t.Fatal("canceled waiter kept operation lock")
				}
				trial.activity.mu.Lock()
				trial.activity.checkpoint.cancel()
				trial.activity.mu.Unlock()
			case "source_replacement":
				trial.world.mu.Lock()
				copy := *trial.world.selectedCore
				trial.world.selectedCore = &copy
				trial.world.mu.Unlock()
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
			}
			writerContext, cancelWriter := context.WithCancel(t.Context())
			writerDone := make(chan struct{})
			trial.world.outbound <- held
			go func() { defer close(writerDone); trial.world.writer(writerContext) }()
			select {
			case err := <-held.done:
				if change == "valid" {
					if err != nil || connection.writes.Load() != 1 || !second.prepared.written {
						t.Fatal("valid second receipt missed actual writer", err)
					}
				} else if err == nil || connection.writes.Load() != 0 || second.prepared.written {
					t.Fatal("retired second receipt wrote old bytes", err)
				}
			case <-time.After(10 * time.Second):
				cancelWriter()
				t.Fatal("second writer did not finish")
			}
			cancelWriter()
			<-writerDone
			if !finished {
				select {
				case err := <-done:
					if change == "valid" && err != nil {
						t.Fatal(err)
					}
				case <-time.After(10 * time.Second):
					t.Fatal("second ACK waiter did not finish")
				}
			}
			want := byte(2)
			if change == "valid" {
				want = 3
			}
			if trial.world.towerBubble.epoch != want || proof.core.ClientSceneInitialized || len(trial.events(t, "strike.checkpoint.retry")) != 0 {
				t.Fatal("second receipt fabricated scene completion or wrong epoch")
			}
		})
	}
}

func TestCheckpointQueenMultipleClaimsHistoryKeepsOnlyEmittedOverlapDelta(t *testing.T) {
	trial := queenMultipleClaimPrefixUntil(t, 1436)
	first := trial.world.towerBubble.entityReleases[4].deliveredClaims[0].claim
	request := queenMultipleClaimRequest(t, trial, 1440)
	mask, err := parseEntityAuthorityMask(request.Body, true)
	if err != nil || mask.UnknownKind == nil {
		t.Fatal("missing original C19 typed mask/kind", err)
	}
	var expected [entityMaskBytes]byte
	for index, bits := range mask.Entities {
		expected[index] = bits &^ first.Entities[index]
		mask.Entities[index] |= first.Entities[index]
	}
	var writer SchemaBitWriter
	writer.WriteUint(uint64(mask.SourceMapSlot), 8)
	for _, bits := range mask.Entities {
		writer.WriteUint(uint64(bits), 8)
	}
	writer.WriteUint(uint64(*mask.UnknownKind+1), 3)
	request.Body = writer.Bytes()
	runQueenAuxiliaryAccountRequest(t, trial.world, request)
	lineage := trial.world.towerBubble.entityReleases[4]
	if len(lineage.deliveredClaims) != 2 || lineage.deliveredClaims[0].claim != first || lineage.deliveredClaims[1].claim.Entities != expected || lineage.deliveredClaims[1].claim.Epoch != 1 || lineage.deliveredClaims[1].claim.UnknownKind != 4 || lineage.pendingClaim == nil || *lineage.pendingClaim != first.Entities {
		t.Fatal("overlap stored request union or enlarged first readiness instead of emitted delta")
	}
	runQueenAuxiliaryAccountRequest(t, trial.world, request)
	if len(trial.world.towerBubble.entityReleases[4].deliveredClaims) != 2 || trial.world.towerBubble.epoch != 1 {
		t.Fatal("overlapping duplicate created another delivery/counter")
	}
}

func TestCheckpointQueenMultipleClaimsCompletedFirstAllowsLaterCurrentWithoutSecondPurge(t *testing.T) {
	trial := queenMultipleClaimPrefixUntil(t, 1440)
	runQueenAuxiliaryAccountRequest(t, trial.world, queenMultipleClaimRequest(t, trial, 1451))
	runQueenAuxiliaryAccountRequest(t, trial.world, queenMultipleClaimRequest(t, trial, 1443))
	runQueenAuxiliaryAccountRequest(t, trial.world, queenMultipleClaimRequest(t, trial, 1447))
	proof := trial.activity.checkpoint.auxiliaryReloads[trial.world]
	before := trial.activity.game.Snapshot()
	if !trial.world.towerBubble.purgeReceived || proof.claim.contributions[1].acknowledgement != nil {
		t.Fatal("C0e dropped completed first barrier or invented later acknowledgement")
	}
	for _, frame := range []int{1455, 1459, 1460, 1461, 1470, 1473, 1481, 1483, 1488} {
		runQueenAuxiliaryAccountRequest(t, trial.primary, queenMultipleClaimRequest(t, trial, frame))
	}
	// New actual Current is a valid-protocol positive, not a captured Queen13
	// resend. Later contributions do not add another scene-readiness barrier.
	var writer SchemaBitWriter
	writer.WriteBit(true)
	writeWorldDelta(&writer, worldAuthority{Current: &worldReference{bubbleReference: proof.peerScene()}, Requested: &worldReference{bubbleReference: bubbleReference{Ordinal: -1, Index: -1, Hash: EmptyDefinitionHash}}, State: resourcePointer(int8(5))})
	runQueenAuxiliaryAccountRequest(t, trial.world, NewSelectedAccountRequest(trial.world.serviceToken, SAClientAuthoritativeDataUpdate, writer.Bytes(), 0))
	if proof.core.PeerWithdrawn || !proof.core.ClientSceneInitialized || !trial.world.towerBubble.sensorOwners[4].enabled || !proof.claim.retired.Load() || len(trial.activity.checkpoint.auxiliaryReloads) != 0 || proof.claim.contributions[1].prepared != nil {
		t.Fatal("later unacknowledged contribution blocked normal Current or acquired synthetic completion")
	}
	if !reflect.DeepEqual(before, trial.activity.game.Snapshot()) || len(trial.events(t, "strike.checkpoint.retry")) != 0 {
		t.Fatal("source Current invented primary readiness/retry")
	}
}

func TestCheckpointQueenMultipleClaimsPendingOrAbsentFirstCannotTransferPurge(t *testing.T) {
	pending := queenMultipleClaimPrefixUntil(t, 1443)
	if pending.world.towerBubble.purgeReceived || pending.activity.checkpoint.auxiliaryReloads[pending.world].claim.firstAcknowledged() {
		t.Fatal("pending first claim acquired a completed purge barrier")
	}
	absent := queenUnboundCheckpointTrial(t)
	packets := queenAuxiliaryPackets(t)
	runQueenAuxiliaryAccountRequest(t, absent.world, packets[1985].request(t, absent.world))
	if absent.world.towerBubble.purgeReceived || absent.activity.checkpoint.auxiliaryReloads[absent.world].claim != nil {
		t.Fatal("nil delivered history borrowed old purge readiness")
	}
}
