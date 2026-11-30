package bap

import (
	"encoding/binary"
	"fmt"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Existing single-participant policy fixtures describe a local scene admission
// with their scene label. Resolve that fixture through the independent adapter
// scene table; this is not a runtime fallback from shared state. The paired
// regressions below supply native Current independently of the shared label.
func restrictionSceneFixture(t *testing.T, definition activityDefinition, state map[string]any) missionRespawnRestrictionContext {
	t.Helper()
	view := missionRespawnRestrictionContext{State: state, SceneIndex: -1}
	scene, _ := state["scene"].(string)
	if scene == "" {
		return view
	}
	if definition.Adapter != nil && definition.Adapter.inventorySpec != nil {
		for _, candidate := range definition.Adapter.inventorySpec.Scenes {
			if candidate.ID == scene {
				view.SceneIndex = candidate.Index
				return view
			}
		}
	}
	if definition.Checkpoints != nil {
		if candidate, ok := definition.Checkpoints.Scenes[scene]; ok {
			view.SceneIndex = candidate.Scene.Index
		}
	}
	return view
}

func participantRestrictionEvent(t *testing.T, trial darknessParticipantTrial, kind string, data map[string]any) {
	t.Helper()
	trial.activity.mu.Lock()
	defer trial.activity.mu.Unlock()
	revision := trial.activity.game.Snapshot().Revision
	event := game.Event{ID: fmt.Sprintf("participant-restriction/%d/%s", revision, kind), Type: kind, Data: data}
	if err := trial.activity.game.Dispatch(t.Context(), event); err != nil {
		t.Fatal(err)
	}
	if err := trial.activity.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
}

func TestParticipantRestrictionDoesNotFollowPeersCurrent(t *testing.T) {
	t.Parallel()
	trials := darknessPairTrial(t)
	host, guest := trials[0], trials[1]
	for _, trial := range trials {
		observeMissionScene(t, trial)
		trial.reconcile(t)
	}
	// The actual pair9 failure retained host Current64 while the other player
	// traversed56→48→64. Only these source-qualified Current/F12 handlers move
	// the fixture; the shared state is not rewritten to represent the host.
	participantRestrictionEvent(t, host, "sensor.signal", map[string]any{"sensor": "ff4a0c1a:29:13"})
	participantRestrictionEvent(t, host, "interaction.evidence", map[string]any{"incident": 2934})
	earned := host.activity.game.Snapshot().State["ghost"]
	for n, current := range []int32{56, 48, 64, 48, 64} {
		enterObservedMissionScene(t, guest, current, uint32(n+2), true)
		state := host.activity.game.Snapshot().State
		if state["phase"] != "deploy_ghost" || !reflect.DeepEqual(state["ghost"], earned) {
			t.Fatal("peer admission changed earned phase/Ghost evidence", state)
		}
		host.session.mu.Lock()
		actualHost := host.session.restorationWire().current.Index
		host.session.mu.Unlock()
		if actualHost != 64 || !host.wipe(t).RespawnRestricted || !host.activity.effectiveRespawnRestriction(host.session) {
			t.Fatal("peer traversal revoked unchanged host Current64 restriction", current, state["scene"])
		}
		wantGuest := current == 64
		if got := guest.wipe(t).RespawnRestricted; got != wantGuest {
			t.Fatal("peer restriction did not follow its own actual Current", current, got, wantGuest)
		}
		if current != 64 && state["scene"] == "lunar" {
			t.Fatal("test failed to reproduce the independent shared scene change")
		}
	}
	// A real earned terminal phase remains authoritative for both participants;
	// actual Current64 alone must not keep the zone on after the Wizard clear.
	participantRestrictionEvent(t, host, "interaction.evidence", map[string]any{"incident": 2805})
	participantRestrictionEvent(t, host, "interaction.evidence", map[string]any{"sensor": true})
	participantRestrictionEvent(t, host, "sensor.signal", map[string]any{"sensor": "ff4a0c1a:29:14"})
	// This fixture has no reward-service launch. Commit the real script's
	// terminal event, then exercise the same restriction reconciliation that
	// drain performs before delivering completion/reward commands.
	host.activity.mu.Lock()
	err := host.activity.game.Dispatch(t.Context(), game.Event{ID: "participant-restriction/wizard-clear", Type: "combat.report", Data: map[string]any{"kind": "kill", "encounter": "dark_wizard"}})
	host.activity.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	for _, trial := range trials {
		trial.reconcile(t)
	}
	if state := host.activity.game.Snapshot().State; state["phase"] != "hive_cleared" {
		t.Fatal("earned terminal fixture did not clear the encounter", state)
	}
	for _, trial := range trials {
		if trial.wipe(t).RespawnRestricted || trial.activity.effectiveRespawnRestriction(trial.session) {
			t.Fatal("earned terminal clear retained a participant's restriction")
		}
	}
}

func departRestrictionPeer(t *testing.T, survivor, departing darknessParticipantTrial) {
	t.Helper()
	departing.session.mu.Lock()
	identity := departing.session.selectedCore.Join.Identity
	departing.session.mu.Unlock()
	if err := departing.session.associatedMain().selectMissionInstance(t.Context(), false, 0, DirectorSelection{}); err != nil {
		t.Fatal(err)
	}
	g := survivor.activity.group
	g.mu.Lock()
	room := g.rooms["primary"]
	delta := cloneMembershipDelta(room.state)
	g.mu.Unlock()
	if err := g.publishMissionMembership(t.Context(), room, delta, nil); err != nil {
		t.Fatal(err)
	}
	g.mu.Lock()
	generation, revision := room.state.Groups, room.state.Revision
	g.mu.Unlock()
	body := make([]byte, 16)
	binary.BigEndian.PutUint32(body, generation)
	binary.BigEndian.PutUint32(body[4:], revision)
	copy(body[8:], identity.HardwareID[:])
	runTriggerAdmissionRequest(t, survivor.session, NewSelectedAccountRequest(survivor.session.currentServiceToken(), SAReleasePeerReservation, body, 0))
}

func TestLocalCheckpointSurvivorAfterPeerBacktrack(t *testing.T) {
	t.Parallel()
	trials := darknessPairTrial(t)
	host, guest := trials[0], trials[1]
	for _, trial := range trials {
		observeMissionScene(t, trial)
		trial.reconcile(t)
	}
	enterObservedMissionScene(t, guest, 48, 2, true)
	departRestrictionPeer(t, host, guest)
	fallbackDeath(t, host, 0x981)
	host.activity.mu.Lock()
	defer host.activity.mu.Unlock()
	checkpoint := &host.activity.checkpoint
	if checkpoint.timer != nil {
		checkpoint.timer.Stop()
		checkpoint.timer = nil
	}
	state := host.activity.game.Snapshot().State
	if checkpoint.state == nil || checkpoint.state.scene != "lunar" || !checkpoint.countdownPublished ||
		state["interrupted"] != true || state["scene"] != "route-6-0" {
		t.Fatal("remaining Current64 actual death did not arm its earned local target", state)
	}
	events := fallbackLifecycleTrial(t, host).events(t, "combat.report")
	if len(events) != 1 || events[0].Data["checkpointWipe"] != true || events[0].Data["solo"] != true {
		t.Fatal("actual captured death did not obtain durable solo permission", events)
	}
}
