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
	stamp                                              int32
	extraCounter, goalCounter                          uint32
	extraField1                                        byte // Opaque schema80800c21 scalar; stable within this operation.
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
	p.Next.stamp = live.Clock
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
		if len(d.ExtraState) > 0 {
			phase, field1, counter, err := decodeDevilsCheckpointExtraFields(d.ExtraState)
			if err != nil {
				return devilsCheckpointPlan{}, err
			}
			extra = phase
			if p.Next.haveExtra && (counter != p.Next.extraCounter || field1 != p.Next.extraField1) {
				return devilsCheckpointPlan{}, fmt.Errorf("checkpoint extra operation changed: field1=%d want=%d counter=%d want=%d", field1, p.Next.extraField1, counter, p.Next.extraCounter)
			}
			p.Next.haveExtra, p.Next.extraField1, p.Next.extraCounter = true, field1, counter
		}
		if len(d.GoalState) > 0 {
			phase, counter, err := decodeDevilsCheckpointGoal(d.GoalState, c.current)
			if err != nil {
				return devilsCheckpointPlan{}, err
			}
			goal = phase
			if p.Next.haveGoal && counter != p.Next.goalCounter {
				return devilsCheckpointPlan{}, fmt.Errorf("checkpoint goal operation changed")
			}
			p.Next.haveGoal, p.Next.goalCounter = true, counter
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
	phaseTwo := func() bool {
		return extra == 2 && goal == 2 && c.step <= 3 &&
			p.Next.released && p.Next.purged && d != nil &&
			observed.State != nil && *observed.State == 2 && observed.Flags != nil &&
			checkpointReference(observed.Requested, c.current) &&
			(observed.Current == nil || observed.Current.Index == -1 && observed.Current.Ordinal == -1) &&
			p.Next.extraCounter == p.Next.goalCounter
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
	if len(observed.ExtraState) > 0 {
		extra, _, _ = decodeDevilsCheckpointExtra(observed.ExtraState)
	}
	if len(observed.GoalState) > 0 {
		goal, _, _ = decodeDevilsCheckpointGoal(observed.GoalState, c.current)
	}
	intermediate = phaseTwo()
	// Goal1 and Extra2 are independent sparse fields: retail coalesced them,
	// but live Refinery L sent Goal1 with Extra1, then Extra2 with Goal3.
	// Retain each witnessed phase within the already counter-validated operation.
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
		ack := worldAuthority{WorldPresent: true, Current: &current, ExtraState: devilsCheckpointExtraFields(2, p.Next.extraField1, p.Next.extraCounter), GoalState: devilsCheckpointGoal(goalPhase, c.current, p.Next.goalCounter)}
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
	if delta.ExtraState != nil {
		next.ExtraState = delta.ExtraState
	}
	if delta.GoalState != nil {
		next.GoalState = delta.GoalState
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
	m.Load = devilsCheckpointLoad(p.Next.epoch, state, p.Next.stamp, phase, p.Next.current, target || p.Next.step >= 2)
	p.Actions = append(p.Actions, devilsCheckpointAction{Kind: "membership", Membership: &m, SensorEpoch: p.Next.epoch})
	return nil
}

func devilsCheckpointLoad(epoch byte, state int8, stamp int32, phase int8, current worldReference, target bool) []byte {
	var w SchemaBitWriter
	w.WriteUint(uint64(epoch), 8)
	w.WriteUint(uint64(state+1), 3)
	w.WriteUint(uint64(uint32(stamp)^0x80000000), 32)
	w.WriteUint(uint64(phase+1), 3)
	if target {
		w.WriteUint(1, 8)
		w.WriteUint(uint64(current.Index+1), 10)
		w.WriteUint(uint64(current.Hash), 32)
	} else {
		w.WriteUint(0, 8)
		w.WriteUint(0, 10)
		w.WriteUint(EmptyDefinitionHash, 32)
	}
	return w.Bytes()
}

// Schema80800c21 is three mandatory scalar fields (3/8/32 bits), not an
// array. Z's second checkpoint changes field1 from1 to2 independently of the
// Goal reference's byte. Retain it as opaque, including all valid uint8 values.
func decodeDevilsCheckpointExtraFields(b []byte) (int8, byte, uint32, error) {
	r := newBubbleReader(b)
	p := int8(r.u(3)) - 1
	field1 := byte(r.u(8))
	c := uint32(r.u(32))
	if len(b) != 6 || !r.padding() || p < 0 || p > 4 {
		return 0, 0, 0, fmt.Errorf("unsupported checkpoint extra state: bytes=%d phase=%d field1=%d", len(b), p, field1)
	}
	return p, field1, c, nil
}
func decodeDevilsCheckpointExtra(b []byte) (int8, uint32, error) {
	phase, _, counter, err := decodeDevilsCheckpointExtraFields(b)
	return phase, counter, err
}
func decodeDevilsCheckpointGoal(b []byte, current worldReference) (int8, uint32, error) {
	r := newBubbleReader(b)
	p := int8(r.u(3)) - 1
	k := r.u(8)
	i := int32(r.u(10)) - 1
	h := uint32(r.u(32))
	c := uint32(r.u(32))
	if len(b) != 11 || !r.padding() || p < 0 || p > 3 || k != 1 || i != current.Index || h != current.Hash {
		return 0, 0, fmt.Errorf("unsupported checkpoint goal")
	}
	return p, c, nil
}

// Native first-operation fixture convenience. Live acknowledgement must use
// devilsCheckpointExtraFields with the operation's observed field1 value.
func devilsCheckpointExtra(phase int8, counter uint32) []byte {
	return devilsCheckpointExtraFields(phase, 1, counter)
}
func devilsCheckpointExtraFields(phase int8, field1 byte, counter uint32) []byte {
	var w SchemaBitWriter
	w.WriteUint(uint64(phase+1), 3)
	w.WriteUint(uint64(field1), 8)
	w.WriteUint(uint64(counter), 32)
	return w.Bytes()
}
func devilsCheckpointGoal(phase int8, current worldReference, counter uint32) []byte {
	var w SchemaBitWriter
	w.WriteUint(uint64(phase+1), 3)
	w.WriteUint(1, 8)
	w.WriteUint(uint64(current.Index+1), 10)
	w.WriteUint(uint64(current.Hash), 32)
	w.WriteUint(uint64(counter), 32)
	return w.Bytes()
}

// buildDevilsLairWipeCountdown matches 9774's 808004a4/80800ab3 authority.
// Forty 100ms sensor ticks imply a four-second solo preservation policy, not
// recovery of the retail all-dead predicate. The timer sample is outer-1.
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
