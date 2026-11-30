package bap

import "time"

const darkWithinGhostInteractionToken uint32 = 0x3ea60d3d

// The simulator reports Ghost incidents. In the native paired capture its
// Subject is the host, while 2805's Player is the guest who pressed Square.
// Keep the generic same-character contract intact; only this authored token
// admits a distinct, currently authenticated participant in the same room.
func (a *activityInstance) darkWithinGhostReportOwned(s *Session, incident StoryIncident, report GhostInteractionReport, owner uint64) bool {
	if report.ownedBy(owner) {
		return true
	}
	if owner == 0 || report.Event != IncidentGhostInteractionTarget || report.Player == nil ||
		report.Header.Subject.Kind != 1 || report.Header.Subject.Key != owner || a.group == nil {
		return false
	}
	interaction, err := DecodeInteractionIncident(incident)
	if err != nil || interaction.Target != darkWithinGhostInteractionToken {
		return false
	}
	reporter, valid := a.checkpointParticipant()
	if !valid || reporter.session != s || reporter.identity.CharacterKey != owner ||
		reporter.current.Index != 64 || !a.missionInteractionParticipantCurrent(reporter) || !a.darkWithinGhostSimulator(reporter) {
		return false
	}
	for _, view := range a.missionParticipants() {
		if view == a || view.group != a.group || view.game != a.game || view.selection != a.selection {
			continue
		}
		initiator, valid := view.checkpointParticipant()
		if valid && initiator.identity.CharacterKey == report.Player.CharacterKey &&
			initiator.current == reporter.current &&
			initiator.sceneEpoch == reporter.sceneEpoch && a.missionInteractionParticipantCurrent(initiator) {
			return true
		}
	}
	return false
}

// Only this private Lunar controller supplies the simulator side of the
// mixed-role Ghost incident. A different participant cannot simulate its F4.
func (a *activityInstance) darkWithinGhostSimulator(member missionCheckpointParticipant) bool {
	s := member.session
	sensorSnapshot := s.missionGroupSensorOwnershipSnapshot(member.core)
	s.mu.Lock()
	defer s.mu.Unlock()
	core := s.selectedCore
	if s.closed.Load() || core != member.core || s.resourceJoinGeneration != member.generation ||
		s.restorationWire().sensorEpoch != member.sensorEpoch || s.restorationWire().current == nil ||
		*s.restorationWire().current != member.current {
		return false
	}
	// Use the same retained sensor-owner check as committed native F4 input.
	// Its registry is private Lunar placement, not the global manager domain.
	scene, err := destinationPackageScene("dark-within", 64)
	if err != nil {
		return false
	}
	for _, definition := range scene.Sensors {
		key, err := definition.sensorKey()
		if err == nil && key == (StorySensorKey{0x41d61614, 4, 46}) {
			return s.ownsMissionGroupSensorFeedbackSnapshot(core, sensorSnapshot, 64, definition)
		}
	}
	return false
}

// The native F4 can be a one-shot while an earlier command write is pending.
// Persist it through the normal script/outbox instead of waiting for another
// native record. Only an already committed, unchanged admission may do this.
func (a *activityInstance) darkWithinCommittedGhostObjects(session *Session, update StorySenseUpdate) map[committedObjectSenseKey]time.Time {
	committed := a.legacyEarthCommittedObjects(session, update, 64)
	if len(committed) != 0 {
		return committed
	}
	member, valid := a.checkpointParticipant()
	if !valid || member.session != session || member.current.Index != 64 || a.group == nil ||
		!a.missionInteractionParticipantCurrent(member) || !a.darkWithinGhostSimulator(member) {
		return nil
	}
	session.mu.Lock()
	defer session.mu.Unlock()
	core, wire := session.selectedCore, session.restorationWire()
	if core != member.core || !core.MissionPublishing || session.resourceJoinGeneration != member.generation ||
		wire.sensorEpoch != member.sensorEpoch || wire.current == nil || *wire.current != member.current {
		return nil
	}
	return core.committedStrikeObjectSenses(update)
}
