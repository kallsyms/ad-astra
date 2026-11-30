package bap

import (
	"context"
	"errors"
	"fmt"
	"io"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Script progress starts cold. Session admission and complete encoded F4
// schemas are protocol fixtures, not evidence of native mission272 allocation.
// Resource ownership/commit, normal Input, projection and whole writes use the
// serving implementation; no mission snapshot or earned flag is injected.
type dreadnaughtCoreRecoveryTrial struct {
	policy   *earnedCheckpointTrial
	activity *activityInstance
	session  *Session
	adapter  *activityAdapter
	ctx      context.Context
	sequence uint32
}

func newDreadnaughtCoreRecoveryTrial(t *testing.T, mains ...*Session) *dreadnaughtCoreRecoveryTrial {
	t.Helper()
	definition := theDreadnaughtDefinition()
	adapter := *definition.Adapter
	definition.Adapter = &adapter
	policy := newEarnedCheckpointTrial(t, definition, theDreadnaughtSpec())
	policy.send("strike.scene.ready", map[string]any{"id": "landing"})
	policy.send("strike.scene.ready", map[string]any{"id": "cores"})
	policy.send("strike.object", map[string]any{"name": "breech", "generation": 3, "authorityGeneration": 3, "hasLiveEntity": true})
	policy.send("strike.ghost-link", map[string]any{"name": "scan:breech", "authorityRevision": 1,
		"restartRevision": 1, "scanning": false, "normalizedProgress": 1})
	policy.send("strike.object", map[string]any{"name": "breech", "generation": 3, "authorityGeneration": 3, "boundDead": true})
	if err := policy.runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	var main *Session
	if len(mains) != 0 {
		main = mains[0]
	} else {
		main = newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	main.lifetime, main.outbound = ctx, make(chan outboundBatch, 8)
	main.conn, main.cryptoReady, main.crypto = &storyPartialWriteConn{}, true,
		newSessionCryptoFromPlaintext(sessionPlaintext())
	writerDone := make(chan struct{})
	go func() {
		defer close(writerDone)
		for {
			select {
			case <-ctx.Done():
				return
			case batch := <-main.outbound:
				err := main.writeMessages(batch.messages)
				if batch.done != nil {
					batch.done <- err
				}
			}
		}
	}()
	t.Cleanup(func() { cancel(); <-writerDone })
	if _, err := main.resourceActivity.selectActivity(theDreadnaughtSelection); err != nil {
		t.Fatal(err)
	}
	activity := &activityInstance{kind: definition.Kind, selection: theDreadnaughtSelection,
		policy: &definition, game: policy.runtime, id: policy.runtime.Snapshot().ID, owner: policy.runtime.Snapshot().Owner}
	main.activity = activity
	session, join := admitGeneratedMissionForTest(t, main, "core-primary", theDreadnaughtSelection)
	session.lifetime, session.outbound = ctx, make(chan outboundBatch, 8)
	activity.sockets[0], session.activity = session, activity
	runCheckpointExpiryRequest(t, session, NewSelectedAccountRequest(join.ServiceToken, SASendClientHeartbeat, []byte{0}, 0))
	core, wire := session.selectedCore, session.restorationWire()
	scene, err := destinationPackageScene("the-dreadnaught", 72)
	if err != nil {
		t.Fatal(err)
	}
	if err := adapter.InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	core.Publication.stop()
	core.ClientSceneInitialized, core.Story.Ready, core.Story.Started = true, true, true
	core.PendingMissionSceneLoad, core.Load.GoalPhase = nil, 0
	session.selectedCoreOwned, session.restorationSocket = true, 1
	wire.current = &bubbleReference{Index: 72, Ordinal: 9, Hash: EmptyDefinitionHash}
	wire.active, wire.handoff, wire.pendingScene = true, false, nil
	core.PhaseScenes.observeCurrent(*wire.current)
	_, world := core.publicationGameplayClock()
	clock, err := newGameplayClock(world, 100)
	if err != nil {
		t.Fatal(err)
	}
	core.commitGameplayClock(clock)
	wire.restoreSensorClock(sensorClockState{Sequence: 500, Frame: 500, At: time.Now()})
	ready := startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 9, 2, true, true)
	writeMSBUintBits(ready.Body, 0, 10, uint64(wire.sensorEpoch)<<1)
	if _, err := session.destinationCoreSensorFeedback(ready); err != nil {
		t.Fatal("ordinary admitted player", err)
	}
	session.conn, session.cryptoReady, session.crypto = &storyPartialWriteConn{}, true, newSessionCryptoFromPlaintext(sessionPlaintext())
	// Isolate core recovery from unrelated music/narration deliveries. The
	// canonical core-state projector and normal Input remain unmodified.
	ordinary := adapter.Project
	adapter.Project = func(ctx context.Context, activity *activityInstance, command game.Command, state map[string]any) error {
		if command.Type == "encounter.activate" && command.Objective == "core-state" {
			return ordinary(ctx, activity, command, state)
		}
		return nil
	}
	trial := &dreadnaughtCoreRecoveryTrial{policy, activity, session, &adapter, ctx, 10}
	commands, err := theDreadnaughtCoreCommands(policy.runtime.Snapshot().State)
	if err != nil {
		t.Fatal(err)
	}
	commands = append(commands, primarySensorCommand(storyCommonRegistry, "lifetime", 16, initialActivityLifetimeState(ActivityLifetimePlaying)))
	trial.write(t, func() error { return activity.projectStoryCommands(ctx, "core-initial-arm", commands) }, false)
	return trial
}

func TestTheDreadnaughtCoreRecoveryDoesNotBlockOrRestartAnotherReceiver(t *testing.T) {
	t.Parallel()
	for _, sameJoin := range []bool{true, false} {
		t.Run(fmt.Sprintf("same-join=%t", sameJoin), func(t *testing.T) {
			sourceMain, peerMain, _, _ := newMissionGroupPair(t)
			source := newDreadnaughtCoreRecoveryTrial(t, sourceMain)
			peer := newDreadnaughtCoreRecoveryTrial(t, peerMain)
			sourceCore, peerCore := source.session.selectedCore, peer.session.selectedCore
			if sourceCore.Join.Identity.CharacterKey == peerCore.Join.Identity.CharacterKey {
				t.Fatal("two-receiver fixture requires independently admitted characters")
			}
			peer.session.resourceJoinGeneration = source.session.resourceJoinGeneration
			if !sameJoin {
				peer.session.resourceJoinGeneration++
			}
			key := StorySensorKey{theDreadnaughtMission, 4, 12}
			sourceGeneration := sourceCore.MissionAuthority[key].(ObjectInitialState).Generation
			peerGeneration := peerCore.MissionAuthority[key].(ObjectInitialState).Generation
			source.policy.send("strike.ghost-link", map[string]any{"name": "scan:wall", "authorityRevision": 1,
				"restartRevision": 1, "scanning": false, "normalizedProgress": 1})
			source.input(t, sourceGeneration, true, true, false)
			peer.input(t, peerGeneration, true, true, false)
			if sourceCore.Senses[key].Sequence != peerCore.Senses[key].Sequence {
				t.Fatal("control lost overlapping per-receiver object sequences")
			}
			source.policy.send("strike.observation.restarted", nil)
			source.policy.send("strike.scene.ready", map[string]any{"id": "cores"})
			if err := source.policy.runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
				t.Fatal(err)
			}
			// Membership is protocol scaffolding; these are actual shared-outbox
			// projections to two independently admitted/written selected cores.
			// Put the non-source first so its missing readiness is discriminating.
			group := &missionGroup{host: source.activity,
				participants: []*activityInstance{peer.activity, source.activity},
				admitted:     map[*activityInstance]bool{source.activity: true, peer.activity: true}}
			source.activity.group, peer.activity.group = group, group
			peer.activity.game = source.policy.runtime
			peer.session.restorationWire().current = &bubbleReference{Index: 128, Ordinal: 16, Hash: EmptyDefinitionHash}
			peerCore.Story.Started = false
			request := source.request(t, sourceGeneration, false, true)
			done := make(chan error, 1)
			go func() { done <- source.adapter.Input(source.ctx, source.activity, source.session, request) }()
		delivery:
			for {
				select {
				case err := <-done:
					if err != nil {
						t.Fatal("non-source receiver held the source recovery", err)
					}
					break delivery
				case batch := <-source.session.outbound:
					if err := finishStoryBatch(source.session, batch); err != nil {
						t.Fatal(err)
					}
				case batch := <-peer.session.outbound:
					if err := finishStoryBatch(peer.session, batch); err != nil {
						t.Fatal(err)
					}
				case <-source.ctx.Done():
					t.Fatal("two-receiver publication timed out", source.ctx.Err())
				}
			}
			state := source.policy.runtime.Snapshot().State
			recovery := state["coreRecoveryRequests"].(map[string]any)["wall"].(map[string]any)
			if recovery["producerCharacter"] != fmt.Sprintf("%016x", sourceCore.Join.Identity.CharacterKey) ||
				recovery["resourceJoin"] != fmt.Sprintf("%016x", source.session.resourceJoinGeneration) {
				t.Fatal("request did not retain its authenticated ingress source", recovery)
			}
			if sourceCore.MissionAuthority[key].(ObjectInitialState).Generation != sourceGeneration+1 ||
				peerCore.MissionAuthority[key].(ObjectInitialState).Generation != peerGeneration ||
				len(source.policy.runtime.Snapshot().Pending) != 0 || len(source.activity.storyPending) != 0 || len(peer.activity.storyPending) != 0 {
				t.Fatal("shared drain omitted source restart, restarted peer or retained the outbox")
			}
		})
	}
}

func TestTheDreadnaughtCoreRecoveryCommittedSourceHandoffKeepsCollidingReceipts(t *testing.T) {
	t.Parallel()
	sourceMain, peerMain, _, _ := newMissionGroupPair(t)
	source := newDreadnaughtCoreRecoveryTrial(t, sourceMain)
	peer := newDreadnaughtCoreRecoveryTrial(t, peerMain)
	key := StorySensorKey{theDreadnaughtMission, 4, 12}
	generation := source.session.selectedCore.MissionAuthority[key].(ObjectInitialState).Generation
	if peer.session.selectedCore.MissionAuthority[key].(ObjectInitialState).Generation != generation {
		t.Fatal("handoff control requires colliding published lifetimes")
	}
	peer.session.resourceJoinGeneration = source.session.resourceJoinGeneration
	source.policy.send("strike.ghost-link", map[string]any{"name": "scan:wall", "authorityRevision": 1,
		"restartRevision": 1, "scanning": false, "normalizedProgress": 1})
	source.input(t, generation, true, true, false)
	source.policy.send("strike.observation.restarted", nil)
	source.policy.send("strike.scene.ready", map[string]any{"id": "cores"})
	if err := source.policy.runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	group := &missionGroup{host: source.activity, participants: []*activityInstance{source.activity, peer.activity},
		admitted: map[*activityInstance]bool{source.activity: true, peer.activity: true}}
	source.activity.group, peer.activity.group = group, group
	peer.activity.game = source.policy.runtime
	sourceProject, peerProject := source.adapter.Project, peer.adapter.Project
	hold := func(context.Context, *activityInstance, game.Command, map[string]any) error {
		return errStoryStreamPending
	}
	source.adapter.Project, peer.adapter.Project = hold, hold
	first := source.request(t, generation, false, true)
	if err := source.adapter.Input(source.ctx, source.activity, source.session, first); !errors.Is(err, errStoryStreamPending) {
		t.Fatal("first committed source did not retain its held request", err)
	}
	before := source.policy.runtime.Snapshot()
	if len(before.Pending) != 1 {
		t.Fatal("first source omitted its recovery command")
	}
	// Both per-main join counters and object sequences collide. An encoded F4
	// alone must not supply trusted source ownership before resource commit.
	peer.sequence = source.sequence - 1
	body := carryRecoverySenseBatch(StorySenseRecord{Sensor: key, State: generation, Sequence: source.sequence,
		Values: []StoryValue{{Schema: 0x80800478, BoundEntity: &ObjectBoundEntitySenseState{}}}})
	writeMSBUintBits(body, 0, 10, uint64(peer.session.restorationWire().sensorEpoch)<<1)
	uncommitted := NewSelectedAccountRequest(peer.session.serviceToken, SAKind06, body, 0)
	if err := peer.adapter.Input(peer.ctx, peer.activity, peer.session, uncommitted); err != nil && !errors.Is(err, errStoryStreamPending) {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(source.policy.runtime.Snapshot(), before) {
		t.Fatal("uncommitted decoded F4 acquired producer identity or changed recovery")
	}
	second := peer.request(t, generation, false, true)
	if peer.sequence != source.sequence {
		t.Fatal("handoff control lost its colliding object sequence")
	}
	if err := peer.adapter.Input(peer.ctx, peer.activity, peer.session, second); !errors.Is(err, errStoryStreamPending) {
		t.Fatal("second committed source lost its held request", err)
	}
	pending := source.policy.runtime.Snapshot().Pending
	request := source.policy.runtime.Snapshot().State["coreRecoveryRequests"].(map[string]any)["wall"].(map[string]any)
	if len(pending) != 2 || pending[0].ID == pending[1].ID ||
		request["producerCharacter"] != fmt.Sprintf("%016x", peer.session.selectedCore.Join.Identity.CharacterKey) {
		t.Fatal("colliding per-receiver reports lost a distinct receipt or suppressed source handoff", pending, request)
	}
	source.adapter.Project, peer.adapter.Project = sourceProject, peerProject
	// The departed source no longer participates in the common drain. Its
	// old command cannot adopt the new receiver's current recovery request.
	source.activity.retired = true
	peer.write(t, func() error { return peer.activity.drain(peer.ctx) }, false)
	newGeneration := peer.session.selectedCore.MissionAuthority[key].(ObjectInitialState).Generation
	if newGeneration != generation+1 || source.session.selectedCore.MissionAuthority[key].(ObjectInitialState).Generation != generation ||
		len(source.policy.runtime.Snapshot().Pending) != 0 {
		t.Fatal("handoff omitted the new source's one restart or restarted the departed source")
	}
	peer.input(t, newGeneration, true, true, false)
	peer.input(t, newGeneration, false, true, false)
	if !theDreadnaughtCoreFlag(source.policy.runtime.Snapshot().State, "coreDead", "wall") ||
		!theDreadnaughtCoreFlag(source.policy.runtime.Snapshot().State, "coreDead", "breech") {
		t.Fatal("current published handoff life could not earn death without losing its earned sibling")
	}
}

func (trial *dreadnaughtCoreRecoveryTrial) write(t *testing.T, action func() error, fail bool) []orderedInitialSensorRecord {
	t.Helper()
	connection := trial.session.conn.(*storyPartialWriteConn)
	connection.fail = fail
	done := make(chan error, 1)
	go func() { done <- action() }()
	var written []orderedInitialSensorRecord
	for {
		select {
		case err := <-done:
			if fail {
				if !errors.Is(err, io.ErrClosedPipe) {
					t.Fatal("expected retained failed whole write", err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			connection.fail = false
			return written
		case batch := <-trial.session.outbound:
			for _, row := range feedbackBatchRows(t, batch) {
				if row.RowKind == SASensorAuthUpdate {
					stream, err := parseSensorInitializationRecords(row.Body)
					if err != nil {
						t.Fatal(err)
					}
					written = append(written, stream.Records...)
				}
			}
			err := finishStoryBatch(trial.session, batch)
			if err != nil && !(fail && errors.Is(err, io.ErrClosedPipe)) {
				t.Fatal(err)
			}
		case <-trial.ctx.Done():
			t.Fatal("core publication timed out", trial.ctx.Err())
		}
	}
}

func (trial *dreadnaughtCoreRecoveryTrial) input(t *testing.T, generation int32, live, bound bool, fail bool) []orderedInitialSensorRecord {
	t.Helper()
	request := trial.request(t, generation, live, bound)
	return trial.write(t, func() error { return trial.adapter.Input(trial.ctx, trial.activity, trial.session, request) }, fail)
}

func (trial *dreadnaughtCoreRecoveryTrial) request(t *testing.T, generation int32, live, bound bool) SelectedAccountRequest {
	t.Helper()
	trial.sequence++
	record := StorySenseRecord{Sensor: StorySensorKey{theDreadnaughtMission, 4, 12}, State: generation, Enabled: live, Sequence: trial.sequence}
	if bound {
		record.Values = []StoryValue{{Schema: 0x80800478, BoundEntity: &ObjectBoundEntitySenseState{}}}
	}
	body := carryRecoverySenseBatch(record)
	writeMSBUintBits(body, 0, 10, uint64(trial.session.restorationWire().sensorEpoch)<<1)
	request := NewSelectedAccountRequest(trial.session.serviceToken, SAKind06, body, 0)
	if _, err := trial.session.destinationCoreSensorFeedback(request); err != nil {
		t.Fatal("ordinary owned whole-packet ingress", err)
	}
	return request
}

func TestTheDreadnaughtLostCoreWitnessPublishesOneGuardedNewLife(t *testing.T) {
	t.Parallel()
	for _, interruption := range []string{"reconnect immediate", "reconnect held", "personal respawn"} {
		t.Run(interruption, func(t *testing.T) {
			trial := newDreadnaughtCoreRecoveryTrial(t)
			core := trial.session.selectedCore
			wallKey := StorySensorKey{theDreadnaughtMission, 4, 12}
			breechKey, passageKey := StorySensorKey{theDreadnaughtMission, 4, 10}, StorySensorKey{theDreadnaughtMission, 4, 11}
			breech, passage := core.MissionAuthority[breechKey], core.MissionAuthority[passageKey]
			generation := core.MissionAuthority[wallKey].(ObjectInitialState).Generation
			trial.policy.send("strike.ghost-link", map[string]any{"name": "scan:wall", "authorityRevision": 1,
				"restartRevision": 1, "scanning": false, "normalizedProgress": 1})
			trial.input(t, generation, false, true, false)
			requests, _ := trial.policy.runtime.Snapshot().State["coreRecoveryRequests"].(map[string]any)
			if len(requests) != 0 {
				t.Fatal("never-live getter requested replacement")
			}
			trial.input(t, generation, true, true, false)
			if interruption != "personal respawn" {
				trial.policy.send("strike.observation.restarted", nil)
				trial.policy.send("strike.scene.ready", map[string]any{"id": "cores"})
			} else {
				trial.policy.send("combat.report", map[string]any{"kind": "death", "solo": false, "checkpointWipe": false})
				trial.policy.send("player.respawned", nil)
				trial.input(t, generation, false, true, false)
				if !theDreadnaughtCoreFlag(trial.policy.runtime.Snapshot().State, "coreDead", "wall") ||
					core.MissionAuthority[wallKey].(ObjectInitialState).Generation != generation {
					t.Fatal("ordinary unrestricted respawn lost its witness or unnecessarily replaced the core")
				}
				return
			}
			if err := trial.policy.runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
				t.Fatal(err)
			}
			// Preserved pre-fix control: Enabled-only observer restoration keeps
			// the same native lifetime and cannot repair an already dead object.
			commands, err := theDreadnaughtCoreCommands(trial.policy.runtime.Snapshot().State)
			if err != nil {
				t.Fatal(err)
			}
			trial.write(t, func() error { return trial.activity.projectStoryCommands(trial.ctx, "old-observer-restore", commands) }, false)
			if core.MissionAuthority[wallKey].(ObjectInitialState).Generation != generation {
				t.Fatal("Enabled-only control unexpectedly replaced the old life")
			}
			trial.input(t, generation-1, false, true, false)
			trial.input(t, generation, false, false, false)
			// A held outbox must use the latest admitted getter when Started
			// returns, even if another newer dead report arrived meanwhile.
			if interruption == "reconnect held" {
				core.Story.Started = false
				for range 2 {
					request := trial.request(t, generation, false, true)
					if err := trial.adapter.Input(trial.ctx, trial.activity, trial.session, request); !errors.Is(err, errStoryStreamPending) {
						t.Fatal("temporarily unready replacement consumed its outbox", err)
					}
				}
				if len(trial.policy.runtime.Snapshot().Pending) != 1 || len(trial.activity.storyPending) != 0 ||
					len(trial.session.outbound) != 0 || core.MissionAuthority[wallKey].(ObjectInitialState).Generation != generation {
					t.Fatal("delayed Started lost/duplicated the request or published early")
				}
				core.Story.Started = true
			}
			failed := interruption == "reconnect held"
			written := trial.input(t, generation, false, true, failed)
			if failed {
				if len(trial.activity.storyPending) != 1 || len(trial.policy.runtime.Snapshot().Pending) != 1 {
					t.Fatal("failed replacement lost its durable command/immutable plan")
				}
				written = trial.write(t, func() error { return trial.activity.drain(trial.ctx) }, false)
			}
			newGeneration := core.MissionAuthority[wallKey].(ObjectInitialState).Generation
			if newGeneration != generation+1 || !reflect.DeepEqual(core.MissionAuthority[breechKey], breech) ||
				!reflect.DeepEqual(core.MissionAuthority[passageKey], passage) {
				t.Fatal("replacement omitted new life or changed earned/sibling authority", generation, newGeneration)
			}
			count := 0
			for _, record := range written {
				if record.Key == wallKey {
					got, present, err := checkpointObjectRecordGeneration(record.initialSensorRecord)
					if err != nil || !present || got != newGeneration {
						t.Fatal("actual whole writer did not publish the new F4 generation", got, err)
					}
					count++
				}
			}
			if count != 1 || theDreadnaughtCoreFlag(trial.policy.runtime.Snapshot().State, "coreDead", "wall") {
				t.Fatal("recovery duplicated native replacement or credited unproven death", count)
			}
			if rows := trial.input(t, generation, false, true, false); len(rows) != 0 {
				t.Fatal("old getter replaced the newer lifetime", rows)
			}
			trial.policy.send("strike.observation.restarted", nil)
			trial.policy.send("strike.scene.ready", map[string]any{"id": "cores"})
			if err := trial.policy.runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
				t.Fatal(err)
			}
			trial.input(t, generation, false, true, false)
			trial.input(t, newGeneration, false, true, false)
			if core.MissionAuthority[wallKey].(ObjectInitialState).Generation != newGeneration ||
				theDreadnaughtCoreFlag(trial.policy.runtime.Snapshot().State, "coreDead", "wall") {
				t.Fatal("readmission/terminal alone restarted or credited the new life")
			}
			trial.input(t, newGeneration, true, true, false)
			trial.input(t, newGeneration, false, true, false)
			if !theDreadnaughtCoreFlag(trial.policy.runtime.Snapshot().State, "coreDead", "wall") ||
				!theDreadnaughtCoreFlag(trial.policy.runtime.Snapshot().State, "coreDead", "breech") {
				t.Fatal("fresh published life could not earn death while retaining its earned sibling")
			}
			if _, restricted := theDreadnaughtRespawnRestriction().Evaluate(missionRespawnRestrictionContext{
				SceneIndex: 72, State: trial.policy.runtime.Snapshot().State}); restricted {
				t.Fatal("test incorrectly relies on an ordinary shared Cores checkpoint")
			}
		})
	}
}

func TestTheDreadnaughtCoreRecoveryRetiresAfterOwnedBacktrack(t *testing.T) {
	t.Parallel()
	for _, stage := range []string{"before plan", "failed whole write", "newer constructor"} {
		t.Run(stage, func(t *testing.T) {
			trial := newDreadnaughtCoreRecoveryTrial(t)
			core := trial.session.selectedCore
			key := StorySensorKey{theDreadnaughtMission, 4, 12}
			prior := core.MissionAuthority[key].(ObjectInitialState)
			trial.policy.send("strike.ghost-link", map[string]any{"name": "scan:wall", "authorityRevision": 1,
				"restartRevision": 1, "scanning": false, "normalizedProgress": 1})
			trial.input(t, prior.Generation, true, true, false)
			trial.policy.send("strike.observation.restarted", nil)
			trial.policy.send("strike.scene.ready", map[string]any{"id": "cores"})
			if err := trial.policy.runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
				t.Fatal(err)
			}
			if stage == "before plan" {
				core.Story.Started = false
				request := trial.request(t, prior.Generation, false, true)
				if err := trial.adapter.Input(trial.ctx, trial.activity, trial.session, request); !errors.Is(err, errStoryStreamPending) {
					t.Fatal("missing Started consumed the recovery command", err)
				}
			} else {
				trial.input(t, prior.Generation, false, true, true)
				if len(trial.activity.storyPending) != 1 {
					t.Fatal("control did not retain a failed native delivery plan")
				}
			}
			pending := trial.policy.runtime.Snapshot().Pending
			if len(pending) != 1 {
				t.Fatal("recovery control omitted its single source command", pending)
			}
			command := pending[0]
			id := command.Type + "/" + command.Objective + "/" + command.ID
			newer := prior
			if stage == "newer constructor" {
				// A later constructor is independent authority. Cancellation
				// must never roll it back to the failed request's old life.
				newer.Generation += 5
				core.MissionAuthority[key] = newer
			}
			join := NewSelectedAccountRequest(trial.session.serviceToken, SAKind06, nil, 0)
			// Ordinary owned Current and its player Ready/Started producer,
			// backtracking to the already earned Landing room, retire the
			// obsolete Cores request through the actual admission path.
			current := movieCurrentRequest(join, 128, EmptyDefinitionHash)
			trial.write(t, func() error { return trial.session.handleGeneratedStory(trial.ctx, current) }, false)
			core.Story.Started = true
			ready := startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 16, 200, true, true)
			writeMSBUintBits(ready.Body, 0, 10, uint64(trial.session.restorationWire().sensorEpoch)<<1)
			trial.write(t, func() error { return trial.session.handleGeneratedStory(trial.ctx, ready) }, false)
			if trial.policy.runtime.Snapshot().State["scene"] != "landing" ||
				len(trial.activity.storyPending) != 0 || core.MissionPublishing ||
				!trial.activity.retiredMissionPublications[id] || trial.activity.storyApplied[id] {
				t.Fatal("source supersession retained/replayed delivery or invented success", trial.policy.runtime.Snapshot().State)
			}
			if got := core.MissionAuthority[key].(ObjectInitialState); !reflect.DeepEqual(got, newer) {
				t.Fatal("retirement failed to restore only its own speculative authority", got, newer)
			}
			// An acknowledgement-save retry cannot revive a cancelled ID.
			if rows := trial.write(t, func() error {
				return trial.adapter.Project(trial.ctx, trial.activity, command, trial.policy.runtime.Snapshot().State)
			}, false); len(rows) != 0 {
				t.Fatal("cancelled source command wrote after retirement", rows)
			}
			current = movieCurrentRequest(join, 72, EmptyDefinitionHash)
			trial.write(t, func() error { return trial.session.handleGeneratedStory(trial.ctx, current) }, false)
			ready = startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 9, 201, true, true)
			writeMSBUintBits(ready.Body, 0, 10, uint64(trial.session.restorationWire().sensorEpoch)<<1)
			trial.write(t, func() error { return trial.session.handleGeneratedStory(trial.ctx, ready) }, false)
			if trial.policy.runtime.Snapshot().State["scene"] != "cores" {
				t.Fatal("ordinary return did not readmit Cores")
			}
			if rows := trial.write(t, func() error {
				return trial.adapter.Project(trial.ctx, trial.activity, command, trial.policy.runtime.Snapshot().State)
			}, false); len(rows) != 0 {
				t.Fatal("cancelled old command revived on Cores revisit", rows)
			}
			returned := core.MissionAuthority[key].(ObjectInitialState).Generation
			trial.input(t, returned, false, true, false)
			replaced := core.MissionAuthority[key].(ObjectInitialState).Generation
			if stage == "newer constructor" {
				if replaced != returned {
					t.Fatal("a constructor's unwitnessed new life was blindly restarted")
				}
			} else if returned != prior.Generation || replaced != returned+1 {
				t.Fatal("returning to the retained dead core could not request one fresh life", prior.Generation, returned, replaced)
			}
			if theDreadnaughtCoreFlag(trial.policy.runtime.Snapshot().State, "coreDead", "wall") {
				t.Fatal("readmission replacement credited unproven death")
			}
			trial.input(t, replaced, true, true, false)
			trial.input(t, replaced, false, true, false)
			if !theDreadnaughtCoreFlag(trial.policy.runtime.Snapshot().State, "coreDead", "wall") {
				t.Fatal("fresh return allocation could not earn the remaining core")
			}
		})
	}
}
