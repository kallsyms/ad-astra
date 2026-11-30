package bap

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Authentication, reservation and C03 are real handlers. Only completion of
// the initial native load is a fixture precondition; Current and own F12 then
// enter through their normal handlers. No earned object or NPC state is set.
func legacyRestoreEnterLunar(t *testing.T, session *Session, readyOnly ...bool) darknessParticipantTrial {
	t.Helper()
	activity := session.missionInstance()
	session.mu.Lock()
	core, wire := session.selectedCore, session.restorationWire()
	core.Publication.stop()
	core.Published, core.ClientSceneInitialized = true, true
	core.Load.GoalPhase = 0
	core.PendingMissionSceneLoad = nil
	core.Story.Ready, core.Story.Started = true, true
	wire.active, wire.handoff, wire.purgeReceived = true, false, false
	wire.pendingScene = nil
	session.mu.Unlock()
	trial := darknessParticipantTrial{activity: activity, session: session}
	started := len(readyOnly) == 0 || !readyOnly[0]
	enterObservedMissionScene(t, trial, 64, 1, started)
	waitCheckpointMembershipPublisher(t, activity.group)
	return trial
}

func legacyRestoreEarnGhost(t *testing.T, trial darknessParticipantTrial) {
	t.Helper()
	owner := trial.session.selectedCore.Join.Identity.CharacterKey
	arrival := triggerIncidentBody(t, owner, StorySensorKey{0xff4a0c1a, 29, 13})
	fixture := darkWithinPairedGhostBodies(t)
	shortBody, _ := hex.DecodeString(fixture.Rows[0].Body)
	shortIncident, err := DecodeStoryIncident(shortBody)
	if err != nil {
		t.Fatal(err)
	}
	short, err := DecodeGhostInteractionReport(shortIncident)
	if err != nil {
		t.Fatal(err)
	}
	targetBody, _ := hex.DecodeString(fixture.Rows[1].Body)
	targetIncident, err := DecodeStoryIncident(targetBody)
	if err != nil {
		t.Fatal(err)
	}
	target, err := DecodeInteractionIncident(targetIncident)
	if err != nil {
		t.Fatal(err)
	}
	target.Header.Subject.Key, target.Player.CharacterKey = owner, owner
	for _, body := range [][]byte{arrival, ghostShortReportBody(t, short.Header.Serial, owner), darkWithinGhostInteractionBody(t, target)} {
		request := NewSelectedAccountRequest(trial.session.currentServiceToken(), SAIncident, body, 2)
		if err := trial.session.handleGeneratedStory(t.Context(), request); err != nil {
			t.Fatal(err)
		}
	}
	body, _ := pair19AcknowledgedObject(t)
	request := NewSelectedAccountRequest(trial.session.currentServiceToken(), SAKind06, body, 2)
	if err := trial.session.handleGeneratedStory(t.Context(), request); err != nil {
		t.Fatal(err)
	}
	if state := trial.activity.game.Snapshot().State; state["phase"] != "enter_hive" {
		t.Fatal("real owned interaction did not earn the door", state)
	}
}

func legacyRestoreDoorOpen(t *testing.T, session *Session) bool {
	t.Helper()
	session.mu.Lock()
	defer session.mu.Unlock()
	object, ok := session.selectedCore.MissionAuthority[StorySensorKey{0x41d61614, 4, 0}].(ObjectInitialState)
	if !ok || !object.Enabled {
		return false
	}
	for _, argument := range object.Arguments {
		if argument.Fields != nil && argument.Fields.Channel2Revision > 0 && argument.Fields.Channel2Target == 1 {
			return true
		}
	}
	return false
}

func legacyRestoreLateGuest(t *testing.T, combat bool) (darknessParticipantTrial, *Session, *Session, SelectedAccountJoin, game.Snapshot) {
	t.Helper()
	leader, follower, nativeJoin, reservation := newMissionGroupPair(t)
	host := admitMissionGroupNativePrimary(t, leader, "earned-host", missionGroupJoinIdentity(t, leader, nativeJoin, 1))
	trial := legacyRestoreEnterLunar(t, host)
	trial.activity.mu.Lock()
	err := trial.activity.ready(t.Context())
	trial.activity.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	legacyRestoreEarnGhost(t, trial)
	if !legacyRestoreDoorOpen(t, host) {
		t.Fatal("host lacks the actually earned open door")
	}
	if combat {
		body := triggerIncidentBody(t, host.selectedCore.Join.Identity.CharacterKey, StorySensorKey{0xff4a0c1a, 29, 14})
		if err := host.handleGeneratedStory(t.Context(), NewSelectedAccountRequest(host.currentServiceToken(), SAIncident, body, 2)); err != nil {
			t.Fatal(err)
		}
		if trial.activity.game.Snapshot().State["phase"] != "combat" {
			t.Fatal("actual Hive entry did not earn the combat phase")
		}
	}
	earned := trial.activity.game.Snapshot()
	guestJoin := missionGroupJoinIdentity(t, follower, nativeJoin, 2)
	trial.activity.group.mu.Lock()
	generation := trial.activity.group.rooms["primary"].state.Groups
	trial.activity.group.mu.Unlock()
	if err := host.handleGeneratedStory(t.Context(), missionGroupReservation(t, host, reservation, generation, guestJoin.Identity)); err != nil {
		t.Fatal("native late reservation", err)
	}
	guest := admitMissionGroupNativePrimary(t, follower, "earned-late-guest", guestJoin)
	if guest.selectedCore.MissionGroupSlot != 1 || guest.missionInstance().game != trial.activity.game {
		t.Fatal("late join did not retain its own authenticated slot around the earned runtime")
	}
	return trial, guest, follower, guestJoin, earned
}

func legacyRestoreAuthorityBytes(t *testing.T, session *Session, families ...int) map[StorySensorKey]string {
	t.Helper()
	session.mu.Lock()
	defer session.mu.Unlock()
	result := map[StorySensorKey]string{}
	for key, state := range session.selectedCore.MissionAuthority {
		for _, family := range families {
			if key.Variant == family {
				data, err := json.Marshal(state)
				if err != nil {
					t.Fatal(err)
				}
				result[key] = string(data)
			}
		}
	}
	return result
}

func TestLegacyDarkWithinLateJoinRestoresEarnedDoor(t *testing.T) {
	t.Parallel()
	for _, combat := range []bool{false, true} {
		t.Run(fmt.Sprintf("combat-%t", combat), func(t *testing.T) {
			trial, guest, _, _, earned := legacyRestoreLateGuest(t, combat)
			hostBefore := legacyRestoreAuthorityBytes(t, trial.session, 1, 2, 4, 5)
			late := legacyRestoreEnterLunar(t, guest, true)
			if legacyRestoreDoorOpen(t, guest) {
				t.Fatal("Ready-only proof reconstructed the earned door")
			}
			beforeNPC := legacyRestoreAuthorityBytes(t, guest, 1, 2, 5)
			feedbackObservedMissionScene(t, late, 2, true)
			if !legacyRestoreDoorOpen(t, guest) {
				t.Fatal("fresh late-join manager kept the closed constructor despite earned Ghost/open-door state")
			}
			if !reflect.DeepEqual(beforeNPC, legacyRestoreAuthorityBytes(t, guest, 1, 2, 5)) ||
				!reflect.DeepEqual(hostBefore, legacyRestoreAuthorityBytes(t, trial.session, 1, 2, 4, 5)) ||
				!reflect.DeepEqual(earned, trial.activity.game.Snapshot()) {
				t.Fatal("late reconstruction replayed gameplay, NPCs or the existing host")
			}
			guest.mu.Lock()
			key := guest.selectedCore.primaryPlayerSensorKey()
			player := guest.selectedCore.MissionAuthority[key].(missionPlayerState)
			life := guest.selectedCore.MissionAuthority[guest.selectedCore.lifetimeSensorKey()].(ActivityLifetimeState)
			guest.mu.Unlock()
			if key.Index != 6 || player.CharacterKey != legacyRestoreGuestCharacter(guest) || player.Core.ContentOrdinal != 8 || !player.Core.Ready() || !player.Core.Started() {
				t.Fatal("restore changed the guest's own player admission", key, player)
			}
			if combat && (life.PhaseIndex != 1 || life.PhaseHash != 0x1bd2fa6c || life.MapBubble != 8) {
				t.Fatal("combat restoration used the earlier entry lifetime", life)
			}
			after := legacyRestoreAuthorityBytes(t, guest, 1, 2, 4, 5, 12, 16, 32)
			for range 3 {
				observeMissionScene(t, late)
			}
			if !reflect.DeepEqual(after, legacyRestoreAuthorityBytes(t, guest, 1, 2, 4, 5, 12, 16, 32)) {
				t.Fatal("sparse traffic recreated the current earned lifetime")
			}
		})
	}
}

func legacyRestoreGuestCharacter(guest *Session) uint64 {
	guest.mu.Lock()
	defer guest.mu.Unlock()
	return guest.selectedCore.Join.Identity.CharacterKey
}

func TestLegacyDarkWithinRestoreFrozenWriteAndReplacement(t *testing.T) {
	t.Parallel()
	for _, replace := range []bool{false, true} {
		t.Run(fmt.Sprintf("replacement-%t", replace), func(t *testing.T) {
			host, guest, follower, join, earned := legacyRestoreLateGuest(t, false)
			late := legacyRestoreEnterLunar(t, guest, true)
			conn := guest.conn.(*storyPartialWriteConn)
			// Atomic fault flag on the already-installed writer, never a live
			// Session.conn replacement or an unsynchronized fail Boolean.
			conn.closed.Store(true)
			request := startupPlayerSensorRequest(t,
				NewSelectedAccountRequest(guest.currentServiceToken(), SAJoinRequest, nil, 0),
				guest.selectedCore.primaryPlayerSensorKey(), 8, 2, true, true)
			err := guest.handleGeneratedStory(t.Context(), request)
			if err == nil || len(guest.activity.storyPending) != 1 {
				t.Fatal("failed actual writer consumed earned restoration", err)
			}
			var pending *storyDeliveryPlan
			for _, plan := range guest.activity.storyPending {
				pending = plan
			}
			batch := pending.batches[0]
			var frozen []byte
			for _, row := range batch.rows {
				frozen = append(frozen, row.Body...)
			}
			conn.closed.Store(false)
			if replace {
				guest.closed.Store(true)
				guest = admitMissionGroupNativePrimary(t, follower, "earned-guest-replacement", join)
				late = legacyRestoreEnterLunar(t, guest)
				if !batch.receipt.retired.Load() || batch.receipt.written.Load() {
					t.Fatal("replacement adopted the old failed restoration receipt")
				}
			} else {
				// server.go resumes retained publications before dispatching
				// each ordinary selected-account request.
				if err := guest.resumePendingMissionPublications(t.Context()); err != nil {
					t.Fatal("ordinary publication prelude did not resume the frozen restore", err)
				}
				request := NewSelectedAccountRequest(guest.currentServiceToken(), SAActivityClientRequestRefresh, []byte{0, 0, 0, 25, 0x7f, 0xff, 0xff, 0xff}, 1)
				if err := guest.handleGeneratedStory(t.Context(), request); err != nil {
					t.Fatal("ordinary refresh did not retry the retained restore", err)
				}
				var retried []byte
				for _, row := range batch.rows {
					retried = append(retried, row.Body...)
				}
				if !batch.receipt.written.Load() || !bytes.Equal(frozen, retried) {
					t.Fatal("retry changed frozen bytes or lacked a whole-write receipt")
				}
			}
			observeMissionScene(t, late)
			if !legacyRestoreDoorOpen(t, guest) || guest.selectedCore.MissionPublishing || len(guest.activity.storyPending) != 0 {
				t.Fatal("failed restoration stranded the admitted guest")
			}
			if !legacyRestoreDoorOpen(t, host.session) || !reflect.DeepEqual(earned.State["stats"], host.activity.game.Snapshot().State["stats"]) {
				t.Fatal("restoration changed host gameplay or earned statistics")
			}
		})
	}
}

func TestLegacyDarkWithinRestoreScopeRejectsOtherLives(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		change func(*Session)
	}{
		{"old player epoch", func(s *Session) {
			key := s.selectedCore.primaryPlayerSensorKey()
			player := s.selectedCore.Senses[key]
			player.LoadEpoch++
			s.selectedCore.Senses[key] = player
		}},
		{"wrong player map", func(s *Session) {
			s.selectedCore.Senses[s.selectedCore.primaryPlayerSensorKey()].PlayerState.Core.ContentOrdinal = 7
		}},
		{"not Started", func(s *Session) {
			s.selectedCore.Senses[s.selectedCore.primaryPlayerSensorKey()].PlayerState.Core.Unknown09 = false
		}},
		{"dead player", func(s *Session) {
			s.selectedCore.Senses[s.selectedCore.primaryPlayerSensorKey()].PlayerState.Core.Unknown0A = true
		}},
		{"different Current", func(s *Session) { s.restorationWire().current.Index = 48 }},
		{"new occurrence", func(s *Session) { s.selectedCore.PhaseScenes.occurrence++ }},
		{"new epoch", func(s *Session) { s.restorationWire().sensorEpoch++ }},
		{"new generation", func(s *Session) { s.resourceJoinGeneration++ }},
		{"new core", func(s *Session) { copy := *s.selectedCore; s.selectedCore = &copy }},
		{"retired activity binding", func(s *Session) { s.activity = nil }},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			_, guest, _, _, _ := legacyRestoreLateGuest(t, false)
			legacyRestoreEnterLunar(t, guest)
			guest.mu.Lock()
			core, wire := guest.selectedCore, guest.restorationWire()
			scope := legacyEarthRestoreScope{activity: guest.activity, session: guest, core: core,
				generation: guest.resourceJoinGeneration, current: *wire.current,
				occurrence: core.PhaseScenes.occurrence, epoch: wire.sensorEpoch}
			if err := scope.validateStoryPublication(guest, core); err != nil {
				guest.mu.Unlock()
				t.Fatal("positive scope did not qualify", err)
			}
			latch, arrival := core.respawnRestrictionReady, core.respawnRestrictionArrival
			var latchValue missionRespawnRestrictionReady
			if latch != nil {
				latchValue = *latch
			}
			arrivalUsed := arrival != nil && arrival.used
			test.change(guest)
			err := scope.validateStoryPublication(guest, guest.selectedCore)
			if core.respawnRestrictionReady != latch || latch != nil && *latch != latchValue ||
				core.respawnRestrictionArrival != arrival || arrival != nil && arrival.used != arrivalUsed {
				guest.mu.Unlock()
				t.Fatal("validation changed independent readiness proof")
			}
			guest.mu.Unlock()
			if err == nil {
				t.Fatal("stale/foreign readiness authorized restoration")
			}
		})
	}
}

func TestLegacyDarkWithinRestoreLeavesEarlyProgressUntouched(t *testing.T) {
	t.Parallel()
	trials := liveAsymmetricCheckpointPair(t)
	for _, trial := range trials {
		before := trial.activity.game.Snapshot()
		if before.State["phase"] != "reach_skywatch" || before.State["ghost"] != nil {
			t.Fatal("fixture already earned Ghost", before.State)
		}
		authority := legacyRestoreAuthorityBytes(t, trial.session, 1, 2, 4, 5, 12, 16, 32)
		observeMissionScene(t, trial)
		if legacyRestoreDoorOpen(t, trial.session) || !reflect.DeepEqual(authority, legacyRestoreAuthorityBytes(t, trial.session, 1, 2, 4, 5, 12, 16, 32)) ||
			!reflect.DeepEqual(before, trial.activity.game.Snapshot()) {
			t.Fatal("an unearned phase reconstructed progress")
		}
	}
}

func TestLegacyDarkWithinRestoreHasOnlyStableResources(t *testing.T) {
	t.Parallel()
	for _, phase := range []string{"enter_hive", "combat"} {
		commands, err := darkWithinEarnedRestoreCommands(phase)
		if err != nil {
			t.Fatal(err)
		}
		console, door, lifetime := 0, 0, 0
		for _, command := range commands {
			if command.Restart || command.Family != 4 && command.Family != 12 && command.Family != 16 && command.Family != 32 {
				t.Fatal("restore replays transient or population commands", command)
			}
			if command.Family == 4 {
				object := command.State.(ObjectInitialState)
				for _, argument := range object.Arguments {
					if argument.Fields == nil {
						continue
					}
					fields := argument.Fields
					if command.Name == "obj_placement_m1_o1b._object" {
						console++
						if fields.Channel2Revision != 2 || fields.Channel2Target != 1 {
							t.Fatal("restore included the earlier console animation", fields)
						}
					} else if command.Name == "o_door01" {
						door++
						want := int32(1)
						if phase == "combat" {
							want = 2
						}
						if fields.Channel2Revision != want || fields.Channel2Target != 1 {
							t.Fatal("restore selected another phase's door state", fields)
						}
					}
				}
			}
			if command.Family == 16 {
				lifetime++
			}
		}
		if console != 1 || door != 1 || lifetime != 1 {
			t.Fatal("stable reconstruction repeated or omitted its object/lifetime", phase, console, door, lifetime)
		}
	}
	if _, err := darkWithinEarnedRestoreCommands("postgame"); err == nil {
		t.Fatal("restore accepted a completed phase")
	}
}
