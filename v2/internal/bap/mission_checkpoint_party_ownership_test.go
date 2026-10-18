package bap

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"
)

// Unlike the smaller direct-policy fixtures, this exercises the production
// writer -> room membership publisher -> canonical ownership reconciliation.
func liveAsymmetricCheckpointPair(t *testing.T, currentHash ...uint32) []darknessParticipantTrial {
	t.Helper()
	trials := darknessPairTrial(t, currentHash...)
	g := trials[0].activity.group
	for _, trial := range trials {
		trial.session.mu.Lock()
		trial.session.selectedCore.Publication.ctx = nil
		trial.session.selectedCore.Publication.cancel = nil
		trial.session.mu.Unlock()
	}
	g.mu.Lock()
	g.publishingMembership = false
	g.mu.Unlock()
	g.startMembershipPublisher(t.Context())
	waitCheckpointMembershipPublisher(t, g)
	for _, trial := range trials {
		// Actual Current and own newer Ready/Started publish the room's slot,
		// rather than relying on the smaller fixture's settled local wire.
		if len(currentHash) == 0 {
			enterObservedMissionScene(t, trial, 64, 2, true)
		} else {
			current := phaseSceneReferenceForTest(t, "dark-within", 64)
			current.Hash = currentHash[0]
			var writer SchemaBitWriter
			writer.WriteBit(true)
			writeWorldDelta(&writer, worldAuthority{Current: &worldReference{bubbleReference: current}})
			runTriggerAdmissionRequest(t, trial.session, NewSelectedAccountRequest(trial.session.currentServiceToken(), SAClientAuthoritativeDataUpdate, writer.Bytes(), 0))
			feedbackObservedMissionScene(t, trial, 2, true)
		}
		waitCheckpointMembershipPublisher(t, g)
		trial.reconcile(t)
	}
	assertCheckpointPairSimulator(t, trials)
	return trials
}

func waitCheckpointMembershipPublisher(t *testing.T, g *missionGroup) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		g.mu.Lock()
		done := !g.publishingMembership && len(g.pendingMembership) == 0
		g.mu.Unlock()
		if done {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("real membership publisher did not settle")
}

func assertCheckpointPairSimulator(t *testing.T, trials []darknessParticipantTrial) {
	t.Helper()
	enabled := 0
	for _, trial := range trials {
		trial.session.mu.Lock()
		wire, core := trial.session.restorationWire(), trial.session.selectedCore
		own := binary.BigEndian.Uint64(core.Join.Identity.HardwareID[:])
		if wire.sensorOwner != own {
			trial.session.mu.Unlock()
			t.Fatal("recipient borrowed another simulator identity")
		}
		if wire.sensorOwners[8].enabled {
			enabled++
			if wire.sensorOwners[8].owner != own {
				trial.session.mu.Unlock()
				t.Fatal("enabled map belongs to another native manager")
			}
		}
		trial.session.mu.Unlock()
	}
	if enabled != 1 {
		t.Fatal("private room requires one native simulator", enabled)
	}
}

func TestPartyCheckpointArmsAsymmetricActualRecipients(t *testing.T) {
	trials := armedAsymmetricCheckpointPair(t)
	for _, trial := range trials {
		if trial.activity.checkpoint.state == nil || !trial.activity.checkpoint.countdownPublished || trial.session.closed.Load() {
			t.Fatal("qualified non-simulator recipient did not receive its own countdown")
		}
	}
	assertCheckpointPairSimulator(t, trials)
}

func earnedAsymmetricCheckpointPair(t *testing.T) []darknessParticipantTrial {
	t.Helper()
	trials := liveAsymmetricCheckpointPair(t)
	host := trials[0]
	for _, trial := range trials {
		if !trial.activity.effectiveRespawnRestriction(trial.session) {
			t.Fatal("fixture lacks delivered native restriction")
		}
	}
	participantRestrictionEvent(t, host, "sensor.signal", map[string]any{"sensor": "ff4a0c1a:29:13"})
	participantRestrictionEvent(t, host, "interaction.evidence", map[string]any{"incident": 2934})
	participantRestrictionEvent(t, host, "interaction.evidence", map[string]any{"incident": 2805})
	participantRestrictionEvent(t, host, "interaction.evidence", map[string]any{"sensor": true})
	return trials
}

func armedAsymmetricCheckpointPair(t *testing.T) []darknessParticipantTrial {
	t.Helper()
	trials := earnedAsymmetricCheckpointPair(t)
	driveCapturedPairDeaths(t, trials)
	for _, trial := range trials {
		localTargetStopCountdown(t, trial)
	}
	return trials
}

func TestPartyCheckpointPreflightRetainsOneShotDeathUntilViewReady(t *testing.T) {
	trials := earnedAsymmetricCheckpointPair(t)
	guest := trials[1]
	guest.session.mu.Lock()
	owner := guest.session.restorationWire().sensorOwners[8]
	guest.session.restorationWire().sensorOwners[8].generation++
	guest.session.mu.Unlock()
	driveCapturedPairDeaths(t, trials)
	for _, trial := range trials {
		if trial.activity.checkpoint.state != nil || trial.wipe(t).Timer.Running || trial.session.closed.Load() {
			t.Fatal("incomplete cohort preflight started a partial countdown or lost the session")
		}
	}
	guest.session.mu.Lock()
	guest.session.restorationWire().sensorOwners[8] = owner
	guest.session.mu.Unlock()
	// Normal traffic resumes the retained lifecycle; no death incident repeats.
	request := NewSelectedAccountRequest(guest.session.currentServiceToken(), SAActivityClientRequestRefresh, []byte{0, 0, 0, 25, 0x7f, 0xff, 0xff, 0xff}, 0)
	if err := guest.session.handleGeneratedStory(t.Context(), request); err != nil {
		t.Fatal(err)
	}
	for _, trial := range trials {
		localTargetStopCountdown(t, trial)
		if !trial.activity.checkpoint.countdownPublished {
			t.Fatal("retained actual death could not finish whole-cohort arming")
		}
	}
}

// The paired capture ended before reset. This tests server continuation with
// each solo-captured C15 transition and an empty C20 for each view. Native
// production of C20 by a continuously nonSIM view remains a separate trial gate.
func TestPartyCheckpointProjectedAcquireUsesRecipientIdentity(t *testing.T) {
	for _, first := range []int{0, 1} {
		t.Run(fmt.Sprintf("first-slot%d", first), func(t *testing.T) {
			trials := armedAsymmetricCheckpointPair(t)
			for _, trial := range trials {
				trial.activity.mu.Lock()
				err := trial.activity.checkpoint.beginNow(t.Context(), trial.activity, trial.session)
				trial.activity.mu.Unlock()
				if err != nil {
					t.Fatal(err)
				}
			}
			waitCheckpointMembershipPublisher(t, trials[0].activity.group)
			raw, err := os.ReadFile("testdata/dark-within-native-reset.json")
			if err != nil {
				t.Fatal(err)
			}
			var fixture struct{ Packets []sparseCheckpointPacket }
			if err := json.Unmarshal(raw, &fixture); err != nil {
				t.Fatal(err)
			}
			type continuation struct {
				trial  darknessParticipantTrial
				packet sparseCheckpointPacket
			}
			var trailing []continuation
			for _, index := range []int{first, 1 - first} {
				trial := trials[index]
				for _, packet := range fixture.Packets {
					if packet.Frame >= 1262 {
						// A client cannot complete Reset phase0 until its Load3
						// response, which waits for both independently fresh views.
						trailing = append(trailing, continuation{trial, packet})
						continue
					}
					if packet.Kind == 0x19 {
						continue
					} // Conditional entity abandonment is absent for the empty allocation.
					request := pairedResetRequest(t, trial, packet)
					trial.conn.mu.Lock()
					before := len(trial.conn.responses)
					trial.conn.mu.Unlock()
					trial.activity.group.mu.Lock()
					canonical := trial.activity.group.rooms["primary"].sensorOwnership[8]
					trial.activity.group.mu.Unlock()
					if err := trial.session.handleGeneratedStory(t.Context(), request); err != nil {
						t.Fatalf("slot%d reset frame%d: %v", index, packet.Frame, err)
					}
					waitCheckpointMembershipPublisher(t, trial.activity.group)
					assertCheckpointWrittenOwnership(t, trial, before)
					if packet.Frame == 1231 {
						assertCheckpointAcquireProjection(t, trial, before, canonical)
					}
				}
			}
			for _, next := range trailing {
				if err := next.trial.session.handleGeneratedStory(t.Context(), pairedResetRequest(t, next.trial, next.packet)); err != nil {
					t.Fatalf("post-barrier reset frame%d: %v", next.packet.Frame, err)
				}
			}
			if trials[0].activity.game.Snapshot().State["interrupted"] != false {
				t.Fatal("per-view acquisition and native ready did not release the shared barrier")
			}
			if got := len(fallbackLifecycleTrial(t, trials[0]).events(t, "strike.checkpoint.retry")); got != 1 {
				t.Fatal("pair did not retry exactly once", got)
			}
			assertCheckpointPairSimulator(t, trials)
		})
	}
}

func acquiredAsymmetricCheckpointView(t *testing.T, failedWrite bool) ([]darknessParticipantTrial, darknessParticipantTrial) {
	t.Helper()
	trials := armedAsymmetricCheckpointPair(t)
	for _, trial := range trials {
		trial.activity.mu.Lock()
		err := trial.activity.checkpoint.beginNow(t.Context(), trial.activity, trial.session)
		trial.activity.mu.Unlock()
		if err != nil {
			t.Fatal(err)
		}
	}
	raw, err := os.ReadFile("testdata/dark-within-native-reset.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct{ Packets []sparseCheckpointPacket }
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	guest := trials[1]
	for _, packet := range fixture.Packets {
		if packet.Kind == 0x19 {
			continue
		}
		if packet.Frame == 1231 && failedWrite {
			guest.conn.mu.Lock()
			guest.conn.fail = true
			guest.conn.mu.Unlock()
		}
		err := guest.session.handleGeneratedStory(t.Context(), pairedResetRequest(t, guest, packet))
		if packet.Frame == 1231 && failedWrite {
			if err == nil {
				t.Fatal("failed acquire write reported success")
			}
			break
		}
		if err != nil {
			t.Fatalf("acquisition frame%d: %v", packet.Frame, err)
		}
		waitCheckpointMembershipPublisher(t, guest.activity.group)
		if packet.Frame == 1231 {
			break
		}
	}
	return trials, guest
}

func TestPartyCheckpointViewAcquisitionRequiresExactWrittenReceipt(t *testing.T) {
	trials, guest := acquiredAsymmetricCheckpointView(t, true)
	a := guest.activity
	a.mu.Lock()
	defer a.mu.Unlock()
	c := &a.checkpoint
	if c.primarySceneAcquired(guest.session) || c.acquired != nil || c.pending == nil {
		t.Fatal("unwritten view acquire supplied completion proof")
	}
	guest.conn.mu.Lock()
	guest.conn.fail = false
	before := len(guest.conn.responses)
	guest.conn.mu.Unlock()
	a.group.mu.Lock()
	canonical := a.group.rooms["primary"].sensorOwnership[8]
	a.group.mu.Unlock()
	if err := c.flush(t.Context(), a, guest.session); err != nil {
		t.Fatal(err)
	}
	if !c.primarySceneAcquired(guest.session) {
		t.Fatal("whole-written nonSIM view did not acquire")
	}
	assertCheckpointAcquireProjection(t, guest, before, canonical)
	if guest.session.restorationWire().sensorOwners[8].enabled {
		t.Fatal("view acquire manufactured guest simulation")
	}
	marker := *c.acquired
	for _, mutate := range []struct {
		name  string
		apply func() func()
	}{
		{"missing-receipt", func() func() { c.acquired = nil; return func() { copy := marker; c.acquired = &copy } }},
		{"serial", func() func() { c.acquired.serial++; return func() { *c.acquired = marker } }},
		{"generation", func() func() { c.acquired.generation++; return func() { *c.acquired = marker } }},
		{"core", func() func() {
			c.acquired.core = trials[0].session.selectedCore
			return func() { *c.acquired = marker }
		}},
		{"epoch", func() func() { c.acquired.epoch++; return func() { *c.acquired = marker } }},
		{"departed-simulator", func() func() { trials[0].activity.retired = true; return func() { trials[0].activity.retired = false } }},
		{"foreign-canonical", func() func() {
			g := a.group
			guest.session.mu.Lock()
			old := guest.session.restorationWire().sensorOwners[8]
			next := old
			next.owner++
			guest.session.restorationWire().sensorOwners[8] = next
			guest.session.mu.Unlock()
			g.mu.Lock()
			previous := g.rooms["primary"].sensorOwnership[8]
			next.enabled = true
			g.rooms["primary"].sensorOwnership[8] = next
			g.mu.Unlock()
			return func() {
				guest.session.mu.Lock()
				guest.session.restorationWire().sensorOwners[8] = old
				guest.session.mu.Unlock()
				g.mu.Lock()
				g.rooms["primary"].sensorOwnership[8] = previous
				g.mu.Unlock()
			}
		}},
	} {
		restore := mutate.apply()
		if c.primarySceneAcquired(guest.session) {
			t.Fatal("stale/foreign acquire accepted", mutate.name)
		}
		restore()
	}
	if !c.primarySceneAcquired(guest.session) {
		t.Fatal("negative validation consumed the valid receipt")
	}
}

func assertCheckpointAcquireProjection(t *testing.T, trial darknessParticipantTrial, after int, canonical bubbleSensorOwner) {
	t.Helper()
	trial.conn.mu.Lock()
	var bodies [][]byte
	acquiring := false
	for _, row := range trial.conn.responses[after:] {
		if row.RowKind == 0x01 || row.RowKind == 0x02 {
			acquiring = true
		}
		if acquiring && row.RowKind == SASensorAuthUpdate {
			bodies = append(bodies, bytes.Clone(row.Body))
			break
		}
	}
	trial.conn.mu.Unlock()
	found := false
	for _, body := range bodies {
		r := newBubbleReader(body)
		header := readSensorHeader(r)
		if r.err != nil {
			t.Fatal(r.err)
		}
		if header.Ownership == nil {
			continue
		}
		owner := header.Ownership.State.Slots[8]
		if owner.Peer == nil || owner.Generation == nil || *owner.Peer != canonical.owner || *owner.Generation != canonical.generation {
			t.Fatal("written view acquire lost canonical owner/generation")
		}
		found = true
	}
	if !found {
		t.Fatal("acquire did not publish an ownership projection")
	}
	assertCheckpointWrittenOwnership(t, trial, after)
}

func pairedResetRequest(t *testing.T, trial darknessParticipantTrial, packet sparseCheckpointPacket) SelectedAccountRequest {
	t.Helper()
	body := packet.body(t)
	trial.session.mu.Lock()
	current := trial.activity.checkpoint.state.current.bubbleReference
	key := trial.session.selectedCore.primaryPlayerSensorKey()
	epoch := trial.activity.checkpoint.state.epoch
	trial.session.mu.Unlock()
	switch packet.Kind {
	case SAClientAuthoritativeDataUpdate:
		authority, ok := decodeWorldAuthority(body)
		if !ok {
			t.Fatal("invalid independent native reset body")
		}
		for _, reference := range []*worldReference{authority.Current, authority.Requested} {
			if reference != nil && reference.Index == current.Index {
				reference.Hash = current.Hash
			}
		}
		if len(authority.SliceTransitionState) != 0 {
			transition, err := ParseWorldSliceTransitionState(authority.SliceTransitionState)
			if err != nil {
				t.Fatal(err)
			}
			if transition.Reference.Index == current.Index {
				transition.Reference.Hash = current.Hash
			}
			authority.SliceTransitionState = transition.Marshal()
		}
		var writer SchemaBitWriter
		writer.WriteBit(true)
		writeWorldDelta(&writer, authority)
		body = writer.Bytes()
	case 0x20:
		// Empty masks are independently present in the actual paired trace.
		body = make([]byte, 1+entityMaskBytes)
		body[0] = byte(current.Index >> 3)
	case SAKind06:
		join := NewSelectedAccountRequest(trial.session.currentServiceToken(), SAJoinRequest, nil, 0)
		request := startupPlayerSensorRequest(t, join, key, current.Index>>3, 1, true, true)
		request.Body[0] = request.Body[0]&0x80 | epoch>>1
		request.Body[1] = request.Body[1]&0x7f | (epoch&1)<<7
		return request
	}
	return NewSelectedAccountRequest(trial.session.currentServiceToken(), packet.Kind, body, 0)
}

func assertCheckpointWrittenOwnership(t *testing.T, trial darknessParticipantTrial, after int) {
	t.Helper()
	trial.session.mu.Lock()
	own := binary.BigEndian.Uint64(trial.session.selectedCore.Join.Identity.HardwareID[:])
	if trial.session.restorationWire().sensorOwner != own {
		t.Fatal("checkpoint replaced the recipient identity")
	}
	trial.session.mu.Unlock()
	trial.conn.mu.Lock()
	var bodies [][]byte
	for _, row := range trial.conn.responses[after:] {
		if row.RowKind == SASensorAuthUpdate {
			bodies = append(bodies, bytes.Clone(row.Body))
		}
	}
	trial.conn.mu.Unlock()
	for _, body := range bodies {
		reader := newBubbleReader(body)
		header := readSensorHeader(reader)
		if reader.err != nil {
			t.Fatal(reader.err)
		}
		if header.Ownership != nil && header.Ownership.Changed[8] {
			owner := header.Ownership.State.Slots[8]
			if owner.Peer == nil || *owner.Peer != own {
				t.Fatal("written acquire enabled a foreign simulator")
			}
		}
	}
}

func driveCapturedPairDeaths(t *testing.T, trials []darknessParticipantTrial) {
	driveCapturedPairDeathSlot(t, trials, -1)
}

func driveCapturedPairDeathSlot(t *testing.T, trials []darknessParticipantTrial, onlySlot int) {
	t.Helper()
	if err := capturedPairDeathError(t, trials, onlySlot); err != nil {
		t.Fatal(err)
	}
}

func capturedPairDeathError(t *testing.T, trials []darknessParticipantTrial, onlySlot int, before ...func(int, int)) error {
	t.Helper()
	raw, err := os.ReadFile("testdata/dark-within-pair12-deaths.json")
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != "a46230bda5ed42dc0a8f378726550e495d2f413b222069affee7dbaa873e2e50" {
		t.Fatal(err)
	}
	var fixture struct {
		Packets []struct {
			sparseCheckpointPacket
			LogicalSlot int `json:"logical_slot"`
		}
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Packets) != 5 {
		t.Fatal("missing captured paired lifecycle")
	}
	for _, packet := range fixture.Packets {
		if onlySlot >= 0 && packet.LogicalSlot != onlySlot {
			continue
		}
		trial := trials[packet.LogicalSlot]
		for _, hook := range before {
			hook(packet.Frame, packet.LogicalSlot)
		}
		body := packet.body(t)
		if packet.Kind == SAIncident {
			body = rebindCapturedPairDeath(t, trial.session, body)
		}
		if err := trial.session.handleGeneratedStory(t.Context(), NewSelectedAccountRequest(trial.session.serviceToken, packet.Kind, body, 0)); err != nil {
			return fmt.Errorf("actual pair frame%d slot%d: %w", packet.Frame, packet.LogicalSlot, err)
		}
	}
	return nil
}

func TestPartyCheckpointStaleCountdownRepreparesPromotedSource(t *testing.T) {
	staleCheckpointCountdownContinuation(t, false)
}

func TestPartyCheckpointStaleCountdownReviveCancelsWithoutReconstruction(t *testing.T) {
	staleCheckpointCountdownContinuation(t, true)
}

func staleCheckpointCountdownContinuation(t *testing.T, revive bool) {
	t.Helper()
	trials := earnedAsymmetricCheckpointPair(t)
	host, guest := trials[0], trials[1]
	countdownConn := &lifecycleCountdownFailureConn{missionMembershipCaptureConn: guest.conn, failCountdown: true}
	guest.session.mu.Lock()
	guest.session.conn = countdownConn
	guest.session.mu.Unlock()
	if err := capturedPairDeathError(t, trials, -1); err == nil {
		t.Fatal("failed countdown write reported success")
	}
	for _, trial := range trials {
		localTargetStopCountdown(t, trial)
	}
	a := guest.activity
	a.mu.Lock()
	old := a.checkpoint.pending
	if old == nil || old.wipe != checkpointWipeCountdown || old.batch.receipt.written.Load() {
		a.mu.Unlock()
		t.Fatal("failed countdown did not remain frozen")
	}
	a.mu.Unlock()
	guest.conn.mu.Lock()
	countdownConn.failCountdown = false
	guest.conn.mu.Unlock()
	// Actual authenticated launch departure drives the ordinary membership
	// publisher/revoke/grant path; no owner or checkpoint proof is injected.
	if err := host.session.associatedMain().selectMissionInstance(t.Context(), false, 0, DirectorSelection{}); err != nil {
		t.Fatal(err)
	}
	waitCheckpointMembershipPublisher(t, a.group)
	if err := guest.session.validateMissionPublication(old.batch.receipt); err == nil {
		t.Fatal("old simulator countdown scope survived promotion")
	}
	if revive {
		before := a.game.Snapshot().State
		lifecycle := fallbackLifecycleTrial(t, guest)
		if err := guest.session.handleGeneratedStory(t.Context(), lifecycle.respawnRequest(t, guest.session)); err != nil {
			t.Fatal(err)
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		after := a.game.Snapshot().State
		if !old.batch.receipt.retired.Load() || old.batch.receipt.written.Load() || a.checkpoint.state != nil ||
			a.group.checkpointAttempt != nil || after["interrupted"] != false || after["sceneEpoch"] != before["sceneEpoch"] ||
			after["phase"] != before["phase"] || len(lifecycle.events(t, "strike.checkpoint.retry")) != 0 ||
			len(lifecycle.events(t, "player.respawned")) != 1 {
			t.Fatal("accepted revive could not retire stale countdown without reconstruction")
		}
		return
	}
	refresh := NewSelectedAccountRequest(guest.session.currentServiceToken(), SAActivityClientRequestRefresh, []byte{0, 0, 0, 25, 0x7f, 0xff, 0xff, 0xff}, 0)
	if err := guest.session.handleGeneratedStory(t.Context(), refresh); err != nil {
		t.Fatal(err)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if timer := a.checkpoint.timer; timer != nil {
		timer.Stop()
		a.checkpoint.timer = nil
	}
	if !old.batch.receipt.retired.Load() || old.batch.receipt.written.Load() || !a.checkpoint.countdownPublished ||
		a.checkpoint.sourceOwner != a.checkpoint.recipientOwner || guest.session.closed.Load() {
		t.Fatal("stale queued countdown did not retire and reprepare against the promoted owner")
	}
}

func TestPartyCheckpointLaterSoloViewAcquisitionKeepsOwnCanonicalSource(t *testing.T) {
	trials := earnedAsymmetricCheckpointPair(t)
	host := trials[0]
	departRestrictionPeer(t, host, trials[1])
	waitCheckpointMembershipPublisher(t, host.activity.group)
	driveCapturedPairDeathSlot(t, trials, 0)
	localTargetStopCountdown(t, host)
	host.activity.mu.Lock()
	c := &host.activity.checkpoint
	if c.state == nil || c.party != nil || c.ownership == nil || c.ownership.room == nil {
		host.activity.mu.Unlock()
		t.Fatal("later solo did not retain its real grouped canonical source")
	}
	err := c.beginNow(t.Context(), host.activity, host.session)
	host.activity.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile("testdata/dark-within-native-reset.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct{ Packets []sparseCheckpointPacket }
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	for _, packet := range fixture.Packets {
		if packet.Kind == 0x19 {
			continue
		}
		if err := host.session.handleGeneratedStory(t.Context(), pairedResetRequest(t, host, packet)); err != nil {
			t.Fatal(err)
		}
		waitCheckpointMembershipPublisher(t, host.activity.group)
		if packet.Frame == 1231 {
			break
		}
	}
	host.activity.mu.Lock()
	defer host.activity.mu.Unlock()
	if !c.primarySceneAcquired(host.session) {
		t.Fatal("own whole-written solo acquire was blocked by retired peer metadata")
	}
	old := c.sourceOwner
	c.sourceOwner++
	if c.primarySceneAcquired(host.session) {
		t.Fatal("later solo borrowed another canonical identity")
	}
	c.sourceOwner = old
}

func rebindCapturedPairDeath(t *testing.T, session *Session, body []byte) []byte {
	t.Helper()
	incident, err := DecodeStoryIncident(body)
	if err != nil {
		t.Fatal(err)
	}
	report, err := DecodeCombatIncident(incident)
	if err != nil || !report.Victim.ownedBy(report.Context.Header.Subject) {
		t.Fatal("captured incident is not an owned death", err)
	}
	reader := newBubbleReader(incident.Payload)
	readCombatContext(reader)
	readCombatActor(reader)
	reader.u(3)
	if reader.bit() {
		reader.u(32)
	}
	reader.u(3)
	reader.u(2)
	reader.u(6)
	reader.u(2)
	for range 2 {
		if reader.bit() {
			reader.u(32)
		}
	}
	if !reader.bit() {
		t.Fatal("captured victim character absent")
	}
	offset := reader.Position
	if reader.u(64) != report.Context.Header.Subject.Key || reader.err != nil {
		t.Fatal("typed victim/header span mismatch", reader.err)
	}
	session.mu.Lock()
	character := session.selectedCore.Join.Identity.CharacterKey
	session.mu.Unlock()
	writeMSBUintBits(incident.Payload, 35, 64, character)
	writeMSBUintBits(incident.Payload, offset, 64, character)
	rebound, err := DecodeCombatIncident(incident)
	if err != nil || !rebound.Victim.ownedBy(rebound.Context.Header.Subject) {
		t.Fatal("typed identity rebind failed", err)
	}
	body, err = incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return body
}
