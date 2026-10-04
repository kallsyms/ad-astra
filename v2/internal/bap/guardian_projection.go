package bap

import (
	"context"
	"fmt"
	"log/slog"
	"maps"
	"time"
)

// Direct incident/timer callers validate their lease before taking the activity
// lock. The outbox already owns that lock and calls the locked entry below.
func (s *Session) sendGuardianEffect(ctx context.Context, req SelectedAccountRequest, name string) error {
	unlock, err := s.lockDestinationAdmission(req)
	if err != nil {
		return err
	}
	core, generation, a := s.selectedCore, s.resourceJoinGeneration, s.activity
	unlock()
	if a == nil {
		return fmt.Errorf("guardian effect has no owned activity")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	s.mu.Lock()
	valid := s.selectedCore == core && s.resourceJoinGeneration == generation
	s.mu.Unlock()
	if !valid {
		return fmt.Errorf("%w: Guardian admission changed", errStoryStreamPending)
	}
	return a.sendGuardianEffectLocked(ctx, s, req, name)
}

func (a *activityInstance) sendGuardianEffectLocked(ctx context.Context, s *Session, req SelectedAccountRequest, name string) error {
	id := "guardian-effect/" + name
	if a.retired || a.sockets[0] != s || s.closed.Load() {
		return fmt.Errorf("%w: Guardian primary changed", errStoryStreamPending)
	}
	if plan := a.storyPending[id]; plan != nil {
		return a.deliverStoryPlan(ctx, id, plan)
	}
	if err := a.publishDueSensorStatus(s); err != nil {
		return err
	}
	s.mu.Lock()
	core := s.selectedCore
	if core == nil || core.Guardian == nil || !s.restorationSent["guardian-gameplay-current"] || s.restorationSent[id] {
		s.mu.Unlock()
		return nil
	}
	if len(a.storyPending) != 0 || core.MissionPublishing {
		s.mu.Unlock()
		return fmt.Errorf("%w: earlier mission effect remains due", errStoryStreamPending)
	}
	commands, err := guardianEffectCommands(name)
	if err != nil {
		s.mu.Unlock()
		return err
	}
	baseline, err := core.storyBaselineAuthorities()
	if err != nil {
		s.mu.Unlock()
		return err
	}
	prepared := core.prepareMissionCommands()
	wire := *s.restorationWire()
	stages, responses, clock, err := prepareGuardianPublication(prepared, &wire, req.ServiceToken, commands)
	if err != nil {
		s.mu.Unlock()
		return fmt.Errorf("guardian %s: %w", name, err)
	}
	ownedBaseline := make(map[StorySensorKey]missionSensorState, len(prepared.changed))
	for key := range prepared.changed {
		ownedBaseline[key] = baseline[key]
	}
	owner := &storyDeliveryOwner{target: s, core: core, generation: s.resourceJoinGeneration, baseline: ownedBaseline, initial: maps.Clone(core.SensorAuthority)}
	receipt := &missionPublicationReceipt{core: core, generation: owner.generation, clock: clock}
	for i := range responses {
		responses[i].missionPublication = receipt
	}
	prepared.commit(core)
	core.MissionPublishing = true
	*s.restorationWire() = wire
	s.mu.Unlock()
	plan := &storyDeliveryPlan{owners: map[int]*storyDeliveryOwner{1: owner}}
	// Some authored events only complete local bookkeeping. An empty command
	// list has no transport write and therefore no write receipt to await.
	if len(responses) != 0 {
		plan.batches = []*storyDeliveryBatch{{role: 1, stages: stages, rows: responses, after: maps.Clone(prepared.changed), receipt: receipt}}
	}
	continuation := &guardianEffectContinuation{name: name}
	plan.finish = func(ctx context.Context, plan *storyDeliveryPlan) error {
		return continuation.finish(ctx, plan.owners[1])
	}
	if a.storyPending == nil {
		a.storyPending = make(map[string]*storyDeliveryPlan)
	}
	a.storyPending[id] = plan
	return a.deliverStoryPlan(ctx, id, plan)
}

type guardianEffectContinuation struct {
	name    string
	started bool
	batch   *storyDeliveryBatch
}

func (c *guardianEffectContinuation) finish(ctx context.Context, owner *storyDeliveryOwner) error {
	s := owner.target
	if c.name == "ship-ready" {
		if c.batch == nil || c.batch.receipt.core != owner.core {
			s.mu.Lock()
			if s.selectedCore != owner.core || s.resourceJoinGeneration != owner.generation {
				s.mu.Unlock()
				return fmt.Errorf("%w: Guardian ship-load owner changed", errStoryStreamPending)
			}
			if !c.started {
				s.startGuardianShipLoadLocked(owner.core)
				c.started = true
			}
			rows, err := s.guardianLoadRowsLocked(s.serviceToken)
			if err != nil {
				s.mu.Unlock()
				return err
			}
			receipt := &missionPublicationReceipt{core: owner.core, generation: owner.generation}
			for i := range rows {
				rows[i].missionPublication = receipt
			}
			c.batch = &storyDeliveryBatch{rows: rows, receipt: receipt}
			s.mu.Unlock()
		}
		if !c.batch.receipt.written.Load() {
			if err := s.sendFrozenStoryBatch(ctx, c.batch); err != nil {
				return err
			}
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.selectedCore != owner.core || s.resourceJoinGeneration != owner.generation {
		return fmt.Errorf("%w: Guardian completion owner changed", errStoryStreamPending)
	}
	if s.restorationSent == nil {
		s.restorationSent = make(map[string]bool)
	}
	s.restorationSent["guardian-effect/"+c.name] = true
	slog.Info("Guardian command effect delivered", "effect", c.name)
	return nil
}

func prepareGuardianEffect(prepared *missionCommandPreparation, wire *towerBubbleState, token [8]byte, commands []storySensorCommand) ([]SelectedAccountResponse, error) {
	_, rows, _, err := prepareGuardianPublication(prepared, wire, token, commands)
	return rows, err
}

func prepareGuardianPublication(prepared *missionCommandPreparation, wire *towerBubbleState, token [8]byte, commands []storySensorCommand) ([]missionPublicationStage, []SelectedAccountResponse, gameplayClockState, error) {
	var publication missionPublicationStages
	clock, world := prepared.core.publicationGameplayClock()
	worldState := maps.Clone(prepared.core.MissionAuthority)
	preparationWire := *wire
	for _, command := range commands {
		key, err := command.sensorKey("guardian")
		if err != nil {
			return nil, nil, clock, err
		}
		preparationWire.advanceSensorClock(time.Now())
		result, err := prepared.apply(key, command.State, command.Restart, preparationWire.sensorSequence)
		if err != nil {
			return nil, nil, clock, err
		}
		record, err := missionCommandRecord(result.Publication, false)
		if err != nil {
			return nil, nil, clock, err
		}
		if err := publication.add(key, record); err != nil {
			return nil, nil, clock, err
		}
		if sequence, ok := command.State.(SequenceSensorState); ok {
			publication.sequences = append(publication.sequences, missionSequencePublication{index: len(publication.current) - 1, state: sequence, restart: command.Restart})
		}
		if cinematic, ok := result.Publication.(CinematicSensorState); ok {
			publication.cinematics = append(publication.cinematics, missionCinematicPublication{index: len(publication.current) - 1, state: cinematic})
		}
		if err := reserveMissionSequence(&preparationWire, 1); err != nil {
			return nil, nil, clock, err
		}
	}
	stages, err := publication.build()
	if err != nil {
		return nil, nil, clock, err
	}
	var responses []SelectedAccountResponse
	for index := range stages {
		stage := &stages[index]
		if prepared.core.Role == SelectedAccountPrimaryStream && prepared.core.Definition.GameplayClockInitiallyPaused {
			if err := stage.includeGameplayClock(clock, activityScoreboardKey); err != nil {
				return nil, nil, clock, err
			}
		}
		response, next, bound, err := stage.responseWithWorldState(wire, token, clock, world, worldState)
		if err != nil {
			return nil, nil, clock, err
		}
		clock = next
		for key, state := range bound {
			worldState[key] = state
			prepared.retain(key, state)
		}
		if stage.pausesGameplay {
			stage.frozenClock = next
		}
		responses = append(responses, response)
	}
	return stages, responses, clock, nil
}
