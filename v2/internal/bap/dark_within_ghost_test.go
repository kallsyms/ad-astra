package bap

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"testing"
)

type darkWithinPairedGhostFixture struct {
	SourceSHA string `json:"source_sha256"`
	Reporter  string `json:"reporter_character"`
	Initiator string `json:"initiator_character"`
	Rows      []struct {
		Frame int                 `json:"frame_order"`
		Kind  SelectedAccountKind `json:"selected_account_kind"`
		Body  string              `json:"body_hex"`
	} `json:"rows"`
}

func darkWithinPairedGhostBodies(t *testing.T) darkWithinPairedGhostFixture {
	t.Helper()
	data, err := os.ReadFile("testdata/dark-within-paired-ghost.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture darkWithinPairedGhostFixture
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.SourceSHA != "6eed3febdae074e7b0d938741f73691d0261b6f16ccd9958bf987da5e7a29808" || len(fixture.Rows) != 3 {
		t.Fatal("missing independently captured mixed simulator/initiator sequence")
	}
	return fixture
}

func darkWithinGhostInteractionBody(t *testing.T, report InteractionIncident) []byte {
	t.Helper()
	var writer SchemaBitWriter
	if err := report.Header.write(&writer); err != nil {
		t.Fatal(err)
	}
	if err := report.Player.write(&writer); err != nil {
		t.Fatal(err)
	}
	writer.WriteUint(uint64(report.Target), 32)
	for _, coordinate := range report.Position {
		writer.WriteUint(uint64(math.Float32bits(coordinate)), 32)
	}
	writer.WriteUint(uint64(report.Unknown60), 32)
	body, err := (StoryIncident{Events: []uint16{2805}, Payload: writer.Bytes()}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func TestDarkWithinCapturedGhostSeparatesSimulatorAndInitiator(t *testing.T) {
	t.Parallel()
	fixture := darkWithinPairedGhostBodies(t)
	reporter, _ := parseHexUint64(fixture.Reporter)
	initiator, _ := parseHexUint64(fixture.Initiator)
	for _, row := range fixture.Rows[:2] {
		body, err := hex.DecodeString(row.Body)
		if err != nil {
			t.Fatal(err)
		}
		incident, err := DecodeStoryIncident(body)
		if err != nil {
			t.Fatal(err)
		}
		report, err := DecodeGhostInteractionReport(incident)
		if err != nil || report.Header.Subject.Key != reporter {
			t.Fatal(row.Frame, report, err)
		}
		if row.Frame == 5408 && (!report.ownedBy(reporter) || report.Player != nil) {
			t.Fatal("short event lost host simulator ownership")
		}
		if row.Frame == 5409 {
			interaction, err := DecodeInteractionIncident(incident)
			if err != nil || interaction.Player.CharacterKey != initiator || interaction.Target != 0x3ea60d3d || report.ownedBy(reporter) {
				t.Fatal("native mixed-role incident or strict generic ownership changed", interaction, err)
			}
		}
	}
	body, _ := hex.DecodeString(fixture.Rows[2].Body)
	update, err := DecodeStorySense(body)
	if err != nil || len(update.Records) != 1 {
		t.Fatal(update, err)
	}
	record := update.Records[0]
	if record.Sensor != (StorySensorKey{0x41d61614, 4, 46}) || record.Sequence != 2 || record.State != 1 || !record.Enabled || len(record.Values) != 2 || !record.Values[0].Bool {
		t.Fatal("native F4 interaction evidence changed", record)
	}
}

type darkWithinGhostTrial struct {
	host, guest darknessParticipantTrial
	short       []byte
	interaction InteractionIncident
	sense       []byte
}

func newDarkWithinGhostTrial(t *testing.T, blockedObjective ...bool) darkWithinGhostTrial {
	t.Helper()
	pair := darknessPairTrial(t)
	trial := darkWithinGhostTrial{host: pair[0], guest: pair[1]}
	host := trial.host.session
	host.mu.Lock()
	hostCore := host.selectedCore
	hardware := binary.BigEndian.Uint64(hostCore.Join.Identity.HardwareID[:])
	host.restorationWire().sensorOwner = hardware
	host.restorationWire().sensorOwners[8] = bubbleSensorOwner{owner: hardware, enabled: true, generation: 1}
	host.mu.Unlock()
	group := trial.host.activity.group
	group.mu.Lock()
	group.rooms["primary"].sensorOwnership[8] = bubbleSensorOwner{owner: hardware, enabled: true, generation: 1}
	group.mu.Unlock()
	fixture := darkWithinPairedGhostBodies(t)
	// Rebind only the two authenticated unit-fixture identities. The captured
	// target, serial, native opaque player fields, position and F4 stay intact.
	shortBody, _ := hex.DecodeString(fixture.Rows[0].Body)
	shortIncident, err := DecodeStoryIncident(shortBody)
	if err != nil {
		t.Fatal(err)
	}
	short, err := DecodeGhostInteractionReport(shortIncident)
	if err != nil {
		t.Fatal(err)
	}
	trial.short = ghostShortReportBody(t, short.Header.Serial, hostCore.Join.Identity.CharacterKey)
	interactionBody, _ := hex.DecodeString(fixture.Rows[1].Body)
	incident, err := DecodeStoryIncident(interactionBody)
	if err != nil {
		t.Fatal(err)
	}
	trial.interaction, err = DecodeInteractionIncident(incident)
	if err != nil {
		t.Fatal(err)
	}
	trial.interaction.Header.Subject.Key = hostCore.Join.Identity.CharacterKey
	trial.interaction.Player.CharacterKey = trial.guest.session.selectedCore.Join.Identity.CharacterKey
	trial.sense, _ = hex.DecodeString(fixture.Rows[2].Body)
	arrival := triggerIncidentBody(t, hostCore.Join.Identity.CharacterKey, StorySensorKey{0xff4a0c1a, 29, 13})
	if len(blockedObjective) != 0 && blockedObjective[0] {
		trial.host.conn.mu.Lock()
		trial.host.conn.fail = true
		trial.host.conn.mu.Unlock()
		request := NewSelectedAccountRequest(host.serviceToken, SAIncident, arrival, 0)
		if err := host.handleGeneratedStory(t.Context(), request); err == nil {
			t.Fatal("failed original objective publication unexpectedly succeeded")
		}
		if !hostCore.MissionPublishing || len(trial.host.activity.game.Snapshot().Pending) == 0 {
			t.Fatal("fixture did not retain actual frozen objective/outbox")
		}
		trial.host.conn.mu.Lock()
		trial.host.conn.fail = false
		trial.host.conn.mu.Unlock()
		trial.guest.conn.mu.Lock()
		trial.guest.conn.fail = true
		trial.guest.conn.mu.Unlock()
	} else {
		trial.input(t, SAIncident, arrival)
	}
	if phase := trial.host.activity.game.Snapshot().State["phase"]; phase != "deploy_ghost" {
		t.Fatal(phase)
	}
	return trial
}

func (trial darkWithinGhostTrial) input(t *testing.T, kind SelectedAccountKind, body []byte) {
	t.Helper()
	a, s := trial.host.activity, trial.host.session
	request := NewSelectedAccountRequest(s.serviceToken, kind, body, 0)
	if kind == SAKind06 {
		if _, err := s.destinationCoreSensorFeedback(request); err != nil {
			t.Fatal("actual captured F4 admission", err)
		}
	}
	if err := a.darkWithinObjectiveInput(t.Context(), s, request); err != nil {
		t.Fatal(err)
	}
}

func TestDarkWithinActualAdapterAcceptsPairedGhostOnce(t *testing.T) {
	t.Parallel()
	for _, differentEpoch := range []bool{false, true} {
		t.Run(fmt.Sprintf("independent-epochs-%t", differentEpoch), func(t *testing.T) {
			trial := newDarkWithinGhostTrial(t)
			if differentEpoch {
				// Load/reset counters are local to each client. This admitted guest
				// has its own new, freshly ready life; reporter and captured F4 stay0.
				trial.guest.session.restorationWire().sensorEpoch = 1
				trial.guest.session.selectedCore.Load.Epoch = 1
				trial.guest.session.selectedCore.respawnRestrictionFloor = 1
				trial.guest.player(t, 2, 1, true)
			}
			trial.input(t, SAIncident, trial.short)
			trial.input(t, SAIncident, darkWithinGhostInteractionBody(t, trial.interaction))
			if phase := trial.host.activity.game.Snapshot().State["phase"]; phase != "deploy_ghost" {
				t.Fatal("incidents bypassed committed object evidence", phase)
			}
			trial.input(t, SAKind06, trial.sense)
			snapshot := trial.host.activity.game.Snapshot()
			if snapshot.State["phase"] != "enter_hive" || len(snapshot.Pending) != 0 {
				t.Fatal("actual pair sequence failed to project door progression", snapshot)
			}
			for _, member := range []darknessParticipantTrial{trial.host, trial.guest} {
				authority, ok := member.session.selectedCore.MissionAuthority[StorySensorKey{0x41d61614, 4, 46}].(ObjectInitialState)
				if !ok || len(authority.Arguments) != 2 || authority.Arguments[1].Fields == nil || authority.Arguments[1].Fields.Channel2Revision != 2 || authority.Arguments[1].Fields.Channel2Target != 1 {
					t.Fatal("shared door effect missing from admitted participant", member.session.id, authority)
				}
			}
			trial.input(t, SAIncident, trial.short)
			trial.input(t, SAIncident, darkWithinGhostInteractionBody(t, trial.interaction))
			trial.input(t, SAKind06, trial.sense)
			if after := trial.host.activity.game.Snapshot(); after.Revision != snapshot.Revision {
				t.Fatal("duplicate interaction replayed one-shot door", snapshot.Revision, after.Revision)
			}
		})
	}
}

func TestDarkWithinPairedGhostRequiresCurrentAdmittedInitiator(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		mutate func(*darkWithinGhostTrial)
	}{
		{"foreign initiator", func(trial *darkWithinGhostTrial) { trial.interaction.Player.CharacterKey++ }},
		{"foreign reporter", func(trial *darkWithinGhostTrial) { trial.interaction.Header.Subject.Key++ }},
		{"wrong authored target", func(trial *darkWithinGhostTrial) { trial.interaction.Target++ }},
		{"departed guest", func(trial *darkWithinGhostTrial) { trial.host.activity.group.admitted[trial.guest.activity] = false }},
		{"retired guest", func(trial *darkWithinGhostTrial) { trial.guest.activity.retired = true }},
		{"closed guest transport", func(trial *darkWithinGhostTrial) { trial.guest.session.closed.Store(true) }},
		{"replacement core", func(trial *darkWithinGhostTrial) {
			copy := *trial.guest.session.selectedCore
			trial.guest.session.selectedCore = &copy
		}},
		{"other native Current", func(trial *darkWithinGhostTrial) { trial.guest.session.restorationWire().current.Index = 48 }},
		{"old native reset epoch", func(trial *darkWithinGhostTrial) { trial.guest.session.restorationWire().sensorEpoch++ }},
		{"old constructor readiness", func(trial *darkWithinGhostTrial) {
			core := trial.guest.session.selectedCore
			core.respawnRestrictionFloor = core.Senses[core.primaryPlayerSensorKey()].Sequence
			core.respawnRestrictionReady = nil // A real new constructor clears the old latch.
		}},
		{"wrong native player ordinal", func(trial *darkWithinGhostTrial) {
			core := trial.guest.session.selectedCore
			key := core.primaryPlayerSensorKey()
			record := core.Senses[key]
			state := *record.PlayerState
			state.Core.ContentOrdinal = 6
			record.PlayerState = &state
			core.Senses[key] = record
		}},
		{"guest pending load", func(trial *darkWithinGhostTrial) { trial.guest.session.selectedCore.Load.GoalPhase = 1 }},
		{"guest dead", func(trial *darkWithinGhostTrial) {
			core := trial.guest.session.selectedCore
			key := core.primaryPlayerSensorKey()
			record := core.Senses[key]
			state := *record.PlayerState
			state.Core.Unknown0A = true
			record.PlayerState = &state
			core.Senses[key] = record
		}},
		{"foreign room identity", func(trial *darkWithinGhostTrial) {
			group := trial.host.activity.group
			group.rooms["primary"].state.Slots[1].Identity[0] ^= 1
		}},
		{"reserved without active admission", func(trial *darkWithinGhostTrial) {
			group := trial.host.activity.group
			*group.rooms["primary"].state.Counters[0] &^= 2
		}},
		{"reporter lost simulation", func(trial *darkWithinGhostTrial) {
			group := trial.host.activity.group
			group.rooms["primary"].sensorOwnership[8].owner++
		}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			trial := newDarkWithinGhostTrial(t)
			trial.input(t, SAIncident, trial.short)
			// Commit the unchanged source F4 before testing only incident admission.
			trial.input(t, SAKind06, trial.sense)
			test.mutate(&trial)
			trial.input(t, SAIncident, darkWithinGhostInteractionBody(t, trial.interaction))
			ghost := darkWithinGhostState(t, trial.host.activity)
			if ghost["2805"] == true || trial.host.activity.game.Snapshot().State["phase"] != "deploy_ghost" {
				t.Fatal(fmt.Sprintf("%s accepted unqualified initiator", test.name), ghost)
			}
		})
	}
}

// Exercise the full selected-account handler. Each native proof is received
// exactly once while an older real objective has a frozen failed publication.
// A normal empty C06 clears the short-lived fresh-object cache, then a normal
// keepalive recovers delivery; neither Ghost incident nor F4 is retransmitted.
func TestDarkWithinOneShotGhostSurvivesFailedPublication(t *testing.T) {
	t.Parallel()
	for _, failHost := range []bool{false, true} {
		for _, senseFirst := range []bool{false, true} {
			t.Run(fmt.Sprintf("host-fails-%t/sense-first-%t", failHost, senseFirst), func(t *testing.T) {
				trial := newDarkWithinGhostTrial(t, true)
				if failHost {
					trial.host.conn.mu.Lock()
					trial.host.conn.fail = true
					trial.host.conn.mu.Unlock()
					trial.guest.conn.mu.Lock()
					trial.guest.conn.fail = false
					trial.guest.conn.mu.Unlock()
				}
				send := func(kind SelectedAccountKind, body []byte) error {
					return trial.host.session.handleGeneratedStory(t.Context(), NewSelectedAccountRequest(trial.host.session.serviceToken, kind, body, 0))
				}
				_ = send(SAIncident, trial.short)
				target := darkWithinGhostInteractionBody(t, trial.interaction)
				if senseFirst {
					_ = send(SAKind06, trial.sense)
					_ = send(SAIncident, target)
				} else {
					_ = send(SAIncident, target)
					_ = send(SAKind06, trial.sense)
				}
				ghost := darkWithinGhostState(t, trial.host.activity)
				if ghost["2805"] != true || ghost["sensed"] != true || trial.host.activity.game.Snapshot().State["phase"] != "enter_hive" {
					t.Fatal("one-shot proof lost while earlier publication remained pending", ghost)
				}
				var empty SchemaBitWriter
				empty.WriteUint(0, 10)
				empty.WriteBit(false)
				_ = send(SAKind06, empty.Bytes())
				trial.host.session.mu.Lock()
				fresh := len(trial.host.session.selectedCore.freshObjectSenses)
				trial.host.session.mu.Unlock()
				if fresh != 0 {
					t.Fatal("normal continuation did not retire per-packet fresh F4 proof")
				}
				trial.host.conn.mu.Lock()
				trial.host.conn.fail = false
				trial.host.conn.mu.Unlock()
				trial.guest.conn.mu.Lock()
				trial.guest.conn.fail = false
				trial.guest.conn.mu.Unlock()
				if err := send(SAActivityClientKeepaliveRequest, nil); err != nil {
					t.Fatal("ordinary continuation failed", err)
				}
				snapshot := trial.host.activity.game.Snapshot()
				if snapshot.State["phase"] != "enter_hive" || len(snapshot.Pending) != 0 {
					t.Fatal("single native sequence stranded frozen door outbox", snapshot)
				}
				for _, member := range []darknessParticipantTrial{trial.host, trial.guest} {
					object, ok := member.session.selectedCore.MissionAuthority[StorySensorKey{0x41d61614, 4, 46}].(ObjectInitialState)
					if !ok || len(object.Arguments) != 2 || object.Arguments[1].Fields == nil || object.Arguments[1].Fields.Channel2Target != 1 {
						t.Fatal("continued door effect was not delivered", member.session.id, object)
					}
				}
			})
		}
	}
}

func TestDarkWithinBusyGhostCannotBorrowChangedLife(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		mutate func(*darkWithinGhostTrial)
	}{
		{"guest reset before proof", func(trial *darkWithinGhostTrial) { trial.guest.session.restorationWire().sensorEpoch++ }},
		{"guest changed Current before proof", func(trial *darkWithinGhostTrial) { trial.guest.session.restorationWire().current.Index = 48 }},
		{"guest replaced before proof", func(trial *darkWithinGhostTrial) {
			core := *trial.guest.session.selectedCore
			trial.guest.session.selectedCore = &core
		}},
		{"reporter lost simulator before proof", func(trial *darkWithinGhostTrial) {
			trial.host.activity.group.rooms["primary"].sensorOwnership[8].owner++
		}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			trial := newDarkWithinGhostTrial(t, true)
			test.mutate(&trial)
			// No retry of this native target-bearing incident is available to rescue
			// a missing ownership check. The pending writer must not grant new proof.
			request := NewSelectedAccountRequest(trial.host.session.serviceToken, SAIncident, darkWithinGhostInteractionBody(t, trial.interaction), 0)
			_ = trial.host.session.handleGeneratedStory(t.Context(), request)
			if darkWithinGhostState(t, trial.host.activity)["2805"] == true {
				t.Fatal("pending publication admitted proof from a changed participant life")
			}
		})
	}
}

func TestDarkWithinInteractionValidationDoesNotConsumeReadiness(t *testing.T) {
	t.Parallel()
	for _, dead := range []bool{false, true} {
		t.Run(fmt.Sprintf("guest-dead-%t", dead), func(t *testing.T) {
			trial := newDarkWithinGhostTrial(t)
			for _, member := range []darknessParticipantTrial{trial.host, trial.guest} {
				core := member.session.selectedCore
				core.respawnRestrictionReady = nil
				core.respawnRestrictionArrival = &missionRespawnRestrictionArrival{}
			}
			if dead {
				core := trial.guest.session.selectedCore
				key := core.primaryPlayerSensorKey()
				record := core.Senses[key]
				state := *record.PlayerState
				state.Core.Unknown0A = true
				record.PlayerState = &state
				core.Senses[key] = record
			}
			incident, err := DecodeStoryIncident(darkWithinGhostInteractionBody(t, trial.interaction))
			if err != nil {
				t.Fatal(err)
			}
			report, err := DecodeGhostInteractionReport(incident)
			if err != nil {
				t.Fatal(err)
			}
			accepted := trial.host.activity.darkWithinGhostReportOwned(trial.host.session, incident, report, trial.interaction.Header.Subject.Key)
			if accepted == dead {
				t.Fatal("incorrect current-life validation", accepted)
			}
			for _, member := range []darknessParticipantTrial{trial.host, trial.guest} {
				core := member.session.selectedCore
				if core.respawnRestrictionReady != nil || core.respawnRestrictionArrival.used {
					t.Fatal("interaction validation consumed independent readiness proof", member.session.id)
				}
			}
		})
	}
}

func TestMissionInteractionPureReadinessPreservesCapturedSparseStarted(t *testing.T) {
	t.Parallel()
	trial := queenRestrictionArrivalTrial(t)
	core := trial.session.selectedCore
	refresh, err := hex.DecodeString(trial.capture.Rows["1802"].RefreshHex)
	if err != nil {
		t.Fatal(err)
	}
	runTriggerAdmissionRequest(t, trial.session, NewSelectedAccountRequest(trial.session.serviceToken, SAActivityClientRequestRefresh, refresh, 0))
	trial.feedback(t, trial.capture.sense(t, "1806"))
	arrival, latch := core.respawnRestrictionArrival, core.respawnRestrictionReady
	if arrival == nil || arrival.used {
		t.Fatal("actual early Started fixture missing unconsumed arrival")
	}
	trial.session.mu.Lock()
	ready := missionInteractionPlayerReady(core, trial.session.restorationWire())
	trial.session.mu.Unlock()
	if ready || arrival.used || core.respawnRestrictionReady != latch {
		t.Fatal("pre-Current interaction consumed sparse readiness")
	}
	missionSequenceCurrent(t, trial.session, 32)
	if !trial.restricted(t) {
		t.Fatal("original constructor lost actual early Started after interaction inspection")
	}
	latch = core.respawnRestrictionReady
	if latch == nil {
		t.Fatal("real restriction publication did not establish matching readiness latch")
	}
	used := arrival.used
	trial.session.mu.Lock()
	ready = missionInteractionPlayerReady(core, trial.session.restorationWire())
	trial.session.mu.Unlock()
	if !ready || core.respawnRestrictionReady != latch || arrival.used != used {
		t.Fatal("accepted inspection changed receipt-qualified sparse readiness")
	}
}
