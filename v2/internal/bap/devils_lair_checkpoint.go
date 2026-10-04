package bap

import (
	"fmt"
	"math"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Blast is the captured reload. Refinery is an explicit entry-reset policy;
// unsupported scenes fail closed rather than borrowing another controller.
// The caller admits only its primary connection and verified SOLO owned death;
// a death in a party is not evidence that every participant has died.
type devilsLairCheckpoint struct {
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
	playerReadyAck                                     bool // Extra3 Load2/phase0 delivered; fresh player may still be pending.
	generation                                         byte
	observed                                           worldAuthority // Present fields from this begun operation only; never admission state.
}

type devilsCheckpointLive struct {
	WaitForPlayer bool            // Adapter must initialize/readmit its owned player before Load3.
	Membership    towerMembership // Current live members, group identities and masks.
	Group         int
	SceneEpoch    uint64
	SensorEpoch   byte
	Clock         int32 // Final outgoing S05 clock domain, not Unix time.
}

type devilsCheckpointReport struct {
	Authority *worldAuthority
	Released  bool // A validated C20 for the owned current scene.
	Purged    bool // Its matching C19; never infer either flag from C15 alone.
}

type devilsCheckpointAction struct {
	Kind        string // membership, scene, withdraw, acquire, retry
	Membership  *towerMembership
	Scene       []byte
	SensorEpoch byte
	SensorSlot  int
	Retry       *game.Event
}

type devilsCheckpointPlan struct {
	Next    devilsLairCheckpoint
	Actions []devilsCheckpointAction
}

type devilsCheckpointSceneBuilder func(scene string, sensorEpoch byte) ([]byte, error)

func armDevilsLairCheckpoint(scene string, sceneEpoch uint64, sensorEpoch byte, current worldReference, ownedDeathID string) (devilsLairCheckpoint, error) {
	policy, supported := devilsCheckpointPolicy(scene)
	if !supported || sceneEpoch == 0 || sceneEpoch >= 1<<53 || sensorEpoch == 255 || ownedDeathID == "" || current.Ordinal != policy.Index || current.Index != policy.Index || current.Hash != policy.Hash {
		return devilsLairCheckpoint{}, fmt.Errorf("unsupported Devils Lair checkpoint context: scene=%q sceneEpoch=%d sensorEpoch=%d deathPresent=%t current={ordinal:%d index:%d hash:%08x kind:%d mode:%d}", scene, sceneEpoch, sensorEpoch, ownedDeathID != "", current.Ordinal, current.Index, current.Hash, current.Kind, current.Mode)
	}
	return devilsLairCheckpoint{scene: scene, sceneEpoch: sceneEpoch, oldEpoch: sensorEpoch, epoch: sensorEpoch + 1, current: current, deathID: ownedDeathID}, nil
}

// begin is called only after the caller's cancellable solo-wipe countdown.
// There is no timer here. Recheck owned death, session, scene and lifetime before
// calling it; cancel on respawn/close/replacement. The native server initiates
// this operation BEFORE the client's Extra/Goal reports (July27 9794..9818).
func (c devilsLairCheckpoint) begin(live devilsCheckpointLive, generate devilsCheckpointSceneBuilder) (devilsCheckpointPlan, error) {
	p := devilsCheckpointPlan{Next: c}
	if c.step != 0 {
		return p, nil
	}
	if err := c.validate(live, true); err != nil {
		return p, err
	}
	p.Next.publicationClock = live.Clock
	p.Next.step = 1
	if err := p.membership(live, nil, 1, 0, false, nil); err != nil {
		return devilsCheckpointPlan{}, err
	}
	if err := p.scene(generate); err != nil {
		return devilsCheckpointPlan{}, err
	}
	if err := p.membership(live, nil, 2, 2, true, nil); err != nil {
		return devilsCheckpointPlan{}, err
	}
	return p, nil
}

func (c devilsLairCheckpoint) expectedSceneEpoch() uint64 {
	if c.step >= 5 {
		return c.sceneEpoch + 1
	}
	return c.sceneEpoch
}

func (c devilsLairCheckpoint) validate(live devilsCheckpointLive, starting bool) error {
	expected := c.epoch
	if starting {
		expected = c.oldEpoch
	}
	if c.deathID == "" || live.SceneEpoch != c.expectedSceneEpoch() || live.SensorEpoch != expected || live.Clock < 0 || live.Group < 0 || live.Group >= 20 || len(live.Membership.Members) != 40 || len(live.Membership.Load) != 12 {
		return fmt.Errorf("stale or incomplete Devils Lair checkpoint context")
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
// Call with Released/Purged on their actual C20/C19 too, so coalesced C15-before-
// C20 ordering does not lose the pending goal. Unknown/truncated tails fail.
func (c devilsLairCheckpoint) advance(live devilsCheckpointLive, report devilsCheckpointReport, generate devilsCheckpointSceneBuilder) (devilsCheckpointPlan, error) {
	p := devilsCheckpointPlan{Next: c}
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
	extra, goal := int8(-1), int8(-1)
	if d != nil {
		for _, ref := range []*worldReference{d.Current, d.Requested} {
			if ref != nil && ref.Index >= 0 && !checkpointReference(ref, c.current) {
				return devilsCheckpointPlan{}, fmt.Errorf("foreign checkpoint world reference")
			}
		}
		if len(d.ResetState) > 0 {
			phase, unknown01, startTickWire, err := decodeDevilsCheckpointExtraFields(d.ResetState)
			if err != nil {
				return devilsCheckpointPlan{}, err
			}
			extra = phase
			if p.Next.haveExtra && (startTickWire != p.Next.resetStartTickWire || unknown01 != p.Next.resetUnknown01) {
				return devilsCheckpointPlan{}, fmt.Errorf("checkpoint extra operation changed: unknown01=%d want=%d startTickWire=%d want=%d", unknown01, p.Next.resetUnknown01, startTickWire, p.Next.resetStartTickWire)
			}
			p.Next.haveExtra, p.Next.resetUnknown01, p.Next.resetStartTickWire = true, unknown01, startTickWire
		}
		if len(d.SliceTransitionState) > 0 {
			transition, err := decodeDevilsCheckpointTransition(d.SliceTransitionState, c.current)
			phase, startTickWire := transition.Phase, uint32(transition.StartTick)^0x80000000
			if err != nil {
				return devilsCheckpointPlan{}, err
			}
			goal = phase
			if p.Next.haveGoal && (startTickWire != p.Next.sliceTransitionStartTickWire || transition.Reference.Unknown00 != p.Next.sliceReferenceUnknown00) {
				return devilsCheckpointPlan{}, fmt.Errorf("checkpoint goal operation changed")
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
		if observed.Flags != nil && d.Flags != nil && *observed.Flags != *d.Flags {
			return devilsCheckpointPlan{}, fmt.Errorf("checkpoint member generation changed")
		}
		var err error
		observed, err = mergeDevilsCheckpointAuthority(observed, *d)
		if err != nil {
			return devilsCheckpointPlan{}, err
		}
	}
	// M's first report was Extra2+Goal2 after both actual release masks.
	// Phase1 is transient and need not be emitted. Admit only this observed
	// complete, scene-bound snapshot; do not accept arbitrary future phases.
	// Reset and transition start ticks identify separate machines. Each remains
	// stable within its operation, but the two clocks need not be equal.
	phaseTwo := func() bool {
		return extra == 2 && goal == 2 && c.step <= 3 &&
			p.Next.released && p.Next.purged && d != nil &&
			observed.State != nil && *observed.State == 2 && observed.Flags != nil &&
			checkpointReference(observed.Requested, c.current) &&
			(observed.Current == nil || observed.Current.Index == -1 && observed.Current.Ordinal == -1)
	}
	intermediate := phaseTwo()
	observedStart := c.step == 1 && intermediate
	if !c.haveExtra && extra >= 0 && extra != 1 && !observedStart {
		return devilsCheckpointPlan{}, fmt.Errorf("checkpoint extra did not start at phase1: step=%d extra=%d goal=%d released=%t purged=%t", c.step, extra, goal, p.Next.released, p.Next.purged)
	}
	if !c.haveGoal && goal >= 0 && goal != 1 && !observedStart {
		return devilsCheckpointPlan{}, fmt.Errorf("checkpoint goal did not start at phase1: step=%d extra=%d goal=%d released=%t purged=%t", c.step, extra, goal, p.Next.released, p.Next.purged)
	}
	p.Next.observed = observed
	incomingExtra, incomingGoal := extra, goal
	// Retain absent phase fields as well as the reference/state fields. This
	// lets independently split ready reports converge without replaying a stage.
	if len(observed.ResetState) > 0 {
		extra, _, _ = decodeDevilsCheckpointExtra(observed.ResetState)
	}
	if len(observed.SliceTransitionState) > 0 {
		goal, _, _ = decodeDevilsCheckpointGoal(observed.SliceTransitionState, c.current)
	}
	intermediate = phaseTwo()
	// Goal1 and Extra2 are independent sparse fields: retail coalesced them,
	// but live Refinery L sent Goal1 with Extra1, then Extra2 with Goal3.
	// Retain each witnessed phase after validating its machine's start tick.
	if c.step == 1 && (goal == 1 || observedStart) {
		p.Next.goalPending = true
	}
	if c.step == 1 && extra == 2 {
		p.Next.extraReady = true
	}
	if p.Next.step == 1 && p.Next.goalPending && p.Next.extraReady && p.Next.released {
		p.Actions = append(p.Actions, devilsCheckpointAction{Kind: "withdraw", SensorEpoch: c.epoch, SensorSlot: int(c.current.Index >> 3)})
		current := c.current
		current.Ordinal = -1
		goalPhase := int8(1)
		if intermediate {
			goalPhase = 2
		} // Echo M's observed phase, not an invented phase1.
		ack := worldAuthority{WorldPresent: true, Current: &current, ResetState: devilsCheckpointExtraFields(2, p.Next.resetUnknown01, p.Next.resetStartTickWire), SliceTransitionState: devilsCheckpointGoalFields(goalPhase, c.current, p.Next.sliceReferenceUnknown00, p.Next.sliceTransitionStartTickWire)}
		if err := p.membership(live, &ack, 2, 2, false, nil); err != nil {
			return devilsCheckpointPlan{}, err
		}
		p.Next.step = 2
	}
	// A coalesced rejoin may now follow the withdrawal in this same plan.
	// No actions are delivered if any remaining rejoin/phase guard fails.
	if extra == 3 && c.step < 4 && !(c.step == 3 && goal == 0) || extra == 4 && c.step < 5 && !(c.step == 4 && c.playerReadyAck) || extra == 0 && c.step < 6 || goal == 0 && c.step < 3 || goal == 3 && p.Next.step < 2 || incomingGoal == 2 && !intermediate {
		return devilsCheckpointPlan{}, fmt.Errorf("out-of-order checkpoint phase: step=%d extra=%d goal=%d extraReady=%t goalPending=%t released=%t purged=%t", c.step, extra, goal, p.Next.extraReady, p.Next.goalPending, p.Next.released, p.Next.purged)
	}

	if goal == 3 && p.Next.step == 2 && !p.Next.purged {
		return devilsCheckpointPlan{}, fmt.Errorf("checkpoint rejoin lacks purge")
	}
	if goal == 3 && p.Next.step == 2 && observed.State != nil && *observed.State == 2 && observed.Flags != nil && checkpointReference(observed.Requested, c.current) && observed.Current != nil && observed.Current.Index == -1 && observed.Current.Ordinal == -1 {
		p.Next.generation = *observed.Flags
		p.Actions = append(p.Actions, devilsCheckpointAction{Kind: "acquire", SensorEpoch: c.epoch, SensorSlot: int(c.current.Index >> 3)})
		ready := false
		if err := p.membership(live, &observed, 2, 3, true, &ready); err != nil {
			return devilsCheckpointPlan{}, err
		}
		p.Next.step = 3
	}
	if goal == 0 && p.Next.step == 3 && observed.State != nil && *observed.State == 5 && checkpointReference(observed.Current, c.current) && observed.Requested != nil && observed.Requested.Index == -1 && observed.Requested.Ordinal == -1 {
		if err := p.scene(generate); err != nil {
			return devilsCheckpointPlan{}, err
		}
		ready := true
		if err := p.membership(live, &observed, 2, 3, true, &ready); err != nil {
			return devilsCheckpointPlan{}, err
		}
		p.Next.step = 4
	}
	if extra == 3 && p.Next.step == 4 {
		if !p.Next.playerReadyAck {
			if err := p.membership(live, &observed, 2, 0, false, nil); err != nil {
				return devilsCheckpointPlan{}, err
			}
			p.Next.playerReadyAck = true
		}
	}
	if p.Next.playerReadyAck && p.Next.step == 4 && !live.WaitForPlayer {
		if err := p.membership(live, nil, 3, 0, false, nil); err != nil {
			return devilsCheckpointPlan{}, err
		}
		event := game.Event{ID: fmt.Sprintf("checkpoint/%s/%d", c.deathID, c.sceneEpoch+1), Type: "strike.checkpoint.retry", Data: map[string]any{"scene": c.scene, "epoch": c.sceneEpoch + 1}}
		p.Actions = append(p.Actions, devilsCheckpointAction{Kind: "retry", SensorEpoch: c.epoch, Retry: &event})
		p.Next.step = 5
	}
	if incomingExtra == 4 && p.Next.step == 4 && p.Next.playerReadyAck {
		// P advances Extra4 after receiving Load2/phase0, before a fresh
		// player core exists. Retain/ack the validated same-operation phase,
		// but do not release Load3 or resume gameplay without that player.
		if err := p.membership(live, &observed, 2, 0, false, nil); err != nil {
			return devilsCheckpointPlan{}, err
		}
	}
	if extra == 4 && p.Next.step == 5 {
		if err := p.membership(live, &observed, 4, 0, false, nil); err != nil {
			return devilsCheckpointPlan{}, err
		}
		p.Next.step = 6
	}
	if extra == 0 && p.Next.step == 6 {
		if err := p.membership(live, &observed, 0, 0, false, nil); err != nil {
			return devilsCheckpointPlan{}, err
		}
		p.Next.step = 7
	}
	if d != nil && len(p.Actions) == 0 && incomingExtra == -1 && incomingGoal == -1 {
		// Ordinary sparse State4/OtherFlags reports and duplicate phase reports
		// need no reset. Echo only during an established operation.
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
		if err := p.membership(live, d, state, phase, false, nil); err != nil {
			return devilsCheckpointPlan{}, err
		}
	}
	return p, nil
}

// Merge only authority fields consumed by the checkpoint. Roundtrip cloning
// prevents a pure plan from aliasing input pointers/slices or prior state.
func mergeDevilsCheckpointAuthority(old, delta worldAuthority) (worldAuthority, error) {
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

func (p *devilsCheckpointPlan) scene(generate devilsCheckpointSceneBuilder) error {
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
	p.Actions = append(p.Actions, devilsCheckpointAction{Kind: "scene", Scene: body, SensorEpoch: p.Next.epoch})
	return nil
}

func (p *devilsCheckpointPlan) membership(live devilsCheckpointLive, d *worldAuthority, state, phase int8, target bool, ready *bool) error {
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
	if ready != nil {
		for i := range m.Members {
			if m.Members[i].Index == p.Next.current.Index {
				m.Members[i].Ready = *ready
				m.Members[i].GroupStates[live.Group] = p.Next.generation
			}
		}
	}
	m.Load = devilsCheckpointLoad(p.Next.epoch, state, p.Next.publicationClock, phase, p.Next.current, target || p.Next.step >= 2)
	p.Actions = append(p.Actions, devilsCheckpointAction{Kind: "membership", Membership: &m, SensorEpoch: p.Next.epoch})
	return nil
}

func devilsCheckpointLoad(epoch byte, state int8, publicationClock int32, phase int8, current worldReference, target bool) []byte {
	reference := WorldLoadReference{Index: -1, Hash: EmptyDefinitionHash}
	if target {
		reference = WorldLoadReference{Unknown00: 1, Index: current.Index, Hash: current.Hash}
	}
	return (MembershipLoadState{Epoch: epoch, Phase: state, Counter: publicationClock, GoalPhase: phase, Goal: reference}).Marshal()
}

// Schema80800c21 is WorldResetState (historically Extra), with mandatory
// phase/Unknown01/StartTick fields. This checkpoint adapter retains StartTick
// as its biased32 wire value. Native00391100 copies Unknown01 from server
// control byte0; preserve it independently of the Goal reference's byte.
func decodeDevilsCheckpointExtraFields(b []byte) (int8, byte, uint32, error) {
	state, err := ParseWorldResetState(b)
	if err != nil || state.Phase < 0 || state.Phase > 4 {
		return 0, 0, 0, fmt.Errorf("unsupported checkpoint reset state")
	}
	return state.Phase, state.Unknown01, uint32(state.StartTick) ^ 0x80000000, nil
}

func decodeDevilsCheckpointExtra(b []byte) (int8, uint32, error) {
	phase, _, startTickWire, err := decodeDevilsCheckpointExtraFields(b)
	return phase, startTickWire, err
}
func decodeDevilsCheckpointGoal(b []byte, current worldReference) (int8, uint32, error) {
	s, err := decodeDevilsCheckpointTransition(b, current)
	return s.Phase, uint32(s.StartTick) ^ 0x80000000, err
}

func decodeDevilsCheckpointTransition(b []byte, current worldReference) (WorldSliceTransitionState, error) {
	s, err := ParseWorldSliceTransitionState(b)
	if err != nil || s.Phase < 0 || s.Phase > 3 || s.Reference.Index != current.Index || s.Reference.Hash != current.Hash {
		return WorldSliceTransitionState{}, fmt.Errorf("unsupported checkpoint transition")
	}
	return s, nil
}

// Native first-operation fixture convenience. Live acknowledgement must use
// devilsCheckpointExtraFields with the operation's observed unknown01 value.
func devilsCheckpointExtra(phase int8, startTickWire uint32) []byte {
	return devilsCheckpointExtraFields(phase, 1, startTickWire)
}
func devilsCheckpointExtraFields(phase int8, unknown01 byte, startTickWire uint32) []byte {
	return (WorldResetState{Phase: phase, Unknown01: unknown01, StartTick: int32(startTickWire ^ 0x80000000)}).Marshal()
}
func devilsCheckpointGoal(phase int8, current worldReference, startTickWire uint32) []byte {
	return devilsCheckpointGoalFields(phase, current, 1, startTickWire)
}
func devilsCheckpointGoalFields(phase int8, current worldReference, unknown00 byte, startTickWire uint32) []byte {
	return (WorldSliceTransitionState{Phase: phase, Reference: WorldLoadReference{Unknown00: unknown00, Index: current.Index, Hash: current.Hash}, StartTick: int32(startTickWire ^ 0x80000000)}).Marshal()
}

// devilsLairWipeCountdown matches 9774's 808004a4/80800ab3 authority.
// Forty 100ms sensor ticks imply a four-second solo preservation policy, not
// recovery of the retail all-dead predicate. The timer sample is outer-1.
// This server initiation delay is separate from WorldResetState's client-side
// phase3 wait, whose deadline uses simulation ticks and parameter1965982f.
func devilsLairWipeCountdown(outgoingClock int32) (HardWipeState, error) {
	if outgoingClock <= 0 {
		return HardWipeState{}, fmt.Errorf("invalid checkpoint countdown clock")
	}
	ticks := int32(game.DevilsLairSoloWipeCountdown / sensorClockTick)
	// July 27's timer stores these two fields at remaining +/- 630720000.
	// Preserve that relationship when choosing the local countdown duration;
	// their purpose is not established as a constructor or a protocol deadline.
	const unknownCountdownOffset = 630720000
	return HardWipeState{
		Unknown00: true,
		Unknown01: true,
		Timer: ActivityTimerState{
			Running:   true,
			Unknown04: ticks - unknownCountdownOffset,
			Unknown08: ticks + unknownCountdownOffset,
			Unknown10: ticks,
			Unknown14: outgoingClock - 1,
			Rate:      1,
		},
	}, nil
}

func buildDevilsLairWipeCountdown(outgoingClock int32) (initialSensorRecord, error) {
	state, err := devilsLairWipeCountdown(outgoingClock)
	if err != nil {
		return initialSensorRecord{}, err
	}
	return state.record(true)
}
