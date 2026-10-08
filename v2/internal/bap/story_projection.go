package bap

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var errStoryStreamPending = errors.New("mission service is not available yet")

func (a *activityInstance) project(ctx context.Context, command game.Command) error {
	if a.isCrotasEnd() {
		return a.projectCrotasEnd(ctx, command)
	}
	if a.kind == "devils-lair" {
		return a.projectDevilsLair(ctx, command)
	}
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
	}
	type pendingPublication struct {
		role      int
		stream    *pendingStream
		builder   missionPublicationStages
		stages    []missionPublicationStage
		responses []SelectedAccountResponse
		after     map[StorySensorKey]missionSensorState
		clock     gameplayClockState
	}
	var publications []*pendingPublication
	pending := map[int]*pendingStream{}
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
			if target.selectedCore.MissionPublishing {
				target.mu.Unlock()
				return fmt.Errorf("%w: role %d is held by another publication", errStoryStreamPending, command.Role)
			}
			baseline, err := target.selectedCore.storyBaselineAuthorities()
			if err != nil {
				target.mu.Unlock()
				return err
			}
			prepared := target.selectedCore.prepareMissionCommands()
			p = &pendingStream{target: target, core: target.selectedCore, generation: target.resourceJoinGeneration, initial: baseline, annotations: maps.Clone(target.selectedCore.SensorAuthority), commands: prepared}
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
		startup, consumed, err := p.commands.prepareStoryStartup(p.core.Catalog, commands[commandIndex:])
		if err != nil {
			return err
		}
		if consumed != 0 {
			publication.builder.addStartup(startup)
			publication.after = maps.Clone(p.commands.changed)
			commandIndex += consumed - 1
			continue
		}
		key, err := command.sensorKey(p.core.Catalog)
		if err != nil {
			return err
		}
		var state missionSensorState
		if command.PlayerTokens != nil {
			player := p.commands.core.currentMissionPlayer(key)
			player.ObjectTokens = append([]uint32(nil), (*command.PlayerTokens)...)
			state = missionPlayerState{player}
			p.commands.retain(key, state)
		} else {
			p.commands.core.MissionClock++
			result, applyErr := p.commands.apply(key, command.State, command.Restart, p.commands.core.MissionClock)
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
		if cinematic, ok := state.(CinematicSensorState); ok {
			publication.builder.cinematics = append(publication.builder.cinematics, missionCinematicPublication{index: len(publication.builder.current) - 1, state: cinematic})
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
	var locked []*pendingStream
	for role := 1; role <= len(a.sockets); role++ {
		p := pending[role]
		if p == nil {
			continue
		}
		p.target.mu.Lock()
		locked = append(locked, p)
		if p.target.closed.Load() || p.target.selectedCore != p.core || p.target.resourceJoinGeneration != p.generation {
			for _, held := range locked {
				held.target.mu.Unlock()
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
	for _, p := range locked {
		p.commands.commit(p.target.selectedCore)
		p.target.selectedCore.MissionPublishing = true
		wire := p.target.restorationWire()
		wire.sensorSequence, wire.responseContext = p.wire.sensorSequence, p.wire.responseContext
	}
	for _, p := range locked {
		p.target.mu.Unlock()
	}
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
		receipt := &missionPublicationReceipt{core: owner.core, generation: owner.generation, clock: publication.clock}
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
		player.Core, player.Adjustments, player.Level = live.Core, live.Adjustments, live.Level
		player.Unknown38, player.Unknown39, player.Unknown3A = live.Unknown38, live.Unknown39, live.Unknown3A
	}
	return player
}
