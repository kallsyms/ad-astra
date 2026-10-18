package bap

import (
	"context"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Death/revive evidence belongs to one authenticated primary admission and
// current scene lifetime. Neither a missing report nor a departed peer is dead.
type missionCheckpointParticipant struct {
	activity    *activityInstance
	session     *Session
	core        *selectedAccountCore
	generation  uint64
	occurrence  uint64
	sensorEpoch byte
	sceneEpoch  uint64
	current     bubbleReference
	slot        int
	identity    SelectedAccountJoinIdentity
}

type missionCheckpointLife struct {
	target        *missionCheckpointTarget
	fallback      *missionCheckpointFallback
	participant   missionCheckpointParticipant
	readyWitness  bool
	readyAfter    uint32
	dead          bool
	deathID       string
	deathSequence uint32
	seenDeaths    map[string]bool
	seenRespawns  map[string]bool
}

type missionCheckpointAttempt struct {
	group       *missionGroup
	members     []missionCheckpointParticipant
	scene       string
	targets     []*missionCheckpointTarget
	epoch       uint64
	deathID     string
	committed   bool
	retried     bool
	driving     bool
	release     bool
	cancelEvent *game.Event
	reviving    *activityInstance
}

func (a *activityInstance) missionProjectionParticipants() []*activityInstance {
	if a.group == nil || a.group.checkpointAttempt == nil || !a.group.checkpointAttempt.committed {
		return a.missionParticipants()
	}
	var participants []*activityInstance
	for _, member := range a.group.checkpointAttempt.currentMembers() {
		participants = append(participants, member.activity)
	}
	return participants
}

func checkpointCancelledRespawn(event game.Event) game.Event {
	data := make(map[string]any, len(event.Data)+1)
	for key, value := range event.Data {
		data[key] = value
	}
	data["checkpointCancelled"] = true
	event.Data = data
	return event
}

func (a *activityInstance) checkpointParticipant() (missionCheckpointParticipant, bool) {
	if a == nil || a.retired || a.game == nil || a.sockets[0] == nil {
		return missionCheckpointParticipant{}, false
	}
	s := a.sockets[0]
	state := a.game.Snapshot().State
	epoch, _ := state["sceneEpoch"].(float64)
	if epoch <= 0 || epoch >= 1<<53 {
		return missionCheckpointParticipant{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	core, wire := s.selectedCore, s.restorationWire()
	if s.closed.Load() || s.activity != a || s.restorationSocket != 1 || !s.selectedCoreOwned ||
		core == nil || core.Role != SelectedAccountPrimaryStream || core.Selection != a.selection ||
		!core.Published || !core.ClientSceneInitialized || core.PeerWithdrawn ||
		core.Join.Identity.AccountKey == 0 || core.Join.Identity.CharacterKey == 0 ||
		core.combatAdmissionIdentity == ([32]byte{}) || wire.current == nil || wire.current.Index < 0 ||
		wire.current.Ordinal < 0 || wire.pendingScene != nil || wire.handoff && !wire.purgeReceived {
		return missionCheckpointParticipant{}, false
	}
	return missionCheckpointParticipant{activity: a, session: s, core: core,
		generation: s.resourceJoinGeneration, occurrence: core.PhaseScenes.occurrence, sensorEpoch: wire.sensorEpoch,
		sceneEpoch: uint64(epoch), current: *wire.current, slot: core.MissionGroupSlot, identity: core.Join.Identity}, true
}

func (a *activityInstance) observeCheckpointLife() bool {
	participant, ok := a.checkpointParticipant()
	if !ok {
		return false
	}
	life := &a.checkpointLife
	if life.participant != participant {
		sameNativeLife := sameCheckpointNativeLife(life.participant, participant)
		wasDead, deathID, deathSequence := life.dead, life.deathID, life.deathSequence
		if life.participant.core != participant.core || life.participant.generation != participant.generation {
			life.seenDeaths, life.seenRespawns = nil, nil
		}
		life.participant = participant
		life.dead, life.readyWitness, life.deathID = false, false, ""
		life.target = nil
		life.deathSequence = 0
		life.readyAfter = 0
		if sameNativeLife && wasDead {
			// A peer advancing the shared script does not resurrect this
			// still-owned dead player in the old native bubble.
			life.dead, life.readyWitness, life.deathID = true, true, deathID
			life.deathSequence = deathSequence
		}
	}
	s := participant.session
	s.mu.Lock()
	if s.selectedCore != participant.core || s.resourceJoinGeneration != participant.generation {
		s.mu.Unlock()
		return false
	}
	if !life.readyWitness && life.readyAfter == 0 {
		life.readyAfter = participant.core.respawnRestrictionFloor
	}
	player := participant.core.Senses[participant.core.primaryPlayerSensorKey()]
	if life.dead && player.PlayerState != nil && player.LoadEpoch == participant.sensorEpoch &&
		player.PlayerState.Core.ContentOrdinal == participant.current.Index>>3 && player.PlayerState.Core.Unknown0A {
		life.deathSequence = player.Sequence
	}
	ready := respawnRestrictionPlayerReady(participant.core, s.restorationWire()) && player.Sequence > life.readyAfter &&
		player.PlayerState != nil && player.LoadEpoch == participant.sensorEpoch &&
		player.PlayerState.Core.Ready() && player.PlayerState.Core.Started()
	s.mu.Unlock()
	if ready && !life.dead {
		life.readyWitness = true
	}
	return life.readyWitness
}

// Caller holds the shared activity event lock. Reservations not yet admitted,
// disconnected members, replacement cores, and a mismatched room all veto a
// new party wipe. The authenticated host reservation is the roster authority.
func (a *activityInstance) checkpointPartyRoster() ([]missionCheckpointParticipant, bool) {
	g := a.group
	if g == nil {
		return nil, false
	}
	g.mu.Lock()
	views := append([]*activityInstance(nil), g.participants...)
	admitted := make(map[*activityInstance]bool, len(views))
	mains := make(map[*activityInstance]*Session, len(views))
	for _, view := range views {
		admitted[view], mains[view] = g.admitted[view], g.mains[view]
	}
	g.mu.Unlock()
	var members []missionCheckpointParticipant
	for _, view := range views {
		if view.retired {
			continue
		}
		main := mains[view]
		if !admitted[view] || main == nil || main.closed.Load() || main.missionInstance() != view ||
			view.group != g || view.game != a.game || view.selection != a.selection {
			return nil, false
		}
		participant, valid := view.checkpointParticipant()
		if !valid {
			return nil, false
		}
		g.mu.Lock()
		room := g.rooms["primary"]
		valid = room != nil && room.cores[participant.session] == participant.core &&
			room.streams[participant.session] == participant.slot && room.state.Counters[0] != nil &&
			*room.state.Counters[0]&(1<<participant.slot) != 0 && room.state.Counters[1] != nil &&
			*room.state.Counters[1]&(1<<participant.slot) != 0
		if valid {
			identity, err := ParseSelectedAccountJoinIdentity(room.state.Slots[participant.slot].Identity)
			valid = err == nil && identity == participant.identity
		}
		g.mu.Unlock()
		if !valid {
			return nil, false
		}
		members = append(members, participant)
	}
	return members, len(members) > 1
}

func (a *activityInstance) checkpointDeathQualification(s *Session, identity string) (solo, teamWipe, permitted bool) {
	solo = s == a.sockets[0] && a.checkpointSolo(s)
	definition, _ := a.activityDefinition()
	if definition.RespawnRestriction == nil {
		return solo, false, solo // Preserve the pre-rollout unmanaged policy.
	}
	if s != a.sockets[0] || !a.observeCheckpointLife() {
		return solo, false, false
	}
	life := &a.checkpointLife
	if life.seenDeaths == nil {
		life.seenDeaths = make(map[string]bool)
	}
	if life.seenDeaths[identity] || life.dead {
		return solo, false, false
	}
	life.seenDeaths[identity], life.dead, life.deathID = true, true, identity
	if player, valid := a.primaryLifecyclePlayer(life.participant); valid {
		life.deathSequence = player.Sequence
	}
	state := a.game.Snapshot().State
	target, supported := a.localCheckpointTarget(life.participant, state)
	eligible := supported && a.effectiveRespawnRestriction(s)
	if solo {
		if eligible {
			life.target = target
		}
		return true, false, eligible
	}
	members, valid := a.checkpointPartyRoster()
	if !valid {
		return false, false, false
	}
	for _, member := range members {
		other := &member.activity.checkpointLife
		if other.participant != member || !other.readyWitness || !other.dead || other.deathID == "" ||
			member.sceneEpoch != life.participant.sceneEpoch {
			return false, false, false
		}
	}
	for _, member := range members {
		if member.current != life.participant.current {
			return false, true, false
		}
	}
	targets := make([]*missionCheckpointTarget, len(members))
	for index, member := range members {
		memberTarget, valid := member.activity.localCheckpointTarget(member, state)
		if !valid || !supported || memberTarget.scene != target.scene || member.current != life.participant.current {
			return false, true, false
		}
		targets[index] = memberTarget
		eligible = eligible && member.activity.effectiveRespawnRestriction(member.session)
	}
	if eligible {
		life.target = target
		a.group.checkpointAttempt = &missionCheckpointAttempt{group: a.group, members: members,
			scene: target.scene, targets: targets, epoch: life.participant.sceneEpoch, deathID: identity}
	}
	return false, true, eligible
}

// Once reset is committed, departure removes only the exact retired member
// from its readiness barrier. A replacement never inherits that member's ready
// or dead proof; it follows ordinary fresh admission to the rebuilt scene.
func (attempt *missionCheckpointAttempt) currentMembers() []missionCheckpointParticipant {
	var current []missionCheckpointParticipant
	for _, member := range attempt.members {
		view, s := member.activity, member.session
		attempt.group.mu.Lock()
		admitted := attempt.group.admitted[view]
		main := attempt.group.mains[view]
		attempt.group.mu.Unlock()
		s.mu.Lock()
		exact := !s.closed.Load() && s.selectedCore == member.core && s.resourceJoinGeneration == member.generation
		s.mu.Unlock()
		if view.retired || !admitted || main == nil || main.closed.Load() || !exact {
			continue
		}
		current = append(current, member)
	}
	return current
}

func (attempt *missionCheckpointAttempt) verify() bool {
	members := attempt.currentMembers()
	if len(members) == 0 {
		return false
	}
	if attempt.committed {
		return true
	}
	// A live replacement/pending admission cannot count as a departed death.
	attempt.group.mu.Lock()
	for _, view := range attempt.group.participants {
		main := attempt.group.mains[view]
		if view.retired || main != nil && main.closed.Load() || view.sockets[0] != nil && view.sockets[0].closed.Load() {
			continue
		}
		found := false
		for _, member := range members {
			found = found || member.activity == view
		}
		if !found || !attempt.group.admitted[view] {
			attempt.group.mu.Unlock()
			return false
		}
	}
	attempt.group.mu.Unlock()
	for _, member := range members {
		live, valid := member.activity.checkpointParticipant()
		if !valid || live != member || !member.activity.checkpointLife.dead {
			return false
		}
	}
	return true
}

func (a *activityInstance) checkpointRespawnInput(ctx context.Context, s *Session, event game.Event) (bool, error) {
	if a.game != nil && a.game.Snapshot().State["checkpointRequired"] == true {
		// An independently committed encounter failure is not cancelled by
		// personal resurrection, including before the cohort unload begins.
		return a.checkpoint.respawn(ctx, a, s, event)
	}
	definition, _ := a.activityDefinition()
	if definition.RespawnRestriction != nil && s == a.sockets[0] {
		life := &a.checkpointLife
		if life.seenRespawns[event.ID] {
			return true, nil
		}
		if a.observeCheckpointLife() || life.dead {
			if life.seenRespawns == nil {
				life.seenRespawns = make(map[string]bool)
			}
			if life.seenRespawns[event.ID] {
				return true, nil
			}
			life.seenRespawns[event.ID] = true
			a.noteCheckpointFallbackRespawn(s)
			life.dead, life.readyWitness, life.deathID = false, false, ""
			life.deathSequence = 0
			s.mu.Lock()
			if s.selectedCore == life.participant.core {
				life.readyAfter = s.selectedCore.Senses[s.selectedCore.primaryPlayerSensorKey()].Sequence
			}
			s.mu.Unlock()
		}
		if a.group != nil && a.group.checkpointAttempt != nil && !a.group.checkpointAttempt.committed {
			attempt := a.group.checkpointAttempt
			if attempt.cancelEvent == nil {
				event = checkpointCancelledRespawn(event)
				attempt.cancelEvent, attempt.reviving = &event, a
			}
			return true, attempt.cancelForRevive(ctx)
		}
	}
	return a.checkpoint.respawn(ctx, a, s, event)
}

func (attempt *missionCheckpointAttempt) cancelForRevive(ctx context.Context) error {
	if attempt.cancelEvent == nil || attempt.committed {
		return nil
	}
	for _, member := range attempt.currentMembers() {
		checkpoint := &member.activity.checkpoint
		checkpoint.retireStaleCountdown(member.session)
		if checkpoint.state == nil {
			continue
		}
		if checkpoint.timer != nil {
			checkpoint.timer.Stop()
			checkpoint.timer = nil
		}
		if checkpoint.pending != nil {
			if err := checkpoint.flush(ctx, member.activity, member.session); err != nil {
				return err
			}
		}
		if checkpoint.state != nil {
			if err := checkpoint.publishWipe(ctx, member.activity, member.session, checkpointWipeClear); err != nil {
				return err
			}
		}
	}
	attempt.group.checkpointAttempt = nil
	if err := attempt.reviving.game.Dispatch(ctx, *attempt.cancelEvent); err != nil {
		attempt.group.checkpointAttempt = attempt
		return err
	}
	return attempt.reviving.drain(ctx)
}

func (attempt *missionCheckpointAttempt) readyToBegin() bool {
	if !attempt.verify() {
		return false
	}
	if attempt.committed {
		return true
	}
	proofs := make(map[*checkpointSession]*missionCheckpointOwnership)
	for _, member := range attempt.currentMembers() {
		checkpoint := &member.activity.checkpoint
		if checkpoint.state == nil || !checkpoint.countdownPublished || checkpoint.pending != nil {
			return false
		}
		if checkpoint.ownership != nil {
			proof, ready := checkpoint.prepareCurrentOwnership(member.activity, member.session)
			if !ready {
				return false
			}
			proofs[checkpoint] = proof
		}
	}
	for checkpoint, proof := range proofs {
		if !proof.validBeforeReset() {
			return false
		}
		checkpoint.ownership, checkpoint.sourceOwner = proof, proof.simulator.owner
	}
	attempt.committed = true
	return true
}

func (attempt *missionCheckpointAttempt) readyToResume() bool {
	if !attempt.committed {
		return false
	}
	members := attempt.currentMembers()
	if len(members) == 0 {
		return false
	}
	for _, member := range members {
		checkpoint := &member.activity.checkpoint
		pendingResume := checkpoint.pending != nil && checkpointPlanRetries(checkpoint.pending.plan)
		if checkpoint.state == nil || checkpoint.state.step < 4 || !checkpoint.state.playerReadyAck ||
			!checkpoint.playerReady() || checkpoint.pending != nil && !pendingResume {
			return false
		}
	}
	return true
}

func checkpointPlanRetries(plan checkpointPlan) bool {
	for _, action := range plan.Actions {
		if action.Retry != nil {
			return true
		}
	}
	return false
}

// All current members first receive their own resume/load/player burst. Only
// after every whole-write receipt succeeds may the shared runtime retry once.
// A failed member retains its exact pending burst; peers never invent readiness.
func (attempt *missionCheckpointAttempt) resume(ctx context.Context) error {
	if attempt.driving || !attempt.readyToResume() {
		return nil
	}
	attempt.driving = true
	defer func() { attempt.driving = false }()
	for _, member := range attempt.currentMembers() {
		view, checkpoint := member.activity, &member.activity.checkpoint
		if checkpoint.pending != nil {
			if err := checkpoint.flush(ctx, view, member.session); err != nil {
				return err
			}
			continue
		}
		if checkpoint.state.step != 4 {
			continue
		}
		live, err := checkpoint.live(view, member.session)
		if err != nil {
			return err
		}
		plan, err := checkpoint.state.advance(live, checkpointReport{}, checkpoint.ownedGenerator)
		if err != nil {
			return err
		}
		if err := checkpoint.deliver(ctx, view, member.session, plan); err != nil {
			return err
		}
	}
	for _, member := range attempt.currentMembers() {
		pending := member.activity.checkpoint.pending
		if pending == nil || !pending.wireDone || !checkpointPlanRetries(pending.plan) {
			return nil
		}
	}
	// A shared retry fans its effects out to every facade. Release all received
	// resume publications before dispatching it; leaving a peer's writer owner
	// held would block that same retry while its first facade was draining.
	for _, member := range attempt.currentMembers() {
		pending := member.activity.checkpoint.pending
		if err := member.activity.flushStorySnapshots(ctx, pending.owner); err != nil {
			return err
		}
	}
	attempt.release = true
	for _, member := range attempt.currentMembers() {
		if err := member.activity.checkpoint.flush(ctx, member.activity, member.session); err != nil {
			return err
		}
	}
	return nil
}

func (a *activityInstance) armPartyCheckpoints(ctx context.Context, attempt *missionCheckpointAttempt) error {
	type preparation struct {
		member missionCheckpointParticipant
		arm    *checkpointArmPreparation
	}
	var prepared []preparation
	// A missing later recipient/source must not leave only earlier recipients
	// counting down. Complete the pure cohort preflight before installing any.
	for _, member := range attempt.currentMembers() {
		view, checkpoint := member.activity, &member.activity.checkpoint
		checkpoint.retireStaleCountdown(member.session)
		if checkpoint.party == attempt && checkpoint.state != nil {
			continue
		}
		policy := view.checkpointPolicy()
		if policy == nil {
			return fmt.Errorf("party checkpoint policy unavailable")
		}
		arm, err := checkpoint.prepareArm(ctx, view, member.session, attempt.deathID, attempt.verify,
			func(scene string, _ byte) ([]byte, error) { return policy.Generate(scene) })
		if err != nil {
			return err
		}
		if arm != nil {
			prepared = append(prepared, preparation{member: member, arm: arm})
		}
	}
	for _, next := range prepared {
		if !next.arm.ownership.validBeforeReset() {
			return errStoryStreamPending
		}
	}
	// Every view reconstructs the same fixed objects. Freeze the cohort maximum
	// before any member clears its local authority/senses; never copy another
	// participant's entity state or identity into this recipient.
	objectGenerations := map[StorySensorKey]int32{}
	for _, member := range attempt.currentMembers() {
		if objects := member.activity.checkpoint.objects; objects != nil {
			for key, generation := range objects.generations {
				objectGenerations[key] = max(objectGenerations[key], generation)
			}
		}
	}
	for _, next := range prepared {
		for key, generation := range next.arm.objects.generations {
			objectGenerations[key] = max(objectGenerations[key], generation)
		}
	}
	for _, next := range prepared {
		for key := range next.arm.objects.generations {
			next.arm.objects.generations[key] = objectGenerations[key]
		}
	}
	for _, next := range prepared {
		checkpoint := &next.member.activity.checkpoint
		checkpoint.installArm(next.arm)
		checkpoint.party = attempt
	}
	var firstError error
	for _, member := range attempt.currentMembers() {
		checkpoint := &member.activity.checkpoint
		var err error
		if checkpoint.pending != nil {
			err = checkpoint.flush(ctx, member.activity, member.session)
		} else if !checkpoint.countdownPublished {
			err = checkpoint.publishWipe(ctx, member.activity, member.session, checkpointWipeCountdown)
		}
		if err != nil && firstError == nil {
			firstError = err
		}
	}
	return firstError
}
