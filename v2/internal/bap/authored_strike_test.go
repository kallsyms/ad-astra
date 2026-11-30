package bap

import (
	"context"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestAuthoredStrikeStartupPublishesPlayingWithoutReplacingInsertion(t *testing.T) {
	t.Parallel()
	const catalog = "will-of-crota"
	key := StorySensorKey{storyCommonRegistry, 16, 3}
	lifetime := willOfCrotaLifetime(3)
	lifetime.Phase = ActivityLifetimeInitial
	core := &selectedAccountCore{Catalog: catalog, MissionAuthority: map[StorySensorKey]missionSensorState{key: lifetime}}
	activity := &activityInstance{kind: catalog}
	session := &Session{selectedCore: core, selectedCoreOwned: true, activity: activity,
		restorationSocket: 1, outbound: make(chan outboundBatch, 1)}
	activity.sockets[0] = session
	adapter := (authoredStrikeSpec{Effects: func(command game.Command, _ map[string]any) ([]storySensorCommand, error) {
		return nil, fmt.Errorf("startup unexpectedly reached encounter effects: %s", command.Type)
	}}).adapter()
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- adapter.Project(ctx, activity, game.Command{Type: "activity.player-ready"}, nil)
	}()
	select {
	case batch := <-session.outbound:
		batch.done <- nil
	case <-ctx.Done():
		t.Fatal("startup did not publish the playing lifetime")
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	want := lifetime
	want.Phase = ActivityLifetimePlaying
	if got := core.MissionAuthority[key].(ActivityLifetimeState); !reflect.DeepEqual(got, want) {
		t.Fatalf("startup lost authored insertion/phase: %+v, want %+v", got, want)
	}
	if err := adapter.Project(ctx, activity, game.Command{Type: "activity.opening-objective"}, nil); err != nil {
		t.Fatal(err)
	}
	if len(session.outbound) != 0 {
		t.Fatal("generic opening effect emitted an objective ahead of mission script")
	}
}

func TestAuthoredStrikeRetirementPreservesCohortAndRejectsOldWitness(t *testing.T) {
	t.Parallel()
	scenes, err := willOfCrotaSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	var binding resolvedStrikeBinding
	for _, candidate := range scenes[72].bindings {
		if candidate.ID == "sq_fallen_initial01" {
			binding = candidate
		}
	}
	if binding.ID == "" {
		t.Fatal("independent package binding absent")
	}
	for _, trial := range []struct {
		name, scene string
		generation  float64
		wantClear   bool
	}{
		{name: "current cleared cohort", scene: "terrestrial", generation: 7, wantClear: true},
		{name: "old authority generation", scene: "terrestrial", generation: 6},
		{name: "another scene", scene: "jovian", generation: 7},
	} {
		t.Run(trial.name, func(t *testing.T) {
			demand := missionRoutedSquadState(SensorReference{willTerrestrial, 3, 0}, 10, 8, []int16{2, 2})
			demand.Generation = resourcePointer(uint32(7))
			core := &selectedAccountCore{Catalog: "will-of-crota", MissionAuthority: map[StorySensorKey]missionSensorState{binding.key: demand}}
			activity := &activityInstance{sockets: [4]*Session{{selectedCore: core}}}
			snapshot := map[string]any{"scene": trial.scene, "squads": map[string]any{
				binding.ID: map[string]any{"cleared": true, "authorityGeneration": trial.generation},
			}}
			commands, err := activity.authoredStrikeRetireCommands(snapshot, scenes)
			if err != nil {
				t.Fatal(err)
			}
			if (len(commands) == 1) != trial.wantClear {
				t.Fatalf("retirement commands=%d, want clear=%v", len(commands), trial.wantClear)
			}
			for _, command := range commands {
				if command.Restart {
					t.Fatal("quota retirement must not restart the actor cohort")
				}
				if _, _, err := core.applyMissionSensorCommand(binding.key, command.State, command.Restart, 1); err != nil {
					t.Fatal(err)
				}
			}
			got := core.MissionAuthority[binding.key].(SquadSensorState)
			if *got.Generation != 7 || !reflect.DeepEqual(got.AIObjective, demand.AIObjective) ||
				!reflect.DeepEqual(got.ObjectiveAttachment, demand.ObjectiveAttachment) {
				t.Fatal("retirement changed the authored route or cohort identity")
			}
			if trial.wantClear {
				if !reflect.DeepEqual(*got.DesiredMemberCounts, []int16{0, 0}) {
					t.Fatal("cleared cohort could respawn from retained demand")
				}
				repeated, err := activity.authoredStrikeRetireCommands(snapshot, scenes)
				if err != nil || len(repeated) != 0 {
					t.Fatal("duplicate clear was not idempotent", err)
				}
			} else if !reflect.DeepEqual(*got.DesiredMemberCounts, []int16{2, 2}) {
				t.Fatal("unowned witness erased the live cohort")
			}
		})
	}
}

// A real Crota terminal incident exercises the shared fixed-actor admission.
// The adapter must remain independent of that mission's particular script.
func TestAuthoredStrikeRejectsUnownedAndAmbiguousBossDeaths(t *testing.T) {
	t.Parallel()
	frame := loadFixtureBAPFrameForTest(t, "captures/rpcs3/analysis/20261007-crota-review/crota-terminal-kill-feedback.jsonl", MsgSelectedAccountReq, 2698)
	request, err := ParseSelectedAccountRequest(frame.Payload)
	if err != nil {
		t.Fatal(err)
	}
	const character uint64 = 0x2000000011f35ec8
	actor := StorySensorKey{0xcbf226c5, 2, 10}
	other := StorySensorKey{0xcbf226c5, 2, 11}
	for _, trial := range []struct {
		name   string
		mutate func(*Session, *resolvedStrikeScene)
		want   float64
	}{
		{name: "owned terminal incident only once", want: 1},
		{name: "another character", mutate: func(s *Session, _ *resolvedStrikeScene) { s.selectedCore.Join.Identity.CharacterKey++ }},
		{name: "preload", mutate: func(s *Session, _ *resolvedStrikeScene) { s.towerBubble.pendingScene = []byte{1} }},
		{name: "wrong authored state", mutate: func(s *Session, _ *resolvedStrikeScene) { s.towerBubble.current.Index++ }},
		{name: "scene not initialized", mutate: func(s *Session, _ *resolvedStrikeScene) { s.selectedCore.ClientSceneInitialized = false }},
		{name: "retired boss", mutate: func(s *Session, _ *resolvedStrikeScene) {
			s.selectedCore.MissionAuthority[actor] = ActorSensorState{Generation: resourcePointer(uint32(4))}
		}},
		{name: "another fixed member", mutate: func(_ *Session, scene *resolvedStrikeScene) {
			binding := scene.bindings[actor]
			binding.MemberNameHash++
			scene.bindings[actor] = binding
		}},
		{name: "ambiguous introduction and final boss", mutate: func(s *Session, scene *resolvedStrikeScene) {
			s.selectedCore.MissionAuthority[other] = s.selectedCore.MissionAuthority[actor]
			scene.bindings[other] = resolvedStrikeBinding{authoredStrikeBinding: authoredStrikeBinding{ID: "introduction", Family: 2, CombatantHash: 0x91f04fce}, key: other, MemberNameHash: 0x5cfe4c22}
		}},
	} {
		t.Run(trial.name, func(t *testing.T) {
			definition := game.Definition{Activity: "binding-test", Source: `(function(ctx) {
                ctx.on("activity.created", function() {
                    ctx.state.scene = "arena"; ctx.state.sceneEpoch = 7;
                    ctx.state.observationEpoch = 0; ctx.state.deaths = 0;
                });
                ctx.on("strike.actor.killed", function(event) {
                    if (event.name === "boss" && event.epoch === 7 && event.authorityGeneration === 4)
                        ctx.state.deaths++;
                });
            })`}
			runtime, err := game.OpenDefinition(t.Context(), t.Name(), "owner", definition, nil)
			if err != nil {
				t.Fatal(err)
			}
			if err := runtime.Dispatch(t.Context(), game.Event{ID: "create", Type: "activity.created"}); err != nil {
				t.Fatal(err)
			}
			session := &Session{restorationSocket: 1, selectedCore: &selectedAccountCore{
				Role: SelectedAccountPrimaryStream, ClientSceneInitialized: true,
				Join:             SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{CharacterKey: character}},
				MissionAuthority: map[StorySensorKey]missionSensorState{actor: ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(4))}},
			}}
			session.towerBubble.current = &bubbleReference{Index: 32, Hash: 0x1234}
			session.towerBubble.purgeReceived = true
			scene := resolvedStrikeScene{authoredStrikeScene: authoredStrikeScene{ID: "arena", Index: 32},
				bindings: map[StorySensorKey]resolvedStrikeBinding{actor: {authoredStrikeBinding: authoredStrikeBinding{ID: "boss", Family: 2, CombatantHash: 0x91f04fce}, key: actor, MemberNameHash: 0x5cfe4c22}}}
			if trial.mutate != nil {
				trial.mutate(session, &scene)
			}
			activity := &activityInstance{kind: "binding-test", game: runtime, sockets: [4]*Session{session}}
			for range 2 {
				if err := activity.authoredStrikeInput(t.Context(), session, request, map[int32]resolvedStrikeScene{32: scene}); err != nil {
					t.Fatal(err)
				}
			}
			if got := runtime.Snapshot().State["deaths"]; got != trial.want {
				t.Fatalf("accepted terminal incidents=%v, want %v", got, trial.want)
			}
		})
	}
}
