package bap

import (
	"context"
	"fmt"
	"maps"
	"math"
	"time"
)

// The writer only records demand. The existing coordinator drains it after
// releasing its locks, so no writer callback takes an activity lock. Clearing
// this obligation before publication preserves any later receipt's new demand.
func (s *Session) resumeStartupAfterLoad(ctx context.Context, core *selectedAccountCore) (err error) {
	s.mu.Lock()
	if s.selectedCore != core || s.closed.Load() || !core.Publication.startup || core.Publication.loadPending() {
		s.mu.Unlock()
		return nil
	}
	core.Publication.startup = false
	a, generation, token := s.activity, s.resourceJoinGeneration, s.serviceToken
	s.restorationWire().advanceSensorClock(time.Now())
	clock := s.restorationWire().sensorSequence
	guardian, destination, story, city := core.Guardian != nil, core.Startup != nil, core.Story != nil, core.City != nil
	guardianFinal := guardian && s.restorationSent["guardian-effect/ship-ready"]
	if guardian && !guardianFinal {
		_, err = core.advanceGuardianIntro(clock)
	} else if destination {
		_, err = core.advanceDestinationStartup(clock)
	}
	s.mu.Unlock()
	defer func() {
		if err != nil {
			s.mu.Lock()
			if s.selectedCore == core && s.resourceJoinGeneration == generation && !s.closed.Load() {
				core.Publication.startup = true
				s.scheduleSelectedAccountPublication(ctx, core)
			}
			s.mu.Unlock()
		}
	}()
	if err != nil {
		return err
	}
	switch {
	case guardian:
		request := SelectedAccountRequest{ServiceToken: token}
		if !guardianFinal {
			return s.sendGuardianOwnedState(ctx, request, false)
		}
		return s.resumeGuardianFinalLoad(ctx, token)
	case city:
		return s.publishCityArrivalInput(ctx, SelectedAccountRequest{ServiceToken: token})
	case destination:
		if err := s.publishDestinationStartup(ctx); err != nil {
			return err
		}
		// A scripted destination can receive its playable player's Ready/Started
		// before the final load-idle write. That write completes the bootstrap;
		// retain the same observation for the ordinary scripted admission below.
		if story && a != nil {
			a.mu.Lock()
			defer a.mu.Unlock()
			return a.advanceRetainedStoryStartup(ctx, s, core)
		}
		return nil
	case story && a != nil:
		a.mu.Lock()
		defer a.mu.Unlock()
		return a.advanceRetainedStoryStartup(ctx, s, core)
	default:
		return nil
	}
}

// This is the existing selected-publication owner's enqueue boundary, under
// projectionMu then Session.mu. Its private preparation can apply this exact
// load while ordinary publishers remain gated. No activity mutex is needed.
func (s *Session) prepareCompoundLoadStartupLocked(core *selectedAccountCore, prepared *selectedAccountPreparedPublication) error {
	// The Guardian adapter already has observed-versus-published state and a
	// pure typed stage builder. Other adapters retain their existing post-write
	// continuation until their compound stage builders are integrated.
	if core.Guardian == nil || s.restorationSent["guardian-effect/ship-ready"] {
		return nil
	}
	private := core.prepareMissionCommands()
	guardian := *core.Guardian
	guardian.observed = maps.Clone(core.Guardian.observed)
	private.core.Guardian = &guardian
	private.core.Publication = selectedAccountPublication{}
	wire := *s.restorationWire()
	wire.advanceSensorClock(time.Now())
	if _, err := private.core.advanceGuardianIntro(wire.sensorSequence); err != nil {
		return err
	}
	if len(guardian.observed) == 0 {
		return nil
	}
	if len(prepared.rows) == 0 || prepared.rows[len(prepared.rows)-1].RowKind != SAReplicateMembership {
		return fmt.Errorf("load startup has no final applied membership")
	}
	if uint64(len(prepared.rows)) > uint64(math.MaxUint32-wire.responseContext) {
		return fmt.Errorf("load startup response context exhausted")
	}
	var rows []SelectedAccountResponse
	for _, row := range prepared.rows[:len(prepared.rows)-1] {
		rows = append(rows, wire.generatedResponse(row.ServiceToken, row.RowKind, row.Body))
	}
	publication, err := prepareGuardianStatePublication(&private.core, wire, s.serviceToken, false)
	if err != nil {
		return err
	}
	if len(publication.rows) == 0 {
		return nil
	}
	rows = append(rows, publication.rows...)
	wire = publication.wire
	if wire.responseContext == math.MaxUint32 {
		return fmt.Errorf("load startup response context exhausted")
	}
	final := prepared.rows[len(prepared.rows)-1]
	rows = append(rows, wire.generatedResponse(final.ServiceToken, final.RowKind, final.Body))
	receipt := &missionPublicationReceipt{core: core, generation: s.resourceJoinGeneration, clock: publication.clock, cinematicObservations: publication.observations, commitStates: publication.states}
	for i := range rows {
		rows[i].missionPublication = receipt
	}
	core.Guardian = &guardian
	core.cinematicLifecycle = private.core.cinematicLifecycle
	core.bindGuardianPublicationObservations(publication)
	core.MissionPublishing = true
	*s.restorationWire() = wire
	prepared.rows, prepared.startup = rows, receipt
	return nil
}
