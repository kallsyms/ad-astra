package bap

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

// The ten unchanged native requests pass through committed core feedback and
// actual Shadow policy/projection. Walker destruction opens Chase once; it
// neither finishes the strike nor manufactures player credit or rewards.
func TestShadowWalkerNativeDestructionOpensChaseOnceWithoutPlayerCredit(t *testing.T) {
	t.Parallel()
	for _, failPublication := range []bool{false, true} {
		t.Run(fmt.Sprintf("publication_retry=%t", failPublication), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
			defer cancel()
			store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "shadow.sqlite"), "tower-solo-gold")
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			account, character, err := store.SelectedAccount(ctx)
			if err != nil {
				t.Fatal(err)
			}
			const characterKey uint64 = 0x2000000011f35ec8
			// Align only this disposable DB fixture with the captured character;
			// the independent native schema bodies remain unchanged.
			if _, err := store.DB().ExecContext(ctx, "UPDATE characters SET runtime_key_hex=? WHERE id=?",
				fmt.Sprintf("%016x", characterKey), character.ID); err != nil {
				t.Fatal(err)
			}
			character, err = store.Character(ctx, character.ID)
			if err != nil {
				t.Fatal(err)
			}
			selection := installedStrikeActivities[305].Selection
			policy := shadowThiefDefinition()
			definition := game.ShadowThiefDefinition()
			definition.ActivityHash = selection.ActivityHash
			const instanceID = "shadow-native-walker-destruction"
			runtime, err := game.OpenDefinition(ctx, instanceID, account.ID+"/"+character.ID, definition, store)
			if err != nil {
				t.Fatal(err)
			}
			prepareShadowNativeWalkerEncounter(t, runtime)
			if err := runtime.Drain(ctx, func(game.Command) error { return nil }); err != nil {
				t.Fatal(err)
			}
			statsBefore := runtime.Snapshot().State["stats"]
			server := &Server{Store: store, Registry: NewRegistry()}
			activity := &activityInstance{id: instanceID, owner: account.ID + "/" + character.ID,
				kind: policy.Kind, policy: &policy, selection: selection, game: runtime,
				startedAt: time.Now().Add(-time.Minute)}
			main := &Session{id: "main", role: "main", server: server, activity: activity,
				outbound: make(chan outboundBatch, 8), cryptoReady: true,
				crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
			publishInitialMissionLevelForTest(t, main, account, character)
			primary := &Session{id: "primary", role: "activity", server: server, activity: activity,
				outbound: make(chan outboundBatch, 8), restorationSocket: 1,
				selectedCoreOwned: true, serviceToken: [8]byte{1}}
			hold, err := destinationPackageScene(policy.Catalog, 56)
			if err != nil {
				t.Fatal(err)
			}
			layout, err := destinationAdmissionLayout(hold)
			if err != nil {
				t.Fatal(err)
			}
			primary.selectedCore = &selectedAccountCore{Catalog: policy.Catalog, Selection: selection,
				Role: SelectedAccountPrimaryStream, ClientSceneInitialized: true, Published: true,
				Definition: policy.Global, Admission: &layout, PlayerCharacterKey: characterKey,
				Join: SelectedAccountJoin{ServiceToken: binary.BigEndian.Uint64(primary.serviceToken[:]),
					Identity: SelectedAccountJoinIdentity{CharacterKey: characterKey}}}
			if err := policy.Checkpoints.Reset(primary.selectedCore, "ketch"); err != nil {
				t.Fatal(err)
			}
			key := StorySensorKey{shadowKetch, 2, 98}
			primary.selectedCore.MissionAuthority[key] = ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(1))}
			primary.towerBubble.current = &bubbleReference{Index: 56, Hash: EmptyDefinitionHash}
			primary.towerBubble.purgeReceived = true
			activity.sockets[0] = primary
			if _, err := main.resourceActivity.selectActivity(selection); err != nil {
				t.Fatal(err)
			}
			primary.resourceJoinGeneration = main.resourceActivity.Generation
			main.resourceActivity.admit(primary.resourceJoinGeneration, primary.selectedCore.Join.ServiceToken, 0)
			main.resourceActivity.prepare(primary.resourceJoinGeneration, primary.selectedCore.Join.ServiceToken)
			server.Registry.register(main)
			server.Registry.register(primary)
			for _, session := range []*Session{main, primary} {
				go func() {
					for {
						select {
						case batch := <-session.outbound:
							if batch.done != nil {
								batch.done <- nil
							}
						case <-ctx.Done():
							return
						}
					}
				}()
			}
			scenes, err := shadowThiefSpec().resolve()
			if err != nil {
				t.Fatal(err)
			}
			published := make(map[string]int)
			project := policy.Adapter.Project
			publicationError := errors.New("test: Walker publication interrupted")
			failed := false
			policy.Adapter.Project = func(ctx context.Context, instance *activityInstance, command game.Command, state map[string]any) error {
				if failPublication && !failed && command.Type == "encounter.activate" && command.Objective == "walker-cleared" {
					failed = true
					return publicationError
				}
				if err := project(ctx, instance, command, state); err != nil {
					return err
				}
				published[command.Type+"/"+command.Objective]++
				return nil
			}
			fixture := loadShadowWalkerTerminalFixture(t)
			for index := range fixture.Frames {
				request := shadowWalkerFixtureRequest(t, fixture, index)
				request.ServiceToken = primary.serviceToken
				if request.Kind == SAKind06 {
					if _, err := primary.destinationCoreSensorFeedback(request); err != nil {
						t.Fatalf("native frame%d commit: %v", index, err)
					}
				}
				err := activity.authoredStrikeInput(ctx, primary, request, scenes)
				if failPublication && index == 9 {
					if !errors.Is(err, publicationError) {
						t.Fatal("failed projection was not retained for retry", err)
					}
				} else if err != nil {
					t.Fatalf("native frame%d: %v", index, err)
				}
				state := runtime.Snapshot().State
				if index < 9 && (state["walkerComplete"] != false || state["phase"] != "walker") {
					t.Fatal("Walker advanced before native retirement sequence388", index, state)
				}
			}
			if err := activity.drain(ctx); err != nil {
				t.Fatal("retained publication retry", err)
			}
			doorKey := earnedCheckpointSensor(t, policy.Catalog, shadowMission, "phase_moonbay_tank.bay_exit_door_object", 4)
			door := primary.selectedCore.MissionAuthority[doorKey].(ObjectInitialState)
			if door.Arguments[0].Fields.Channel2Target != 1 {
				t.Fatal("corroborated destruction did not open the actual Walker exit", door)
			}
			for _, index := range []int{8, 9, 8, 9} {
				request := shadowWalkerFixtureRequest(t, fixture, index)
				request.ServiceToken = primary.serviceToken
				if request.Kind == SAKind06 {
					if _, err := primary.destinationCoreSensorFeedback(request); err != nil {
						t.Fatal("duplicate native getter commit", err)
					}
				}
				if err := activity.authoredStrikeInput(ctx, primary, request, scenes); err != nil {
					t.Fatal("duplicate native delivery", err)
				}
			}
			state := runtime.Snapshot().State
			if state["walkerComplete"] != true || state["phase"] != "chase" || state["completed"] != false ||
				!reflect.DeepEqual(statsBefore, state["stats"]) || activity.resultsScheduled || len(runtime.Snapshot().Pending) != 0 {
				t.Fatal("tank destruction changed completion/player stats or retained commands", state)
			}
			if !reflect.DeepEqual(door, primary.selectedCore.MissionAuthority[doorKey]) ||
				!reflect.DeepEqual(published, map[string]int{"objective.activate/chase": 1, "encounter.activate/walker-cleared": 1, "encounter.activate/chase": 1}) {
				t.Fatal("duplicate destruction changed projection or emitted player/quest credit", published)
			}
			if _, found, err := store.ActivityAwardReceipt(ctx, instanceID, "mission-complete", character.ID); err != nil || found {
				t.Fatal("tank destruction manufactured a strike reward", found, err)
			}
		})
	}
}

// Earlier traversal/cohort prerequisites use production events. Only Walker's
// actual native packets establish its destruction; this setup never kills it.
func prepareShadowNativeWalkerEncounter(t *testing.T, runtime *game.Instance) {
	t.Helper()
	serial := 0
	send := func(kind string, data map[string]any) {
		t.Helper()
		serial++
		if data == nil {
			data = map[string]any{}
		}
		state := runtime.Snapshot().State
		data["scene"], data["epoch"], data["observationEpoch"] = state["scene"], state["sceneEpoch"], state["observationEpoch"]
		data["sequence"] = serial
		if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprintf("prerequisite/%d", serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	clear := func(names ...string) {
		t.Helper()
		for _, name := range names {
			send("strike.squad", map[string]any{"name": name, "generation": 1, "authorityGeneration": 1,
				"quota": []int{1}, "consumedByTemplate": []int{1}})
		}
	}
	observe := func(name string, vitality int) {
		t.Helper()
		send("strike.actor", map[string]any{"name": name, "generation": 1, "authorityGeneration": 1,
			"bodyVitality": vitality, "retired": false})
	}
	send("activity.created", nil)
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "launch-tubes"})
	send("strike.scene.ready", map[string]any{"id": "warrens"})
	clear("sq_captain", "sq_vandals_right", "sq_sniper_rock", "sq_vandal_sword_left", "sq_vandal_sword_right")
	observe("warrens-taniks", 14)
	observe("warrens-taniks", 10)
	send("strike.scene.ready", map[string]any{"id": "ketch"})
	observe("eye-taniks", 12)
	observe("eye-taniks", 9)
	clear("sq_eye_capt_bouncer", "sq_eye_shock_vandals", "sq_eye_dagger_dregs")
	send("strike.observation.restarted", nil)
	send("strike.observation.restarted", nil)
	state := runtime.Snapshot().State
	if state["phase"] != "walker" || state["scene"] != "ketch" || state["sceneEpoch"] != float64(3) ||
		state["observationEpoch"] != float64(2) || state["eyeComplete"] != true || state["boardingEarned"] != true || state["walkerComplete"] != false {
		t.Fatal("production prerequisites did not reach the recorded Walker encounter", state)
	}
}
