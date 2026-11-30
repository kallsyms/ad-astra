package bap

import (
	"os"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestAuthoredStrikePublicObjectUsesOwnedWorldAllocation(t *testing.T) {
	t.Parallel()
	// This hardware object observation supplies the native generation and
	// interaction shape independently of the world-ownership admission checks.
	body, err := os.ReadFile("testdata/interaction-object-sense.bin")
	if err != nil {
		t.Fatal(err)
	}
	sense, err := DecodeStorySense(body)
	if err != nil || len(sense.Records) != 1 {
		t.Fatal("native object fixture", err)
	}
	record := sense.Records[0]
	object, ok := record.ObjectState()
	if !ok {
		t.Fatal("fixture has no object state")
	}
	for _, trial := range []struct {
		name   string
		mutate func(*activityInstance, *Session, *Session)
		want   float64
	}{
		{name: "same admitted activity and map", want: 1},
		{name: "different activity", mutate: func(_ *activityInstance, _, world *Session) { world.activity = &activityInstance{} }},
		{name: "replaced world socket", mutate: func(a *activityInstance, _, _ *Session) { a.sockets[1] = &Session{} }},
		{name: "different character", mutate: func(_ *activityInstance, _, world *Session) { world.selectedCore.Join.Identity.CharacterKey++ }},
		{name: "different source catalog", mutate: func(_ *activityInstance, _, world *Session) { world.selectedCore.Catalog = "moon_world" }},
		{name: "wrong stream role", mutate: func(_ *activityInstance, _, world *Session) { world.selectedCore.Role = SelectedAccountPrimaryStream }},
		{name: "world remains in previous map", mutate: func(a *activityInstance, _, _ *Session) { a.streams[1].current.Index = 24 }},
		{name: "world publication pending", mutate: func(a *activityInstance, _, _ *Session) { a.streams[1].pendingScene = []byte{1} }},
		{name: "primary readmission pending", mutate: func(_ *activityInstance, primary, _ *Session) {
			primary.selectedCore.ResumedMission = true
			primary.selectedCore.Load.GoalPhase = 2
		}},
		{name: "primary has not admitted player", mutate: func(_ *activityInstance, primary, _ *Session) { primary.selectedCore.Senses = nil }},
		{name: "primary scene replaced", mutate: func(_ *activityInstance, primary, _ *Session) { primary.towerBubble.current.Index = 24 }},
		{name: "primary awaits entity purge", mutate: func(_ *activityInstance, primary, _ *Session) { primary.towerBubble.handoff = true }},
		{name: "object allocation replaced", mutate: func(_ *activityInstance, _, world *Session) {
			world.selectedCore.MissionAuthority[record.Sensor] = ObjectInitialState{Enabled: true, Generation: object.Generation + 1}
		}},
		{name: "retired object", mutate: func(_ *activityInstance, _, world *Session) {
			world.selectedCore.MissionAuthority[record.Sensor] = ObjectInitialState{Generation: object.Generation}
		}},
	} {
		t.Run(trial.name, func(t *testing.T) {
			runtime, err := game.OpenDefinition(t.Context(), t.Name(), "owner", game.Definition{
				Activity: "public-object-test", Source: `(function(ctx) {
                    ctx.on("activity.created", function() {
                        ctx.state.scene = "mesa"; ctx.state.sceneEpoch = 2;
                        ctx.state.observationEpoch = 0; ctx.state.observed = 0;
                    });
                    ctx.on("strike.object", function(event) {
                        if (event.name === "console" && event.scene === "mesa" && event.interactionActive)
                            ctx.state.observed++;
                    });
                })`,
			}, nil)
			if err != nil {
				t.Fatal(err)
			}
			if err := runtime.Dispatch(t.Context(), game.Event{ID: "created", Type: "activity.created"}); err != nil {
				t.Fatal(err)
			}
			primaryCore := &selectedAccountCore{Role: SelectedAccountPrimaryStream, ClientSceneInitialized: true,
				Story: &storyMissionState{Started: true}, Join: SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{CharacterKey: 9}}}
			player := initialPlayerSensorState(0)
			player.Core = PlayerCore{ContentOrdinal: 4, Unknown08: true, Unknown09: true}
			playerKey := primaryCore.primaryPlayerSensorKey()
			primaryCore.Senses = map[StorySensorKey]StorySenseRecord{playerKey: {Sensor: playerKey, Sequence: 3, PlayerState: &player}}
			primary := &Session{restorationSocket: 1, selectedCore: primaryCore}
			primary.towerBubble.current = &bubbleReference{Index: 32}
			world := &Session{restorationSocket: 2, selectedCore: &selectedAccountCore{
				Role: SelectedAccountCurrentWorldStream, Catalog: "mars_world", ClientSceneInitialized: true,
				Join:             SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{CharacterKey: 9}},
				MissionAuthority: map[StorySensorKey]missionSensorState{record.Sensor: ObjectInitialState{Enabled: true, Generation: object.Generation}},
			}}
			activity := &activityInstance{kind: "public-object-test", game: runtime, sockets: [4]*Session{primary, world}}
			world.activity = activity
			activity.streams[1].current = &bubbleReference{Index: 32}
			scene := resolvedStrikeScene{authoredStrikeScene: authoredStrikeScene{ID: "mesa", Index: 32},
				bindings: map[StorySensorKey]resolvedStrikeBinding{record.Sensor: {key: record.Sensor,
					authoredStrikeBinding: authoredStrikeBinding{ID: "console", Family: 4, Role: 2, Catalog: "mars_world"}}}}
			if trial.mutate != nil {
				trial.mutate(activity, primary, world)
			}
			for range 2 {
				if err := activity.authoredStrikeInput(t.Context(), world, SelectedAccountRequest{Kind: SAKind06, Body: body},
					map[int32]resolvedStrikeScene{32: scene}); err != nil {
					t.Fatal(err)
				}
			}
			if got := runtime.Snapshot().State["observed"]; got != trial.want {
				t.Fatalf("accepted world observations=%v, want %v", got, trial.want)
			}
		})
	}
}
