package bap

import (
	"context"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestAuthoredCarryEncodedDestructionPublishesOneReplacement(t *testing.T) {
	t.Parallel()
	activity, _, spec, scenes := echoCarryTrial(t)
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", spec.Definition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	send := func(kind string, data map[string]any) {
		t.Helper()
		state := runtime.Snapshot().State
		data["scene"], data["epoch"], data["observationEpoch"] = state["scene"], state["sceneEpoch"], state["observationEpoch"]
		if err := runtime.Dispatch(t.Context(), game.Event{ID: kind + fmt.Sprint(runtime.Snapshot().Revision), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	send("activity.ready", map[string]any{})
	send("strike.scene.ready", map[string]any{"id": "campus"})
	for _, name := range []string{"sq_charge_guard[0]", "sq_charge_guard[1]"} {
		send("strike.squad", map[string]any{"name": name, "generation": 2, "authorityGeneration": 2,
			"sequence": 1, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
	// The fixture already supplies the admitted pickup/filter/socket authority.
	// Consume setup effects before testing the actual carry publication path.
	if err := runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	activity.game, activity.kind = runtime, spec.Catalog
	activity.policy = &activityDefinition{Adapter: spec.adapter()}
	session := activity.sockets[0]
	session.activity, session.restorationSocket, session.selectedCoreOwned = activity, 1, true
	session.resourceJoinGeneration = 3
	session.towerBubble.current = &bubbleReference{Index: 168}
	session.outbound = make(chan outboundBatch, 4)
	session.conn, session.cryptoReady = &storyPartialWriteConn{}, true
	session.crypto = newSessionCryptoFromPlaintext(sessionPlaintext())
	core := session.selectedCore
	core.Role = SelectedAccountPrimaryStream
	core.Join.Identity.CharacterKey = core.MissionAuthority[StorySensorKey{storyCommonRegistry, 12, 5}].(missionPlayerState).CharacterKey
	core.Senses = map[StorySensorKey]StorySenseRecord{}
	carry := spec.Carries[0]
	pickup := StorySensorKey{echoSouthern, 4, 122}
	scene, err := destinationPackageScene(spec.Catalog, 168)
	if err != nil {
		t.Fatal(err)
	}
	keyFor := func(name string, family int) StorySensorKey {
		t.Helper()
		definition, err := scene.sensorNamed(fmt.Sprintf("%08x", carry.Registry), name, family)
		if err != nil {
			t.Fatal(err)
		}
		key, err := definition.sensorKey()
		if err != nil {
			t.Fatal(err)
		}
		return key
	}
	filterKey := keyFor(carry.HolderFilter, 33)
	interactionKey := keyFor(carry.Interaction, 4)
	priorPickup := core.MissionAuthority[pickup].(ObjectInitialState)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	input := func(record StorySenseRecord) []orderedInitialSensorRecord {
		t.Helper()
		body := carryRecoverySenseBatch(record)
		decoded, err := DecodeStorySense(body)
		if err != nil {
			t.Fatal(err)
		}
		// Production commits the validated whole packet before adapter input.
		for _, observed := range decoded.Records {
			if old, exists := core.Senses[observed.Sensor]; !exists || observed.Sequence > old.Sequence {
				core.Senses[observed.Sensor] = observed
			}
		}
		done := make(chan error, 1)
		go func() {
			done <- activity.authoredStrikeInput(ctx, session, SelectedAccountRequest{Kind: SAKind06, Body: body}, scenes)
		}()
		var published []orderedInitialSensorRecord
		for {
			select {
			case err := <-done:
				if err != nil {
					t.Fatal(err)
				}
				return published
			case batch := <-session.outbound:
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
				if err := finishStoryBatch(session, batch); err != nil {
					t.Fatal(err)
				}
			case <-ctx.Done():
				t.Fatal("carry publication did not finish", ctx.Err())
			}
		}
	}
	input(StorySenseRecord{Sensor: pickup, State: 7, Enabled: true, Sequence: 1,
		Values: []StoryValue{{Schema: 0x80800478, BoundEntity: &ObjectBoundEntitySenseState{
			HasParent: true, ParentCharacterKey: core.Join.Identity.CharacterKey,
		}}}})
	if filter := core.MissionAuthority[filterKey].(ObjectFilterState); len(filter.Predicates) != 1 ||
		!core.MissionAuthority[interactionKey].(ObjectInitialState).Enabled {
		t.Fatal("real live input did not authorize its exact holder")
	}
	priorInteraction := core.MissionAuthority[interactionKey].(ObjectInitialState)
	death := StorySenseRecord{Sensor: pickup, State: 7, Sequence: 2,
		Values: []StoryValue{{Schema: 0x80800478, BoundEntity: &ObjectBoundEntitySenseState{}}}}
	published := input(death)
	current := core.MissionAuthority[pickup].(ObjectInitialState)
	want := priorPickup
	want.Generation++
	if !reflect.DeepEqual(current, want) {
		t.Fatal("replacement changed arguments or advanced its generation incorrectly", current, want)
	}
	interaction := core.MissionAuthority[interactionKey].(ObjectInitialState)
	if len(core.MissionAuthority[filterKey].(ObjectFilterState).Predicates) != 0 || interaction.Enabled ||
		interaction.Arguments[0].Filter.Field2 <= priorInteraction.Arguments[0].Filter.Field2 || interaction.Arguments[0].Filter.Field3 {
		t.Fatal("published replacement retained holder or delivery authorization", interaction)
	}
	replacements, withdrewFilter, withdrewInteraction := 0, false, false
	for _, record := range published {
		switch record.Key {
		case pickup:
			replacements++
			r := newBubbleReader(record.Data)
			reset, authority := r.bit(), r.bit()
			generation, enabled := int32(uint32(r.u(32))^0x80000000), r.bit()
			// Restart advances managed-object generation. It does not reset the
			// authority schema; the two native lifetime mechanisms are separate.
			if r.err != nil || reset || !authority || generation != 8 || !enabled {
				t.Fatal("native replacement bytes lost the enabled new generation", record, r.err)
			}
		case filterKey:
			r := newBubbleReader(record.Data)
			reset, authority, predicates := r.bit(), r.bit(), r.u(4)
			if r.err != nil || !reset || !authority || predicates != 0 {
				t.Fatal("native withdrawal retained its holder predicate", record, r.err)
			}
			withdrewFilter = true
		case interactionKey:
			r := newBubbleReader(record.Data)
			r.bit()
			authority := r.bit()
			generation, enabled := int32(uint32(r.u(32))^0x80000000), r.bit()
			if r.err != nil || !authority || generation != interaction.Generation || enabled {
				t.Fatal("native withdrawal left the delivery interaction enabled", record, r.err)
			}
			withdrewInteraction = true
		}
	}
	if replacements != 1 || !withdrewFilter || !withdrewInteraction || len(activity.storyPending) != 0 || core.MissionPublishing {
		t.Fatal("recovery did not deliver one replacement and both authorization withdrawals", replacements, withdrewFilter, withdrewInteraction)
	}
	state := runtime.Snapshot().State
	if state["phase"] != "southern_charge" || state["southernGate"] != float64(0) || state["completed"] == true {
		t.Fatal("replacement credited a deposit or completed the encounter", state)
	}
	if records := input(death); len(records) != 0 {
		t.Fatal("replayed old death republished its replacement", records)
	}
	death.Sequence++
	if records := input(death); len(records) != 0 || core.MissionAuthority[pickup].(ObjectInitialState).Generation != 8 {
		t.Fatal("old-generation getter replaced the new pickup", records)
	}
}
