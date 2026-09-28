package bap

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"time"
)

// Owned by activityInstance under a.mu. The root integration needs one field,
// `devilsCheckpoint devilsCheckpointSession`, plus the hooks documented below.
// This is same-session recovery; it does not reconstruct an interrupted load
// from a database after process restart.
type devilsCheckpointSession struct {
	state       *devilsLairCheckpoint
	sourceOwner uint64 // Validated current slot owner, retained across withdrawal.
	timer       *time.Timer
	serial      uint64
	release     devilsCheckpointRelease
	generate    devilsCheckpointSceneBuilder
	verifySolo  func() bool // Called under a.mu, including countdown expiry.
	pending     *devilsCheckpointDelivery
	player      devilsCheckpointPlayerAdmission
}
type devilsCheckpointDelivery struct {
	plan         devilsCheckpointPlan
	rows         []SelectedAccountResponse
	wireDone     bool
	resumePlayer *initialSensorRecord // Immutable owned admission used by this retry batch.
}

// cancel must be called for an owned respawn, launch retirement or close while
// holding a.mu. A completed checkpoint can subsequently arm a new death.
func (c *devilsCheckpointSession) cancel() {
	if c.timer != nil {
		c.timer.Stop()
	}
	c.timer = nil
	c.state = nil
	c.sourceOwner = 0
	c.pending = nil
	c.player = devilsCheckpointPlayerAdmission{}
	c.release = devilsCheckpointRelease{}
	c.serial++
}

// arm is called AFTER durable combat.report death dispatch/drain, with a.mu
// held, and only when the caller independently verified this is a solo launch.
// A party's one dead player never authorizes this policy. generate must rebuild
// this current scene without captured player state and without resetting other
// scenes. For Blast the existing devilsBlastScene is the bounded source.
func (c *devilsCheckpointSession) arm(ctx context.Context, a *activityInstance, s *Session, deathID string, verifySolo func() bool, generate devilsCheckpointSceneBuilder) error {
	if verifySolo == nil || !verifySolo() {
		return fmt.Errorf("checkpoint requires verified solo ownership")
	}
	if a == nil || a.kind != "devils-lair" || a.game == nil || a.retired || s == nil || s.closed.Load() || a.sockets[0] != s || s.restorationSocket != 1 || ctx.Err() != nil {
		return fmt.Errorf("checkpoint primary unavailable")
	}
	state := a.game.Snapshot().State
	scene, _ := state["scene"].(string)
	epoch, _ := state["sceneEpoch"].(float64)
	interrupted, _ := state["interrupted"].(bool)
	phase, _ := state["phase"].(string)
	if !devilsCheckpointPhase(scene, phase) || !interrupted || epoch <= 0 || epoch >= 1<<53 || generate == nil {
		return fmt.Errorf("unsupported checkpoint encounter")
	}
	if c.state != nil && c.state.deathID == deathID {
		return nil
	}
	s.mu.Lock()
	b := s.restorationWire()
	if b.current == nil {
		sensorEpoch := b.sensorEpoch
		s.mu.Unlock()
		return fmt.Errorf("checkpoint current world reference unavailable: scene=%q sceneEpoch=%.0f sensorEpoch=%d", scene, epoch, sensorEpoch)
	}
	ref := worldReference{bubbleReference: *b.current}
	sensorEpoch := b.sensorEpoch
	owner := uint64(0)
	if slot, valid := sensorSlotForBubble(ref.Index); valid && b.sensorOwners[slot].enabled {
		owner = b.sensorOwners[slot].owner
	}
	s.mu.Unlock()
	if owner == 0 {
		return fmt.Errorf("checkpoint current sensor owner unavailable")
	}
	next, err := armDevilsLairCheckpoint(scene, uint64(epoch), sensorEpoch, ref, deathID)
	if err != nil {
		return err
	}
	// Validate the scene before publishing a countdown or installing a timer.
	body, err := generate(scene, next.epoch)
	if err != nil {
		return err
	}
	if body, err = checkpointOwnedScene(body); err != nil {
		return err
	}
	if _, err = checkpointSceneLifecycle(body, scene, false); err != nil {
		return err
	}
	c.cancel()
	c.state = &next
	c.sourceOwner = owner
	c.generate = generate
	c.verifySolo = verifySolo
	s.mu.Lock()
	b = s.restorationWire()
	b.advanceSensorClock(time.Now())
	clock := uint64(b.sensorSequence) + 1
	if clock > math.MaxInt32 {
		s.mu.Unlock()
		c.cancel()
		return fmt.Errorf("checkpoint clock overflow")
	}
	record, err := buildDevilsLairWipeCountdown(int32(clock))
	if err != nil {
		s.mu.Unlock()
		c.cancel()
		return err
	}
	body, err = buildMissionRecordBody(StorySensorKey{0x4786c0e0, 34, 1}, record.Data, record.Bits)
	if err != nil {
		s.mu.Unlock()
		c.cancel()
		return err
	}
	response := b.sensorResponse(s.serviceToken, body)
	// sensorResponse may advance across another100ms boundary. Build the sample
	// from its FINAL outer clock, not the earlier scheduling observation.
	actual := uint32(readMSBUintBits(response.Body, 9, 32))
	if actual > math.MaxInt32 {
		s.mu.Unlock()
		c.cancel()
		return fmt.Errorf("checkpoint final clock overflow")
	}
	record, err = buildDevilsLairWipeCountdown(int32(actual))
	if err != nil {
		s.mu.Unlock()
		c.cancel()
		return err
	}
	body, err = buildMissionRecordBody(StorySensorKey{0x4786c0e0, 34, 1}, record.Data, record.Bits)
	if err != nil {
		s.mu.Unlock()
		c.cancel()
		return err
	}
	body[0] = response.Body[0]
	writeMSBUintBits(body, 9, 32, uint64(actual))
	response.Body = body
	s.mu.Unlock()
	if err = s.sendSelectedAccountResponsesAndWait(ctx, []SelectedAccountResponse{response}); err != nil {
		c.cancel()
		return err
	}
	c.schedule(ctx, a, s, 4*time.Second, time.Second)
	return nil
}

func (c *devilsCheckpointSession) schedule(ctx context.Context, a *activityInstance, s *Session, delay, retry time.Duration) {
	serial := c.serial
	c.timer = time.AfterFunc(delay, func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		if c.serial != serial || c.state == nil {
			return
		}
		c.timer = nil
		if !c.alive(ctx, a, s) {
			c.cancel()
			return
		}
		if err := c.beginNow(ctx, a, s); err != nil && ctx.Err() == nil {
			slog.Warn("Devils Lair checkpoint begin", "instance_id", a.id, "error", err)
			c.schedule(ctx, a, s, retry, min(30*time.Second, 2*retry))
		}
	})
}
func (c *devilsCheckpointSession) beginNow(ctx context.Context, a *activityInstance, s *Session) error {
	if !c.alive(ctx, a, s) {
		return fmt.Errorf("checkpoint ownership or solo proof changed")
	}
	if c.pending != nil {
		return c.flush(ctx, a, s)
	}
	live, err := c.live(a, s)
	if err != nil {
		return err
	}
	plan, err := c.state.begin(live, c.ownedGenerator)
	if err != nil {
		return err
	}
	return c.deliver(ctx, a, s, plan)
}

func checkpointOwnedScene(body []byte) ([]byte, error) {
	// First-entry callbacks may retain unrelated globals, but never somebody
	// else's player, statistics or reward timer. Do not silently filter a bad
	// generator because that would hide an incomplete scene contract.
	parsed, err := parseSensorInitializationRecords(body)
	if err != nil {
		return nil, err
	}
	if len(body) < 6 || body[1]&0x80 != 0 || len(parsed.Records) == 0 {
		return nil, fmt.Errorf("invalid checkpoint scene header")
	}
	for _, r := range parsed.Records {
		if r.Key.Variant == 12 || r.Key.Variant == 15 || r.Key.Variant == 17 {
			return nil, fmt.Errorf("checkpoint generator contains player state %+v", r.Key)
		}
	}
	return append([]byte(nil), body...), nil
}
func (c *devilsCheckpointSession) ownedGenerator(scene string, epoch byte) ([]byte, error) {
	b, e := c.generate(scene, epoch)
	if e != nil {
		return nil, e
	}
	b, e = checkpointOwnedScene(b)
	if e != nil {
		return nil, e
	}
	return checkpointSceneLifecycle(b, scene, false)
}

func (c *devilsCheckpointSession) alive(ctx context.Context, a *activityInstance, s *Session) bool {
	if ctx.Err() != nil || a.retired || s.closed.Load() || a.sockets[0] != s || a.game == nil || c.state == nil || c.verifySolo == nil || !c.verifySolo() {
		return false
	}
	state := a.game.Snapshot().State
	scene, _ := state["scene"].(string)
	epoch, _ := state["sceneEpoch"].(float64)
	if scene != c.state.scene {
		return false
	}
	expected := c.state.expectedSceneEpoch()
	// A pending retry may already have persisted its event before drain failed.
	if c.pending != nil && c.pending.plan.Next.step >= 5 && epoch == float64(c.state.sceneEpoch+1) {
		return true
	}
	if epoch != float64(expected) {
		return false
	}
	if c.state.step < 5 {
		interrupted, _ := state["interrupted"].(bool)
		if !interrupted {
			return false
		}
	}
	return true
}

func (c *devilsCheckpointSession) live(a *activityInstance, s *Session) (devilsCheckpointLive, error) {
	state := a.game.Snapshot().State
	epoch, _ := state["sceneEpoch"].(float64)
	s.mu.Lock()
	defer s.mu.Unlock()
	b := s.restorationWire()
	b.advanceSensorClock(time.Now())
	if b.sensorSequence > math.MaxInt32 {
		return devilsCheckpointLive{}, fmt.Errorf("checkpoint clock overflow")
	}
	// This adapter is explicitly SOLO group0. Absent identities and masks are
	// sparse "retain" operations, never zeros; member records come from the live
	// wire tracker. No fixture account, peer, owner or recipient mask is inserted.
	m := towerMembership{Revision: b.revision, Groups: 1, Members: append([]bubbleMember(nil), b.members...), Load: make([]byte, 12)}
	return devilsCheckpointLive{Membership: m, Group: 0, SceneEpoch: uint64(epoch), SensorEpoch: b.sensorEpoch, Clock: int32(b.sensorSequence), WaitForPlayer: c.state.step < 4 || !c.player.ready()}, nil
}

// handle must run before the generic private-bubble handler, with a.mu held.
// It intercepts only a live, armed checkpoint; ordinary travel remains with the
// existing handler. While the countdown runs all input is left to that handler.
func (c *devilsCheckpointSession) handle(ctx context.Context, a *activityInstance, s *Session, req SelectedAccountRequest) (bool, error) {
	if c.state == nil || s == nil || a.sockets[0] != s || s.restorationSocket != 1 {
		return false, nil
	}
	if !c.alive(ctx, a, s) {
		c.cancel()
		return false, nil
	}
	if c.pending != nil {
		if err := c.flush(ctx, a, s); err != nil {
			return true, err
		}
	}
	if c.timer != nil || c.state.step == 0 || c.state.step == 7 {
		return false, nil
	}
	selector, body, ok := selectedAccountSchemaBody(req)
	if !ok || selector != 0 {
		return false, nil
	}
	if req.Kind == SAActivityClientRequestRefresh || req.Kind == SAKind06 {
		c.player.observe(req.Kind, body)
		if c.state.step == 4 && c.state.playerReadyAck && c.player.ready() {
			live, err := c.live(a, s)
			if err != nil {
				return true, err
			}
			plan, err := c.state.advance(live, devilsCheckpointReport{}, c.ownedGenerator)
			if err != nil {
				return true, err
			}
			if err := c.deliver(ctx, a, s, plan); err != nil {
				return true, err
			}
		}
		// Preserve ordinary encounter handling for C06 after this observation.
		return req.Kind == SAActivityClientRequestRefresh, nil
	}
	var report devilsCheckpointReport
	switch req.Kind {
	case SAClientAuthoritativeDataUpdate:
		d, ok := decodeWorldAuthority(body)
		if !ok {
			return true, fmt.Errorf("malformed checkpoint authority")
		}
		report.Authority = &d
	case 0x20, 0x19:
		next, err := c.release.add(req.Kind, body, byte(c.state.current.Index>>3))
		if err != nil {
			return true, err
		}
		c.release = next
		report.Released = next.Seen20 && next.Seen19
		report.Purged = report.Released
	default:
		return false, nil
	}
	live, err := c.live(a, s)
	if err != nil {
		return true, err
	}
	plan, err := c.state.advance(live, report, c.ownedGenerator)
	if err != nil {
		return true, err
	}

	return true, c.deliver(ctx, a, s, plan)
}

func (c *devilsCheckpointSession) deliver(ctx context.Context, a *activityInstance, s *Session, plan devilsCheckpointPlan) error {
	if c.pending != nil {
		return fmt.Errorf("checkpoint delivery already pending")
	}
	for _, action := range plan.Actions {
		if action.Retry != nil && !c.player.ready() {
			return fmt.Errorf("checkpoint resume planned before fresh player admission")
		}
	}
	// Regenerate owned initial players at each reset. Filtering captured state
	// alone leaves eighteen mandatory global sensors uninitialized.
	var resetPlayers []orderedInitialSensorRecord
	for _, action := range plan.Actions {
		if action.Kind == "scene" {
			key, stats, err := devilsCheckpointOwnedPlayerState(ctx, a, s)
			if err != nil {
				return err
			}
			resetPlayers, err = devilsCheckpointPlayerRecords(key, stats, nil)
			if err != nil {
				return err
			}
			break
		}
	}
	// Rebind any admitted scene fields before consuming transport clocks.
	for i := range plan.Actions {
		action := &plan.Actions[i]
		if action.Kind != "scene" {
			continue
		}

		var err error
		action.Scene, err = devilsCheckpointAppendPlayers(action.Scene, resetPlayers)
		if err != nil {
			return err
		}
	}
	var resume []byte
	var resumePlayer *initialSensorRecord
	for _, action := range plan.Actions {
		if action.Retry != nil {
			body, err := c.ownedGenerator(c.state.scene, plan.Next.epoch)
			if err != nil {
				return err
			}
			resume, err = checkpointSceneLifecycle(body, c.state.scene, true)
			if err != nil {
				return err
			}
			key, stats, err := devilsCheckpointOwnedPlayerState(ctx, a, s)
			if err != nil {
				return err
			}
			active, err := devilsCheckpointResumePlayer(ctx, s, c.player, key)
			if err != nil {
				return err
			}
			resumePlayer = &active
			players, err := devilsCheckpointPlayerRecords(key, stats, &active)
			if err != nil {
				return err
			}
			resume, err = devilsCheckpointAppendPlayers(resume, players)
			if err != nil {
				return err
			}
		}
	}
	s.mu.Lock()
	b := s.restorationWire()
	copyWire := *b
	copyWire.sensorEpoch = plan.Next.epoch
	var rows []SelectedAccountResponse
	releaseAck := false
	for _, action := range plan.Actions {
		switch action.Kind {
		case "membership":
			m := action.Membership
			copyWire.revision = m.Revision
			copyWire.members = append([]bubbleMember(nil), m.Members...)
			if d := m.Slots[0].Authority; d != nil {
				if d.Current != nil {
					v := d.Current.bubbleReference
					copyWire.current = &v
				}
				if d.Requested != nil {
					v := d.Requested.bubbleReference
					copyWire.requested = &v
				}
				if d.Flags != nil {
					copyWire.memberVersion = *d.Flags
				}
			}
			rows = append(rows, copyWire.response(s.serviceToken, SAReplicateMembership, m.marshal()))
			if releaseAck {
				if copyWire.epoch == 255 {
					s.mu.Unlock()
					return fmt.Errorf("checkpoint release epoch overflow")
				}
				copyWire.epoch++
				body, err := c.release.response(copyWire.epoch)
				if err != nil {
					s.mu.Unlock()
					return err
				}
				rows = append(rows, copyWire.response(s.serviceToken, 0x18, body))
				releaseAck = false
				copyWire.purgeReceived = true
			}
		case "retry":
			if resume != nil {
				rows = append(rows, copyWire.sensorResponse(s.serviceToken, resume))
			}
		case "scene":
			rows = append(rows, copyWire.sensorResponse(s.serviceToken, action.Scene))
		case "withdraw":
			if c.sourceOwner == 0 {
				s.mu.Unlock()
				return fmt.Errorf("checkpoint owner unavailable")
			}
			rows = append(rows, copyWire.sensorMapResponse(s.serviceToken, action.SensorSlot, false))
			releaseAck = true
		case "acquire":
			if copyWire.sensorOwners[action.SensorSlot].generation == math.MaxUint16 {
				s.mu.Unlock()
				return fmt.Errorf("checkpoint sensor generation overflow")
			}
			// These globals are live admission state, not a captured foreign player.
			for _, v := range []struct {
				k SelectedAccountKind
				b []byte
			}{{0x01, copyWire.global}, {0x02, copyWire.world}} {
				if len(v.b) > 0 {
					rows = append(rows, copyWire.response(s.serviceToken, v.k, append([]byte(nil), v.b...)))
				}
			}
			// Withdrawal can make observeSensorMap select an unrelated enabled
			// slot's owner. Reacquire with the owner validated at Arm.
			copyWire.sensorOwner = c.sourceOwner
			rows = append(rows, copyWire.sensorMapResponse(s.serviceToken, action.SensorSlot, true))
			copyWire.sensorReleased = 0
		}
	}
	*b = copyWire
	s.mu.Unlock()
	c.pending = &devilsCheckpointDelivery{plan: plan, rows: rows, resumePlayer: resumePlayer}
	return c.flush(ctx, a, s)
}

func (c *devilsCheckpointSession) flush(ctx context.Context, a *activityInstance, s *Session) error {
	p := c.pending
	if p == nil {
		return nil
	}
	if !p.wireDone {
		if err := s.sendSelectedAccountResponsesAndWait(ctx, p.rows); err != nil {
			return err
		}
		p.wireDone = true
		s.mu.Lock()
		core := s.selectedCore
		if core != nil {
			for _, action := range p.plan.Actions {
				if action.Kind == "membership" {
					mergeTowerMembership(&core.Membership, *action.Membership)
					if len(core.Membership.Load) > 0 {
						load, err := ParseMembershipLoadState(core.Membership.Load)
						if err != nil {
							s.mu.Unlock()
							return err
						}
						core.Load = load
					}
				}
				if action.Kind == "scene" {
					if err := core.resetDevilsLairScene(c.state.scene); err != nil {
						s.mu.Unlock()
						return err
					}
				}
			}
			for _, row := range p.rows {
				if row.RowKind != SASensorAuthUpdate || len(row.Body) < 2 || row.Body[1]&0x80 != 0 {
					continue
				}
				parsed, err := parseSensorInitializationRecords(row.Body)
				if err != nil {
					s.mu.Unlock()
					return err
				}
				for _, record := range parsed.Records {
					if record.Key.Variant == 16 {
						life, err := readActivityLifetimeRecord(record.initialSensorRecord)
						if err != nil {
							s.mu.Unlock()
							return err
						}
						core.MissionAuthority[record.Key] = life
					}
					switch record.Key.Variant {
					case 15:
						board, _, err := parseActivityScoreboard(record.initialSensorRecord)
						if err != nil {
							s.mu.Unlock()
							return err
						}
						core.MissionAuthority[record.Key] = board
					case 17:
						core.MissionAuthority[record.Key] = missionTimerState{inactiveActivityTimer()}
					case 34:
						core.MissionAuthority[record.Key] = devilsLairIdleWipe(p.resumePlayer != nil)
					}
					if record.Key.Variant == 12 {
						player, err := parsePlayerSensorRecord(record.initialSensorRecord)
						if err != nil {
							s.mu.Unlock()
							return err
						}
						if player.Authority != nil {
							core.MissionAuthority[record.Key] = missionPlayerState{*player.Authority}
						}
					}
				}
			}
		}
		s.mu.Unlock()
		for _, action := range p.plan.Actions {
			if action.Kind == "scene" {
				// Each successfully emitted reset establishes a fresh sensed
				// lifetime. Keep independent C11, never its old/dead C06 core.
				c.player.core = nil
				c.player.sequence = 0
			}
		}
	}
	for _, action := range p.plan.Actions {
		if action.Retry == nil {
			continue
		}
		if err := a.game.Dispatch(ctx, *action.Retry); err != nil {
			return err
		}
		if err := a.drain(ctx); err != nil {
			return err
		}
	}
	next := p.plan.Next
	c.state = &next
	c.pending = nil
	return nil
}

// respawn cancels a still-pending wipe and clears its UI timer. Once a reload
// has begun, its client respawn belongs to that lifecycle: do not allow the
// ordinary same-epoch game resume to bypass the ready/new-epoch retry gate.
// Returns true when that ordinary respawn should be consumed by the checkpoint.
// Caller holds a.mu.
func (c *devilsCheckpointSession) respawn(ctx context.Context, a *activityInstance, s *Session) (bool, error) {
	if c.state == nil {
		return false, nil
	}
	if c.state.step > 0 && c.state.step < 7 {
		return true, nil
	}
	clear := c.state.step == 0
	c.cancel()
	if !clear || a.retired || s.closed.Load() || ctx.Err() != nil {
		return false, nil
	}
	record := buildDevilsLairWipeIdle(true)
	body, err := buildMissionRecordBody(StorySensorKey{0x4786c0e0, 34, 1}, record.Data, record.Bits)
	if err != nil {
		return false, err
	}
	s.mu.Lock()
	row := s.restorationWire().sensorResponse(s.serviceToken, body)
	s.mu.Unlock()
	return false, s.sendSelectedAccountResponsesAndWait(ctx, []SelectedAccountResponse{row})
}
