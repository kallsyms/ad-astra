package bap

import (
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

// Real captured approach incidents remain distinct from the boss-room gate.
// The actual production projector retires Chase and opens its existing door
// in one earned effect; an interrupted publication retains that effect.
func TestShadowChaseRetreatOpensDepotBeforeFinalRoom(t *testing.T) {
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
			const instanceID = "shadow-earned-chase-depot"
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
			// This fixture begins after scene admission; the retained Walker
			// capture starts inside combat and omits that earlier boundary.
			admitStrikePresentationSceneForTest(t, primary)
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

			walker := loadShadowWalkerTerminalFixture(t)
			for index := range walker.Frames {
				request := shadowWalkerFixtureRequest(t, walker, index)
				request.ServiceToken = primary.serviceToken
				if request.Kind == SAKind06 {
					if _, err := primary.destinationCoreSensorFeedback(request); err != nil {
						t.Fatal(err)
					}
				}
				if err := activity.authoredStrikeInput(ctx, primary, request, scenes); err != nil {
					t.Fatal(err)
				}
			}
			depotKey := earnedCheckpointSensor(t, policy.Catalog, shadowMission,
				"phase_moonbay_chase.depot_entrance_door_object", 4)
			before := primary.selectedCore.MissionAuthority[depotKey].(ObjectInitialState)
			if before.Arguments[0].Fields.Channel2Target != 0 {
				t.Fatal("depot opened before Chase retreat", before)
			}
			published := map[string]int{}
			project := policy.Adapter.Project
			publicationError := errors.New("test: earned Chase retreat publication interrupted")
			failed := false
			policy.Adapter.Project = func(ctx context.Context, instance *activityInstance, command game.Command, state map[string]any) error {
				if failPublication && !failed && command.Type == "encounter.activate" && command.Objective == "chase-retreat" {
					failed = true
					return publicationError
				}
				if err := project(ctx, instance, command, state); err != nil {
					return err
				}
				published[command.Type+"/"+command.Objective]++
				return nil
			}
			observeChase := func(id string, sequence, body int) {
				t.Helper()
				state := runtime.Snapshot().State
				err := runtime.Dispatch(ctx, game.Event{ID: id, Type: "strike.actor", Data: map[string]any{
					"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
					"name": "chase-taniks", "generation": 1, "authorityGeneration": 1,
					"sequence": sequence, "bodyVitality": body, "retired": false,
				}})
				if err != nil {
					t.Fatal(err)
				}
			}
			observeChase("native-coarse-baseline", 1, 9)
			if err := activity.drain(ctx); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(before, primary.selectedCore.MissionAuthority[depotKey]) {
				t.Fatal("baseline damage opened depot")
			}
			observeChase("native-coarse-retreat", 2, 8)
			err = activity.drain(ctx)
			if failPublication {
				if !errors.Is(err, publicationError) || len(runtime.Snapshot().Pending) != 1 ||
					!reflect.DeepEqual(before, primary.selectedCore.MissionAuthority[depotKey]) {
					t.Fatal("failed publication changed door or lost earned effect", err, runtime.Snapshot().Pending)
				}
				if err := activity.drain(ctx); err != nil {
					t.Fatal("retry", err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			after := primary.selectedCore.MissionAuthority[depotKey].(ObjectInitialState)
			for _, alias := range []string{"phase_moonbay_pretank.depot_entrance_door_object", "phase_moonbay_boss.depot_entrance_door_object"} {
				key := earnedCheckpointSensor(t, policy.Catalog, shadowMission, alias, 4)
				if primary.selectedCore.MissionAuthority[key].(ObjectInitialState).Enabled {
					t.Fatal("earned depot opening retained an overlapping closed phase spawner", alias)
				}
			}
			if after.Arguments[0].Fields.Channel2Target != 1 ||
				after.Arguments[0].Fields.Channel0Target != before.Arguments[0].Fields.Channel0Target ||
				after.Arguments[0].Fields.Channel2Revision != before.Arguments[0].Fields.Channel2Revision+1 {
				t.Fatal("retreat did not advance only retained depot motion channel", before, after)
			}
			chaseActor := primary.selectedCore.MissionAuthority[StorySensorKey{shadowKetch, 2, 125}].(ActorSensorState)
			finalActor, _ := primary.selectedCore.MissionAuthority[StorySensorKey{shadowKetch, 2, 127}].(ActorSensorState)
			if chaseActor.Enabled || finalActor.Enabled {
				t.Fatal("retreat retained Chase or summoned final early", chaseActor, finalActor)
			}
			state := runtime.Snapshot().State
			if state["phase"] != "chase" || state["finalEntered"] != false || state["completed"] != false {
				t.Fatal("door opening changed final gate", state)
			}
			observeChase("duplicate-retreat", 2, 8)
			observeChase("later-retreat", 3, 8)
			if err := activity.drain(ctx); err != nil {
				t.Fatal(err)
			}
			for _, request := range shadowDepotCapturedTriggers(t) {
				request.ServiceToken = primary.serviceToken
				if err := activity.authoredStrikeInput(ctx, primary, request, scenes); err != nil {
					t.Fatal(err)
				}
			}
			state = runtime.Snapshot().State
			if state["phase"] != "chase" || state["finalEntered"] != false ||
				!reflect.DeepEqual(after, primary.selectedCore.MissionAuthority[depotKey]) ||
				!reflect.DeepEqual(published, map[string]int{"encounter.activate/chase-retreat": 1}) ||
				!reflect.DeepEqual(statsBefore, state["stats"]) || activity.resultsScheduled {
				t.Fatal("approach/duplicate reports crossed final gate or duplicated projection", published, state)
			}
			request := shadowDepotBossRoomControl(t)
			request.ServiceToken = primary.serviceToken
			if err := activity.authoredStrikeInput(ctx, primary, request, scenes); err != nil {
				t.Fatal(err)
			}
			state = runtime.Snapshot().State
			finalActor, finalPublished := primary.selectedCore.MissionAuthority[StorySensorKey{shadowKetch, 2, 127}].(ActorSensorState)
			if state["phase"] != "final" || state["finalEntered"] != true || !finalPublished || !finalActor.Enabled || state["completed"] != false {
				t.Fatal("actual final-room binding did not own final summon", state, finalActor)
			}
			if _, found, err := store.ActivityAwardReceipt(ctx, instanceID, "mission-complete", character.ID); err != nil || found {
				t.Fatal("entry manufactured a strike reward", found, err)
			}
		})
	}
}

func shadowDepotCapturedTriggers(t *testing.T) []SelectedAccountRequest {
	t.Helper()
	path := filepath.Join("..", "..", "..", "testdata", "research", "rpcs3", "analysis", "20261009-shadow-replay", "depot-entry-native-triggers.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Triggers []struct {
			RequestBodyHex string `json:"request_body_hex"`
			RawFrame       struct {
				PayloadHex string `json:"payload_hex"`
			} `json:"raw_frame"`
		} `json:"triggers"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	var requests []SelectedAccountRequest
	for index, frame := range fixture.Triggers {
		payload, err := hex.DecodeString(frame.RawFrame.PayloadHex)
		if err != nil {
			t.Fatal(err)
		}
		request, err := ParseSelectedAccountRequest(payload)
		if err != nil || request.Kind != SAIncident || hex.EncodeToString(request.Body) != frame.RequestBodyHex {
			t.Fatal("unaltered native trigger body", err)
		}
		incident, err := DecodeStoryIncident(request.Body)
		if err != nil {
			t.Fatal(err)
		}
		trigger, err := DecodeTriggerIncident(incident)
		if err != nil {
			t.Fatal(err)
		}
		expected := []SensorReference{{shadowMission, 29, 54}, {shadowKetch, 29, 183}}
		if trigger.Sensor != expected[index] || trigger.Player.CharacterKey != 0x2000000011f35ec8 {
			t.Fatal("native approach trigger identity", trigger)
		}
		requests = append(requests, request)
	}
	if len(requests) != 2 {
		t.Fatal("requires both independently captured approach triggers")
	}
	return requests
}

// This is a typed test control for the separately authored boss-room187.
// The two captured native approach payloads above are never rewritten.
func shadowDepotBossRoomControl(t *testing.T) SelectedAccountRequest {
	t.Helper()
	requests := shadowDepotCapturedTriggers(t)
	incident, err := DecodeStoryIncident(requests[1].Body)
	if err != nil {
		t.Fatal(err)
	}
	trigger, err := DecodeTriggerIncident(incident)
	if err != nil {
		t.Fatal(err)
	}
	trigger.Header.Serial++
	trigger.Sensor.Index = 187
	var payload SchemaBitWriter
	if err := trigger.Header.write(&payload); err != nil {
		t.Fatal(err)
	}
	if err := trigger.Player.write(&payload); err != nil {
		t.Fatal(err)
	}
	if err := trigger.Sensor.write(&payload); err != nil {
		t.Fatal(err)
	}
	payload.WriteUint(uint64(trigger.Unknown48), 32)
	incident.Payload = payload.Bytes()
	body, err := incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return NewSelectedAccountRequest([8]byte{}, SAIncident, body, 0)
}
