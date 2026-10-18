package bap

import (
	"context"
	"maps"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// A world incident is evidence for an owned primary life, never world mission
// authority. Keep one bounded fact through C12/C06 reordering and failed stats
// publication. The activity event lock owns it and every continuation.
type missionPlayerLifecycleEvidence struct {
	participant   missionCheckpointParticipant
	source        *Session
	sourceCore    *selectedAccountCore
	generation    uint64
	token         [8]byte
	current       bubbleReference
	sequence      uint32
	deathSequence uint32
	waiting       bool
	ambient       bool
	event         game.Event
}

func (a *activityInstance) managedPlayerLifecycle() bool {
	definition, _ := a.activityDefinition()
	if definition.RespawnRestriction == nil || a.checkpointPolicy() == nil || a.sockets[0] == nil {
		return false
	}
	primary := a.sockets[0]
	primary.mu.Lock()
	defer primary.mu.Unlock()
	return primary.selectedCore != nil
}

func (a *activityInstance) currentWorldCheckpointDeathEligible() bool {
	state := a.game.Snapshot().State
	participant, valid := a.checkpointParticipant()
	_, supported := a.localCheckpointTarget(participant, state)
	return valid && supported &&
		a.effectiveRespawnRestriction(a.sockets[0]) && a.observeCheckpointLife()
}

func (a *activityInstance) primaryLifecyclePlayer(participant missionCheckpointParticipant) (StorySenseRecord, bool) {
	s := participant.session
	s.mu.Lock()
	defer s.mu.Unlock()
	core, wire := s.selectedCore, s.restorationWire()
	if core != participant.core || s.resourceJoinGeneration != participant.generation ||
		wire.sensorEpoch != participant.sensorEpoch || wire.current == nil || *wire.current != participant.current {
		return StorySenseRecord{}, false
	}
	player := core.Senses[core.primaryPlayerSensorKey()]
	return player, player.PlayerState != nil && player.LoadEpoch == participant.sensorEpoch &&
		player.PlayerState.Core.ContentOrdinal == participant.current.Index>>3 &&
		player.PlayerState.Core.Ready() && player.PlayerState.Core.Started()
}

func (a *activityInstance) retainMissionPlayerLifecycle(ctx context.Context, source *Session, request SelectedAccountRequest, event game.Event, serial string) (bool, error) {
	if !a.managedPlayerLifecycle() || a.game == nil {
		return false, nil
	}
	primary := a.sockets[0]
	ambient := source != primary
	identity, valid := a.missionDeathReceiptIdentity(serial)
	if !valid {
		return true, nil
	}
	kind, _ := event.Data["kind"].(string)
	if event.Type == "player.respawned" {
		kind = "respawn"
		identity += "/respawn"
	}
	event.ID = identity + "/lifecycle"
	seen, err := a.game.EventSeen(ctx, event.ID)
	if err != nil {
		return true, err
	}
	if seen {
		return true, nil // A historical duplicate cannot replace pending new life evidence.
	}
	if !ambient && kind == "respawn" && a.checkpoint.retainsArmedCheckpoint(ctx, a, primary) {
		// This exact controller already owns the admitted primary operation,
		// including failed countdown delivery and reset-time sparse readiness.
		// Its established respawn continuation must retain the newer clear
		// before retrying that countdown. Only world evidence needs the extra
		// current-life F12 corroboration below.
		a.playerLifecycle = nil
		_, err := a.checkpointRespawnInput(ctx, primary, a.checkpointRespawnTarget(primary, event))
		return true, err
	}
	if ambient {
		if _, valid := a.currentWorldPlayerAdmission(source, request, a.primaryLifecycleCharacter(), true); !valid {
			return true, nil
		}
	}
	participant, valid := a.checkpointParticipant()
	if !valid {
		return true, nil
	}
	if pending := a.playerLifecycle; pending != nil && pending.event.ID == event.ID {
		if !ambient && pending.participant == participant {
			// The admitted primary retains its established direct-incident
			// authority even if a world copy arrived before its sensed state.
			pending.source, pending.sourceCore = source, participant.core
			pending.generation, pending.token = participant.generation, request.ServiceToken
			pending.current, pending.ambient, pending.waiting = participant.current, false, false
		}
		return true, nil
	}
	if ambient {
		state := a.game.Snapshot().State
		_, supported := a.localCheckpointTarget(participant, state)
		if kind == "death" && (!supported || a.checkpointLife.dead) {
			return true, nil
		}
		if kind == "respawn" && !a.checkpointLife.dead {
			// A real resurrection retires any unconsumed death evidence, but
			// cannot create a revive lifecycle before an owned death existed.
			a.playerLifecycle = nil
			return true, nil
		}
	}
	// Retention grants no lifecycle authority. In particular an earlier S05
	// retry may hold MissionPublishing while the native restriction is already
	// on. Drain that owner before testing the received effective restriction.
	player, ready := a.primaryLifecyclePlayer(participant)
	if !ready {
		return true, nil
	}
	source.mu.Lock()
	core, wire := source.selectedCore, source.restorationWire()
	if core == nil || wire.current == nil {
		source.mu.Unlock()
		return true, nil
	}
	evidence := &missionPlayerLifecycleEvidence{participant: participant, source: source,
		sourceCore: core, generation: source.resourceJoinGeneration, token: request.ServiceToken,
		current: *wire.current, ambient: ambient, event: event, sequence: player.Sequence,
		deathSequence: a.checkpointLife.deathSequence}
	source.mu.Unlock()
	// Raw0A is capture-qualified with real death/respawn incidents; Ready and
	// Started remain true in both states. It is not a global named getter.
	evidence.waiting = ambient && player.PlayerState.Core.Unknown0A != (kind == "death")
	a.playerLifecycle = evidence
	return true, nil
}

func (a *activityInstance) primaryLifecycleCharacter() uint64 {
	primary := a.sockets[0]
	if primary == nil {
		return 0
	}
	primary.mu.Lock()
	defer primary.mu.Unlock()
	if primary.selectedCore == nil {
		return 0
	}
	return primary.selectedCore.Join.Identity.CharacterKey
}

func (e *missionPlayerLifecycleEvidence) owned(a *activityInstance) bool {
	participant, valid := a.checkpointParticipant()
	if valid && participant != e.participant && e.event.Type == "player.respawned" && a.checkpointLife.dead {
		previousEpoch := participant
		previousEpoch.sceneEpoch = e.participant.sceneEpoch
		if previousEpoch == e.participant {
			// A surviving peer can advance the shared script while this exact
			// native player is still dead in the old bubble. Its pending personal
			// resurrection keeps the native admission/reset/current fences.
			e.participant = participant
		}
	}
	if !valid || participant != e.participant {
		return false
	}
	s := e.source
	s.mu.Lock()
	exact := !s.closed.Load() && s.selectedCore == e.sourceCore &&
		s.resourceJoinGeneration == e.generation && s.serviceToken == e.token &&
		s.restorationWire().current != nil && *s.restorationWire().current == e.current
	s.mu.Unlock()
	if !exact {
		return false
	}
	if e.ambient {
		_, valid = a.currentWorldPlayerAdmission(s, SelectedAccountRequest{ServiceToken: e.token}, e.participant.identity.CharacterKey, true)
		return valid
	}
	return s == a.sockets[0]
}

// Called only after the ordinary outbox/control publications have completed.
// Nested drain preserves this evidence until the lifecycle event and any
// checkpoint clear/countdown have their normal receipts.
func (a *activityInstance) resumeMissionPlayerLifecycle(ctx context.Context) error {
	e := a.playerLifecycle
	if e == nil || a.processingPlayerLifecycle {
		return nil
	}
	if !e.owned(a) {
		a.playerLifecycle = nil
		return nil
	}
	a.processingPlayerLifecycle = true
	defer func() { a.processingPlayerLifecycle = false }()
	seen, err := a.game.EventSeen(ctx, e.event.ID)
	if err != nil {
		return err
	}
	if seen {
		if a.checkpointLife.dead && a.checkpointLife.deathID == e.event.ID {
			return a.finishPlayerDeathCheckpoint(ctx, e)
		}
		if e.event.Type == "player.respawned" {
			a.adoptPlayerRespawnWitness(e)
		}
		a.playerLifecycle = nil
		return nil
	}
	kind, _ := e.event.Data["kind"].(string)
	if e.event.Type == "player.respawned" {
		kind = "respawn"
	}
	if e.ambient {
		if kind == "death" && !a.currentWorldCheckpointDeathEligible() {
			a.playerLifecycle = nil
			return nil
		}
		player, ready := a.primaryLifecyclePlayer(e.participant)
		if !ready || player.Sequence < e.sequence {
			a.playerLifecycle = nil
			return nil
		}
		if e.waiting && player.Sequence == e.sequence {
			return nil
		}
		matches := player.PlayerState.Core.Unknown0A == (kind == "death")
		if !matches {
			if !e.waiting && player.Sequence > e.sequence {
				a.playerLifecycle = nil
			}
			return nil
		}
		if kind == "respawn" && (!a.checkpointLife.dead || a.checkpointLife.deathSequence == 0 ||
			player.Sequence <= a.checkpointLife.deathSequence) {
			return nil
		}
	}
	if kind == "respawn" {
		e.event = a.checkpointRespawnTarget(e.participant.session, e.event)
		consume, err := a.checkpointRespawnInput(ctx, e.participant.session, e.event)
		if err != nil {
			return err
		}
		if !consume {
			if err := a.game.Dispatch(ctx, e.event); err != nil {
				return err
			}
			if err := a.drain(ctx); err != nil {
				return err
			}
		}
		a.adoptPlayerRespawnWitness(e)
		a.playerLifecycle = nil
		return nil
	}
	if a.checkpointLife.dead {
		a.playerLifecycle = nil // A second route cannot dispatch a false wipe.
		return nil
	}
	previous := a.checkpointLife
	previous.seenDeaths = maps.Clone(previous.seenDeaths)
	var oldAttempt *missionCheckpointAttempt
	if a.group != nil {
		oldAttempt = a.group.checkpointAttempt
	}
	solo, team, permitted := a.checkpointDeathQualification(e.participant.session, e.event.ID)
	e.event.Data["solo"], e.event.Data["teamWipe"], e.event.Data["checkpointWipe"] = solo, team, permitted
	a.addCheckpointTarget(&e.event)
	if err := a.game.Dispatch(ctx, e.event); err != nil {
		a.checkpointLife = previous
		if a.group != nil {
			a.group.checkpointAttempt = oldAttempt
		}
		return err
	}
	a.commitCheckpointDeathFallback()
	if err := a.drain(ctx); err != nil {
		return err
	}
	return a.finishPlayerDeathCheckpoint(ctx, e)
}

func (a *activityInstance) adoptPlayerRespawnWitness(e *missionPlayerLifecycleEvidence) {
	if a.checkpointLife.dead || a.checkpointLife.participant != e.participant ||
		a.checkpoint.state != nil || e.deathSequence == 0 {
		return
	}
	player, valid := a.primaryLifecyclePlayer(e.participant)
	if valid && !player.PlayerState.Core.Unknown0A && player.Sequence > e.deathSequence {
		// This exact fresh live report can precede its C12. Do not require a
		// duplicate native report after the acknowledged cancellation.
		a.checkpointLife.readyAfter = e.deathSequence
		a.checkpointLife.readyWitness = true
	}
}

func (a *activityInstance) finishPlayerDeathCheckpoint(ctx context.Context, e *missionPlayerLifecycleEvidence) error {
	if err := a.armMissionCheckpoint(ctx, e.participant.session, e.event.ID); err != nil {
		return err
	}
	checkpoint := &a.checkpoint
	if checkpoint.pending != nil {
		if err := checkpoint.flush(ctx, a, e.participant.session); err != nil {
			return err
		}
	}
	if checkpoint.pending == nil && (checkpoint.state == nil || checkpoint.countdownPublished) {
		a.playerLifecycle = nil
	}
	return nil
}
