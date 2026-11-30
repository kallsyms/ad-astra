package bap

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type darknessParticipantTrial struct {
	activity *activityInstance
	session  *Session
	conn     *missionMembershipCaptureConn
}

// Use the actual authenticated C03 reservation/admission and production legacy
// mission. Settling Current below is an explicit unit fixture for the completed
// native travel handshake, not evidence that an emulator traversed the route.
func darknessPairTrial(t *testing.T, currentHash ...uint32) []darknessParticipantTrial {
	t.Helper()
	leader, follower, join, reservation := newMissionGroupPair(t)
	host := admitMissionGroupNativePrimary(t, leader, "darkness-host", missionGroupJoinIdentity(t, leader, join, 1))
	leader.missionInstance().group.mu.Lock()
	leader.missionInstance().group.publishingMembership = true
	leader.missionInstance().group.mu.Unlock()
	guestJoin := missionGroupJoinIdentity(t, follower, join, 2)
	if err := host.handleGeneratedStory(t.Context(), missionGroupReservation(t, host, reservation, 1, guestJoin.Identity)); err != nil {
		t.Fatal(err)
	}
	guest := admitMissionGroupNativePrimary(t, follower, "darkness-guest", guestJoin)
	activity := leader.missionInstance()
	hostSensorOwner := binary.BigEndian.Uint64(host.selectedCore.Join.Identity.HardwareID[:])
	activity.group.mu.Lock()
	activity.group.rooms["primary"].sensorOwnership[8] = bubbleSensorOwner{owner: hostSensorOwner, enabled: true, generation: 1}
	activity.group.mu.Unlock()
	for index, event := range []game.Event{
		{Type: "activity.ready"},
		{Type: "strike.scene.ready", Data: map[string]any{"id": "lunar", "epoch": 0, "observationEpoch": 0}},
	} {
		event.ID = fmt.Sprintf("darkness/setup/%d", index)
		if err := activity.game.Dispatch(t.Context(), event); err != nil {
			t.Fatal(err)
		}
	}
	if err := activity.game.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	var trials []darknessParticipantTrial
	for _, session := range []*Session{host, guest} {
		view := session.missionInstance()
		conn := &missionMembershipCaptureConn{key: bytes.Clone(session.crypto.key), nonce: bytes.Clone(session.crypto.txNonce)}
		session.mu.Lock()
		session.conn = conn
		core, wire := session.selectedCore, session.restorationWire()
		core.Publication.stop()
		core.Published, core.ClientSceneInitialized = true, true
		core.Load.GoalPhase = 0
		core.PendingMissionSceneLoad = nil
		core.Story.Started, core.Story.Ready = true, true
		scene, err := destinationPackageScene(core.Catalog, 64)
		if err != nil {
			session.mu.Unlock()
			t.Fatal(err)
		}
		hash, err := strconv.ParseUint(scene.StateHash, 16, 32)
		if err != nil {
			session.mu.Unlock()
			t.Fatal(err)
		}
		if len(currentHash) != 0 {
			hash = uint64(currentHash[0])
		}
		wire.current = &bubbleReference{Ordinal: 64, Index: 64, Hash: uint32(hash)}
		wire.active, wire.handoff, wire.purgeReceived = true, false, false
		wire.pendingScene = nil
		wire.sensorEpoch = 0
		if _, err := core.buildDestinationSensorSnapshot(64, true, true); err != nil {
			session.mu.Unlock()
			t.Fatal(err)
		}
		for index := range wire.members {
			if wire.members[index].Index == 64 {
				wire.members[index].Index = -1
			}
		}
		wire.members[2].Index = 64
		wire.sensorOwner = binary.BigEndian.Uint64(core.Join.Identity.HardwareID[:])
		wire.sensorOwners[8] = bubbleSensorOwner{owner: hostSensorOwner, enabled: session == host, generation: 1}
		wire.sensorSequence = 14842
		currentRef := *wire.current
		slot := core.MissionGroupSlot
		session.mu.Unlock()
		// This direct-policy fixture settles the local and canonical reference
		// together. The separate liveAsymmetricCheckpointPair regression earns
		// these rows through C15 and runs the real membership publisher.
		view.group.mu.Lock()
		view.group.rooms["primary"].state.Slots[slot].Authority.Current = &worldReference{bubbleReference: currentRef}
		view.group.mu.Unlock()
		commands, err := storyEffectCommands("activity.player-ready/dark-within")
		if err != nil {
			t.Fatal(err)
		}
		var lifetime []storySensorCommand
		for _, command := range commands {
			if command.Family == 16 {
				lifetime = append(lifetime, command)
			}
		}
		if err := view.projectStoryCommands(t.Context(), "darkness/playing/"+session.id, lifetime); err != nil {
			t.Fatal(err)
		}
		trial := darknessParticipantTrial{view, session, conn}
		trial.player(t, 1, 0, true)
		trials = append(trials, trial)
		t.Cleanup(func() { view.mu.Lock(); view.checkpoint.cancel(); view.cancelRespawnRestriction(); view.mu.Unlock() })
	}
	return trials
}

func (trial darknessParticipantTrial) player(t *testing.T, sequence uint32, epoch byte, started bool) {
	t.Helper()
	// Native independently decoded Ready+Started core from the July checkpoint
	// fixture, changing only this test's map and Started flag via the typed codec.
	body, _ := hex.DecodeString("80a8f0d81c03600170000000502393b8b921048c114c000000000000000000060000080000000000000010")
	update, err := DecodeStorySense(body)
	if err != nil {
		t.Fatal(err)
	}
	record := update.Records[0]
	record.Sequence, record.LoadEpoch = sequence, epoch
	state := *record.PlayerState
	trial.session.mu.Lock()
	ordinal := trial.session.restorationWire().current.Index >> 3
	trial.session.mu.Unlock()
	state.Core.ContentOrdinal, state.Core.Unknown09 = ordinal, started
	var writer SchemaBitWriter
	if err := state.Core.write(&writer); err != nil {
		t.Fatal(err)
	}
	record.PlayerState, record.PlayerCore = &state, writer.Bytes()
	trial.session.mu.Lock()
	core := trial.session.selectedCore
	record.Sensor = core.primaryPlayerSensorKey()
	if core.Senses == nil {
		core.Senses = map[StorySensorKey]StorySenseRecord{}
	}
	core.Senses[record.Sensor] = record
	trial.session.mu.Unlock()
}

func (trial darknessParticipantTrial) reconcile(t *testing.T) {
	t.Helper()
	trial.activity.mu.Lock()
	defer trial.activity.mu.Unlock()
	if err := trial.activity.reconcileRespawnRestriction(t.Context(), trial.activity.game.Snapshot().State, true); err != nil {
		t.Fatal(err)
	}
}

func (trial darknessParticipantTrial) wipe(t *testing.T) HardWipeState {
	t.Helper()
	trial.session.mu.Lock()
	defer trial.session.mu.Unlock()
	core := trial.session.selectedCore
	for key, state := range core.MissionAuthority {
		if key.Variant == 34 && key.Key == core.lifetimeSensorKey().Key {
			return state.(HardWipeState)
		}
	}
	t.Fatal("actual cold constructor omitted F34")
	return HardWipeState{}
}

func TestManagedRestrictionActualAdmissionFreshLifeAndWholeWrite(t *testing.T) {
	t.Parallel()
	trials := darknessPairTrial(t)
	trial := trials[0]
	if trial.wipe(t).RespawnRestricted {
		t.Fatal("cold admission restricted before fresh native readiness")
	}
	trial.player(t, 2, 1, true)
	trial.reconcile(t)
	if trial.wipe(t).RespawnRestricted {
		t.Fatal("old/reset-mismatched Started armed restriction")
	}
	trial.player(t, 3, 0, false)
	trial.reconcile(t)
	if trial.wipe(t).RespawnRestricted {
		t.Fatal("Ready alone armed restriction")
	}
	trial.player(t, 4, 0, true)
	trial.conn.mu.Lock()
	trial.conn.fail = true
	trial.conn.mu.Unlock()
	trial.activity.mu.Lock()
	err := trial.activity.reconcileRespawnRestriction(t.Context(), trial.activity.game.Snapshot().State, true)
	trial.activity.mu.Unlock()
	if err == nil || trial.wipe(t).RespawnRestricted || trial.activity.respawnRestriction == nil {
		t.Fatal("partial write committed B0", err)
	}
	frozen := bytes.Clone(trial.activity.respawnRestriction.batch.rows[0].Body)
	trial.conn.mu.Lock()
	trial.conn.fail = false
	trial.conn.mu.Unlock()
	trial.reconcile(t)
	if !trial.wipe(t).RespawnRestricted {
		t.Fatal("complete retry did not enable B0")
	}
	trial.conn.mu.Lock()
	last := trial.conn.responses[len(trial.conn.responses)-1].Body
	trial.conn.mu.Unlock()
	if !bytes.Equal(frozen, last) {
		t.Fatal("retry changed frozen publication")
	}
	trial.player(t, 5, 0, false)
	trial.reconcile(t)
	if !trial.wipe(t).RespawnRestricted || !trial.activity.effectiveRespawnRestriction(trial.session) {
		t.Fatal("dead-player Started change revoked admitted life")
	}
	trial.session.mu.Lock()
	core := trial.session.selectedCore
	if _, err := core.buildDestinationSensorSnapshot(64, true, true); err != nil {
		trial.session.mu.Unlock()
		t.Fatal(err)
	}
	trial.session.mu.Unlock()
	trial.reconcile(t)
	if trial.wipe(t).RespawnRestricted {
		t.Fatal("readmission reused prior Started")
	}
}

func TestPartyDeathRequiresEveryCurrentLifeAndReviveCancels(t *testing.T) {
	t.Parallel()
	trials := darknessPairTrial(t)
	for _, trial := range trials {
		trial.reconcile(t)
	}
	host, guest := trials[0], trials[1]
	activity := host.activity
	activity.mu.Lock()
	defer activity.mu.Unlock()
	solo, team, permitted := activity.checkpointDeathQualification(host.session, "first-death")
	if solo || team || permitted {
		t.Fatal("one dead player qualified a party wipe")
	}
	solo, team, permitted = guest.activity.checkpointDeathQualification(guest.session, "last-death")
	if solo || !team || !permitted {
		t.Fatal("authenticated all-dead party did not qualify")
	}
	if err := activity.game.Dispatch(t.Context(), game.Event{ID: "actual-party-death", Type: "combat.report", Data: map[string]any{"kind": "death", "solo": false, "teamWipe": true, "checkpointWipe": true}}); err != nil {
		t.Fatal(err)
	}
	if activity.game.Snapshot().State["interrupted"] != true {
		t.Fatal("actual mission did not interrupt")
	}
	host.conn.mu.Lock()
	host.conn.fail = true
	host.conn.mu.Unlock()
	if err := activity.armMissionCheckpoint(t.Context(), guest.session, "last-death"); err == nil {
		t.Fatal("partial first countdown was accepted")
	}
	if host.activity.checkpoint.state == nil || guest.activity.checkpoint.state == nil {
		t.Fatal("one failed writer prevented the peer's retained checkpoint")
	}
	host.conn.mu.Lock()
	host.conn.fail = false
	host.conn.mu.Unlock()
	if err := activity.armPartyCheckpoints(t.Context(), activity.group.checkpointAttempt); err != nil {
		t.Fatal(err)
	}
	for _, trial := range trials {
		if trial.activity.checkpoint.timer != nil {
			trial.activity.checkpoint.timer.Stop()
			trial.activity.checkpoint.timer = nil
		}
	}
	guest.conn.mu.Lock()
	guest.conn.fail = true
	guest.conn.mu.Unlock()
	event := game.Event{ID: "actual-revive", Type: "player.respawned", Data: map[string]any{"scene": "lunar", "epoch": 1}}
	if handled, err := activity.checkpointRespawnInput(t.Context(), host.session, event); !handled || err == nil {
		t.Fatal("failed peer clear was not retained", handled, err)
	}
	if activity.game.Snapshot().State["interrupted"] != true || activity.group.checkpointAttempt == nil {
		t.Fatal("partial peer clear resumed the mission")
	}
	guest.conn.mu.Lock()
	guest.conn.fail = false
	guest.conn.mu.Unlock()
	if err := activity.group.checkpointAttempt.cancelForRevive(t.Context()); err != nil {
		t.Fatal(err)
	}
	state := activity.game.Snapshot().State
	if state["interrupted"] != false || state["sceneEpoch"] != float64(1) || state["phase"] != "reach_skywatch" || activity.group.checkpointAttempt != nil {
		t.Fatal("revive reset live encounter or left interruption", state)
	}
	for _, trial := range trials {
		if trial.activity.checkpoint.state != nil {
			t.Fatal("revive retained countdown")
		}
	}
}

func TestCheckpointNativeResetEpochRejectsDelayedStarted(t *testing.T) {
	t.Parallel()
	body, _ := hex.DecodeString("80a8f0d81c03600170000000502393b8b921048c114c000000000000000000060000080000000000000010")
	decoded, err := DecodeStorySense(body)
	if err != nil || len(decoded.Records) != 1 || decoded.Records[0].LoadEpoch != 1 {
		t.Fatal("known-schema player path lost native C06 load epoch", err)
	}
	content, _ := hex.DecodeString("0000003780000002")
	key, epoch := StorySensorKey{0x4786c0e0, 12, 5}, byte(2)
	var admission checkpointPlayerAdmission
	admission.observeEpoch(key, SAActivityClientRequestRefresh, content, &epoch)
	admission.observeEpoch(key, SAKind06, body, &epoch)
	if admission.ready() {
		t.Fatal("previous-reset Started admitted")
	}
	writeMSBUintBits(body, 1, 8, 2)
	admission.observeEpoch(key, SAKind06, body, &epoch)
	if !admission.ready() {
		t.Fatal("matching native load epoch rejected")
	}
}

func failedRestrictionSnapshotTrial(t *testing.T) (darknessParticipantTrial, *missionRespawnRestrictionPublication) {
	t.Helper()
	return failedRestrictionSnapshotFor(t, darknessPairTrial(t)[0], 64)
}

func failedRestrictionSnapshotFor(t *testing.T, trial darknessParticipantTrial, index int32) (darknessParticipantTrial, *missionRespawnRestrictionPublication) {
	t.Helper()
	entered, release := make(chan struct{}), make(chan struct{})
	trial.conn.mu.Lock()
	trial.conn.entered, trial.conn.release = entered, release
	trial.conn.mu.Unlock()
	done := make(chan error, 1)
	go func() {
		trial.activity.mu.Lock()
		defer trial.activity.mu.Unlock()
		done <- trial.activity.reconcileRespawnRestriction(t.Context(), trial.activity.game.Snapshot().State, true)
	}()
	select {
	case <-entered:
	case <-time.After(10 * time.Second):
		t.Fatal("control writer did not start")
	}
	trial.session.mu.Lock()
	body, err := trial.session.selectedCore.destinationSensorSnapshot(index, true)
	trial.session.mu.Unlock()
	if err != nil || body != nil {
		close(release)
		<-done
		t.Fatal("refresh did not defer behind control", err)
	}
	trial.conn.mu.Lock()
	trial.conn.fail = true
	trial.conn.mu.Unlock()
	close(release)
	if err := <-done; err == nil {
		t.Fatal("failed follow-up snapshot was accepted")
	}
	pending := trial.activity.respawnRestriction
	if pending == nil || pending.owner.snapshot == nil || !trial.wipe(t).RespawnRestricted {
		t.Fatal("delivered control lost failed follow-up owner")
	}
	return trial, pending
}

func TestRestrictionRetainsFailedDeferredSnapshotOwner(t *testing.T) {
	t.Parallel()
	trial, pending := failedRestrictionSnapshotTrial(t)
	frozen := clonePublicationRows(pending.owner.snapshot.rows)
	trial.conn.mu.Lock()
	trial.conn.fail = false
	trial.conn.mu.Unlock()
	trial.reconcile(t)
	trial.session.mu.Lock()
	held := trial.session.selectedCore.MissionPublishing
	trial.session.mu.Unlock()
	if held || trial.activity.respawnRestriction != nil {
		t.Fatal("received refresh retained publication ownership")
	}
	trial.conn.mu.Lock()
	defer trial.conn.mu.Unlock()
	if len(trial.conn.responses) < len(frozen) {
		t.Fatal("missing retried refresh")
	}
	written := trial.conn.responses[len(trial.conn.responses)-len(frozen):]
	for index := range frozen {
		if !bytes.Equal(frozen[index].Body, written[index].Body) {
			t.Fatal("deferred retry rebuilt frozen body")
		}
	}
}

func TestPeerSceneKeepsFailedRestrictionSnapshotDemand(t *testing.T) {
	t.Parallel()
	trial, pending := failedRestrictionSnapshotTrial(t)
	oldSnapshot := pending.owner.snapshot
	trial.activity.mu.Lock()
	err := trial.activity.game.Dispatch(t.Context(), game.Event{ID: "deferred-snapshot-scene-departure", Type: "strike.scene.ready",
		Data: map[string]any{"id": "route-9-0", "epoch": 1, "observationEpoch": 0}})
	trial.activity.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	trial.conn.mu.Lock()
	trial.conn.fail = false
	trial.conn.mu.Unlock()
	trial.reconcile(t)
	if oldSnapshot.receipt.retired.Load() || !oldSnapshot.receipt.written.Load() {
		t.Fatal("peer scene retired the unchanged Current's failed snapshot")
	}
	trial.session.mu.Lock()
	core := trial.session.selectedCore
	retained := core.MissionPublishing || core.DeferredMissionSnapshot != nil
	trial.session.mu.Unlock()
	if retained || trial.activity.respawnRestriction != nil || !trial.wipe(t).RespawnRestricted {
		t.Fatal("peer scene lost same-current refresh obligation or restriction")
	}
}

func TestCurrentChangeRetiresRestrictionOwnerBeforeFreshSceneInitialization(t *testing.T) {
	t.Parallel()
	trial, pending := failedRestrictionSnapshotTrial(t)
	oldSnapshot := pending.owner.snapshot
	core := trial.session.selectedCore
	current := phaseSceneReferenceForTest(t, core.Catalog, 56)
	var body SchemaBitWriter
	body.WriteBit(true)
	writeWorldDelta(&body, worldAuthority{Current: &worldReference{bubbleReference: current}})
	request := NewSelectedAccountRequest(trial.session.currentServiceToken(), SAClientAuthoritativeDataUpdate, body.Bytes(), 0)
	if handled, err := trial.session.handleSelectedAccountCore(t.Context(), request); !handled || err != nil {
		t.Fatal("fresh Current did not defer owned initialization", handled, err)
	}
	trial.session.mu.Lock()
	deferred := !core.ClientSceneInitialized && core.DeferredMissionSnapshot != nil && core.DeferredMissionSnapshot.scene == 56 && core.DeferredMissionSnapshot.phaseScene
	trial.session.mu.Unlock()
	if !deferred {
		t.Fatal("actual Current path lost fresh scene demand behind old owner")
	}
	trial.conn.mu.Lock()
	trial.conn.fail = false
	trial.conn.mu.Unlock()
	trial.reconcile(t)
	if !oldSnapshot.receipt.retired.Load() || oldSnapshot.receipt.written.Load() || trial.activity.respawnRestriction != nil {
		t.Fatal("uninitialized Current retained old scene publication")
	}
	// The first Current was already accepted; no repeated C08 or direct scene
	// call may be required to recover its deferred initializer.
	if err := trial.session.resumePendingMissionPublications(t.Context()); err != nil {
		t.Fatal("fresh baseline remained blocked", err)
	}
	trial.session.mu.Lock()
	initialized := core.ClientSceneInitialized && core.VisitedScenes[56] && !core.MissionPublishing && core.respawnRestrictionReady == nil
	trial.session.mu.Unlock()
	if !initialized || oldSnapshot.receipt.written.Load() {
		t.Fatal("fresh baseline did not own initialization/readiness")
	}
	trial.conn.mu.Lock()
	beforeReplay := len(trial.conn.responses)
	trial.conn.mu.Unlock()
	if err := trial.session.sendFrozenStoryBatch(t.Context(), oldSnapshot); !errors.Is(err, errStoryStreamPending) {
		t.Fatal("retired old-scene snapshot could replay into the new initializer", err)
	}
	trial.conn.mu.Lock()
	defer trial.conn.mu.Unlock()
	if len(trial.conn.responses) != beforeReplay {
		t.Fatal("retired old-scene snapshot reached the native writer")
	}
}

func TestAuxiliaryCloseDoesNotCancelPrimaryRestrictionSnapshot(t *testing.T) {
	t.Parallel()
	trial, pending := failedRestrictionSnapshotTrial(t)
	auxiliary := &Session{activity: trial.activity, restorationSocket: 2}
	trial.activity.sockets[1] = auxiliary
	auxiliary.closeMissionCheckpoint(nil)
	if trial.activity.respawnRestriction != pending || pending.owner.snapshot.receipt.retired.Load() {
		t.Fatal("auxiliary close retired primary refresh owner")
	}
	trial.conn.mu.Lock()
	trial.conn.fail = false
	trial.conn.mu.Unlock()
	trial.reconcile(t)
	if trial.activity.respawnRestriction != nil {
		t.Fatal("primary could not finish retained refresh after auxiliary close")
	}
}

func TestGenericCurrentSnapshotContinuesAfterRestrictionOwnerRetires(t *testing.T) {
	t.Parallel()
	leader, _, join, _ := newMissionGroupPair(t)
	selection := installedStrikeActivities[300].Selection
	if _, err := leader.resourceActivity.selectActivity(selection); err != nil {
		t.Fatal(err)
	}
	if err := leader.selectMissionInstance(t.Context(), true, 91, selection); err != nil {
		t.Fatal(err)
	}
	session := admitMissionGroupNativePrimary(t, leader, "generic-current-will", missionGroupJoinIdentity(t, leader, join, 1))
	activity := leader.missionInstance()
	for index, event := range []game.Event{{Type: "activity.ready"}, {Type: "strike.scene.ready", Data: map[string]any{"id": "terrestrial", "epoch": 0, "observationEpoch": 0}}} {
		event.ID = fmt.Sprintf("generic-current-setup/%d", index)
		if err := activity.game.Dispatch(t.Context(), event); err != nil {
			t.Fatal(err)
		}
	}
	if err := activity.game.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	conn := &missionMembershipCaptureConn{key: bytes.Clone(session.crypto.key), nonce: bytes.Clone(session.crypto.txNonce)}
	session.mu.Lock()
	session.conn = conn
	core, wire := session.selectedCore, session.restorationWire()
	core.Publication.stop()
	core.Published, core.ClientSceneInitialized = true, true
	core.Load.GoalPhase = 0
	core.Story.Started, core.Story.Ready = true, true
	current := phaseSceneReferenceForTest(t, core.Catalog, 72)
	wire.current, wire.active = &current, true
	if _, err := core.buildDestinationSensorSnapshot(72, true, true); err != nil {
		session.mu.Unlock()
		t.Fatal(err)
	}
	session.mu.Unlock()
	commands, err := willOfCrotaObjective("terrestrial")
	if err != nil {
		t.Fatal(err)
	}
	var playing []storySensorCommand
	for _, command := range commands {
		if command.Family == 16 {
			playing = append(playing, command)
		}
	}
	if err := activity.projectStoryCommands(t.Context(), "generic-current-playing", playing); err != nil {
		t.Fatal(err)
	}
	trial := darknessParticipantTrial{activity, session, conn}
	t.Cleanup(func() { activity.mu.Lock(); activity.cancelRespawnRestriction(); activity.mu.Unlock() })
	trial.player(t, 1, 0, true)
	trial, pending := failedRestrictionSnapshotFor(t, trial, 72)
	if core.ownsPhaseScenePublication() {
		t.Fatal("generic regression accidentally selected the phase-scene branch")
	}
	oldSnapshot := pending.owner.snapshot
	next := phaseSceneReferenceForTest(t, core.Catalog, 80)
	var body SchemaBitWriter
	body.WriteBit(true)
	writeWorldDelta(&body, worldAuthority{Current: &worldReference{bubbleReference: next}})
	request := NewSelectedAccountRequest(session.currentServiceToken(), SAClientAuthoritativeDataUpdate, body.Bytes(), 0)
	if handled, err := session.handleSelectedAccountCore(t.Context(), request); !handled || err != nil {
		t.Fatal("generic Current did not defer", handled, err)
	}
	if core.DeferredMissionSnapshot == nil || !core.DeferredMissionSnapshot.coupled || core.DeferredMissionSnapshot.phaseScene || core.DeferredMissionSnapshot.scene != 80 {
		t.Fatal("generic coupled demand did not supersede old scene")
	}
	conn.mu.Lock()
	conn.fail = false
	conn.mu.Unlock()
	trial.reconcile(t)
	if err := session.resumePendingMissionPublications(t.Context()); err != nil {
		t.Fatal(err)
	}
	if !oldSnapshot.receipt.retired.Load() || oldSnapshot.receipt.written.Load() || !core.ClientSceneInitialized || !core.VisitedScenes[80] || core.MissionPublishing || core.DeferredMissionSnapshot != nil {
		t.Fatal("one generic Current could not publish its new baseline")
	}
}

func TestPartyResumeBarrierReceiptsAndExactlyOneSharedRetry(t *testing.T) {
	t.Parallel()
	for _, scenario := range []struct {
		name                    string
		followerFirst, departed bool
		launchDeparture         bool
	}{
		{name: "host-ready-first"}, {name: "follower-ready-first", followerFirst: true}, {name: "peer-departs-before-ready", departed: true},
		{name: "peer-launches-away-before-ready", departed: true, launchDeparture: true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			trials := darknessPairTrial(t)
			for _, trial := range trials {
				trial.reconcile(t)
			}
			activity := trials[0].activity
			activity.mu.Lock()
			defer activity.mu.Unlock()
			activity.checkpointDeathQualification(trials[0].session, "barrier-first")
			_, team, permitted := trials[1].activity.checkpointDeathQualification(trials[1].session, "barrier-last")
			if !team || !permitted {
				t.Fatal("pair did not qualify")
			}
			if err := activity.game.Dispatch(t.Context(), game.Event{ID: "barrier-death", Type: "combat.report", Data: map[string]any{"kind": "death", "teamWipe": true, "checkpointWipe": true}}); err != nil {
				t.Fatal(err)
			}
			if err := activity.armMissionCheckpoint(t.Context(), trials[1].session, "barrier-last"); err != nil {
				t.Fatal(err)
			}
			attempt := activity.group.checkpointAttempt
			attempt.committed = true
			for _, trial := range trials {
				checkpoint := &trial.activity.checkpoint
				if checkpoint.timer != nil {
					checkpoint.timer.Stop()
					checkpoint.timer = nil
				}
				// The shared native handshake tests independently exercise steps0–4.
				// Here the real adapter/frozen writer starts at the Load2 barrier.
				checkpoint.state.step, checkpoint.state.playerReadyAck = 4, true
				checkpoint.state.observed.ResetState = checkpointExtra(3, 0x80000064)
				checkpoint.state.observed.SliceTransitionState = checkpointGoal(0, checkpoint.state.current, 0x80000064)
				checkpoint.state.haveExtra, checkpoint.state.haveGoal = true, true
				trial.session.mu.Lock()
				trial.session.restorationWire().sensorEpoch = checkpoint.state.epoch
				trial.session.mu.Unlock()
			}
			first, last := trials[0], trials[1]
			if scenario.followerFirst {
				first, last = last, first
			}
			ready := func(trial darknessParticipantTrial) {
				trial.player(t, 2, trial.activity.checkpoint.state.epoch, true)
				trial.session.mu.Lock()
				record := trial.session.selectedCore.Senses[trial.session.selectedCore.primaryPlayerSensorKey()]
				trial.session.mu.Unlock()
				ordinal := int32(8)
				trial.activity.checkpoint.player = checkpointPlayerAdmission{ordinal: &ordinal, core: bytes.Clone(record.PlayerCore), sequence: record.Sequence}
			}
			ready(first)
			if scenario.departed {
				if scenario.launchDeparture {
					main := last.session.associatedMain()
					activity.mu.Unlock()
					err := main.selectMissionInstance(t.Context(), false, 0, DirectorSelection{})
					activity.mu.Lock()
					if err != nil {
						t.Fatal(err)
					}
				} else {
					last.session.closed.Store(true)
					last.activity.checkpoint.cancel()
					if err := attempt.resume(t.Context()); err != nil {
						t.Fatal(err)
					}
				}
				if !attempt.retried || activity.game.Snapshot().State["sceneEpoch"] != float64(2) {
					t.Fatal("departed admission trapped ready survivor")
				}
				return
			}
			if err := attempt.resume(t.Context()); err != nil {
				t.Fatal(err)
			}
			if attempt.retried || first.activity.checkpoint.pending != nil {
				t.Fatal("one fresh player released party barrier")
			}
			ready(last)
			last.conn.mu.Lock()
			last.conn.fail = true
			last.conn.mu.Unlock()
			if err := attempt.resume(t.Context()); err == nil {
				t.Fatal("partial peer resume was accepted")
			}
			if attempt.retried || activity.game.Snapshot().State["sceneEpoch"] != float64(1) {
				t.Fatal("shared retry preceded every resume receipt")
			}
			last.conn.mu.Lock()
			last.conn.fail = false
			last.conn.mu.Unlock()
			if err := attempt.resume(t.Context()); err != nil {
				t.Fatal(err)
			}
			if !attempt.retried || activity.game.Snapshot().State["sceneEpoch"] != float64(2) || activity.game.Snapshot().State["interrupted"] != false {
				t.Fatal("complete pair did not retry exactly once")
			}
			if err := attempt.resume(t.Context()); err != nil {
				t.Fatal(err)
			}
			if activity.game.Snapshot().State["sceneEpoch"] != float64(2) {
				t.Fatal("duplicate barrier advanced shared epoch")
			}
		})
	}
}

func TestPartyReadmissionDepartureAndSplitSceneCannotInheritDeath(t *testing.T) {
	t.Parallel()
	trials := darknessPairTrial(t)
	for _, trial := range trials {
		trial.reconcile(t)
	}
	host, guest := trials[0], trials[1]
	activity := host.activity
	activity.mu.Lock()
	defer activity.mu.Unlock()
	activity.checkpointDeathQualification(host.session, "split-first")
	if err := activity.game.Dispatch(t.Context(), game.Event{ID: "split-bubble-transition", Type: "strike.scene.ready", Data: map[string]any{"id": "route-9-0", "epoch": 1, "observationEpoch": 0}}); err != nil {
		t.Fatal(err)
	}
	host.conn.mu.Lock()
	host.conn.fail = true
	host.conn.mu.Unlock()
	if err := activity.reconcileRespawnRestriction(t.Context(), activity.game.Snapshot().State, false); err != nil {
		t.Fatal("peer observation tried to publish OFF to an unchanged Current", err)
	}
	if !host.wipe(t).RespawnRestricted || !activity.checkpointLife.dead {
		t.Fatal("peer transition cleared the unchanged map or resurrected dead player")
	}
	host.conn.mu.Lock()
	host.conn.fail = false
	host.conn.mu.Unlock()
	if err := activity.reconcileRespawnRestriction(t.Context(), activity.game.Snapshot().State, false); err != nil {
		t.Fatal(err)
	}
	if !host.wipe(t).RespawnRestricted {
		t.Fatal("unchanged restricted map followed the peer's scene label")
	}
	guest.session.mu.Lock()
	guest.session.restorationWire().current.Index = 72
	guest.session.restorationWire().current.Ordinal = 72
	guest.session.mu.Unlock()
	_, team, permitted := guest.activity.checkpointDeathQualification(guest.session, "split-last")
	if team || permitted || activity.group.checkpointAttempt != nil || activity.game.Snapshot().State["interrupted"] == true {
		t.Fatal("split-scene stale player proof invented a cross-map reset")
	}
	// The production lifecycle installs ordinary-respawn fallback only after
	// this final death is durably dispatched; qualification alone cannot write
	// a peer's OFF control. Dedicated handler tests exercise those receipts.
	// A reconnect/new admission cannot inherit either dead or readiness proof.
	guest.session.mu.Lock()
	guest.session.resourceJoinGeneration++
	guest.session.selectedCore.respawnRestrictionFloor = 2
	guest.session.selectedCore.respawnRestrictionReady = nil
	guest.session.mu.Unlock()
	if guest.activity.observeCheckpointLife() || guest.activity.checkpointLife.dead {
		t.Fatal("replacement inherited prior life")
	}
	members, _ := activity.checkpointPartyRoster()
	attempt := &missionCheckpointAttempt{group: activity.group, members: members, committed: true}
	guest.session.closed.Store(true)
	if current := attempt.currentMembers(); len(current) != 1 || current[0].session != host.session {
		t.Fatal("departed exact facade trapped remaining cohort")
	}
}

func TestPromotedGuestSoloRecoveryUsesItsAdmittedSlot(t *testing.T) {
	t.Parallel()
	trials := liveAsymmetricCheckpointPair(t)
	for _, trial := range trials {
		trial.reconcile(t)
	}
	host, guest := trials[0], trials[1]
	host.session.mu.Lock()
	departed := host.session.selectedCore.Join.Identity
	host.session.mu.Unlock()
	if err := host.session.associatedMain().selectMissionInstance(t.Context(), false, 0, DirectorSelection{}); err != nil {
		t.Fatal(err)
	}
	g := guest.activity.group
	g.mu.Lock()
	room := g.rooms["primary"]
	delta := cloneMembershipDelta(room.state)
	promoted := g.host == guest.activity && room.host == guest.session
	g.mu.Unlock()
	if !promoted || guest.session.selectedCore.MissionGroupSlot != 1 {
		t.Fatal("real departure did not preserve promoted guest slot")
	}
	if err := g.publishMissionMembership(t.Context(), room, delta, nil); err != nil {
		t.Fatal(err)
	}
	waitCheckpointMembershipPublisher(t, g)
	guest.activity.mu.Lock()
	reserved := guest.activity.checkpointSolo(guest.session)
	guest.activity.mu.Unlock()
	if reserved {
		t.Fatal("pending departed reservation was treated as solo")
	}
	// The newly promoted native host explicitly releases the old reservation.
	// A disconnect alone cannot prove that an unknown/pending member is dead.
	g.mu.Lock()
	generation, revision := room.state.Groups, room.state.Revision
	g.mu.Unlock()
	body := make([]byte, 16)
	binary.BigEndian.PutUint32(body, generation)
	binary.BigEndian.PutUint32(body[4:], revision)
	copy(body[8:], departed.HardwareID[:])
	request := NewSelectedAccountRequest(guest.session.currentServiceToken(), SAReleasePeerReservation, body, 0)
	if err := guest.session.handleGeneratedStory(t.Context(), request); err != nil {
		t.Fatal(err)
	}
	waitCheckpointMembershipPublisher(t, g)
	guest.activity.mu.Lock()
	defer guest.activity.mu.Unlock()
	solo, team, permitted := guest.activity.checkpointDeathQualification(guest.session, "promoted-guest-death")
	if !solo || team || !permitted {
		t.Fatal("received slot1 solo roster could not recover", solo, team, permitted)
	}
	if err := guest.activity.game.Dispatch(t.Context(), game.Event{ID: "promoted-guest-qualified-death", Type: "combat.report", Data: map[string]any{"kind": "death", "solo": true, "checkpointWipe": true}}); err != nil {
		t.Fatal(err)
	}
	if err := guest.activity.armMissionCheckpoint(t.Context(), guest.session, "promoted-guest-death"); err != nil {
		t.Fatal(err)
	}
	if guest.activity.checkpoint.state == nil {
		t.Fatal("promoted guest did not arm its actual checkpoint")
	}
}
