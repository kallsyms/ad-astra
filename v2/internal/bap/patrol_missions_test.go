package bap

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
	"time"
)

func hardwarePatrolIncidents(t *testing.T) []StoryIncident {
	t.Helper()
	return patrolFixtureIncidents(t, "testdata/patrol-acceptance-combat.json")
}

func patrolFixtureIncidents(t *testing.T, path string) []StoryIncident {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		Events  []uint16
		Payload string `json:"payload_hex"`
	}
	if err := json.Unmarshal(data, &rows); err != nil {
		t.Fatal(err)
	}
	var incidents []StoryIncident
	for _, row := range rows {
		payload, err := hex.DecodeString(row.Payload)
		if err != nil {
			t.Fatal(err)
		}
		incidents = append(incidents, StoryIncident{Events: row.Events, Payload: payload})
	}
	return incidents
}

func TestPatrolAbandonmentIsScopedToOwnedActiveMission(t *testing.T) {
	t.Parallel()
	incidents := patrolFixtureIncidents(t, "testdata/patrol-abandon-rpcs3.json")
	accepted, err := DecodeInteractionIncident(incidents[0])
	if err != nil {
		t.Fatal(err)
	}
	abandoned, err := DecodeObjectiveAbandonIncident(incidents[1])
	if err != nil {
		t.Fatal(err)
	}
	const primaryService = 0x0b14e0d25713c2a9
	character := accepted.Player.CharacterKey
	state := &patrolMissionState{Serial: accepted.Header.Serial}
	if state.abandon(abandoned, character+1, primaryService) || state.abandon(abandoned, character, primaryService+1) {
		t.Fatal("foreign character or scenario cancelled the mission")
	}
	if !state.abandon(abandoned, character, primaryService) || state.abandon(abandoned, character, primaryService) {
		t.Fatal("owned cancellation must be accepted exactly once")
	}
	state = &patrolMissionState{Serial: abandoned.Header.Serial + 1}
	if state.abandon(abandoned, character, primaryService) {
		t.Fatal("delayed abandonment cancelled a later mission")
	}
	state = &patrolMissionState{Serial: accepted.Header.Serial, CompletedAt: time.Now()}
	if state.abandon(abandoned, character, primaryService) {
		t.Fatal("abandonment interrupted a completed mission's reward")
	}
	truncated := incidents[1]
	truncated.Payload = truncated.Payload[:len(truncated.Payload)-1]
	if _, err := DecodeObjectiveAbandonIncident(truncated); err == nil {
		t.Fatal("truncated cancellation accepted")
	}
}

func TestPatrolAcceptanceRequiresLoadedOfferedTerminal(t *testing.T) {
	t.Parallel()
	native := hardwarePatrolIncidents(t)[0]
	report, err := DecodeInteractionIncident(native)
	if err != nil {
		t.Fatal(err)
	}
	const character = 0x200000000ef35ec8
	if report.Target != 0xb3bcbb79 || !report.ownedBy(character) || report.ownedBy(character+1) {
		t.Fatalf("native interaction identity: %+v", report)
	}
	key := StorySensorKey{0x639c0b08, 4, 1}
	core := &selectedAccountCore{Catalog: "patrol", VisitedSensors: map[StorySensorKey]bool{key: true}, MissionAuthority: map[StorySensorKey]missionSensorState{key: patrolTerminalState(true)}}
	core.PlayerCharacterKey = character
	primary := &Session{selectedCore: core, restorationSocket: 1}
	world := &Session{selectedCore: &selectedAccountCore{PlayerCharacterKey: character}, restorationSocket: 2, towerBubble: towerBubbleState{current: &bubbleReference{Index: 56}}}
	activity := &activityInstance{sockets: [4]*Session{primary, world}}
	if _, offered := activity.offeredPatrolInteraction(world, report); !offered {
		t.Fatal("world-stream interaction failed to resolve primary-stream offer")
	}
	world.selectedCore.PlayerCharacterKey++
	if _, offered := activity.offeredPatrolInteraction(world, report); offered {
		t.Fatal("foreign world-stream character claimed primary offer")
	}
	world.selectedCore.PlayerCharacterKey = character

	if _, offered := core.offeredPatrolTerminal(report, 7); !offered {
		t.Fatal("authored native terminal unavailable")
	}
	if _, offered := core.offeredPatrolTerminal(report, 6); offered {
		t.Fatal("interaction accepted in wrong map")
	}
	changed := report
	changed.Position[0] += 20
	if _, offered := core.offeredPatrolTerminal(changed, 7); offered {
		t.Fatal("wrong placement accepted")
	}
	changed = report
	changed.Target++
	if _, offered := core.offeredPatrolTerminal(changed, 7); offered {
		t.Fatal("unoffered token accepted")
	}
	core.MissionAuthority[key] = patrolTerminalState(false)
	if _, offered := core.offeredPatrolTerminal(report, 7); offered {
		t.Fatal("disabled offer accepted")
	}
	core.MissionAuthority[key] = patrolTerminalState(true)
	delete(core.VisitedSensors, key)
	if _, offered := core.offeredPatrolTerminal(report, 7); offered {
		t.Fatal("unregistered terminal accepted")
	}
	native.Payload = native.Payload[:len(native.Payload)-1]
	if _, err := DecodeInteractionIncident(native); err == nil {
		t.Fatal("truncated interaction accepted")
	}
}

func TestPatrolCountsOwnedKillsOnceAfterAcceptance(t *testing.T) {
	t.Parallel()
	incidents := hardwarePatrolIncidents(t)
	accepted, err := DecodeInteractionIncident(incidents[0])
	if err != nil {
		t.Fatal(err)
	}
	character := accepted.Player.CharacterKey
	state := &patrolMissionState{Serial: accepted.Header.Serial, Definition: &patrolDestinations["patrol"].Missions[0], Seen: map[uint32]bool{}}
	for _, in := range incidents[1:] {
		before := state.Progress
		if state.creditKill(in, character+1) {
			t.Fatal("another character earned progress")
		}
		credited := state.creditKill(in, character)
		if state.creditKill(in, character) {
			t.Fatal("duplicate incident earned progress")
		}
		if credited && state.Progress != before+1 {
			t.Fatal("one kill did not earn one point")
		}
	}
	// This retail interval contains eleven kills plus trigger/medal companions.
	// The local ten-kill policy must stop at its goal, regardless of companions.
	if state.Progress != 10 {
		t.Fatalf("progress=%d", state.Progress)
	}
	state = &patrolMissionState{Serial: 0x307c90fa, Definition: &patrolDestinations["patrol"].Missions[0], Seen: map[uint32]bool{}}
	for _, in := range incidents {
		if state.creditKill(in, character) {
			t.Fatal("old incident advanced new patrol")
		}
	}
}
