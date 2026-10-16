package bap

import (
	"context"
	"fmt"
	"maps"
)

// prepareStartupLifetimeStage prepares the common lifetime/player handshake.
// Player authority is derived from the admitted roster and retained state;
// readiness feedback supplies only the validated live player's shared fields.
// The caller owns phase policy and commits returned authority with its plan.
func (core *selectedAccountCore) prepareStartupLifetimeStage(previous ActivityLifetimePhase, next ActivityLifetimeState) (missionPublicationStage, map[StorySensorKey]missionSensorState, error) {
	baseline, err := core.storyBaselineAuthorities()
	if err != nil {
		return missionPublicationStage{}, nil, err
	}
	return core.prepareStartupLifetimeWithRoster(previous, next, baseline)
}

// Explicit authored player changes are folded into this same admitted roster
// before serialization; the helper must not replace them with a second live
// feedback overlay while composing the handshake.
func (core *selectedAccountCore) prepareStartupLifetimeWithRoster(previous ActivityLifetimePhase, next ActivityLifetimeState, baseline map[StorySensorKey]missionSensorState) (missionPublicationStage, map[StorySensorKey]missionSensorState, error) {
	if core.Role != SelectedAccountPrimaryStream {
		return missionPublicationStage{}, nil, fmt.Errorf("startup lifetime requires primary world ownership")
	}
	scene, err := destinationPackageScene(core.Catalog, core.Definition.InitialInsertion)
	if err != nil {
		return missionPublicationStage{}, nil, err
	}
	layout, err := destinationAdmissionLayout(scene)
	if err != nil {
		return missionPublicationStage{}, nil, err
	}
	lifetimeKey := StorySensorKey{layout.Registry, 16, layout.Lifetime}
	lifetime, err := missionCommandRecord(next, false)
	if err != nil {
		return missionPublicationStage{}, nil, err
	}
	records := []orderedInitialSensorRecord{{Key: lifetimeKey, initialSensorRecord: lifetime}}
	states := map[StorySensorKey]missionSensorState{lifetimeKey: next}
	var playerKeys []StorySensorKey
	starting := (previous == ActivityLifetimeInitial || previous == ActivityLifetimeReady) && (next.Phase == ActivityLifetimePlaying || next.Phase == ActivityLifetimeCinematic)
	if previous == ActivityLifetimeInitial && next.Phase == ActivityLifetimeReady {
		character := core.PlayerCharacterKey
		if character == 0 {
			character = core.Join.Identity.CharacterKey
		}
		if character == 0 {
			return missionPublicationStage{}, nil, fmt.Errorf("startup readiness has no admitted character")
		}
		for slot := range layout.PlayerSlots {
			key := StorySensorKey{layout.Registry, 12, layout.FirstPlayer + slot}
			if player, ok := baseline[key].(missionPlayerState); ok && player.CharacterKey == character {
				playerKeys = append(playerKeys, key)
			}
		}
		if len(playerKeys) != 1 {
			return missionPublicationStage{}, nil, fmt.Errorf("startup readiness has %d roster entries for admitted character", len(playerKeys))
		}
	} else if starting {
		for slot := range layout.PlayerSlots {
			playerKeys = append(playerKeys, StorySensorKey{layout.Registry, 12, layout.FirstPlayer + slot})
		}
	}
	for _, key := range playerKeys {
		player, ok := baseline[key].(missionPlayerState)
		if !ok {
			return missionPublicationStage{}, nil, fmt.Errorf("startup roster has no typed player authority for %v", key)
		}
		if starting {
			// Required byte at native+44 changes0→1 at this handshake in
			// independent cinematic and playable admissions. Meaning remains
			// unresolved; this does not initialize a new sensed buffer.
			player.Unknown44 = 1
		}
		record, err := player.record(true)
		if err != nil {
			return missionPublicationStage{}, nil, err
		}
		records = append(records, orderedInitialSensorRecord{Key: key, initialSensorRecord: record})
		states[key] = player
	}
	body, err := marshalOrderedSensorRecords(records, false)
	if err != nil {
		return missionPublicationStage{}, nil, err
	}
	stage := missionPublicationStage{body: body, commands: 1, records: records,
		startsGameplay: core.Definition.GameplayClockInitiallyPaused && previous != ActivityLifetimePlaying && next.Phase == ActivityLifetimePlaying}
	return stage, states, nil
}

func startupLifetimeTransition(previous, next ActivityLifetimePhase) bool {
	switch previous {
	case ActivityLifetimeInitial:
		return next == ActivityLifetimeReady || next == ActivityLifetimePlaying || next == ActivityLifetimeCinematic
	case ActivityLifetimeReady:
		return next == ActivityLifetimePlaying || next == ActivityLifetimeCinematic
	case ActivityLifetimeCinematic:
		return next == ActivityLifetimePlaying
	default:
		return false
	}
}

// Consume only the contiguous primary lifetime/player handshake. Later local
// controllers and role changes retain their authored application ordering.
func (p *missionCommandPreparation) prepareStoryStartup(catalog string, commands []storySensorCommand) (missionPublicationStage, int, error) {
	command := commands[0]
	next, ok := command.State.(ActivityLifetimeState)
	if !ok || command.Role != 1 || p.core.Role != SelectedAccountPrimaryStream || command.Registry != p.core.lifetimeSensorKey().Key || !p.core.Definition.GameplayClockInitiallyPaused {
		return missionPublicationStage{}, 0, nil
	}
	key, err := command.sensorKey(catalog)
	if err != nil {
		return missionPublicationStage{}, 0, err
	}
	baseline, err := p.core.storyBaselineAuthorities()
	if err != nil {
		return missionPublicationStage{}, 0, err
	}
	previous, ok := baseline[key].(ActivityLifetimeState)
	if !ok || !startupLifetimeTransition(previous.Phase, next.Phase) {
		return missionPublicationStage{}, 0, nil
	}
	p.core.MissionClock++
	result, err := p.apply(key, next, command.Restart, p.core.MissionClock)
	if err != nil {
		return missionPublicationStage{}, 0, err
	}
	next = result.Publication.(ActivityLifetimeState)
	consumed := 1
	var playerKeys []StorySensorKey
	for consumed < len(commands) && previous.Phase != ActivityLifetimeCinematic && next.Phase != ActivityLifetimeReady {
		playerCommand := commands[consumed]
		if playerCommand.Role != command.Role || playerCommand.Registry != command.Registry || playerCommand.Family != 12 {
			break
		}
		playerKey, err := playerCommand.sensorKey(catalog)
		if err != nil {
			return missionPublicationStage{}, 0, err
		}
		priorPlayer, exists := baseline[playerKey].(missionPlayerState)
		if !exists {
			return missionPublicationStage{}, 0, fmt.Errorf("startup player command has no admitted roster slot %v", playerKey)
		}
		var state missionSensorState
		if playerCommand.PlayerTokens != nil {
			player := priorPlayer
			player.ObjectTokens = append([]uint32(nil), (*playerCommand.PlayerTokens)...)
			state = player
		} else {
			applied, err := p.apply(playerKey, playerCommand.State, playerCommand.Restart, p.core.MissionClock)
			if err != nil {
				return missionPublicationStage{}, 0, err
			}
			state = applied.Retained
		}
		player, valid := state.(missionPlayerState)
		if !valid || player.CharacterKey != priorPlayer.CharacterKey {
			return missionPublicationStage{}, 0, fmt.Errorf("startup player command changed admitted roster identity %v", playerKey)
		}
		baseline[playerKey] = state
		playerKeys = append(playerKeys, playerKey)
		consumed++
	}
	stage, changed, err := p.core.prepareStartupLifetimeWithRoster(previous.Phase, next, baseline)
	if err != nil {
		return missionPublicationStage{}, 0, err
	}
	for _, key := range playerKeys {
		if _, included := changed[key]; !included {
			return missionPublicationStage{}, 0, fmt.Errorf("startup player command is outside published roster %v", key)
		}
	}
	for key, state := range changed {
		p.retain(key, state)
	}
	return stage, consumed, nil
}

// Destination startup uses the same launch-owned frozen delivery as authored
// missions. Phase observation is separate from publication: a failed write
// retains this plan, including its candidate clock origin and authority baseline.
func (s *Session) publishDestinationStartup(ctx context.Context) error {
	s.mu.Lock()
	a, core := s.activity, s.selectedCore
	s.mu.Unlock()
	if a == nil || core == nil || core.Startup == nil {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	const id = "destination-startup"
	if plan := a.storyPending[id]; plan != nil {
		if err := a.deliverStoryPlan(ctx, id, plan); err != nil {
			return err
		}
	}
	if len(a.storyPending) != 0 {
		return errStoryStreamPending
	}
	if err := a.publishDueSensorStatus(s); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.selectedCore != core || a.retired || a.sockets[0] != s || s.closed.Load() {
		return errStoryStreamPending
	}
	// The startup owns only the first playable admission. Later scripted
	// phases, including another movie, retain their own lifetime authority.
	// A completed mission can retry its pending Results before the replacement
	// player reports Started. That player's admission must not replay Playing.
	completedReadmission := core.Story != nil && core.Story.PlayerReadmission &&
		a.game != nil && a.game.Snapshot().State["completed"] == true
	if core.Startup.Complete && core.Story != nil && (core.Story.Started || completedReadmission) {
		return nil
	}
	lifetimeKey := StorySensorKey{storyCommonRegistry, 16, 3}
	previous, ok := core.MissionAuthority[lifetimeKey].(ActivityLifetimeState)
	if !ok {
		return fmt.Errorf("destination startup has no retained lifetime")
	}
	if previous.Phase == core.Startup.Lifetime.Phase {
		return nil
	}
	baseline, err := core.storyBaselineAuthorities()
	if err != nil {
		return err
	}
	stage, changed, err := core.prepareStartupLifetimeStage(previous.Phase, core.Startup.Lifetime)
	if err != nil {
		return err
	}
	stages := []missionPublicationStage{stage}
	var companions []orderedInitialSensorRecord
	if core.Startup.CinematicKey != nil && core.Startup.Lifetime.Phase == ActivityLifetimeCinematic {
		key := *core.Startup.CinematicKey
		record, err := missionCommandRecord(core.Startup.Cinematic, false)
		if err != nil {
			return err
		}
		companions = append(companions, orderedInitialSensorRecord{Key: key, initialSensorRecord: record})
		changed[key] = core.Startup.Cinematic
	}
	if core.Startup.Lifetime.Phase == ActivityLifetimePlaying && core.Startup.Objective != nil {
		record, err := core.Startup.Objective.record(false)
		if err != nil {
			return err
		}
		companions = append(companions, orderedInitialSensorRecord{Key: core.Startup.ObjectiveKey, initialSensorRecord: record})
		changed[core.Startup.ObjectiveKey] = *core.Startup.Objective
	}
	if len(companions) != 0 {
		companion := missionPublicationStage{commands: 1, records: companions}
		if stage.startsGameplay {
			clockRecord, bits, err := buildMissionClockRecord(0)
			if err != nil {
				return err
			}
			companion.clockRecord = resourcePointer(len(companions))
			companion.records = append(companion.records, orderedInitialSensorRecord{Key: activityScoreboardKey, initialSensorRecord: initialSensorRecord{clockRecord, bits}})
		}
		companion.body, err = marshalOrderedSensorRecords(companion.records, false)
		if err != nil {
			return err
		}
		stages = append(stages, companion)
	}
	wire := *s.restorationWire()
	clock, worldID := core.publicationGameplayClock()
	var rows []SelectedAccountResponse
	for _, stage := range stages {
		row, next, err := stage.responseWithGameplayClock(&wire, s.serviceToken, clock, worldID)
		if err != nil {
			return err
		}
		clock = next
		rows = append(rows, row)
	}
	ownedBaseline := make(map[StorySensorKey]missionSensorState, len(changed))
	for key := range changed {
		ownedBaseline[key] = baseline[key]
	}
	owner := &storyDeliveryOwner{target: s, core: core, generation: s.resourceJoinGeneration, baseline: ownedBaseline, initial: maps.Clone(core.SensorAuthority)}
	receipt := &missionPublicationReceipt{core: core, generation: owner.generation, clock: clock}
	for i := range rows {
		rows[i].missionPublication = receipt
	}
	core.retainMissionSensorStates(changed)
	core.MissionPublishing = true
	*s.restorationWire() = wire
	plan := &storyDeliveryPlan{owners: map[int]*storyDeliveryOwner{1: owner}, batches: []*storyDeliveryBatch{{role: 1, stages: stages, rows: rows, after: changed, receipt: receipt}}}
	if a.storyPending == nil {
		a.storyPending = make(map[string]*storyDeliveryPlan)
	}
	a.storyPending[id] = plan
	// The delivery primitive waits without the session lock. The activity lock
	// continues to own the plan, while concurrent feedback records newer demand.
	s.mu.Unlock()
	err = a.deliverStoryPlan(ctx, id, plan)
	s.mu.Lock()
	return err
}
