package bap

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func chaliceRefreshSenseBatch(t *testing.T, records ...StorySenseRecord) []byte {
	t.Helper()
	schemas, err := loadSensedSchemas()
	if err != nil {
		t.Fatal(err)
	}
	var writer SchemaBitWriter
	writer.WriteUint(0, 10)
	for _, record := range records {
		writer.WriteBit(true)
		writer.WriteUint(uint64(record.Sensor.Key), 32)
		writer.WriteUint(uint64(record.Sensor.Variant+1), 7)
		writer.WriteUint(uint64(record.Sensor.Index+32768), 16)
		writer.WriteBit(true)
		if record.Sensor.Variant == 2 {
			fields := bapwire.SchemaFields{}
			for index, value := range record.NativeFields {
				fields[index] = bapwire.SchemaValue{Scalar: value}
			}
			state := bapwire.SchemaRecord{Schema: bapwire.SchemaID(schemas[2]), Fields: fields}
			if err := state.WriteTo(&writer); err != nil {
				t.Fatal(err)
			}
		} else if record.Sensor.Variant == 4 {
			// The native dynamic object shape is independently covered by the
			// carry fixtures; this packet combines it with the actor schema.
			writer.WriteUint(uint64(uint32(record.State)^0x80000000), 32)
			writer.WriteBit(record.Enabled)
			writer.WriteUint(0x80000000, 32)
			writer.WriteUint(0, 32)
			writer.WriteUint(0, 32)
			writer.WriteUint(1, 2)
			writer.WriteBit(true)
			writer.WriteUint(0x80800478, 32)
			writer.WriteBit(false)
			writer.WriteUint(0, 64)
		} else {
			t.Fatal("unsupported Chalice test sensor", record.Sensor)
		}
		writer.WriteUint(uint64(record.Sequence), 32)
	}
	writer.WriteBit(false)
	return writer.Bytes()
}

type chaliceRefreshTrial struct {
	activity *activityInstance
	core     *selectedAccountCore
	session  *Session
	actor    StorySensorKey
	polyps   map[string]StorySensorKey
	input    func([]byte, int) ([]orderedInitialSensorRecord, error)
	send     func(string, map[string]any)
}

func newChaliceRefreshTrial(t *testing.T, previouslyObserved bool) chaliceRefreshTrial {
	t.Helper()
	spec := blightedChaliceSpec()
	scenes, err := spec.resolve()
	if err != nil {
		t.Fatal(err)
	}
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", spec.Definition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	send := func(kind string, data map[string]any) {
		t.Helper()
		if data == nil {
			data = map[string]any{}
		}
		state := runtime.Snapshot().State
		data["scene"], data["epoch"], data["observationEpoch"] = state["scene"], state["sceneEpoch"], state["observationEpoch"]
		if err := runtime.Dispatch(t.Context(), game.Event{ID: kind + fmt.Sprint(runtime.Snapshot().Revision), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	send("activity.created", nil)
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "pits"})
	for _, name := range []string{"opening-taken-left", "opening-taken-right"} {
		send("strike.squad", map[string]any{"name": name, "sequence": 1, "generation": 7,
			"authorityGeneration": 7, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
	for lock := 1; lock <= 3; lock++ {
		groups := []string{fmt.Sprintf("hive-thrall-%d", lock), fmt.Sprintf("hive-floor-%d", lock)}
		if lock > 1 {
			groups = append(groups, fmt.Sprintf("hive-upper-%d", lock))
		}
		for _, name := range groups {
			send("strike.squad", map[string]any{"name": name, "sequence": 1, "generation": 7,
				"authorityGeneration": 7, "quota": []int{1}, "consumedByTemplate": []int{1}})
		}
		send("strike.object", map[string]any{"name": fmt.Sprintf("husk-lock-%d", lock), "sequence": 1,
			"generation": 7, "authorityGeneration": 7, "authorityInteractionRevision": 1,
			"authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
	}
	send("strike.scene.ready", map[string]any{"id": "shrine"})
	send("strike.object", map[string]any{"name": "entrance-blight", "sequence": 1,
		"generation": 7, "authorityGeneration": 7, "boundDead": true})
	send("strike.squad", map[string]any{"name": "shrine-worshipers", "sequence": 1, "generation": 7,
		"authorityGeneration": 7, "quota": []int{1}, "consumedByTemplate": []int{1}})
	send("strike.actor", map[string]any{"name": "malok", "sequence": 1, "generation": 7,
		"authorityGeneration": 7, "bodyVitality": 14, "retired": false})
	if runtime.Snapshot().State["phase"] != "malok" {
		t.Fatal("trial did not earn the boss encounter")
	}
	if err := runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	scene, err := destinationPackageScene(spec.Catalog, 72)
	if err != nil {
		t.Fatal(err)
	}
	scene, err = spec.SceneGlobals(scene)
	if err != nil {
		t.Fatal(err)
	}
	annotations, commands, err := spec.Initialize(scene)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: spec.Catalog, Role: SelectedAccountPrimaryStream,
		ClientSceneInitialized: true, Join: SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{CharacterKey: 0x2000000011f35ec8}},
		Senses: map[StorySensorKey]StorySenseRecord{}}
	if err := core.initializeMissionScene(scene, annotations, commands); err != nil {
		t.Fatal(err)
	}
	polyps := map[string]StorySensorKey{}
	var actor StorySensorKey
	for key, binding := range scenes[72].bindings {
		if binding.ID == "malok" {
			actor = key
			core.MissionAuthority[key] = ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(7))}
		}
		for _, blight := range blightedChaliceBlights[1:] {
			if binding.ID != blight.ID {
				continue
			}
			polyps[blight.ID] = key
			state := core.MissionAuthority[key].(ObjectInitialState)
			state.Enabled, state.Generation = true, 7
			core.MissionAuthority[key] = state
			if previouslyObserved {
				send("strike.object", map[string]any{"name": binding.ID, "sequence": 1,
					"generation": 7, "authorityGeneration": 7, "hasLiveEntity": true})
			}
		}
	}
	definition := blightedChaliceDefinition(335, 41)
	activity := &activityInstance{kind: spec.Catalog, game: runtime, policy: &definition}
	session := &Session{activity: activity, selectedCore: core, selectedCoreOwned: true,
		restorationSocket: 1, resourceJoinGeneration: 3, outbound: make(chan outboundBatch, 4),
		conn: &storyPartialWriteConn{}, cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	session.towerBubble.current = &bubbleReference{Index: 72}
	activity.sockets[0] = session
	input := func(body []byte, failBatch int) ([]orderedInitialSensorRecord, error) {
		t.Helper()
		if decoded, err := DecodeStorySense(body); err == nil {
			for _, record := range decoded.Records {
				if previous, exists := core.Senses[record.Sensor]; !exists || record.Sequence > previous.Sequence {
					core.Senses[record.Sensor] = record
				}
			}
		}
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		done := make(chan error, 1)
		go func() {
			done <- definition.Mission.Input(ctx, activity, session, SelectedAccountRequest{Kind: SAKind06, Body: body})
		}()
		var published []orderedInitialSensorRecord
		batches := 0
		for {
			select {
			case err := <-done:
				return published, err
			case batch := <-session.outbound:
				batches++
				for _, message := range batch.messages {
					row, err := ParseSelectedAccountResponse(message.payload)
					if err != nil {
						t.Fatal(err)
					}
					stream, err := parseSensorInitializationRecords(row.Body)
					if err != nil {
						t.Fatal(err)
					}
					published = append(published, stream.Records...)
				}
				session.conn.(*storyPartialWriteConn).fail = batches == failBatch
				finishStoryBatch(session, batch)
				session.conn.(*storyPartialWriteConn).fail = false
			case <-ctx.Done():
				t.Fatal("Chalice packet publication did not finish", ctx.Err())
			}
		}
	}
	return chaliceRefreshTrial{activity: activity, core: core, session: session, actor: actor, polyps: polyps, input: input, send: send}
}

func TestBlightedChaliceRefreshRejectsUnadmittedBatchBoundaries(t *testing.T) {
	for _, kind := range []string{"malformed", "unbound", "old-generation", "auxiliary"} {
		t.Run(kind, func(t *testing.T) {
			trial := newChaliceRefreshTrial(t, false)
			trial.send("strike.actor", map[string]any{"name": "malok", "sequence": 2,
				"generation": 7, "authorityGeneration": 7, "bodyVitality": 12, "retired": false})
			record := StorySenseRecord{Sensor: trial.actor, Sequence: 3, NativeFields: map[int]uint64{0: 7, 8: 12, 9: 15}}
			body := chaliceRefreshSenseBatch(t, record)
			switch kind {
			case "malformed":
				body = []byte{0}
			case "unbound":
				record.Sensor = StorySensorKey{0x12345678, 4, 32767}
				record.State = 7
				body = chaliceRefreshSenseBatch(t, record)
			case "old-generation":
				record.NativeFields[0] = 6
				body = chaliceRefreshSenseBatch(t, record)
			case "auxiliary":
				trial.session.restorationSocket = 2
				trial.activity.sockets[1] = trial.session
			}
			if _, err := trial.input(body, 0); err != nil {
				t.Fatal(err)
			}
			trial.session.restorationSocket = 1
			trial.activity.sockets[1] = nil
			if trial.activity.game.Snapshot().State["blightRefreshPending"] != true {
				t.Fatal("unadmitted batch flushed primary pending refresh")
			}
			for name, key := range trial.polyps {
				if trial.core.MissionAuthority[key].(ObjectInitialState).Generation != 7 {
					t.Fatal("unadmitted batch rearmed a source", name)
				}
			}
			record = StorySenseRecord{Sensor: trial.actor, Sequence: 4, NativeFields: map[int]uint64{0: 7, 8: 12, 9: 15}}
			if _, err := trial.input(chaliceRefreshSenseBatch(t, record), 0); err != nil {
				t.Fatal(err)
			}
			if trial.activity.game.Snapshot().State["blightRefreshPending"] == true {
				t.Fatal("admitted primary batch failed to settle deferred refresh")
			}
		})
	}
}

func TestBlightedChaliceEncodedRefreshSettlesOldDeathsInBothOrders(t *testing.T) {
	for _, observed := range []bool{false, true} {
		for _, actorFirst := range []bool{false, true} {
			t.Run(fmt.Sprintf("observed-%t/actor-first-%t", observed, actorFirst), func(t *testing.T) {
				trial := newChaliceRefreshTrial(t, observed)
				actor := StorySenseRecord{Sensor: trial.actor, Sequence: 2,
					NativeFields: map[int]uint64{0: 7, 8: 12, 9: 15}}
				death := StorySenseRecord{Sensor: trial.polyps["blight-door"], State: 7, Sequence: 2}
				records := []StorySenseRecord{death, actor}
				if actorFirst {
					records = []StorySenseRecord{actor, death}
				}
				body := chaliceRefreshSenseBatch(t, records...)
				if _, err := trial.input(body, 0); err != nil {
					t.Fatal(err)
				}
				state := trial.activity.game.Snapshot().State
				if len(state["clearedBlights"].(map[string]any)) != 0 || state["blightRefreshPending"] == true {
					t.Fatal("old packet cleared a replacement or retained its deferred refresh", state)
				}
				for name, key := range trial.polyps {
					polyp := trial.core.MissionAuthority[key].(ObjectInitialState)
					if polyp.Generation != 8 || !polyp.Enabled {
						t.Fatal("same-packet replacement was duplicated or disabled", name, polyp)
					}
				}
				if published, err := trial.input(body, 0); err != nil || len(published) != 0 {
					t.Fatal("packet retry republished a refresh", err)
				}
				death.Sequence = 3
				if _, err := trial.input(chaliceRefreshSenseBatch(t, death), 0); err != nil {
					t.Fatal(err)
				}
				if !trial.core.MissionAuthority[death.Sensor].(ObjectInitialState).Enabled {
					t.Fatal("old generation cleared the replacement after publication")
				}
				// A current one-shot destruction needs no preceding live getter.
				death.State, death.Sequence = 8, 4
				if _, err := trial.input(chaliceRefreshSenseBatch(t, death), 0); err != nil {
					t.Fatal(err)
				}
				if trial.core.MissionAuthority[death.Sensor].(ObjectInitialState).Enabled ||
					!trial.core.MissionAuthority[trial.polyps["blight-reactor"]].(ObjectInitialState).Enabled {
					t.Fatal("current destruction failed or cleared an unrelated replacement")
				}
			})
		}
	}
}

func TestBlightedChaliceEncodedBatchCoalescesMultipleRefreshThresholds(t *testing.T) {
	trial := newChaliceRefreshTrial(t, false)
	var records []StorySenseRecord
	for index, vitality := range []uint64{12, 9, 6} {
		records = append(records, StorySenseRecord{Sensor: trial.actor, Sequence: uint32(index + 2),
			NativeFields: map[int]uint64{0: 7, 8: vitality, 9: 15}})
	}
	if _, err := trial.input(chaliceRefreshSenseBatch(t, records...), 0); err != nil {
		t.Fatal(err)
	}
	for name, key := range trial.polyps {
		polyp := trial.core.MissionAuthority[key].(ObjectInitialState)
		if polyp.Generation != 8 || !polyp.Enabled {
			t.Fatal("one native packet created multiple replacement cohorts", name, polyp)
		}
	}
}

func TestBlightedChaliceRefreshWaitsForClearReceiptAndRetriesOnce(t *testing.T) {
	for _, failBatch := range []int{1, 2} {
		t.Run(fmt.Sprintf("failed-batch-%d", failBatch), func(t *testing.T) {
			trial := newChaliceRefreshTrial(t, false)
			body := chaliceRefreshSenseBatch(t,
				StorySenseRecord{Sensor: trial.polyps["blight-door"], State: 7, Sequence: 2},
				StorySenseRecord{Sensor: trial.actor, Sequence: 2, NativeFields: map[int]uint64{0: 7, 8: 12, 9: 15}})
			if _, err := trial.input(body, failBatch); err == nil {
				t.Fatal("failed publication unexpectedly acknowledged the packet")
			}
			if failBatch == 1 && trial.core.MissionAuthority[trial.polyps["blight-door"]].(ObjectInitialState).Generation != 7 {
				t.Fatal("replacement preceded the old clear's receipt")
			}
			if _, err := trial.input(body, 0); err != nil {
				t.Fatal(err)
			}
			for name, key := range trial.polyps {
				polyp := trial.core.MissionAuthority[key].(ObjectInitialState)
				if polyp.Generation != 8 || !polyp.Enabled {
					t.Fatal("receipt retry duplicated or lost replacement", name, polyp)
				}
			}
		})
	}
}
