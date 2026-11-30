package bap

import (
	"testing"
	"time"
)

func TestPatrolScanRequiresInteractionBeforeAnalysis(t *testing.T) {
	t.Parallel()
	start := time.Unix(100, 0)
	newScan := func() *patrolMissionState {
		return &patrolMissionState{Definition: &patrolDestinations["patrol"].Missions[1], Serial: 42}
	}
	state := newScan()
	state.advanceScan(start)
	state.advanceScan(start.Add(time.Hour))
	if !state.ScanStartedAt.IsZero() || !state.CompletedAt.IsZero() {
		t.Fatal("missing interaction evidence started or completed analysis")
	}
	state = newScan()
	state.ScanInteraction = true
	state.advanceScan(start)
	state.advanceScan(start.Add(patrolScanDuration - time.Nanosecond))
	if !state.CompletedAt.IsZero() {
		t.Fatal("analysis completed before its deadline")
	}
	state.advanceScan(start.Add(patrolScanDuration))
	if state.Progress != 1 || state.CompletedAt.IsZero() || state.PendingID == "" {
		t.Fatal("completed analysis did not queue publication")
	}
	id, deadline := state.PendingID, state.CompletedAt
	state.advanceScan(start.Add(time.Hour))
	if state.PendingID != id || state.CompletedAt != deadline {
		t.Fatal("retry created another completion")
	}
	state = newScan()
	state.ScanInteraction, state.Abandoned = true, true
	state.advanceScan(start)
	state.advanceScan(start.Add(time.Hour))
	if !state.CompletedAt.IsZero() {
		t.Fatal("abandoned scan earned completion")
	}
}

func TestPatrolScanRejectsForeignOrWrongTargetInteraction(t *testing.T) {
	t.Parallel()
	d := &patrolDestinations["patrol"].Missions[1]
	key := d.Scan.Object.sensor()
	incidents := patrolFixtureIncidents(t, "testdata/patrol-scan-rpcs3.json")
	accepted, err := DecodeInteractionIncident(incidents[0])
	if err != nil {
		t.Fatal(err)
	}
	report, err := DecodeInteractionIncident(incidents[1])
	if err != nil {
		t.Fatal(err)
	}
	character := accepted.Player.CharacterKey
	core := &selectedAccountCore{PlayerCharacterKey: character, Catalog: "patrol",
		VisitedSensors:   map[StorySensorKey]bool{key: true},
		MissionAuthority: map[StorySensorKey]missionSensorState{key: ObjectInitialState{Enabled: true}}}
	primary := &Session{selectedCore: core}
	world := &Session{selectedCore: &selectedAccountCore{PlayerCharacterKey: character},
		towerBubble: towerBubbleState{current: &bubbleReference{Index: 56}}}
	a := &activityInstance{sockets: [4]*Session{primary, world}}

	for _, test := range []struct {
		name   string
		change func(*InteractionIncident)
	}{
		{"subject kind", func(r *InteractionIncident) { r.Header.Subject.Kind = 0 }},
		{"same serial", func(r *InteractionIncident) { r.Header.Serial = accepted.Header.Serial }},
		{"subject", func(r *InteractionIncident) { r.Header.Subject.Key++ }},
		{"player", func(r *InteractionIncident) { r.Player.CharacterKey++ }},
		{"target", func(r *InteractionIncident) { r.Target++ }},
		{"position", func(r *InteractionIncident) { r.Position[0] += 10 }},
		{"old", func(r *InteractionIncident) { r.Header.Serial = accepted.Header.Serial - 1 }},
	} {
		t.Run(test.name, func(t *testing.T) {
			a.patrolMission = &patrolMissionState{Definition: d, Serial: accepted.Header.Serial}
			changed := report
			test.change(&changed)
			a.patrolScanInteraction(world, changed)
			if a.patrolMission.ScanInteraction {
				t.Fatal("invalid interaction advanced analysis")
			}
		})
	}
	a.patrolMission = &patrolMissionState{Definition: d, Serial: accepted.Header.Serial}
	world.towerBubble.current.Index = 48
	a.patrolScanInteraction(world, report)
	if a.patrolMission.ScanInteraction {
		t.Fatal("wrong loaded map accepted")
	}
	world.towerBubble.current.Index = 56
	core.MissionAuthority[key] = ObjectInitialState{Enabled: false}
	a.patrolScanInteraction(world, report)
	if a.patrolMission.ScanInteraction {
		t.Fatal("inactive scan object accepted interaction")
	}
	core.MissionAuthority[key] = ObjectInitialState{Enabled: true}
	delete(core.VisitedSensors, key)
	a.patrolScanInteraction(world, report)
	if a.patrolMission.ScanInteraction {
		t.Fatal("unregistered scan object accepted interaction")
	}
	core.VisitedSensors[key] = true
	a.patrolScanInteraction(world, report)
	if !a.patrolMission.ScanInteraction {
		t.Fatal("owned world report did not reach primary scan controller")
	}
}
