package bap

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestAuthoredStrikeNativeInitialReferenceUsesCommittedSlice(t *testing.T) {
	t.Parallel()
	const source = "testdata/research/rpcs3/analysis/20261008-strike-trials/nexus-initial-readiness.jsonl"
	frame := loadFixtureBAPFrameForTest(t, source, MsgSelectedAccountReq, 286)
	request, err := ParseSelectedAccountRequest(frame.Payload)
	if err != nil {
		t.Fatal(err)
	}
	authority, ok := decodeWorldAuthority(request.Body)
	if !ok || authority.Current == nil {
		t.Fatal("native admission lacks its committed current reference")
	}
	scenes, err := nexusSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	scene := scenes[authority.Current.Index]
	core := &selectedAccountCore{Definition: nexusDefinition().Global}
	current := authority.Current.bubbleReference
	if !authoredStrikeSceneMatches(core, &current, scene) {
		t.Fatal("native initial reference rejected the admitted spawn-group hash")
	}
	for _, order := range []int{307, 348} {
		frame := loadFixtureBAPFrameForTest(t, source, MsgSelectedAccountReq, order)
		request, err := ParseSelectedAccountRequest(frame.Payload)
		if err != nil {
			t.Fatal(err)
		}
		update, err := DecodeStorySense(request.Body)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, record := range update.Records {
			if record.PlayerState != nil {
				found = record.PlayerState.Core.ContentOrdinal == current.Index>>3
			}
		}
		if !found {
			t.Fatal("native player readiness does not belong to the admitted map")
		}
	}
	current.Hash++
	if !authoredStrikeSceneMatches(core, &current, scene) {
		t.Fatal("spawn group was confused with scenario state identity")
	}
	current.Index++
	if authoredStrikeSceneMatches(core, &current, scene) {
		t.Fatal("a different authored state was accepted")
	}
}

// The first native Pits/Nexus trials sent player readiness before the entity
// handshake. A ready player need not change a local encounter sensor again.
func TestAuthoredStrikeSceneReadinessRetainsEarlyPlayerFeedback(t *testing.T) {
	t.Parallel()
	for _, trial := range []struct {
		name   string
		change func(*Session)
		ready  bool
	}{
		{name: "initial scene has no purge", ready: true},
		{name: "source handoff awaits purge", change: func(s *Session) { s.towerBubble.handoff = true }},
		{name: "scene publication pending", change: func(s *Session) { s.towerBubble.pendingScene = []byte{1} }},
		{name: "withdrawn scene", change: func(s *Session) { s.towerBubble.current.Ordinal = -1 }},
		{name: "different spawn group in committed scene", ready: true, change: func(s *Session) { s.towerBubble.current.Hash++ }},
		{name: "different authored state", change: func(s *Session) { s.towerBubble.current.Index++ }},
		{name: "not initialized", change: func(s *Session) { s.selectedCore.ClientSceneInitialized = false }},
		{name: "startup not acknowledged", change: func(s *Session) { s.selectedCore.Story.Started = false }},
		{name: "completed readmission spawn", ready: true, change: func(s *Session) {
			s.selectedCore.ResumedMission, s.selectedCore.ResumedScene = true, 32
			s.selectedCore.Load.Goal = WorldLoadReference{Unknown00: 2, Index: 32, Hash: EmptyDefinitionHash}
			s.towerBubble.current.Hash = EmptyDefinitionHash
		}},
		{name: "readmission load still pending", change: func(s *Session) {
			s.selectedCore.ResumedMission, s.selectedCore.ResumedScene = true, 32
			s.selectedCore.Load.Goal = WorldLoadReference{Unknown00: 2, Index: 32, Hash: EmptyDefinitionHash}
			s.selectedCore.Load.GoalPhase = 2
			s.towerBubble.current.Hash = EmptyDefinitionHash
		}},
		{name: "player remains in old map", change: func(s *Session) {
			s.selectedCore.Senses[s.selectedCore.primaryPlayerSensorKey()].PlayerState.Core.ContentOrdinal--
		}},
	} {
		t.Run(trial.name, func(t *testing.T) {
			runtime, err := game.OpenDefinition(t.Context(), t.Name(), "owner", game.Definition{
				Activity: "scene-test", Source: `(function(ctx) {
                    ctx.on("activity.created", function() {
                        ctx.state.scene = ""; ctx.state.sceneEpoch = 0;
                        ctx.state.observationEpoch = 0; ctx.state.arrivals = 0;
                    });
                    ctx.on("strike.scene.ready", function(event) {
                        ctx.state.scene = event.id; ctx.state.sceneEpoch++;
                        ctx.state.arrivals++;
                    });
                })`,
			}, nil)
			if err != nil {
				t.Fatal(err)
			}
			if err := runtime.Dispatch(t.Context(), game.Event{ID: "create", Type: "activity.created"}); err != nil {
				t.Fatal(err)
			}
			core := &selectedAccountCore{Role: SelectedAccountPrimaryStream, ClientSceneInitialized: true,
				Story: &storyMissionState{Started: true}}
			player := initialPlayerSensorState(0)
			player.Core = PlayerCore{ContentOrdinal: 4, Unknown08: true, Unknown09: true}
			key := core.primaryPlayerSensorKey()
			core.Senses = map[StorySensorKey]StorySenseRecord{key: {Sensor: key, Sequence: 2, PlayerState: &player}}
			session := &Session{selectedCore: core, restorationSocket: 1}
			session.towerBubble.current = &bubbleReference{Index: 32, Hash: 0x1234}
			activity := &activityInstance{kind: "scene-test", game: runtime, sockets: [4]*Session{session}}
			scenes := map[int32]resolvedStrikeScene{32: {authoredStrikeScene: authoredStrikeScene{ID: "arena", Index: 32}}}
			if trial.change != nil {
				trial.change(session)
			}
			for range 2 {
				if err := activity.reconcileAuthoredStrikeScene(t.Context(), session, scenes); err != nil {
					t.Fatal(err)
				}
			}
			want := float64(0)
			if trial.ready {
				want = 1
			}
			if got := runtime.Snapshot().State["arrivals"]; got != want {
				t.Fatalf("arrivals=%v, want %v", got, want)
			}
			if trial.name == "source handoff awaits purge" {
				// The ownership machine acknowledges the claim; no second C06 is
				// needed and this does not fabricate a player/controller report.
				session.towerBubble.purgeReceived = true
				if err := activity.reconcileAuthoredStrikeScene(t.Context(), session, scenes); err != nil {
					t.Fatal(err)
				}
				if got := runtime.Snapshot().State["arrivals"]; got != float64(1) {
					t.Fatalf("retained readiness lost after purge: %v", got)
				}
			}
		})
	}
}

func TestAuthoredStrikeNativePrivateCrossingAdvancesScene(t *testing.T) {
	t.Parallel()
	const source = "testdata/research/rpcs3/analysis/20261008-strike-trials/pits-gatehouse-crossing.jsonl"
	requestAt := func(order int) SelectedAccountRequest {
		frame := loadFixtureBAPFrameForTest(t, source, MsgSelectedAccountReq, order)
		request, err := ParseSelectedAccountRequest(frame.Payload)
		if err != nil {
			t.Fatal(err)
		}
		return request
	}
	authority, ok := decodeWorldAuthority(requestAt(1033).Body)
	if !ok || authority.Current == nil {
		t.Fatal("missing native committed reference")
	}
	update, err := DecodeStorySense(requestAt(1044).Body)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Role: SelectedAccountPrimaryStream, ClientSceneInitialized: true,
		Story: &storyMissionState{Started: true}, Senses: map[StorySensorKey]StorySenseRecord{}}
	for _, record := range update.Records {
		core.Senses[record.Sensor] = record
	}
	scenes, err := summoningPitsSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "owner", game.Definition{
		Activity: "native-crossing-test", Source: `(function(ctx) {
            ctx.on("activity.created", function() {
                ctx.state.scene = "route-2"; ctx.state.sceneEpoch = 1;
                ctx.state.observationEpoch = 0; ctx.state.arrivals = 0;
            });
            ctx.on("strike.scene.ready", function(event) {
                ctx.state.scene = event.id; ctx.state.sceneEpoch++;
                ctx.state.arrivals++;
            });
        })`,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.Dispatch(t.Context(), game.Event{ID: "create", Type: "activity.created"}); err != nil {
		t.Fatal(err)
	}
	session := &Session{selectedCore: core, restorationSocket: 1}
	current := authority.Current.bubbleReference
	session.towerBubble.current = &current
	activity := &activityInstance{kind: "native-crossing-test", game: runtime, sockets: [4]*Session{session}}
	for range 2 {
		if err := activity.reconcileAuthoredStrikeScene(t.Context(), session, scenes); err != nil {
			t.Fatal(err)
		}
	}
	state := runtime.Snapshot().State
	if state["scene"] != "gatehouse" || state["arrivals"] != float64(1) {
		t.Fatalf("native crossing did not arrive once: %+v", state)
	}
}
