package bap

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strconv"
	"sync/atomic"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// This is an authenticated two-primary protocol fixture, not a native gameplay
// pass. The guest's real Current/F12 handler moves to public Skywatch while the
// host remains in restricted Lunar. No shared scene or earned phase is patched.
func splitCheckpointFallbackTrial(t *testing.T) []darknessParticipantTrial {
	t.Helper()
	trials := darknessPairTrial(t)
	for _, trial := range trials {
		main := trial.session.associatedMain()
		main.outbound = make(chan outboundBatch, 8)
		startTriggerAdmissionWriter(t, main) // Ordinary heartbeats also publish on the owned main.
		trial.reconcile(t)
		observeMissionScene(t, trial) // Consume matching initial Current before the peer leaves.
	}
	enterObservedMissionScene(t, trials[1], 48, 2, true)
	if !trials[0].wipe(t).RespawnRestricted || trials[1].wipe(t).RespawnRestricted ||
		trials[0].activity.game.Snapshot().State["scene"] != "route-6-0" {
		t.Fatal("fixture needs a restricted host64 and a real guest48 admission")
	}
	return trials
}

// Shrine of Oryx has two declared restricted find-shrine scenes: Wisdom104
// and Shrine72. Admit two real managers, earn the Baron terminal through the
// existing resolved actor helper, then publish each
// scene's declared Playing lifetime through the normal projector. This tests
// the case where BOTH clients have received effective restriction, rather than
// inferring it from a callback or pretending these clients were native-driven.
func restrictedSplitCheckpointFallbackTrial(t *testing.T) []darknessParticipantTrial {
	t.Helper()
	leader, follower, join, reservation := newMissionGroupPair(t)
	selection := shrineOryxSelection
	for _, main := range []*Session{leader, follower} {
		main.outbound = make(chan outboundBatch, 8)
		startTriggerAdmissionWriter(t, main)
		_, _ = main.resourceActivity.selectActivity(selection)
		if err := main.selectMissionInstance(t.Context(), true, 3, selection); err != nil {
			t.Fatal(err)
		}
	}
	host := admitMissionGroupNativePrimary(t, leader, "fallback-shrine-host", missionGroupJoinIdentity(t, leader, join, 1))
	leader.missionInstance().group.mu.Lock()
	leader.missionInstance().group.publishingMembership = true
	leader.missionInstance().group.mu.Unlock()
	guestJoin := missionGroupJoinIdentity(t, follower, join, 2)
	if err := host.handleGeneratedStory(t.Context(), missionGroupReservation(t, host, reservation, 1, guestJoin.Identity)); err != nil {
		t.Fatal(err)
	}
	guest := admitMissionGroupNativePrimary(t, follower, "fallback-shrine-guest", guestJoin)
	a := leader.missionInstance()
	a.group.mu.Lock()
	a.group.rooms["primary"].sensorOwnership[13] = bubbleSensorOwner{owner: 12345, enabled: true, generation: 1}
	a.group.mu.Unlock()
	var trials []darknessParticipantTrial
	for _, session := range []*Session{host, guest} {
		view := session.missionInstance()
		conn := &missionMembershipCaptureConn{key: bytes.Clone(session.crypto.key), nonce: bytes.Clone(session.crypto.txNonce)}
		session.mu.Lock()
		session.conn = conn
		core, wire := session.selectedCore, session.restorationWire()
		core.Publication.stop()
		core.Published, core.ClientSceneInitialized = true, true
		core.Load.GoalPhase, core.PendingMissionSceneLoad = 0, nil
		core.Story.Ready, core.Story.Started = true, true
		scene, err := destinationPackageScene(core.Catalog, 104)
		if err != nil {
			session.mu.Unlock()
			t.Fatal(err)
		}
		hash, err := strconv.ParseUint(scene.StateHash, 16, 32)
		if err != nil {
			session.mu.Unlock()
			t.Fatal(err)
		}
		wire.current = &bubbleReference{Index: 104, Ordinal: 104, Hash: uint32(hash)}
		wire.active, wire.handoff, wire.purgeReceived = true, false, false
		wire.pendingScene = nil
		wire.sensorEpoch, wire.sensorOwner, wire.sensorSequence = 0, 12345, 14842
		wire.sensorOwners[13] = bubbleSensorOwner{owner: 12345, enabled: true, generation: 1}
		wire.members[2].Index = 104
		// The earned prefix visited the Gatehouse before Wisdom. Retain that
		// source constructor so its terminal's normal door effect has authority.
		if _, err := core.buildDestinationSensorSnapshot(96, true, true); err != nil {
			session.mu.Unlock()
			t.Fatal("source Gatehouse constructor", err)
		}
		// Retain the adjacent Shrine source constructor as a fixture preload.
		// It enables the authored passage object; only the earned script
		// effects below choose its open target. This is not native travel proof.
		if _, err := core.buildDestinationSensorSnapshot(72, true, true); err != nil {
			session.mu.Unlock()
			t.Fatal("source Shrine preload constructor", err)
		}
		if _, err := core.buildDestinationSensorSnapshot(104, true, true); err != nil {
			session.mu.Unlock()
			t.Fatal("source Wisdom constructor", err)
		}
		session.mu.Unlock()
		trial := darknessParticipantTrial{view, session, conn}
		trial.player(t, 1, 0, true)
		trials = append(trials, trial)
		t.Cleanup(func() { view.mu.Lock(); view.checkpoint.cancel(); view.cancelRespawnRestriction(); view.mu.Unlock() })
	}
	spec := shrineOryxSpec()
	scenes, err := spec.resolve()
	if err != nil {
		t.Fatal("earned Shrine projection", err)
	}
	earned := &earnedCheckpointTrial{t: t, runtime: a.game, activity: shrineOryxDefinition(), spec: spec, scenes: scenes}
	earned.send("activity.ready", nil)
	earned.send("strike.scene.ready", map[string]any{"id": "gatehouse"})
	earned.killFixed(96, "frigoris")
	earned.send("strike.scene.ready", map[string]any{"id": "wisdom"})
	a.mu.Lock()
	err = a.drain(t.Context())
	a.mu.Unlock()
	if err != nil {
		t.Fatal("earned Shrine projection", err)
	}
	guestTrial := trials[1]
	current := phaseSceneReferenceForTest(t, "shrine-oryx", 72)
	var writer SchemaBitWriter
	writer.WriteBit(true)
	writeWorldDelta(&writer, worldAuthority{Current: &worldReference{bubbleReference: current}})
	if handled, err := guest.handleSelectedAccountCore(t.Context(), NewSelectedAccountRequest(guest.serviceToken, SAClientAuthoritativeDataUpdate, writer.Bytes(), 0)); !handled || err != nil {
		t.Fatal("actual Shrine Current admission", handled, err)
	}
	fallbackLifecycleTrial(t, guestTrial).player(t, 2, false)
	for _, trial := range trials {
		trial.session.mu.Lock()
		core, wire := trial.session.selectedCore, trial.session.restorationWire()
		entry := int32(2)
		if wire.current.Index == 72 {
			entry = 3
		}
		key := core.lifetimeSensorKey()
		trial.session.mu.Unlock()
		life := shrineOryxLifetime(entry)
		trial.activity.mu.Lock()
		err := trial.activity.projectStoryCommands(t.Context(), "fallback/source-playing/"+trial.session.id,
			[]storySensorCommand{{Role: 1, Registry: key.Key, Name: "lifetime", Family: 16, State: life}})
		if err == nil {
			err = trial.activity.reconcileRespawnRestriction(t.Context(), a.game.Snapshot().State, true)
		}
		effective := trial.activity.effectiveRespawnRestriction(trial.session)
		trial.activity.mu.Unlock()
		if err != nil || !effective || !trial.wipe(t).RespawnRestricted {
			t.Fatal("declared local Playing publication did not produce two received restrictions", err)
		}
	}
	state := a.game.Snapshot().State
	if state["phase"] != "find-shrine" || state["frigorisDefeated"] != true || state["scene"] != "shrine" {
		t.Fatal("two-restricted-map fixture did not retain its earned Baron clear", state)
	}
	return trials
}

func fallbackLifecycleTrial(t *testing.T, trial darknessParticipantTrial) playerLifecycleTrial {
	t.Helper()
	return playerLifecycleTrial{main: trial.session.associatedMain(), primary: trial.session,
		activity: trial.activity, fixture: capturedPlayerLifecycle(t)}
}

// Rebind only the independently decoded header subject, victim character and
// serial of the retained Queen death incident to this actual admission. The
// remaining payload/tags retain their original native evidence.
func fallbackDeathRequest(t *testing.T, trial darknessParticipantTrial, serial uint32) SelectedAccountRequest {
	t.Helper()
	fixture := capturedPlayerLifecycle(t)
	incident, err := DecodeStoryIncident(lifecycleFixtureBody(t, fixture.Queen["2507"]))
	if err != nil {
		t.Fatal(err)
	}
	report, err := DecodeCombatIncident(incident)
	if err != nil || !report.Victim.ownedBy(report.Context.Header.Subject) {
		t.Fatal("native fixture is not an owned player death", err)
	}
	reader := newBubbleReader(incident.Payload)
	readCombatContext(reader)
	readCombatActor(reader) // Attacker.
	reader.u(3)
	if reader.bit() {
		reader.u(32)
	}
	reader.u(3)
	reader.u(2)
	reader.u(6)
	reader.u(2)
	for range 2 {
		if reader.bit() {
			reader.u(32)
		}
	}
	if !reader.bit() {
		t.Fatal("native victim character is absent")
	}
	victimOffset := reader.Position
	if reader.u(64) != report.Context.Header.Subject.Key || reader.err != nil {
		t.Fatal("victim span differs from the independent decoder", reader.err)
	}
	trial.session.mu.Lock()
	character := trial.session.selectedCore.Join.Identity.CharacterKey
	trial.session.mu.Unlock()
	writeMSBUintBits(incident.Payload, 0, 32, uint64(serial))
	writeMSBUintBits(incident.Payload, 35, 64, character)
	writeMSBUintBits(incident.Payload, victimOffset, 64, character)
	rebound, err := DecodeCombatIncident(incident)
	if err != nil || !rebound.Victim.ownedBy(rebound.Context.Header.Subject) || rebound.Context.Header.Subject.Key != character {
		t.Fatal("death identity rebind changed its typed ownership", err)
	}
	body, err := incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return NewSelectedAccountRequest(trial.session.serviceToken, SAIncident, body, 0)
}

func fallbackDeath(t *testing.T, trial darknessParticipantTrial, serial uint32) {
	t.Helper()
	lifecycle := fallbackLifecycleTrial(t, trial)
	lifecycle.player(t, 3, true)
	runTriggerAdmissionRequest(t, trial.session, fallbackDeathRequest(t, trial, serial))
}

func requireFallbackOff(t *testing.T, trials []darknessParticipantTrial) {
	t.Helper()
	for _, trial := range trials {
		if trial.activity.checkpointLife.fallback == nil || trial.wipe(t).RespawnRestricted ||
			trial.activity.checkpoint.state != nil || trial.activity.game.Snapshot().State["interrupted"] == true {
			t.Fatal("split all-dead did not retain ordinary respawn without a checkpoint")
		}
	}
}

func TestSplitCheckpointFallbackOrdinaryRespawnNeedsBothFreshProofs(t *testing.T) {
	t.Parallel()
	for _, playerFirst := range []bool{false, true} {
		t.Run(fmt.Sprint(playerFirst), func(t *testing.T) {
			trials := splitCheckpointFallbackTrial(t)
			host, guest := trials[0], trials[1]
			before := host.activity.game.Snapshot().State
			fallbackDeath(t, host, 0x771)
			if host.activity.checkpointLife.fallback != nil || guest.activity.checkpointLife.fallback != nil || !host.wipe(t).RespawnRestricted {
				t.Fatal("a live split peer authorized fallback")
			}
			fallbackDeath(t, guest, 0x772)
			requireFallbackOff(t, trials)
			for _, field := range []string{"scene", "sceneEpoch", "phase", "ghost"} {
				if !reflect.DeepEqual(before[field], host.activity.game.Snapshot().State[field]) {
					t.Fatal("fallback changed shared progression", field)
				}
			}
			lifecycle := fallbackLifecycleTrial(t, host)
			if playerFirst {
				lifecycle.player(t, 4, false)
				if host.wipe(t).RespawnRestricted || host.activity.checkpointLife.fallback == nil {
					t.Fatal("an alive F12 alone released fallback")
				}
			}
			runTriggerAdmissionRequest(t, host.session, lifecycle.respawnRequest(t, host.session))
			if !playerFirst {
				if host.wipe(t).RespawnRestricted || host.activity.checkpointLife.fallback == nil {
					t.Fatal("a respawn incident alone released fallback")
				}
				lifecycle.player(t, 4, false)
			}
			if host.activity.checkpointLife.fallback != nil || !host.wipe(t).RespawnRestricted ||
				!host.activity.checkpointLife.readyWitness || host.activity.checkpointLife.dead ||
				guest.activity.checkpointLife.fallback == nil || guest.wipe(t).RespawnRestricted {
				t.Fatal("fresh personal resurrection failed or released another dead life")
			}
			// No repeated live F12 is needed before the next truthful primary death.
			runTriggerAdmissionRequest(t, host.session, fallbackDeathRequest(t, host, 0x773))
			if !host.activity.checkpointLife.dead {
				t.Fatal("accepted sparse live witness could not qualify the next life")
			}
		})
	}
}

type checkpointFallbackOffFailureConn struct {
	*missionMembershipCaptureConn
	fail     atomic.Bool
	failures atomic.Int32
}

func (conn *checkpointFallbackOffFailureConn) Write(data []byte) (int, error) {
	conn.mu.Lock()
	start := len(conn.responses)
	conn.mu.Unlock()
	n, err := conn.missionMembershipCaptureConn.Write(data)
	if err != nil {
		return n, err
	}
	conn.mu.Lock()
	defer conn.mu.Unlock()
	for _, response := range conn.responses[start:] {
		if !conn.fail.Load() || response.RowKind != SASensorAuthUpdate {
			continue
		}
		parsed, err := parseSensorInitializationRecords(response.Body)
		if err != nil {
			return 0, err
		}
		for _, record := range parsed.Records {
			if record.Key.Variant != 34 {
				continue
			}
			wipe, err := readHardWipeRecord(record.initialSensorRecord)
			if err == nil && !wipe.RespawnRestricted {
				conn.failures.Add(1)
				return len(data) / 2, io.ErrClosedPipe
			}
		}
	}
	return n, nil
}

func failedSplitCheckpointFallback(t *testing.T) ([]darknessParticipantTrial, *missionRespawnRestrictionPublication, *checkpointFallbackOffFailureConn) {
	t.Helper()
	trials := restrictedSplitCheckpointFallbackTrial(t)
	host, guest := trials[0], trials[1]
	fallbackDeath(t, host, 0x781)
	connection := &checkpointFallbackOffFailureConn{missionMembershipCaptureConn: &missionMembershipCaptureConn{
		key: bytes.Clone(host.session.crypto.key), nonce: bytes.Clone(host.session.crypto.txNonce)}}
	connection.fail.Store(true)
	host.session.mu.Lock()
	host.session.conn = connection
	host.session.mu.Unlock()
	fallbackLifecycleTrial(t, guest).player(t, 3, true)
	if err := guest.session.handleGeneratedStory(t.Context(), fallbackDeathRequest(t, guest, 0x782)); err == nil || connection.failures.Load() == 0 {
		t.Fatal("actual split OFF did not reach its half-write failure", err)
	}
	pending := host.activity.respawnRestriction
	if pending == nil || pending.batch.receipt.written.Load() || !host.wipe(t).RespawnRestricted ||
		host.activity.checkpointLife.fallback == nil || guest.activity.checkpointLife.fallback == nil {
		t.Fatal("partial OFF write was treated as received or lost its continuation")
	}
	return trials, pending, connection
}

func TestSplitCheckpointFallbackOneShotDeathRetriesWholeOffOnOrdinaryTraffic(t *testing.T) {
	t.Parallel()
	trials, pending, connection := failedSplitCheckpointFallback(t)
	host, guest := trials[0], trials[1]
	frozen := clonePublicationRows(pending.batch.rows)
	if err := fallbackLifecycleTrial(t, host).drain(t); err == nil || pending.batch.receipt.written.Load() || !reflect.DeepEqual(frozen, pending.batch.rows) {
		t.Fatal("repeated failed OFF rebuilt or committed its immutable publication", err)
	}
	connection.fail.Store(false)
	// No death/C06 resend: the normal handler resumes the exact pending OFF.
	runTriggerAdmissionRequest(t, host.session, NewSelectedAccountRequest(host.session.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	requireFallbackOff(t, trials)
	if !pending.batch.receipt.written.Load() || !reflect.DeepEqual(frozen, pending.batch.rows) ||
		!host.activity.checkpointLife.dead || !guest.activity.checkpointLife.dead {
		t.Fatal("ordinary traffic lost dead-life proof or did not finish the same OFF receipt")
	}
}

func TestSplitCheckpointFallbackFrozenOffCannotCrossAdmissionBoundaries(t *testing.T) {
	t.Parallel()
	for _, boundary := range []string{"departure", "new-launch-generation", "primary-replacement", "returned-current-occurrence"} {
		t.Run(boundary, func(t *testing.T) {
			trials, pending, connection := failedSplitCheckpointFallback(t)
			host := trials[0]
			main := host.session.associatedMain()
			oldCore := host.session.selectedCore
			oldWipe := host.activity.checkpointLife.fallback.wipe
			connection.fail.Store(false)
			switch boundary {
			case "departure":
				if err := main.selectMissionInstance(t.Context(), false, 0, DirectorSelection{}); err != nil {
					t.Fatal(err)
				}
			case "new-launch-generation":
				_, _ = main.resourceActivity.selectActivity(darkWithinActivity)
				if err := main.selectMissionInstance(t.Context(), true, 20, darkWithinActivity); err != nil {
					t.Fatal(err)
				}
				if main.resourceActivity.Generation == pending.scope.generation {
					t.Fatal("new selection did not retire the original generation")
				}
			case "primary-replacement":
				host.session.closed.Store(true)
				host.session.server.Registry.unregister(host.session.id)
				// A new authenticated service must retain the reserved native
				// identity/profile, rather than inventing a different hardware ID.
				fresh := admitMissionGroupNativePrimary(t, main, "fallback-replacement", oldCore.Join)
				if fresh.selectedCore == oldCore || fresh.selectedCore.Role != SelectedAccountPrimaryStream {
					t.Fatal("new authenticated manager did not replace the retired primary")
				}
				host.activity.mu.Lock()
				fresh.mu.Lock()
				borrowed := host.activity.checkpointFallbackSuppressed(fresh.selectedCore, fresh.restorationWire())
				fresh.mu.Unlock()
				host.activity.mu.Unlock()
				if borrowed || host.activity.checkpointLife.fallback != nil {
					t.Fatal("new primary inherited the prior dead-life suppression")
				}
			case "returned-current-occurrence":
				// The original OFF is still frozen. Admit an actual excursion
				// and return without F12 or policy evaluation in between, so
				// all old scope fields except the Current occurrence match.
				occurrence := oldCore.PhaseScenes.occurrence
				for _, index := range []int32{96, 104} {
					current := phaseSceneReferenceForTest(t, "shrine-oryx", index)
					var writer SchemaBitWriter
					writer.WriteBit(true)
					writeWorldDelta(&writer, worldAuthority{Current: &worldReference{bubbleReference: current}})
					request := NewSelectedAccountRequest(host.session.serviceToken, SAClientAuthoritativeDataUpdate, writer.Bytes(), 0)
					if handled, err := host.session.handleSelectedAccountCore(t.Context(), request); !handled || err != nil {
						t.Fatal("actual Current excursion", handled, err)
					}
				}
				host.session.mu.Lock()
				returned := *host.session.restorationWire().current == pending.scope.current &&
					host.session.restorationWire().sensorEpoch == pending.scope.epoch &&
					oldCore.PhaseScenes.occurrence != occurrence
				host.session.mu.Unlock()
				if !returned {
					t.Fatal("actual excursion did not isolate the new occurrence boundary")
				}
			}
			connection.mu.Lock()
			before := len(connection.responses)
			connection.mu.Unlock()
			if err := host.session.sendFrozenStoryBatch(t.Context(), pending.batch); err == nil {
				t.Fatal("old OFF publication remained deliverable after", boundary)
			}
			host.session.commitMissionPublication(pending.batch.receipt)
			connection.mu.Lock()
			after := len(connection.responses)
			connection.mu.Unlock()
			if after != before || pending.batch.receipt.written.Load() ||
				!oldCore.MissionAuthority[oldWipe].(HardWipeState).RespawnRestricted {
				t.Fatal("retired OFF sent bytes or acquired its old receipt", boundary)
			}
		})
	}
}

type checkpointFallbackDispatchFailureStore struct {
	game.Store
	fail atomic.Bool
}

func (store *checkpointFallbackDispatchFailureStore) CommitGameState(ctx context.Context, id string, revision uint64, state, event []byte, processed ...string) error {
	var input game.Event
	if err := json.Unmarshal(event, &input); err != nil {
		return err
	}
	if input.Type == "combat.report" && input.Data["kind"] == "death" && store.fail.Swap(false) {
		return errors.New("injected final death dispatch failure")
	}
	return store.Store.CommitGameState(ctx, id, revision, state, event, processed...)
}

func TestSplitCheckpointFallbackCannotPublishBeforeFinalDeathIsDurable(t *testing.T) {
	t.Parallel()
	trials := splitCheckpointFallbackTrial(t)
	host, guest := trials[0], trials[1]
	fallbackDeath(t, host, 0x791)
	store := &checkpointFallbackDispatchFailureStore{Store: host.session.server.Store}
	definition, _ := host.activity.activityDefinition()
	mission, _ := definition.gameDefinition()
	mission.ActivityHash = host.activity.selection.ActivityHash
	runtime, err := game.OpenDefinition(t.Context(), host.activity.id, host.activity.owner, mission, store)
	if err != nil {
		t.Fatal(err)
	}
	for _, trial := range trials {
		trial.activity.game = runtime
	}
	store.fail.Store(true)
	fallbackLifecycleTrial(t, guest).player(t, 3, true)
	if err := guest.session.handleGeneratedStory(t.Context(), fallbackDeathRequest(t, guest, 0x792)); err == nil {
		t.Fatal("fixture did not reject the final durable death dispatch")
	}
	if host.activity.checkpointLife.fallback != nil || guest.activity.checkpointLife.fallback != nil ||
		!host.wipe(t).RespawnRestricted || guest.activity.checkpointLife.dead {
		t.Fatal("failed final death installed peer suppression or committed dead state")
	}
	runTriggerAdmissionRequest(t, guest.session, NewSelectedAccountRequest(guest.session.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	requireFallbackOff(t, trials)
}

func TestSplitCheckpointFallbackPreservesLiveReportBeforeInstallation(t *testing.T) {
	t.Parallel()
	trials := splitCheckpointFallbackTrial(t)
	host, guest := trials[0], trials[1]
	fallbackDeath(t, host, 0x7a1)
	// A native live update can arrive before its independent respawn incident
	// while another member is still dying. It must not become a new death floor.
	lifecycle := fallbackLifecycleTrial(t, host)
	lifecycle.player(t, 4, false)
	fallbackDeath(t, guest, 0x7a2)
	requireFallbackOff(t, trials)
	if host.activity.checkpointLife.fallback.deathSequence >= 4 {
		t.Fatal("fallback mistook a queued live report for dead-life freshness")
	}
	runTriggerAdmissionRequest(t, host.session, lifecycle.respawnRequest(t, host.session))
	if host.activity.checkpointLife.fallback != nil || !host.wipe(t).RespawnRestricted {
		t.Fatal("the actual respawn required repeating the already-received live F12")
	}
}

func TestSplitCheckpointFallbackRejectsStaleLiveProofAndRetiresOldScope(t *testing.T) {
	t.Parallel()
	trials := splitCheckpointFallbackTrial(t)
	host, guest := trials[0], trials[1]
	fallbackDeath(t, host, 0x7b1)
	fallbackDeath(t, guest, 0x7b2)
	requireFallbackOff(t, trials)
	lifecycle := fallbackLifecycleTrial(t, host)
	runTriggerAdmissionRequest(t, host.session, lifecycle.respawnRequest(t, host.session))
	host.session.mu.Lock()
	core, wire := host.session.selectedCore, host.session.restorationWire()
	key, epoch, ordinal := core.primaryPlayerSensorKey(), wire.sensorEpoch, wire.current.Index>>3
	host.session.mu.Unlock()
	for _, proof := range []struct {
		name    string
		ordinal int32
		epoch   byte
		started bool
	}{{"wrong-map", ordinal + 1, epoch, true}, {"old-load", ordinal, epoch + 1, true}, {"ready-only", ordinal, epoch, false}} {
		request := startupPlayerSensorRequest(t, SelectedAccountRequest{ServiceToken: host.session.serviceToken}, key, proof.ordinal, 20, true, proof.started)
		request.Body[0] = request.Body[0]&0x80 | proof.epoch>>1
		request.Body[1] = request.Body[1]&0x7f | (proof.epoch&1)<<7
		runTriggerAdmissionRequest(t, host.session, request)
		if host.activity.checkpointLife.fallback == nil || host.wipe(t).RespawnRestricted {
			t.Fatal("stale or incomplete live proof released fallback", proof.name)
		}
	}
	lifecycle.player(t, 21, false)
	if host.activity.checkpointLife.fallback != nil || !host.wipe(t).RespawnRestricted {
		t.Fatal("later exact live proof could not resume local restriction")
	}
	// The other still-dead player actually changes Current and supplies fresh
	// readiness. Its old fallback must not leak to that new local occurrence.
	old := guest.activity.checkpointLife.fallback
	enterObservedMissionScene(t, guest, 56, 4, true)
	if old == nil || guest.activity.checkpointLife.fallback != nil || guest.wipe(t).RespawnRestricted {
		t.Fatal("a new received Current inherited the old dead-life fallback")
	}
}

func TestSplitCheckpointFallbackReturnCannotInheritUnreadyExcursion(t *testing.T) {
	t.Parallel()
	trials := splitCheckpointFallbackTrial(t)
	host, guest := trials[0], trials[1]
	fallbackDeath(t, host, 0x7c1)
	fallbackDeath(t, guest, 0x7c2)
	requireFallbackOff(t, trials)
	// No B F12 or desired-policy evaluation occurs before the actual return.
	// Full Current, core and native load epoch alone now equal the old scope.
	reportObservedMissionCurrent(t, host, 56)
	reportObservedMissionCurrent(t, host, 64)
	feedbackObservedMissionScene(t, host, 4, true)
	if host.activity.checkpointLife.fallback != nil || host.activity.checkpointLife.dead || !host.wipe(t).RespawnRestricted {
		t.Fatal("new returned Current occurrence inherited the old dead-life suppression")
	}
}
