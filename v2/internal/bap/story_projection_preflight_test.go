package bap

import (
	"context"
	"reflect"
	"testing"
)

func TestStoryProjectionRejectsInvalidLaterCommandBeforeSending(t *testing.T) {
	t.Parallel()
	a := &activityInstance{kind: "restoration"}
	core := &selectedAccountCore{Catalog: "restoration", MissionSeed: 99}
	target := &Session{activity: a, restorationSocket: 1, selectedCore: core, selectedCoreOwned: true, outbound: make(chan outboundBatch, 2)}
	a.sockets[0] = target
	before := target.towerBubble
	commands := []storySensorCommand{
		{Role: 1, Registry: 0x0de80b0d, Name: "seq_m_intro", Family: 5, State: SequenceSensorState{Source: nullSensorReference()}},
		// Repeating the first key completes a stage before the later error.
		{Role: 1, Registry: 0x0de80b0d, Name: "seq_m_intro", Family: 5, State: SequenceSensorState{Marker: 1, Source: nullSensorReference()}},
		{Role: 1, Registry: 0xb41e2f1d, Name: "sq_amb_fallen_ultra", Family: 1, State: SquadSensorState{DesiredMemberCounts: resourcePointer([]int16{-1})}, Restart: true},
	}
	key, err := commands[0].sensorKey("restoration")
	if err != nil {
		t.Fatal(err)
	}
	initial := SequenceSensorState{Marker: SequenceStoppedMarker, StartTick: -1, Source: nullSensorReference()}
	core.MissionAuthority = map[StorySensorKey]missionSensorState{key: initial}
	core.PublicWorld = &publicWorldState{Scenes: map[int32]*publicSceneState{1: {Authority: map[StorySensorKey]missionSensorState{key: initial}}}}
	for range 2 {
		if err := a.projectStoryCommands(context.Background(), "bad-command", commands); err == nil {
			t.Fatal("invalid demand accepted")
		}
		if len(target.outbound) != 0 || len(core.MissionAuthority) != 1 || !reflect.DeepEqual(core.MissionAuthority[key], initial) || !reflect.DeepEqual(core.PublicWorld.Scenes[1].Authority[key], initial) || len(a.storyApplied) != 0 || !reflect.DeepEqual(before, target.towerBubble) {
			t.Fatal("invalid command consumed state, clock or delivery")
		}
	}
}
