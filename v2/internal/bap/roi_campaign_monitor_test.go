package bap

import (
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestROICampaignMonitorRequiresAppliedCurrentOccupancy(t *testing.T) {
	chapter := roiCampaignChapter{Kind: "monitor-contract", Catalog: "orbis56578_roi_the_iron_tomb", Stages: []roiCampaignStage{{ID: "escape", Map: 19,
		Witnesses: []roiCampaignWitness{{ID: "escape", Type: "monitor", Registry: 0xde5cc722, Name: "mission_mutt_tomb_escape_phase.tomb_escape_monitor", Family: 28}}}}}
	for _, test := range []struct {
		name   string
		change func(*activityInstance, *Session, *StorySenseRecord)
		want   bool
	}{
		{name: "applied current native occupancy", want: true},
		{name: "not yet applied", change: func(_ *activityInstance, s *Session, _ *StorySenseRecord) { s.selectedCore.MissionPublishing = true }},
		{name: "whole effect pending", change: func(a *activityInstance, _ *Session, _ *StorySenseRecord) {
			a.storyPending = map[string]*storyDeliveryPlan{"escape": {}}
		}},
		{name: "old authority", change: func(_ *activityInstance, s *Session, r *StorySenseRecord) {
			s.selectedCore.MissionAuthority[r.Sensor] = PlayerMonitorState{Filter: nullSensorReference(), Unknown08: 1}
		}},
		{name: "old native echo", change: func(_ *activityInstance, _ *Session, r *StorySenseRecord) { r.NativeFields[3] = 0x80000001 }},
		{name: "unapplied sequence", change: func(_ *activityInstance, _ *Session, r *StorySenseRecord) { r.Sequence = 5 }},
		{name: "old map", change: func(_ *activityInstance, s *Session, _ *StorySenseRecord) { s.towerBubble.current.Index = 144 }},
		{name: "not current player", change: func(_ *activityInstance, s *Session, _ *StorySenseRecord) {
			s.selectedCore.Senses[s.selectedCore.primaryPlayerSensorKey()].PlayerState.Core.ContentOrdinal = 20
		}},
		{name: "foreign owner", change: func(_ *activityInstance, s *Session, _ *StorySenseRecord) { s.selectedCoreOwned = false }},
		{name: "retired socket", change: func(a *activityInstance, _ *Session, _ *StorySenseRecord) { a.sockets[0] = &Session{} }},
		{name: "empty monitor", change: func(_ *activityInstance, _ *Session, r *StorySenseRecord) {
			r.NativeFields[0], r.NativeFields[2] = 0, 0x80000000
		}},
		{name: "load pending", change: func(_ *activityInstance, s *Session, _ *StorySenseRecord) { s.selectedCore.Load.GoalPhase = 2 }},
		{name: "unpublished", change: func(_ *activityInstance, s *Session, _ *StorySenseRecord) { s.selectedCore.Published = false }},
	} {
		t.Run(test.name, func(t *testing.T) {
			runtime, err := game.OpenDefinition(t.Context(), t.Name(), "owner", game.Definition{Activity: "roi-monitor-contract", Source: `(function(ctx) {
                ctx.on("activity.created", function() { ctx.state.scene="slice-152"; ctx.state.sceneEpoch=2; ctx.state.observationEpoch=3; ctx.state.interactionRevision=2; ctx.state.stageIndex=0; ctx.state.accepted=0; });
                ctx.on("roi.monitor", function(event) { if(event.count>0) ctx.state.accepted++; ctx.state.monitorClock=event.atUnixMilli; });
            })`}, nil)
			if err != nil {
				t.Fatal(err)
			}
			if err := runtime.Dispatch(t.Context(), game.Event{ID: "create", Type: "activity.created"}); err != nil {
				t.Fatal(err)
			}
			key := StorySensorKey{0xde5cc722, 28, 51}
			record := StorySenseRecord{Sensor: key, Sequence: 4, NativeFields: map[int]uint64{0: 1, 1: 1, 2: 0x80000001, 3: 0x80000002}}
			core := &selectedAccountCore{Role: SelectedAccountPrimaryStream, Catalog: chapter.Catalog, Published: true, ClientSceneInitialized: true,
				Story: &storyMissionState{Started: true}, MissionAuthority: map[StorySensorKey]missionSensorState{key: PlayerMonitorState{Filter: nullSensorReference(), Unknown08: 2}}}
			player := initialPlayerSensorState(0)
			player.Core = PlayerCore{ContentOrdinal: 19, Unknown08: true, Unknown09: true}
			playerKey := core.primaryPlayerSensorKey()
			core.Senses = map[StorySensorKey]StorySenseRecord{playerKey: {Sensor: playerKey, Sequence: 2, PlayerState: &player}, key: record}
			session := &Session{selectedCoreOwned: true, selectedCore: core, restorationSocket: 1, resourceJoinGeneration: 3}
			session.towerBubble.active = true
			session.towerBubble.current = &bubbleReference{Index: 152, Ordinal: 1}
			activity := &activityInstance{game: runtime, sockets: [4]*Session{session}}
			if test.change != nil {
				test.change(activity, session, &record)
			}
			before := time.Now().UnixMilli()
			if err := chapter.monitorSense(t.Context(), activity, session, StorySenseUpdate{Records: []StorySenseRecord{record}}); err != nil {
				t.Fatal(err)
			}
			want := float64(0)
			if test.want {
				want = 1
			}
			if runtime.Snapshot().State["accepted"] != want {
				t.Fatal("monitor admission ignored native source/owner/publication guard", runtime.Snapshot().State)
			}
			if test.want {
				clock, present := runtime.Snapshot().State["monitorClock"].(float64)
				if !present || clock < float64(before) || clock > float64(time.Now().UnixMilli()) {
					t.Fatal("accepted native monitor omitted its server receipt clock", runtime.Snapshot().State)
				}
			}
		})
	}
}
