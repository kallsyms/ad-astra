package bap

import (
	"testing"
	"time"
)

// Combat projection fixtures begin inside an already admitted scene. Supply
// that omitted player/bootstrap boundary explicitly using the same complete
// native-shaped F12 as the startup tests. Do not use this in cold-admission or
// readiness-negative tests, and do not alter their actor/door/scanner reports.
func admitStrikePresentationSceneForTest(t *testing.T, session *Session) {
	t.Helper()
	core, wire := session.selectedCore, session.restorationWire()
	if core == nil || core.Role != SelectedAccountPrimaryStream || !core.Published ||
		!core.ClientSceneInitialized || wire.current == nil || wire.current.Index < 0 ||
		core.PendingMissionSceneLoad != nil || core.Publication.loadPending() || core.Join.ServiceToken == 0 {
		t.Fatal("presentation fixture lacks an admitted primary scene")
	}
	if core.Story == nil {
		core.Story = &storyMissionState{Kind: core.Catalog}
	}
	core.Story.Ready, core.Story.Started = true, true
	wire.active = true
	core.observeMissionSceneCurrent(session)
	key := core.primaryPlayerSensorKey()
	request := startupPlayerSensorRequest(t, SelectedAccountRequest{ServiceToken: session.serviceToken},
		key, wire.current.Index>>3, core.Senses[key].Sequence+1, true, true)
	decoded, err := DecodeStorySense(request.Body)
	if err != nil || len(decoded.Records) != 1 {
		t.Fatal("admitted player fixture failed to decode", err)
	}
	player := decoded.Records[0]
	player.LoadEpoch = wire.sensorEpoch
	if core.Senses == nil {
		core.Senses = make(map[StorySensorKey]StorySenseRecord)
	}
	core.Senses[key] = player
	if clock, _ := core.publicationGameplayClock(); !clock.started {
		worldID := core.Join.ServiceToken
		board := core.admissionScoreboard(core.scoreboardSensorKey()).(ActivityScoreboard)
		board.ClockReference = &ActivityClockReference{WorldID: resourcePointer(worldID)}
		core.MissionAuthority[core.scoreboardSensorKey()] = board
		clock, err := newGameplayClock(worldID, 100)
		if err != nil {
			t.Fatal(err)
		}
		core.commitGameplayClock(clock)
	}
	wire.restoreSensorClock(sensorClockState{Sequence: 500, Frame: 500, At: time.Now()})
}
