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

// The unchanged seven native requests pass through committed core feedback,
// actual Shield policy and its production projection. Fixed actor destruction
// opens Hold once; it neither finishes the strike nor supplies player credit.
func TestShieldBrothersNativeTankDestructionOpensHoldOnceWithoutPlayerCredit(t *testing.T) {
	t.Parallel()
	for _, failPublication := range []bool{false, true} {
		t.Run(fmt.Sprintf("publication_retry=%t", failPublication), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
			defer cancel()
			store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "shield.sqlite"), "tower-solo-gold")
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
			selection := installedStrikeActivities[291].Selection
			policy := shieldBrothersDefinition()
			definition := game.ShieldBrothersDefinition()
			definition.ActivityHash = selection.ActivityHash
			const instanceID = "shield-native-tank-destruction"
			runtime, err := game.OpenDefinition(ctx, instanceID, account.ID+"/"+character.ID, definition, store)
			if err != nil {
				t.Fatal(err)
			}
			for _, event := range []game.Event{
				{ID: "ready", Type: "activity.ready"},
				{ID: "hold", Type: "strike.scene.ready", Data: map[string]any{"id": "hold", "epoch": 0, "observationEpoch": 0}},
			} {
				if err := runtime.Dispatch(ctx, event); err != nil {
					t.Fatal(err)
				}
			}
			if state := runtime.Snapshot().State; state["scene"] != "hold" || state["phase"] != "tank" {
				t.Fatal("production state machine did not admit Hold", state)
			}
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
			hold, err := destinationPackageScene(policy.Catalog, 96)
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
			if err := policy.Checkpoints.Reset(primary.selectedCore, "hold"); err != nil {
				t.Fatal(err)
			}
			key := StorySensorKey{shieldHold, 2, 29}
			primary.selectedCore.MissionAuthority[key] = ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(1))}
			primary.towerBubble.current = &bubbleReference{Index: 96, Hash: EmptyDefinitionHash}
			primary.towerBubble.purgeReceived = true
			admitStrikePresentationSceneForTest(t, primary)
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
			scenes, err := shieldBrothersSpec().resolve()
			if err != nil {
				t.Fatal(err)
			}
			published := make(map[string]int)
			project := policy.Adapter.Project
			publicationError := errors.New("test: Hold publication interrupted")
			failed := false
			policy.Adapter.Project = func(ctx context.Context, instance *activityInstance, command game.Command, state map[string]any) error {
				if failPublication && !failed && command.Type == "encounter.activate" && command.Objective == "hold_open" {
					failed = true
					return publicationError
				}
				if err := project(ctx, instance, command, state); err != nil {
					return err
				}
				published[command.Type+"/"+command.Objective]++
				return nil
			}
			fixture := loadTankDestructionFixture(t)
			for index := range fixture.Frames {
				request := tankFixtureRequest(t, fixture, index)
				request.ServiceToken = primary.serviceToken
				if request.Kind == SAKind06 {
					if _, err := primary.destinationCoreSensorFeedback(request); err != nil {
						t.Fatalf("native frame%d commit: %v", index, err)
					}
				}
				err := activity.authoredStrikeInput(ctx, primary, request, scenes)
				if failPublication && index == 6 {
					if !errors.Is(err, publicationError) {
						t.Fatal("failed projection was not retained for retry", err)
					}
				} else if err != nil {
					t.Fatalf("native frame%d: %v", index, err)
				}
				state := runtime.Snapshot().State
				if index < 6 && (state["tankComplete"] != false || state["phase"] != "tank") {
					t.Fatal("tank advanced before native retirement sequence119", index, state)
				}
			}
			if err := activity.drain(ctx); err != nil {
				t.Fatal("retained publication retry", err)
			}
			doorKey := earnedCheckpointSensor(t, policy.Catalog, shieldHoldDoors, "deck_door_device", 22)
			door := primary.selectedCore.MissionAuthority[doorKey].(DeviceControllerState)
			if door.Channels[0].Target != 1 {
				t.Fatal("corroborated destruction did not open the actual Hold exit", door)
			}
			for _, index := range []int{5, 6, 5, 6} {
				request := tankFixtureRequest(t, fixture, index)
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
			if state["tankComplete"] != true || state["phase"] != "travel" || state["completed"] != false ||
				!reflect.DeepEqual(statsBefore, state["stats"]) || activity.resultsScheduled || len(runtime.Snapshot().Pending) != 0 {
				t.Fatal("tank destruction changed completion/player stats or retained commands", state)
			}
			if !reflect.DeepEqual(door, primary.selectedCore.MissionAuthority[doorKey]) ||
				!reflect.DeepEqual(published, map[string]int{"objective.activate/deck": 1, "encounter.activate/hold_open": 1, "encounter.activate/presentation/tank-clear": 1}) {
				t.Fatal("duplicate destruction changed projection or emitted player/quest credit", published)
			}
			if _, found, err := store.ActivityAwardReceipt(ctx, instanceID, "mission-complete", character.ID); err != nil || found {
				t.Fatal("tank destruction manufactured a strike reward", found, err)
			}
		})
	}
}
