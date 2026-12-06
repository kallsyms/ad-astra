package bap

import (
	"fmt"
	"math"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Shared unload/reconstruction handshake, grounded in the captured Blast reload.
// The activity definition selects the scene and its reconstruction policy.
// The caller admits its owned primary and independently qualifies either a
// solo death or the complete current admitted cohort. One party death is not
// evidence that every participant has died.
type sceneCheckpoint struct {
	retryType                                          string
	scene                                              string
	sceneEpoch                                         uint64
	oldEpoch, epoch                                    byte
	current                                            worldReference
	deathID                                            string
	step                                               int
	publicationClock                                   int32  // Outgoing S05 clock retained for S04 Load publication.
	resetStartTickWire, sliceTransitionStartTickWire   uint32 // Independently sampled signed ticks, still biased by 0x80000000 on the wire.
	sliceReferenceUnknown00                            byte
	resetUnknown01                                     byte // 80800c21+01: copied from server control byte0; meaning unresolved.
	haveExtra, haveGoal, released, purged, goalPending bool
	extraReady                                         bool
	playerReadyAck                                     bool           // Reset-ready Load2/phase0 delivered; fresh player may still be pending.
	generation                                         byte           // Latest accepted requested-transition version mirrored to member groups.
	observed                                           worldAuthority // Present fields from this begun operation only; never admission state.
}

type checkpointLive struct {
	WaitForPlayer        bool            // Adapter must initialize/readmit its owned player before Load3.
	Membership           towerMembership // Current live members, group identities and masks.
	Group                int
	SceneEpoch           uint64
	SensorEpoch          byte
	Clock                int32 // Final outgoing S05 clock domain, not Unix time.
	SharedRetryCommitted bool  // Other freshly readmitted party members share this one game retry.
}

type checkpointReport struct {
	Authority *worldAuthority
	Released  bool // The pre-reset role's authored-source abdication obligation is satisfied.
	Purged    bool // Permits purging only the received owned masks during withdrawal; C19 is independent/optional.
}

type checkpointAction struct {
	Kind        string // membership, scene, withdraw, acquire, retry, purge
	Membership  *towerMembership
	Scene       []byte
	Purge       *EntityAuthorityPurge
	SensorEpoch byte
	SensorSlot  int
	Retry       *game.Event
}

type checkpointPlan struct {
	Next    sceneCheckpoint
	Actions []checkpointAction
}

type checkpointSceneBuilder func(scene string, sensorEpoch byte) ([]byte, error)

// The caller supplies the committed, owned Current reference. Its hash names
// the entry connection, independently of the authored scene/state hash. Freeze
// the complete reference here; all subsequent reset reports must match it.
func armSceneCheckpoint(policy checkpointScenePolicy, retryType, scene string, sceneEpoch uint64, sensorEpoch byte, current worldReference, ownedDeathID string) (sceneCheckpoint, error) {
	if retryType == "" || sceneEpoch == 0 || sceneEpoch >= 1<<53 || sensorEpoch == 255 || ownedDeathID == "" || current.Ordinal != policy.Index || current.Index != policy.Index {
		return sceneCheckpoint{}, fmt.Errorf("unsupported checkpoint context: scene=%q sceneEpoch=%d sensorEpoch=%d deathPresent=%t current={ordinal:%d index:%d hash:%08x kind:%d mode:%d}", scene, sceneEpoch, sensorEpoch, ownedDeathID != "", current.Ordinal, current.Index, current.Hash, current.Kind, current.Mode)
	}
	return sceneCheckpoint{retryType: retryType, scene: scene, sceneEpoch: sceneEpoch, oldEpoch: sensorEpoch, epoch: sensorEpoch + 1, current: current, deathID: ownedDeathID}, nil
}

// begin is called only after the caller's cancellable solo-wipe countdown.
// There is no timer here. Recheck owned death, session, scene and lifetime before
// calling it; cancel on respawn/close/replacement. The native server initiates
// this operation BEFORE the client's Extra/Goal reports (July27 9794..9818).
func (c sceneCheckpoint) begin(live checkpointLive, generate checkpointSceneBuilder) (checkpointPlan, error) {
	p := checkpointPlan{Next: c}
	if c.step != 0 {
		return p, nil
	}
	if err := c.validate(live, true); err != nil {
		return p, err
	}
	p.Next.publicationClock = live.Clock
	p.Next.step = 1
	if err := p.membership(live, nil, 1, 0, false, nil); err != nil {
		return checkpointPlan{}, err
	}
	if err := p.scene(generate); err != nil {
		return checkpointPlan{}, err
	}
	if err := p.membership(live, nil, 2, 2, true, nil); err != nil {
		return checkpointPlan{}, err
	}
	return p, nil
}

func (c sceneCheckpoint) expectedSceneEpoch() uint64 {
	if c.step >= 5 {
		return c.sceneEpoch + 1
	}
	return c.sceneEpoch
}

func (c sceneCheckpoint) validate(live checkpointLive, starting bool) error {
	expected := c.epoch
	if starting {
		expected = c.oldEpoch
	}
	epochMatches := live.SceneEpoch == c.expectedSceneEpoch() ||
		live.SharedRetryCommitted && c.step == 4 && live.SceneEpoch == c.sceneEpoch+1
	if c.deathID == "" || !epochMatches || live.SensorEpoch != expected || live.Clock < 0 || live.Group < 0 || live.Group >= 20 || len(live.Membership.Members) != 40 || len(live.Membership.Load) != 12 {
		return fmt.Errorf("stale or incomplete mission checkpoint context")
	}
	matches := 0
	for _, m := range live.Membership.Members {
		if m.Index == c.current.Index {
			matches++
		}
	}
	if matches != 1 {
		return fmt.Errorf("checkpoint requires one live current member")
	}
	return nil
}

// advance is a pure planner: retain Next only after all actions are delivered.
// On a partial write failure retry the SAME plan, not a newly numbered plan.
// Call with validated release readiness on C20 too, so coalesced C15-before-
// C20 ordering does not lose the pending goal. Unknown/truncated tails fail.
func (c sceneCheckpoint) advance(live checkpointLive, report checkpointReport, generate checkpointSceneBuilder) (checkpointPlan, error) {
	p := checkpointPlan{Next: c}
	if c.step == 0 {
		return p, fmt.Errorf("checkpoint has not begun")
	}
	if c.step == 7 {
		return p, nil
	}
	if err := c.validate(live, false); err != nil {
		return p, err
	}
	p.Next.released = c.released || report.Released
	p.Next.purged = c.purged || report.Purged
	d := report.Authority
	requestGenerationChanged := false
	extra, goal := int8(-1), int8(-1)
	if d != nil {
		for _, ref := range []*worldReference{d.Current, d.Requested} {
			if ref != nil && ref.Index >= 0 && !checkpointReference(ref, c.current) {
				return checkpointPlan{}, fmt.Errorf("foreign checkpoint world reference")
			}
			if ref != nil && ref.Index < 0 && !checkpointEmptyReference(ref) {
				return checkpointPlan{}, fmt.Errorf("unsupported checkpoint empty world reference")
			}
		}
		if len(d.ResetState) > 0 {
			phase, unknown01, startTickWire, err := decodeCheckpointExtraFields(d.ResetState)
			if err != nil {
				return checkpointPlan{}, err
			}
			extra = phase
			if phase < 0 || phase > 4 {
				return checkpointPlan{}, fmt.Errorf("unsupported checkpoint extra phase: %d", phase)
			}
			if p.Next.haveExtra && (startTickWire != p.Next.resetStartTickWire || unknown01 != p.Next.resetUnknown01) {
				return checkpointPlan{}, fmt.Errorf("checkpoint extra operation changed: unknown01=%d want=%d startTickWire=%d want=%d", unknown01, p.Next.resetUnknown01, startTickWire, p.Next.resetStartTickWire)
			}
			p.Next.haveExtra, p.Next.resetUnknown01, p.Next.resetStartTickWire = true, unknown01, startTickWire
		}
		if len(d.SliceTransitionState) > 0 {
			transition, err := decodeCheckpointTransition(d.SliceTransitionState, c.current)
			phase, startTickWire := transition.Phase, uint32(transition.StartTick)^0x80000000
			if err != nil {
				return checkpointPlan{}, err
			}
			goal = phase
			if phase < 0 || phase > 3 {
				return checkpointPlan{}, fmt.Errorf("unsupported checkpoint goal phase: %d", phase)
			}
			if p.Next.haveGoal && (startTickWire != p.Next.sliceTransitionStartTickWire || transition.Reference.Unknown00 != p.Next.sliceReferenceUnknown00) {
				return checkpointPlan{}, fmt.Errorf("checkpoint goal operation changed")
			}
			p.Next.haveGoal, p.Next.sliceTransitionStartTickWire = true, startTickWire
			p.Next.sliceReferenceUnknown00 = transition.Reference.Unknown00
		}
	}
	// Build a private accumulated view only after the operation has supplied
	// Extra/Goal evidence. Unrelated in-flight authority before that cannot
	// seed a generation or satisfy a later sparse phase.
	observed := c.observed
	if d != nil && (p.Next.haveExtra || p.Next.haveGoal) {
		requestGenerationChanged = observed.Flags != nil && d.Flags != nil && *observed.Flags != *d.Flags
		// Extra and Goal advance independently. A later sparse or duplicate
		// report must not erase an already witnessed reset phase while the
		// slice transition is still pending. Phase0 is consumed only after
		// delivered Load4 below; the initial operation identity remains strict.
		delta := *d
		if extra >= 1 && len(observed.ResetState) > 0 {
			previous, _, _, err := decodeCheckpointExtraFields(observed.ResetState)
			if err != nil {
				return checkpointPlan{}, err
			}
			if previous > extra {
				delta.ResetState = observed.ResetState
			}
		}
		if goal >= 0 && len(observed.SliceTransitionState) > 0 {
			previous, _, err := decodeCheckpointGoal(observed.SliceTransitionState, c.current)
			if err != nil {
				return checkpointPlan{}, err
			}
			// Goal0 is completion after3, rather than the lowest phase.
			// Lower same-operation snapshots cannot erase that completion.
			if previous == 0 && goal != 0 || goal != 0 && previous > goal {
				delta.SliceTransitionState = observed.SliceTransitionState
			}
		}
		if c.step >= 3 {
			// Ready fields can arrive independently before Goal0. A lower
			// or duplicate same-operation snapshot must not erase any already
			// witnessed part. This exact world remains the checkpoint target
			// until completion/cancel; no packet sequence distinguishes older
			// full tuples. Forward missing fields still merge independently.
			if checkpointReference(observed.Current, c.current) && delta.Current != nil && delta.Current.Index < 0 {
				delta.Current = nil
			}
			if checkpointEmptyReference(observed.Requested) && delta.Requested != nil && !checkpointEmptyReference(delta.Requested) {
				delta.Requested = nil
			}
			if observed.State != nil && *observed.State == 5 && delta.State != nil && *delta.State != 5 {
				delta.State = nil
			}
		}
		var err error
		observed, err = mergeCheckpointAuthority(observed, delta)
		if err != nil {
			return checkpointPlan{}, err
		}
	}
	// Phase1 is transient. S.A.B.E.R. first sent Extra2+Goal2 after release,
	// without State. The Orbis Nest sent the same phases and explicit State2
	// before release. Retain the latter so a later source release can drive
	// withdrawal without the client repeating its requested scene.
	// Reset and transition start ticks identify separate machines. Each remains
	// stable within its operation, but the two clocks need not be equal.
	phaseTwo := func() bool {
		loading := observed.State != nil && *observed.State == 2
		earlyRequest := !p.Next.released && !p.Next.purged && loading && observed.Flags != nil && *observed.Flags != 0
		return extra == 2 && goal == 2 && c.step <= 3 &&
			(earlyRequest || p.Next.released && p.Next.purged) && d != nil &&
			(observed.State == nil || loading) && observed.Flags != nil &&
			checkpointReference(observed.Requested, c.current) &&
			(observed.Current == nil || observed.Current.Index == -1 && observed.Current.Ordinal == -1)
	}
	intermediate := phaseTwo()
	observedStart := c.step == 1 && intermediate
	if !c.haveExtra && extra >= 0 && extra != 1 && !observedStart {
		return checkpointPlan{}, fmt.Errorf("checkpoint extra did not start at phase1: step=%d extra=%d goal=%d released=%t purged=%t", c.step, extra, goal, p.Next.released, p.Next.purged)
	}
	if !c.haveGoal && goal >= 0 && goal != 1 && !observedStart {
		return checkpointPlan{}, fmt.Errorf("checkpoint goal did not start at phase1: step=%d extra=%d goal=%d released=%t purged=%t", c.step, extra, goal, p.Next.released, p.Next.purged)
	}
	p.Next.observed = observed
	incomingExtra, incomingGoal := extra, goal
	// Retain absent phase fields as well as the reference/state fields. This
	// lets independently split ready reports converge without replaying a stage.
	if len(observed.ResetState) > 0 {
		extra, _, _ = decodeCheckpointExtra(observed.ResetState)
	}
	if len(observed.SliceTransitionState) > 0 {
		goal, _, _ = decodeCheckpointGoal(observed.SliceTransitionState, c.current)
	}
	loadingAcquiredTarget := c.step == 3 && goal == 3 && checkpointAcquisitionState(observed.State) &&
		checkpointReference(observed.Requested, c.current) && checkpointEmptyReference(observed.Current)
	if requestGenerationChanged {
		// Native00353a94 can retry the same requested scene through00352138,
		// which advances this nonzero byte independently of Extra/Goal identity.
		// Support that retry only in the already-acquired, unloaded window.
		if !loadingAcquiredTarget || *observed.Flags == 0 {
			return checkpointPlan{}, fmt.Errorf("checkpoint member generation changed outside acquired request")
		}
		p.Next.generation = *observed.Flags
	}
	intermediate = phaseTwo()
	// Goal1 and Extra2 are independent sparse fields: retail coalesced them,
	// but live Refinery L sent Goal1 with Extra1, then Extra2 with Goal3.
	// Retain each witnessed phase after validating its machine's start tick.
	if c.step == 1 && (goal == 1 || observedStart) {
		p.Next.goalPending = true
	}
	if c.step == 1 && extra >= 2 && extra <= 4 {
		p.Next.extraReady = true
	}
	if p.Next.step == 1 && p.Next.goalPending && p.Next.extraReady && p.Next.released {
		p.Actions = append(p.Actions, checkpointAction{Kind: "withdraw", SensorEpoch: c.epoch, SensorSlot: int(c.current.Index >> 3)})
		current := c.current
		current.Ordinal = -1
		goalPhase := int8(1)
		if intermediate || goal == 2 {
			goalPhase = 2
		} // Preserve the witnessed transition phase, including independent Goal2.
		ack := worldAuthority{WorldPresent: true, Current: &current, ResetState: checkpointExtraFields(2, p.Next.resetUnknown01, p.Next.resetStartTickWire), SliceTransitionState: checkpointGoalFields(goalPhase, c.current, p.Next.sliceReferenceUnknown00, p.Next.sliceTransitionStartTickWire)}
		if err := p.membership(live, &ack, 2, 2, false, nil); err != nil {
			return checkpointPlan{}, err
		}
		p.Next.step = 2
	}
	// A coalesced rejoin may now follow the withdrawal in this same plan.
	// No actions are delivered if any remaining rejoin/phase guard fails.
	// Reset phases3/4 do not depend on Goal0 or source acquisition: native
	// 00391100 advances on its transition channel and own deadline. Retain
	// them in this begun operation, but keep scene/retry publication behind
	// the independently validated Goal/current/player convergence below.
	if extra == 0 && c.step < 6 || goal == 0 && c.step < 3 {
		return checkpointPlan{}, fmt.Errorf("out-of-order checkpoint phase: step=%d extra=%d goal=%d extraReady=%t goalPending=%t released=%t purged=%t", c.step, extra, goal, p.Next.extraReady, p.Next.goalPending, p.Next.released, p.Next.purged)
	}

	if goal == 3 && p.Next.step == 2 && p.Next.purged && checkpointAcquisitionState(observed.State) && observed.Flags != nil && checkpointReference(observed.Requested, c.current) && observed.Current != nil && observed.Current.Index == -1 && observed.Current.Ordinal == -1 {
		p.Next.generation = *observed.Flags
		p.Actions = append(p.Actions, checkpointAction{Kind: "acquire", SensorEpoch: c.epoch, SensorSlot: int(c.current.Index >> 3)})
		// This is the requested world's availability bit consumed by native
		// 00351df0/00354acc for local-world fallback, not player readiness.
		// Acquisition may first report2,3 or4; mirror ordinary membership.
		ready := worldMemberReadyAtStage(*observed.State)
		if err := p.membership(live, &observed, 2, 3, true, &ready); err != nil {
			return checkpointPlan{}, err
		}
		p.Next.step = 3
	}
	if goal == 0 && p.Next.step == 3 && observed.State != nil && *observed.State == 5 && checkpointReference(observed.Current, c.current) && checkpointEmptyReference(observed.Requested) {
		if err := p.scene(generate); err != nil {
			return checkpointPlan{}, err
		}
		ready := true
		if err := p.membership(live, &observed, 2, 3, true, &ready); err != nil {
			return checkpointPlan{}, err
		}
		p.Next.step = 4
	}
	if (extra == 3 || extra == 4) && p.Next.step == 4 {
		if !p.Next.playerReadyAck {
			if err := p.membership(live, &observed, 2, 0, false, nil); err != nil {
				return checkpointPlan{}, err
			}
			p.Next.playerReadyAck = true
		}
	}
	if p.Next.playerReadyAck && p.Next.step == 4 && !live.WaitForPlayer {
		if err := p.membership(live, nil, 3, 0, false, nil); err != nil {
			return checkpointPlan{}, err
		}
		event := game.Event{ID: fmt.Sprintf("checkpoint/%s/%d", c.deathID, c.sceneEpoch+1), Type: c.retryType, Data: map[string]any{"scene": c.scene, "epoch": c.sceneEpoch + 1}}
		p.Actions = append(p.Actions, checkpointAction{Kind: "retry", SensorEpoch: c.epoch, Retry: &event})
		p.Next.step = 5
	}
	previousExtra := int8(-1)
	if len(c.observed.ResetState) > 0 {
		previousExtra, _, _ = decodeCheckpointExtra(c.observed.ResetState)
	}
	if incomingExtra == 4 && previousExtra < 4 && c.step == 4 && c.playerReadyAck && p.Next.step == 4 {
		// P advances Extra4 after receiving Load2/phase0, before a fresh
		// player core exists. Retain/ack the validated same-operation phase,
		// but do not release Load3 or resume gameplay without that player.
		if err := p.membership(live, &observed, 2, 0, false, nil); err != nil {
			return checkpointPlan{}, err
		}
	}
	if extra == 4 && p.Next.step == 5 {
		if err := p.membership(live, &observed, 4, 0, false, nil); err != nil {
			return checkpointPlan{}, err
		}
		p.Next.step = 6
	}
	if extra == 0 && p.Next.step == 6 {
		if err := p.membership(live, &observed, 0, 0, false, nil); err != nil {
			return checkpointPlan{}, err
		}
		p.Next.step = 7
	}
	memberChanged := false
	if d != nil && p.Next.step == 3 && (d.State != nil && checkpointAcquisitionState(d.State) || requestGenerationChanged) {
		for _, member := range live.Membership.Members {
			if member.Index == c.current.Index {
				memberChanged = requestGenerationChanged && member.GroupStates[live.Group] != p.Next.generation ||
					d.State != nil && member.Ready != worldMemberReadyAtStage(*d.State)
				break
			}
		}
	}
	if d != nil && len(p.Actions) == 0 && (incomingExtra == -1 && incomingGoal == -1 || memberChanged) {
		// Ordinary sparse State4/OtherFlags reports and duplicate phase reports
		// need no reset. A phase-bearing status needs another echo only when
		// availability or request generation differs from the target member.
		state, phase := int8(2), int8(2)
		if p.Next.step >= 3 {
			phase = 3
		}
		if p.Next.step == 4 && p.Next.playerReadyAck {
			phase = 0
		}
		if p.Next.step >= 5 {
			state, phase = 3, 0
		}
		if p.Next.step >= 6 {
			state = 4
		}
		ack := *d
		if p.Next.haveExtra || p.Next.haveGoal {
			ack = observed
		}
		var ready *bool
		if p.Next.step == 3 && d.State != nil {
			// A later received status can change the same acquired target's
			// availability. Omitted status preserves it; Current and fresh
			// player convergence still own the following reset stages.
			ready = resourcePointer(worldMemberReadyAtStage(*d.State))
		}
		if err := p.membership(live, &ack, state, phase, false, ready); err != nil {
			return checkpointPlan{}, err
		}
	}
	return p, nil
}

// Merge only authority fields consumed by the checkpoint. Roundtrip cloning
// prevents a pure plan from aliasing input pointers/slices or prior state.
func mergeCheckpointAuthority(old, delta worldAuthority) (worldAuthority, error) {
	next := old
	next.Identity = nil
	next.IdentityArrays = nil
	next.WorldPresent = old.WorldPresent || delta.WorldPresent
	if delta.Current != nil {
		next.Current = delta.Current
	}
	if delta.Requested != nil {
		next.Requested = delta.Requested
	}
	if delta.Flags != nil {
		next.Flags = delta.Flags
	}
	if delta.OtherFlags != nil {
		next.OtherFlags = delta.OtherFlags
	}
	if delta.State != nil {
		next.State = delta.State
	}
	if delta.ResetState != nil {
		next.ResetState = delta.ResetState
	}
	if delta.SliceTransitionState != nil {
		next.SliceTransitionState = delta.SliceTransitionState
	}
	var w SchemaBitWriter
	w.WriteBit(true)
	writeWorldDelta(&w, next)
	copy, ok := decodeWorldAuthority(w.Bytes())
	if !ok {
		return worldAuthority{}, fmt.Errorf("invalid accumulated checkpoint authority")
	}
	return copy, nil
}

func checkpointReference(ref *worldReference, want worldReference) bool {
	return ref != nil && ref.Ordinal == want.Ordinal && ref.Index == want.Index && ref.Hash == want.Hash && ref.Kind == want.Kind && ref.Mode == want.Mode
}

// Native00352138/003525f0/003536f8 derive these acquisition states from
// independent timing/readiness checks; State2 need not be sampled. Goal3 and
// the exact unloaded Current/request tuple remain separately required above.
// State5 belongs to the actual current/request swap in Native003557a8.
// Proof: progress_logs/2026-10-17-darkness-implementation/shared-re/
// queen-checkpoint-acquisition.json and the unchanged native request fixture.
func checkpointAcquisitionState(state *int8) bool {
	if state == nil {
		return false
	}
	switch *state {
	case 2, 3, 4:
		return true
	default:
		return false
	}
}

// The native empty Requested tuple names no slice. Kind/Mode are retained
// decoded fields; the sentinel identity is the ordinal/index/hash triple.
func checkpointEmptyReference(ref *worldReference) bool {
	return ref != nil && ref.Ordinal == -1 && ref.Index == -1 && ref.Hash == EmptyDefinitionHash
}

func (p *checkpointPlan) scene(generate checkpointSceneBuilder) error {
	if generate == nil {
		return fmt.Errorf("checkpoint scene generator unavailable")
	}
	body, err := generate(p.Next.scene, p.Next.epoch)
	if err != nil {
		return err
	}
	if len(body) < 6 || body[1]&0x80 != 0 {
		return fmt.Errorf("checkpoint scene must omit ownership map")
	}
	parsed, err := parseSensorInitializationRecords(body)
	if err != nil {
		return err
	}
	if len(parsed.Records) == 0 {
		return fmt.Errorf("empty checkpoint scene")
	}
	parsed.Header.Epoch = p.Next.epoch
	parsed.Header.StreamStart = true
	body, err = marshalSensorStream(parsed.Header, parsed.Records)
	if err != nil {
		return err
	}
	p.Actions = append(p.Actions, checkpointAction{Kind: "scene", Scene: body, SensorEpoch: p.Next.epoch})
	return nil
}

func (p *checkpointPlan) membership(live checkpointLive, d *worldAuthority, state, phase int8, target bool, ready *bool) error {
	// Clone through the typed codec so even opaque identity/name arrays cannot
	// alias live state. Keep every unrelated member and recipient mask unchanged.
	m, ok := decodeTowerMembership(live.Membership.marshal())
	if !ok {
		return fmt.Errorf("invalid live checkpoint membership")
	}
	n := uint32(1)
	for _, a := range p.Actions {
		if a.Membership != nil {
			n++
		}
	}
	if m.Revision > math.MaxUint32-n {
		return fmt.Errorf("checkpoint membership revision overflow")
	}
	m.Revision += n
	if d != nil {
		ack := *d
		ack.Identity = nil
		ack.IdentityArrays = nil
		m.Slots[live.Group].Authority = &ack
	} else {
		m.Slots[live.Group].Authority = nil
	}
	if ready != nil || p.Next.step == 3 {
		for i := range m.Members {
			if m.Members[i].Index == p.Next.current.Index {
				if ready != nil {
					m.Members[i].Ready = *ready
				}
				m.Members[i].GroupStates[live.Group] = p.Next.generation
			}
		}
	}
	m.Load = checkpointLoad(p.Next.epoch, state, p.Next.publicationClock, phase, p.Next.current, target || p.Next.step >= 2)
	p.Actions = append(p.Actions, checkpointAction{Kind: "membership", Membership: &m, SensorEpoch: p.Next.epoch})
	return nil
}

func checkpointLoad(epoch byte, state int8, publicationClock int32, phase int8, current worldReference, target bool) []byte {
	reference := WorldLoadReference{Index: -1, Hash: EmptyDefinitionHash}
	if target {
		reference = WorldLoadReference{Unknown00: 1, Index: current.Index, Hash: current.Hash}
	}
	return (MembershipLoadState{Epoch: epoch, Phase: state, Unknown04: publicationClock, GoalPhase: phase, Goal: reference}).Marshal()
}

// Schema80800c21 is WorldResetState (historically Extra), with mandatory
// phase/Unknown01/StartTick fields. This checkpoint adapter retains StartTick
// as its biased32 wire value. Native00391100 copies Unknown01 from server
// control byte0; preserve it independently of the Goal reference's byte.
func decodeCheckpointExtraFields(b []byte) (int8, byte, uint32, error) {
	state, err := ParseWorldResetState(b)
	if err != nil || state.Phase < 0 || state.Phase > 4 {
		return 0, 0, 0, fmt.Errorf("unsupported checkpoint reset state")
	}
	return state.Phase, state.Unknown01, uint32(state.StartTick) ^ 0x80000000, nil
}

func decodeCheckpointExtra(b []byte) (int8, uint32, error) {
	phase, _, startTickWire, err := decodeCheckpointExtraFields(b)
	return phase, startTickWire, err
}
func decodeCheckpointGoal(b []byte, current worldReference) (int8, uint32, error) {
	s, err := decodeCheckpointTransition(b, current)
	return s.Phase, uint32(s.StartTick) ^ 0x80000000, err
}

func decodeCheckpointTransition(b []byte, current worldReference) (WorldSliceTransitionState, error) {
	s, err := ParseWorldSliceTransitionState(b)
	if err != nil || s.Phase < 0 || s.Phase > 3 || s.Reference.Index != current.Index || s.Reference.Hash != current.Hash {
		return WorldSliceTransitionState{}, fmt.Errorf("unsupported checkpoint transition")
	}
	return s, nil
}

// Native first-operation fixture convenience. Live acknowledgement must use
// checkpointExtraFields with the operation's observed unknown01 value.
func checkpointExtra(phase int8, startTickWire uint32) []byte {
	return checkpointExtraFields(phase, 1, startTickWire)
}
func checkpointExtraFields(phase int8, unknown01 byte, startTickWire uint32) []byte {
	return (WorldResetState{Phase: phase, Unknown01: unknown01, StartTick: int32(startTickWire ^ 0x80000000)}).Marshal()
}
func checkpointGoal(phase int8, current worldReference, startTickWire uint32) []byte {
	return checkpointGoalFields(phase, current, 1, startTickWire)
}
func checkpointGoalFields(phase int8, current worldReference, unknown00 byte, startTickWire uint32) []byte {
	return (WorldSliceTransitionState{Phase: phase, Reference: WorldLoadReference{Unknown00: unknown00, Index: current.Index, Hash: current.Hash}, StartTick: int32(startTickWire ^ 0x80000000)}).Marshal()
}

// Countdown encoding is grounded in frame9774's 808004a4/80800ab3 authority.
// The timer sample is outer-1; its duration comes from the activity policy.
// This server initiation delay is separate from WorldResetState's client-side
// phase3 wait, whose deadline uses simulation ticks and parameter1965982f.
func checkpointCountdownState(outgoingClock int32, duration time.Duration) (HardWipeState, error) {
	if outgoingClock <= 0 || duration < sensorClockTick || duration/sensorClockTick > math.MaxInt32-630720000 {
		return HardWipeState{}, fmt.Errorf("invalid checkpoint countdown clock")
	}
	ticks := int32(duration / sensorClockTick)
	// July 27's timer bounds elapsed progression at remaining +/-630720000.
	// Native00c15080 establishes the clamping semantics; the constructor's
	// choice of this wide range remains unrecovered.
	const capturedElapsedRangeTicks = 630720000
	return HardWipeState{
		RespawnRestricted: true,
		Unknown01:         true,
		Timer: ActivityTimerState{
			Running:         true,
			MinElapsedTicks: ticks - capturedElapsedRangeTicks,
			MaxElapsedTicks: ticks + capturedElapsedRangeTicks,
			RemainingTicks:  ticks,
			SampleTick:      outgoingClock - 1,
			Rate:            1,
		},
	}, nil
}
