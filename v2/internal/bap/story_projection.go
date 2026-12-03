package bap

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"sort"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var errStoryStreamPending = errors.New("mission service is not available yet")

func (a *activityInstance) project(ctx context.Context, command game.Command) error {
	var state map[string]any
	if a.game != nil {
		state = a.game.Snapshot().State
	}
	return a.missionProjector(state)(ctx, command)
}

func (a *activityInstance) projectStoryCommand(ctx context.Context, command game.Command) error {
	commands, err := storyEffectCommands(command.Type + "/" + command.Objective)
	if err != nil {
		return err
	}
	return a.projectStoryCommands(ctx, command.Type+"/"+command.Objective+"/"+command.ID, commands)
}

// The activity mutex serializes mission commands. Build and validate the whole
// effect before committing authority or consuming output contexts. Retained
// state is committed once before sending. Frozen delivery plans track receipts;
// replacement snapshots recover the last published baseline before pending stages.
func (a *activityInstance) projectStoryCommands(ctx context.Context, id string, commands []storySensorCommand) error {
	if a.storyApplied[id] {
		return nil
	}
	if plan := a.storyPending[id]; plan != nil {
		return a.deliverStoryPlan(ctx, id, plan)
	}
	if len(a.storyPending) != 0 {
		return fmt.Errorf("%w: an earlier mission publication remains due", errStoryStreamPending)
	}
	for _, command := range commands {
		if err := command.validatePlayerReferencePreservation(); err != nil {
			return err
		}
	}
	// Authored policy names its local player. Fireteam membership chooses the
	// concrete primary sensor; stream Role remains a separate dimension.
	if primary := a.sockets[0]; primary != nil {
		primary.mu.Lock()
		slot := 0
		if primary.selectedCore != nil {
			slot = primary.selectedCore.MissionGroupSlot
		}
		primary.mu.Unlock()
		if slot != 0 {
			commands = append([]storySensorCommand(nil), commands...)
			for i := range commands {
				if commands[i].Role == 1 && commands[i].Family == 12 && commands[i].Name == "players[0]" && !commands[i].PreservePlayerReference {
					commands[i].Name = fmt.Sprintf("players[%d]", slot)
				}
			}
		}
	}
	// Idle demand is independent of command validity. Process an already-due
	// status before sampling command clocks or taking publication ownership.
	seenIdleRoles := map[int]bool{}
	for _, command := range commands {
		if command.Role < 1 || command.Role > len(a.sockets) || seenIdleRoles[command.Role] {
			continue
		}
		seenIdleRoles[command.Role] = true
		if target := a.sockets[command.Role-1]; target != nil {
			if err := a.publishDueSensorStatus(target); err != nil {
				return err
			}
		}
	}
	type pendingStream struct {
		target      *Session
		core        *selectedAccountCore
		generation  uint64
		initial     map[StorySensorKey]missionSensorState
		annotations map[StorySensorKey]SensorInitialState
		commands    *missionCommandPreparation
		wire        towerBubbleState
		clock       gameplayClockState
		worldID     uint64
		worldState  map[StorySensorKey]missionSensorState
		boundStates map[StorySensorKey]missionSensorState
		retainWorld map[StorySensorKey]bool
	}
	type pendingPublication struct {
		role      int
		stream    *pendingStream
		builder   missionPublicationStages
		stages    []missionPublicationStage
		responses []SelectedAccountResponse
		after     map[StorySensorKey]missionSensorState
		clock     gameplayClockState
		guards    []storyPublicationGuard
	}
	var publications []*pendingPublication
	pending := map[int]*pendingStream{}
	type allocationTarget struct {
		role int
		key  StorySensorKey
	}
	seenTargets := map[allocationTarget]bool{}
	for commandIndex := 0; commandIndex < len(commands); commandIndex++ {
		command := commands[commandIndex]
		if command.Role < 1 || command.Role > len(a.sockets) {
			return fmt.Errorf("invalid mission role %d", command.Role)
		}
		target := a.sockets[command.Role-1]
		if target == nil || target.closed.Load() {
			return fmt.Errorf("%w: role %d", errStoryStreamPending, command.Role)
		}
		p := pending[command.Role]
		if p == nil {
			target.mu.Lock()
			if target.selectedCore == nil {
				target.mu.Unlock()
				return fmt.Errorf("mission role %d has not joined", command.Role)
			}
			if target.selectedCore.PeerWithdrawn || target.selectedCore.MissionPublishing {
				target.mu.Unlock()
				return fmt.Errorf("%w: role %d is held by another publication", errStoryStreamPending, command.Role)
			}
			baseline, err := target.selectedCore.storyBaselineAuthorities()
			if err != nil {
				target.mu.Unlock()
				return err
			}
			prepared := target.selectedCore.prepareMissionCommands()
			p = &pendingStream{target: target, core: target.selectedCore, generation: target.resourceJoinGeneration, initial: baseline, annotations: maps.Clone(target.selectedCore.SensorAuthority), commands: prepared, retainWorld: make(map[StorySensorKey]bool)}
			clock := *target.restorationWire()
			clock.advanceSensorClock(time.Now())
			prepared.core.MissionClock = clock.sensorSequence
			target.mu.Unlock()
			pending[command.Role] = p
		}
		// A role switch remains a transport/application boundary. Startup
		// composes its roster into one stage inside this same role batch.
		if len(publications) == 0 || publications[len(publications)-1].role != command.Role {
			publications = append(publications, &pendingPublication{role: command.Role, stream: p})
		}
		publication := publications[len(publications)-1]
		if command.PublicationGuard != nil {
			publication.guards = append(publication.guards, command.PublicationGuard)
		}
		startup, consumed, err := p.commands.prepareStoryStartup(p.core.Catalog, commands[commandIndex:])
		if err != nil {
			return err
		}
		if consumed != 0 {
			for _, rest := range commands[commandIndex+1 : commandIndex+consumed] {
				if rest.PublicationGuard != nil {
					publication.guards = append(publication.guards, rest.PublicationGuard)
				}
			}
			for _, startupCommand := range commands[commandIndex : commandIndex+consumed] {
				if startupCommand.RetainWorld {
					return fmt.Errorf("startup cannot retain an unadmitted world controller")
				}
				if startupCommand.ResumeAllocation {
					return fmt.Errorf("startup cannot resume an allocation")
				}
			}
			publication.builder.addStartup(startup)
			publication.after = maps.Clone(p.commands.changed)
			commandIndex += consumed - 1
			continue
		}
		key, err := command.sensorKey(p.core.Catalog)
		if err != nil {
			return err
		}
		targetKey := allocationTarget{command.Role, key}
		if previousResume, seen := seenTargets[targetKey]; seen && (previousResume || command.ResumeAllocation) {
			return fmt.Errorf("allocation resume cannot share a target with another command")
		}
		seenTargets[targetKey] = command.ResumeAllocation
		if command.ResumeAllocation {
			// p.initial precedes this immutable plan. A locally staged first
			// allocation is not a published lifetime to inherit. Earlier pending
			// plans and active publications were rejected before this planning;
			// retries use their frozen bytes rather than deciding again here.
			command.Restart, err = command.resumeAllocationRestart(p.initial[key])
			if err != nil {
				return err
			}
			command = command.retainResumedActorCommands(p.initial[key])
		}
		if command.RetainWorld {
			if command.Role != 2 {
				return fmt.Errorf("retained world authority requires mission role2")
			}
			p.retainWorld[key] = true
		}
		var state missionSensorState
		if command.ActorArguments != nil && (command.PlayerTokens != nil || command.State != nil || command.Restart || command.DeviceTargets != nil) {
			return fmt.Errorf("actor argument update cannot replace or restart authority")
		}
		if command.DeviceTargets != nil && (command.PlayerTokens != nil || command.State != nil || command.Restart) {
			return fmt.Errorf("device target update cannot replace or restart authority")
		}
		if command.PlayerTokens != nil {
			player := p.commands.core.currentMissionPlayer(key)
			player.ObjectTokens = append([]uint32(nil), (*command.PlayerTokens)...)
			state = missionPlayerState{player}
			p.commands.retain(key, state)
		} else {
			if wipe, ok := command.State.(HardWipeState); ok && p.commands.core.managedRespawnRestriction() {
				// Managed Boolean0 belongs to the explicit boundary publisher.
				// Legacy effects may still own B1/timer fields, but cannot turn
				// restriction on or off as an accidental whole-record default.
				published, _ := p.initial[key].(HardWipeState)
				command.State = wipe.withRespawnRestriction(published.RespawnRestricted)
			}
			if command.ActorArguments != nil {
				command.State, err = p.commands.core.actorNamedArgumentState(key, command.ActorArguments)
				if err != nil {
					return err
				}
			}
			if command.DeviceTargets != nil {
				command.State, err = p.commands.core.deviceTargetState(key, command.DeviceTargets)
				if err != nil {
					return err
				}
			}
			if command.RetainWorld && p.target.newPublicMissionCohort(p.core, key, p.commands.core.MissionAuthority[key], command.State) {
				// Start an omitted controller, or take over its original ambient
				// generation. A retained mission generation is a surviving
				// occurrence, including on normal replacement.
				command.Restart = true
			}
			p.commands.core.MissionClock++
			result, applyErr := p.commands.apply(key, command.State, command.Restart, p.commands.core.MissionClock, command.Cinematic)
			state, err = result.Publication, applyErr
			if err != nil {
				return err
			}
		}
		lifetime, fullResults := state.(ActivityLifetimeState)
		fullResults = fullResults && lifetime.Phase == ActivityLifetimeResults
		record, err := missionCommandRecord(state, false)
		if err != nil {
			return err
		}
		if fullResults {
			// Both authorities must reach the same native apply/callback pass.
			// The terminal sample comes from the previously owned countdown;
			// delayed publication must not move its completion deadline.
			if publication.builder.keys[key] {
				publication.builder.barrier()
			}
			countdownKey := p.commands.core.activityTimerSensorKey()
			prior, exists := p.commands.core.MissionAuthority[countdownKey].(missionTimerState)
			if !exists {
				return fmt.Errorf("results require an owned mission countdown")
			}
			timer, err := terminalMissionCountdown(prior.ActivityTimerState)
			if err != nil {
				return err
			}
			if err := publication.builder.addDerived(countdownKey, timer.record(true)); err != nil {
				return err
			}
			p.commands.retain(countdownKey, missionTimerState{timer})
		}
		if err := publication.builder.add(key, record); err != nil {
			return err
		}
		if sequence, ok := command.State.(SequenceSensorState); ok {
			publication.builder.sequences = append(publication.builder.sequences, missionSequencePublication{
				index: len(publication.builder.current) - 1, state: sequence, restart: command.Restart,
			})
		}
		if command.SampleObjectTimer {
			object, ok := state.(ObjectInitialState)
			if !ok {
				return fmt.Errorf("object timer command has non-object authority")
			}
			publication.builder.objectTimers = append(publication.builder.objectTimers, missionObjectTimerPublication{
				index: len(publication.builder.current) - 1, state: object, deadlineUnixMilli: command.ObjectTimerDeadlineUnixMilli,
			})
		}
		if command.ObjectiveTimerDeadlineUnixMilli != 0 {
			objective, ok := state.(PlayerObjectiveState)
			if !ok || objective.Timer == nil {
				return fmt.Errorf("objective deadline requires objective timer authority")
			}
			publication.builder.objectiveTimers = append(publication.builder.objectiveTimers, missionObjectiveTimerPublication{
				index: len(publication.builder.current) - 1, state: objective, deadlineUnixMilli: command.ObjectiveTimerDeadlineUnixMilli,
			})
		}
		if cinematic, ok := state.(CinematicSensorState); ok {
			publication.builder.cinematics = append(publication.builder.cinematics, missionCinematicPublication{index: len(publication.builder.current) - 1, state: cinematic, intent: command.Cinematic})
		}
		publication.after = maps.Clone(p.commands.changed)
	}
	for _, publication := range publications {
		var err error
		publication.stages, err = publication.builder.build()
		if err != nil {
			return err
		}
	}
	var toLock []*pendingStream
	for role := 1; role <= len(a.sockets); role++ {
		if p := pending[role]; p != nil {
			toLock = append(toLock, p)
		}
	}
	sort.Slice(toLock, func(i, j int) bool {
		return sessionLockOrderKey(toLock[i].target) < sessionLockOrderKey(toLock[j].target)
	})
	var guardSets [][]storyPublicationGuard
	for _, publication := range publications {
		if len(publication.guards) > 0 {
			guardSets = append(guardSets, publication.guards)
		}
	}
	unlockGroups := lockStoryPublicationGroups(guardSets...)
	groupsReleased := false
	defer func() {
		if !groupsReleased {
			unlockGroups()
		}
	}()
	var locked []*pendingStream
	for _, p := range toLock {
		p.target.mu.LockOrdered(sessionLockOrderKey(p.target))
		locked = append(locked, p)
		if p.target.closed.Load() || p.target.selectedCore != p.core || p.target.resourceJoinGeneration != p.generation {
			for index := len(locked) - 1; index >= 0; index-- {
				locked[index].target.mu.Unlock()
			}
			return fmt.Errorf("%w: owner changed before commit", errStoryStreamPending)
		}
	}
	// Other handlers may advance a stream while its commands are prepared.
	// Reserve against fresh locked counters, not the earlier clock snapshot.
	for _, p := range locked {
		p.wire = *p.target.restorationWire()
		p.clock, p.worldID = p.core.publicationGameplayClock()
		p.worldState = maps.Clone(p.initial)
		p.boundStates = make(map[StorySensorKey]missionSensorState)
	}
	for _, publication := range publications {
		p := publication.stream
		for index := range publication.stages {
			stage := &publication.stages[index]
			if p.core.Role == SelectedAccountPrimaryStream {
				if err := stage.includeGameplayClock(p.clock, p.core.scoreboardSensorKey()); err != nil {
					for _, held := range locked {
						held.target.mu.Unlock()
					}
					return err
				}
			}
			response, next, bound, err := stage.responseWithWorldState(&p.wire, p.target.serviceToken, p.clock, p.worldID, p.worldState)
			if err != nil {
				for _, held := range locked {
					held.target.mu.Unlock()
				}
				return err
			}
			publication.responses = append(publication.responses, response)
			p.clock = next
			if stage.pausesGameplay {
				stage.frozenClock = next
			}
			for key, state := range bound {
				p.worldState[key] = state
				p.boundStates[key] = state
				p.commands.retain(key, state)
			}
			if stage.startsGameplay || stage.clockRecord != nil {
				publication.clock = next
			}
		}
		// This batch's recovery authority must carry the same resolved starts
		// as its bytes, including starts inherited from an earlier role batch.
		for key, state := range p.boundStates {
			if _, affected := publication.after[key]; affected {
				publication.after[key] = state
			}
		}
	}
	// New mission-owned world controllers are absent from the ambient cache.
	// Validate their exact current scene now, but adopt them only through the
	// successful whole-write receipt below.
	worldPublications := make(map[*pendingPublication]*publicMissionAuthorityPublication)
	for _, publication := range publications {
		p := publication.stream
		states := make(map[StorySensorKey]missionSensorState)
		for key := range p.retainWorld {
			if state, present := publication.after[key]; present {
				states[key] = state
			}
		}
		retained, err := p.target.preparePublicMissionAuthority(p.core, states)
		if err != nil {
			for _, held := range locked {
				held.target.mu.Unlock()
			}
			return err
		}
		worldPublications[publication] = retained
	}
	for _, publication := range publications {
		for _, guard := range publication.guards {
			if err := validateStoryPublicationGuardWithGroupLocked(guard, publication.stream.target, publication.stream.core); err != nil {
				for _, held := range locked {
					held.target.mu.Unlock()
				}
				return err
			}
		}
	}
	for _, p := range locked {
		p.commands.commitWithDeferredWorld(p.target.selectedCore, p.retainWorld)
		p.target.selectedCore.MissionPublishing = true
		wire := p.target.restorationWire()
		wire.sensorSequence, wire.responseContext = p.wire.sensorSequence, p.wire.responseContext
	}
	for _, p := range locked {
		p.target.mu.Unlock()
	}
	unlockGroups()
	groupsReleased = true
	plan := &storyDeliveryPlan{owners: make(map[int]*storyDeliveryOwner)}
	for role, p := range pending {
		baseline := make(map[StorySensorKey]missionSensorState, len(p.commands.changed))
		for key := range p.commands.changed {
			baseline[key] = p.initial[key]
		}
		plan.owners[role] = &storyDeliveryOwner{target: p.target, core: p.core, generation: p.generation, baseline: baseline, initial: p.annotations}
	}
	for _, publication := range publications {
		rows := clonePublicationRows(publication.responses)
		owner := plan.owners[publication.role]
		owner.guards = append(owner.guards, publication.guards...)
		receipt := &missionPublicationReceipt{core: owner.core, generation: owner.generation, clock: publication.clock, worldAuthority: worldPublications[publication], guards: append([]storyPublicationGuard(nil), publication.guards...)}
		for i := range rows {
			rows[i].missionPublication = receipt
		}
		plan.batches = append(plan.batches, &storyDeliveryBatch{role: publication.role, stages: publication.stages, rows: rows, after: publication.after, receipt: receipt})
	}
	if a.storyPending == nil {
		a.storyPending = make(map[string]*storyDeliveryPlan)
	}
	a.storyPending[id] = plan
	return a.deliverStoryPlan(ctx, id, plan)
}

type missionPlayerState struct{ PlayerSensorState }

func (s missionPlayerState) record(reset bool) (initialSensorRecord, error) {
	return (PlayerSensorRecord{Reset: reset, Authority: &s.PlayerSensorState}).marshal()
}
func (core *selectedAccountCore) currentMissionPlayer(key StorySensorKey) PlayerSensorState {
	character := core.PlayerCharacterKey
	if character == 0 {
		character = core.Join.Identity.CharacterKey
	}
	player := initialPlayerSensorState(character)
	if retained, ok := core.MissionAuthority[key].(missionPlayerState); ok {
		player = retained.PlayerSensorState
	}
	if sensed, ok := core.Senses[key]; ok && sensed.PlayerState != nil {
		live := sensed.PlayerState
		player.Core, player.Adjustments, player.LevelMetric = live.Core, live.Adjustments, live.LevelMetric
		player.Unknown38, player.Unknown39, player.Unknown3A = live.Unknown38, live.Unknown39, live.Unknown3A
		if sensed.orbisPlayerWordBit > 0 {
			player.OrbisUnknown28 = live.OrbisUnknown28
		}
	}
	return player
}
