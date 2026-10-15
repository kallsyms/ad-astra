package bap

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Delivery failures retry the same prepared batch. These operational bounds
// are independent of the visible wipe countdown and native load-ready reports.
const (
	checkpointRetryInitial = time.Second
	checkpointRetryMaximum = 30 * time.Second
)

// Owned by activityInstance under a.mu. The root integration needs one field,
// `checkpoint checkpointSession`, plus the hooks documented below.
// This is same-session recovery; it does not reconstruct an interrupted load
// from a database after process restart.
type checkpointSession struct {
	definition          checkpointDefinition
	state               *sceneCheckpoint
	sourceOwner         uint64 // Validated current slot owner, retained across withdrawal.
	admissionCore       *selectedAccountCore
	admissionGeneration uint64
	timer               *time.Timer
	serial              uint64
	release             checkpointRelease
	generate            checkpointSceneBuilder
	verifySolo          func() bool // Called under a.mu, including countdown expiry.
	pending             *checkpointDelivery
	player              checkpointPlayerAdmission
	countdownPublished  bool
	respawnEvent        *game.Event
	auxiliaryReloads    map[*Session]checkpointAuxiliaryReload
	expiredAuxiliaries  map[int]*checkpointAuxiliaryExpiry
}
type checkpointDelivery struct {
	wipe         checkpointWipePublication
	plan         checkpointPlan
	rows         []SelectedAccountResponse
	wireDone     bool
	batch        *storyDeliveryBatch
	owner        *storyDeliveryOwner
	resumePlayer *initialSensorRecord // Immutable owned admission used by this retry batch.
}

type checkpointWipePublication uint8

const (
	checkpointWipeNone checkpointWipePublication = iota
	checkpointWipeCountdown
	checkpointWipeClear
)

// cancel retires a completed respawn, launch or closed admission under a.mu.
// A completed checkpoint can subsequently arm a new death.
func (c *checkpointSession) cancel() {
	if c.timer != nil {
		c.timer.Stop()
	}
	c.timer = nil
	c.state = nil
	c.countdownPublished = false
	c.respawnEvent = nil
	c.sourceOwner = 0
	c.admissionCore = nil
	c.admissionGeneration = 0
	c.auxiliaryReloads = nil
	c.expiredAuxiliaries = nil
	if c.pending != nil && c.pending.owner != nil {
		owner := c.pending.owner
		owner.target.mu.Lock()
		if c.pending.batch != nil && !c.pending.batch.receipt.written.Load() {
			c.pending.batch.receipt.retired.Store(true)
		}
		if owner.snapshot != nil && !owner.snapshot.receipt.written.Load() {
			owner.snapshot.receipt.retired.Store(true)
		}
		if owner.target.selectedCore == owner.core && owner.target.resourceJoinGeneration == owner.generation {
			owner.core.MissionPublishing = false
			if owner.target.ownsSensorIdle(owner.target.sensorIdle) {
				owner.target.scheduleSensorIdle(owner.target.sensorIdle)
			}
		}
		owner.target.mu.Unlock()
	}
	c.pending = nil
	c.player = checkpointPlayerAdmission{}
	c.release = checkpointRelease{}
	c.serial++
}

// arm is called AFTER durable combat.report death dispatch/drain, with a.mu
// held, and only when the caller independently verified this is a solo launch.
// A party's one dead player never authorizes this policy. generate must rebuild
// this current scene without captured player state and without resetting other
// scenes. The activity policy supplies this scene generator.
func (c *checkpointSession) arm(ctx context.Context, a *activityInstance, s *Session, deathID string, verifySolo func() bool, generate checkpointSceneBuilder) error {
	if verifySolo == nil || !verifySolo() {
		return fmt.Errorf("checkpoint requires verified solo ownership")
	}
	if a == nil || a.game == nil || a.retired || s == nil || s.closed.Load() || a.sockets[0] != s || s.restorationSocket != 1 || ctx.Err() != nil {
		return fmt.Errorf("checkpoint primary unavailable")
	}
	state := a.game.Snapshot().State
	scene, _ := state["scene"].(string)
	epoch, _ := state["sceneEpoch"].(float64)
	interrupted, _ := state["interrupted"].(bool)
	phase, _ := state["phase"].(string)
	definition, err := a.checkpointDefinition(scene, phase)
	if err != nil || !interrupted || epoch <= 0 || epoch >= 1<<53 || generate == nil {
		return fmt.Errorf("unsupported checkpoint encounter")
	}
	if c.retainsArmedCheckpoint(ctx, a, s) {
		return nil
	}
	s.mu.Lock()
	admissionCore, admissionGeneration := s.selectedCore, s.resourceJoinGeneration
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
	next, err := armSceneCheckpoint(definition.Scene, definition.RetryType, scene, uint64(epoch), sensorEpoch, ref, deathID)
	if err != nil {
		return err
	}
	// Validate the scene before publishing a countdown or installing a timer.
	body, err := generate(scene, next.epoch)
	if err != nil {
		return err
	}
	if body, err = checkpointOwnedScene(body, definition.Admission.Registry); err != nil {
		return err
	}
	if _, err = definition.lifecycle(body, false); err != nil {
		return err
	}
	c.cancel()
	c.definition = definition
	c.state = &next
	c.sourceOwner = owner
	c.admissionCore, c.admissionGeneration = admissionCore, admissionGeneration
	c.generate = generate
	c.verifySolo = verifySolo
	return c.publishWipe(ctx, a, s, checkpointWipeCountdown)
}

// A hard wipe can itself produce a new owned death incident. That incident and
// the encounter's timeout describe one reset, even though their event IDs differ.
// Replacing the armed operation would discard its player readiness and publish
// another scene epoch. A bare state, completed reset or replacement admission
// cannot retain that operation.
func (c *checkpointSession) retainsArmedCheckpoint(ctx context.Context, a *activityInstance, s *Session) bool {
	if c.state == nil || c.state.step >= 7 || c.state.deathID == "" || c.sourceOwner == 0 ||
		c.admissionCore == nil || c.generate == nil || c.definition.RetryType == "" ||
		!c.countdownPublished && (c.pending == nil || c.pending.wipe != checkpointWipeCountdown) ||
		!c.alive(ctx, a, s) {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.selectedCore == c.admissionCore && s.resourceJoinGeneration == c.admissionGeneration
}

// Countdown and clear use the checkpoint's existing frozen batch and exact
// admission receipt. Only the complete write starts the visible countdown or
// releases the retained one-shot respawn continuation.
func (c *checkpointSession) publishWipe(ctx context.Context, a *activityInstance, s *Session, kind checkpointWipePublication) error {
	if c.pending != nil {
		return c.flush(ctx, a, s)
	}
	s.mu.Lock()
	core := s.selectedCore
	if core == nil || core.Role != SelectedAccountPrimaryStream || core.MissionPublishing {
		s.mu.Unlock()
		return errStoryStreamPending
	}
	state := idleHardWipeState(true)
	if kind == checkpointWipeCountdown {
		var err error
		state, err = checkpointCountdownState(1, c.definition.Countdown)
		if err != nil {
			s.mu.Unlock()
			return err
		}
	}
	record, err := state.record(true)
	if err != nil {
		s.mu.Unlock()
		return err
	}
	key := c.definition.Wipe
	stage := missionPublicationStage{commands: 1, records: []orderedInitialSensorRecord{{Key: key, initialSensorRecord: record}}, wipeTimer: &state}
	clock, worldID := core.publicationGameplayClock()
	wire := *s.restorationWire()
	row, clock, changed, err := stage.responseWithWorldState(&wire, s.serviceToken, clock, worldID, core.MissionAuthority)
	if err != nil {
		s.mu.Unlock()
		return err
	}
	owner := &storyDeliveryOwner{target: s, core: core, generation: s.resourceJoinGeneration}
	receipt := &missionPublicationReceipt{core: core, generation: owner.generation, clock: clock, commitStates: changed}
	row.missionPublication = receipt
	rows := []SelectedAccountResponse{row}
	core.MissionPublishing = true
	*s.restorationWire() = wire
	c.pending = &checkpointDelivery{wipe: kind, plan: checkpointPlan{Next: *c.state}, rows: rows, owner: owner, batch: &storyDeliveryBatch{rows: rows, receipt: receipt}}
	s.mu.Unlock()
	return c.flush(ctx, a, s)
}

func (c *checkpointSession) schedule(ctx context.Context, a *activityInstance, s *Session, delay, retry time.Duration) {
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
			slog.Warn("Checkpoint begin", "instance_id", a.id, "error", err)
			c.schedule(ctx, a, s, retry, min(checkpointRetryMaximum, 2*retry))
		}
	})
}
func (c *checkpointSession) beginNow(ctx context.Context, a *activityInstance, s *Session) error {
	if !c.alive(ctx, a, s) {
		return fmt.Errorf("checkpoint ownership or solo proof changed")
	}
	if c.pending != nil {
		return c.flush(ctx, a, s)
	}
	if c.respawnEvent != nil {
		return c.publishWipe(ctx, a, s, checkpointWipeClear)
	}
	if !c.countdownPublished {
		return c.publishWipe(ctx, a, s, checkpointWipeCountdown)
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

func checkpointOwnedScene(body []byte, commonRegistry uint32) ([]byte, error) {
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
		if checkpointReservedSensor(r.Key, commonRegistry) {
			return nil, fmt.Errorf("checkpoint generator contains player state %+v", r.Key)
		}
	}
	return append([]byte(nil), body...), nil
}
func (c *checkpointSession) ownedGenerator(scene string, epoch byte) ([]byte, error) {
	b, e := c.generate(scene, epoch)
	if e != nil {
		return nil, e
	}
	b, e = checkpointOwnedScene(b, c.definition.Admission.Registry)
	if e != nil {
		return nil, e
	}
	return c.definition.lifecycle(b, false)
}

func (c *checkpointSession) alive(ctx context.Context, a *activityInstance, s *Session) bool {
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
	if c.state.step < 5 && c.respawnEvent == nil {
		interrupted, _ := state["interrupted"].(bool)
		if !interrupted {
			return false
		}
	}
	return true
}

func (c *checkpointSession) live(a *activityInstance, s *Session) (checkpointLive, error) {
	state := a.game.Snapshot().State
	epoch, _ := state["sceneEpoch"].(float64)
	s.mu.Lock()
	defer s.mu.Unlock()
	b := s.restorationWire()
	b.advanceSensorClock(time.Now())
	if b.sensorSequence > math.MaxInt32 {
		return checkpointLive{}, fmt.Errorf("checkpoint clock overflow")
	}
	// This adapter is explicitly SOLO group0. Absent identities and masks are
	// sparse "retain" operations, never zeros; member records come from the live
	// wire tracker. No fixture account, peer, owner or recipient mask is inserted.
	m := towerMembership{Revision: b.revision, Groups: 1, Members: append([]bubbleMember(nil), b.members...), Load: make([]byte, 12)}
	return checkpointLive{Membership: m, Group: 0, SceneEpoch: uint64(epoch), SensorEpoch: b.sensorEpoch, Clock: int32(b.sensorSequence), WaitForPlayer: c.state.step < 4 || !c.player.ready()}, nil
}

// handle must run before the generic private-bubble handler, with a.mu held.
// It intercepts only a live, armed checkpoint; ordinary travel remains with the
// existing handler. While the countdown runs all input is left to that handler.
func (c *checkpointSession) handle(ctx context.Context, a *activityInstance, s *Session, req SelectedAccountRequest) (handled bool, returnedErr error) {
	if c.state == nil || s == nil || a.sockets[0] != s || s.restorationSocket != 1 {
		return false, nil
	}
	if !c.alive(ctx, a, s) {
		c.cancel()
		return false, nil
	}
	if req.Kind == SAIncident {
		// The mission input path validates/classifies one-shot combat and
		// respawn reports. Retrying a failed countdown here would consume that
		// input before the respawn observer can retain its clear continuation.
		return false, nil
	}
	if c.pending != nil {
		if err := c.flush(ctx, a, s); err != nil {
			return true, err
		}
	}
	if c.state == nil {
		return false, nil
	}
	if c.respawnEvent != nil {
		return true, c.publishWipe(ctx, a, s, checkpointWipeClear)
	}
	if c.state.step == 0 && !c.countdownPublished {
		if err := c.publishWipe(ctx, a, s, checkpointWipeCountdown); err != nil {
			return true, err
		}
	}
	if c.timer != nil || c.state.step == 0 || c.state.step == 7 && req.Kind != 0x20 && req.Kind != 0x19 {
		return false, nil
	}
	selector, body, ok := selectedAccountSchemaBody(req)
	if !ok || selector != 0 {
		return false, nil
	}
	if req.Kind == SAActivityClientRequestRefresh || req.Kind == SAKind06 {
		layout := c.definition.Admission
		c.player.observe(StorySensorKey{layout.Registry, 12, layout.FirstPlayer}, req.Kind, body)
		if c.state.step == 4 && c.state.playerReadyAck && c.player.ready() {
			live, err := c.live(a, s)
			if err != nil {
				return true, err
			}
			plan, err := c.state.advance(live, checkpointReport{}, c.ownedGenerator)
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
	var report checkpointReport
	var additionalPurge *EntityAuthorityPurge
	switch req.Kind {
	case SAClientAuthoritativeDataUpdate:
		d, ok := decodeWorldAuthority(body)
		if !ok {
			return true, fmt.Errorf("malformed checkpoint authority")
		}
		report.Authority = &d
	case 0x20, 0x19:
		mask, err := parseEntityAuthorityMask(body, req.Kind == 0x19)
		if err != nil || mask.SourceMapSlot > 64 {
			return true, fmt.Errorf("malformed checkpoint entity release")
		}
		if mask.SourceMapSlot != byte(c.state.current.Index>>3) {
			// Native Will300 releases Current72's slot9, then independently
			// abandons slot0. Keep that source with the ordinary authority
			// handler; it cannot satisfy or extend this scene's release mask.
			return false, nil
		}
		if c.state.step >= 3 {
			// Acquisition starts a new allocation lifetime in this same slot.
			// Generationless input from the retained reset must not purge it.
			// The owned respawn/scene retirement ends this checkpoint operation.
			return true, nil
		}
		next, err := c.release.add(req.Kind, body, byte(c.state.current.Index>>3))
		if err != nil {
			return true, err
		}
		if c.state.step == 2 {
			s.mu.Lock()
			wire := s.restorationWire()
			withdrawn := wire.current != nil && wire.current.Index == c.state.current.Index &&
				wire.current.Ordinal == -1 && !wire.sensorOwners[mask.SourceMapSlot].enabled
			s.mu.Unlock()
			if !withdrawn {
				return true, fmt.Errorf("checkpoint release outlived its withdrawn source")
			}
			purge := EntityAuthorityPurge{UnknownKind: checkpointPurgeKind}
			for i, value := range next.Mask {
				purge.Entities[i] = value &^ c.release.Mask[i]
			}
			if purge.Entities != ([entityMaskBytes]byte{}) {
				additionalPurge = &purge
			}
		}
		previous := c.release
		defer func() {
			// A prepared frozen delivery retains its mask for an exact retry.
			// Failure before preparation must leave the new bits available.
			if returnedErr != nil && c.pending == nil {
				c.release = previous
			}
		}()
		c.release = next
		report.Released = next.Seen20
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
	if additionalPurge != nil {
		plan.Actions = append(plan.Actions, checkpointAction{Kind: "purge", Purge: additionalPurge})
	}

	return true, c.deliver(ctx, a, s, plan)
}

func (c *checkpointSession) deliver(ctx context.Context, a *activityInstance, s *Session, plan checkpointPlan) error {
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
			key, stats, err := checkpointOwnedPlayerState(ctx, a, s)
			if err != nil {
				return err
			}
			resetPlayers, err = checkpointPlayerRecords(c.definition.Admission, key, stats, nil)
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
		action.Scene, err = checkpointAppendPlayers(c.definition.Admission, action.Scene, resetPlayers)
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
			resume, err = c.definition.lifecycle(body, true)
			if err != nil {
				return err
			}
			key, stats, err := checkpointOwnedPlayerState(ctx, a, s)
			if err != nil {
				return err
			}
			active, err := checkpointResumePlayer(ctx, s, c.player, key)
			if err != nil {
				return err
			}
			resumePlayer = &active
			players, err := checkpointPlayerRecords(c.definition.Admission, key, stats, &active)
			if err != nil {
				return err
			}
			resume, err = checkpointAppendPlayers(c.definition.Admission, resume, players)
			if err != nil {
				return err
			}
		}
	}
	s.mu.Lock()
	core := s.selectedCore
	if core == nil || core.Role != SelectedAccountPrimaryStream || core.MissionPublishing {
		s.mu.Unlock()
		return errStoryStreamPending
	}
	owner := &storyDeliveryOwner{target: s, core: core, generation: s.resourceJoinGeneration}
	clock, worldID := core.publicationGameplayClock()
	b := s.restorationWire()
	copyWire := *b
	if copyWire.sensorEpoch != plan.Next.epoch {
		// This checkpoint explicitly unloads/reconstructs the source scene.
		// Its entity slots may be reused even though Current stays in the same
		// map. Ordinary source-owner reacquisition does not end that lifetime.
		copyWire.entityReleases = nil
		copyWire.claimEpochStarted = false
		copyWire.sensorReleased = [65]bool{}
	}
	copyWire.sensorEpoch = plan.Next.epoch
	var rows []SelectedAccountResponse
	releaseAck := false
	for _, action := range plan.Actions {
		switch action.Kind {
		case "purge":
			if action.Purge == nil || copyWire.epoch == 255 {
				s.mu.Unlock()
				return fmt.Errorf("invalid checkpoint purge continuation")
			}
			copyWire.epoch++
			body := action.Purge.acknowledgement(copyWire.epoch)
			rows = append(rows, copyWire.response(s.serviceToken, 0x18, body))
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
		case "retry", "scene":
			body := action.Scene
			if action.Kind == "retry" {
				body = resume
			}
			if body == nil {
				continue
			}
			stage, err := checkpointGameplayStageFor(body, clock, core.scoreboardSensorKey())
			if err != nil {
				s.mu.Unlock()
				return err
			}
			row, next, err := stage.responseWithGameplayClock(&copyWire, s.serviceToken, clock, worldID)
			if err != nil {
				s.mu.Unlock()
				return err
			}
			clock = next
			rows = append(rows, row)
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
			copyWire.sensorReleased = [65]bool{}
		}
	}
	var batch *storyDeliveryBatch
	if len(rows) != 0 {
		receipt := &missionPublicationReceipt{core: core, generation: owner.generation, clock: clock}
		for i := range rows {
			rows[i].missionPublication = receipt
		}
		batch = &storyDeliveryBatch{rows: rows, receipt: receipt}
		core.MissionPublishing = true
	}
	*b = copyWire
	s.mu.Unlock()
	c.pending = &checkpointDelivery{plan: plan, rows: rows, resumePlayer: resumePlayer, batch: batch, owner: owner}
	return c.flush(ctx, a, s)
}

func (c *checkpointSession) flush(ctx context.Context, a *activityInstance, s *Session) error {
	p := c.pending
	if p == nil {
		return nil
	}
	if !p.wireDone {
		if p.batch != nil {
			if err := s.sendFrozenStoryBatch(ctx, p.batch); err != nil {
				return err
			}
		}
		s.mu.Lock()
		if s.selectedCore != p.owner.core || s.resourceJoinGeneration != p.owner.generation || s.closed.Load() {
			s.mu.Unlock()
			return errStoryStreamPending
		}
		core := p.owner.core
		if core != nil {
			for _, action := range p.plan.Actions {
				if action.Kind == "membership" {
					core.mergeMembership(*action.Membership)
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
					if err := c.definition.Reset(core, c.state.scene); err != nil {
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
						core.retainMissionSensorState(record.Key, board)
					case 17:
						// Only the owned player supplement installs this timer.
						// Encounter timers keep their scene constructor's state.
						layout := c.definition.Admission
						if record.Key.Key == layout.Registry && record.Key.Index == layout.Timer {
							core.MissionAuthority[record.Key] = missionTimerState{inactiveActivityTimer()}
						}
					case 34:
						if p.wipe == checkpointWipeNone {
							core.MissionAuthority[record.Key] = idleHardWipeState(p.resumePlayer != nil)
						}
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
		p.wireDone = true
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
	if err := a.flushStorySnapshots(ctx, p.owner); err != nil {
		return err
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
	if p.wipe == checkpointWipeClear {
		if c.respawnEvent != nil {
			if err := a.game.Dispatch(ctx, *c.respawnEvent); err != nil {
				return err
			}
			if err := a.drain(ctx); err != nil {
				return err
			}
		}
		c.cancel()
		return nil
	}
	next := p.plan.Next
	c.state = &next
	c.pending = nil
	c.retireCompletedAuxiliaryExpiries(ctx, a)
	if p.wipe == checkpointWipeCountdown {
		c.countdownPublished = true
		if c.respawnEvent == nil {
			c.schedule(ctx, a, s, c.definition.Countdown, checkpointRetryInitial)
		}
	}
	return nil
}

// respawn cancels a still-pending wipe and clears its UI timer. Once a reload
// has begun, its client respawn belongs to that lifecycle: do not allow the
// ordinary same-epoch game resume to bypass the ready/new-epoch retry gate.
// Returns true when that ordinary respawn should be consumed by the checkpoint.
// Caller holds a.mu.
func (c *checkpointSession) respawn(ctx context.Context, a *activityInstance, s *Session, event game.Event) (bool, error) {
	// A terminal encounter failure survives individual resurrection. Keep the
	// armed unload/rejoin continuation; cancelling it would retain lethal
	// controllers and leave an encounter that no longer accepts progress.
	if a != nil && a.game != nil && a.game.Snapshot().State["checkpointRequired"] == true {
		return true, nil
	}
	if c.state == nil {
		return false, nil
	}
	if c.state.step > 0 && c.state.step < 7 || c.pending != nil && c.pending.wipe == checkpointWipeNone {
		// A frozen reload already owns this respawn, even before its waiter
		// sees a receipt. It must finish the fresh-admission lifecycle.
		return true, nil
	}
	if c.state.step == 7 {
		c.cancel()
		return false, nil
	}
	if c.respawnEvent == nil {
		c.respawnEvent = &event
	}
	if c.timer != nil {
		c.timer.Stop()
		c.timer = nil
	}
	if c.pending != nil {
		if err := c.flush(ctx, a, s); err != nil {
			return true, err
		}
		if c.state == nil {
			return true, nil
		}
	}
	return true, c.publishWipe(ctx, a, s, checkpointWipeClear)
}
