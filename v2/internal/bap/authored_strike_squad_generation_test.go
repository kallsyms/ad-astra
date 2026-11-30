package bap

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func sunlessSparseGenerationFixture(t *testing.T) (StorySenseRecord, StorySenseRecord, SquadSensorState) {
	t.Helper()
	data, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261009-dreadnaught-trials/sunless-founts-sparse-generation-native.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Initial struct {
			Record StorySenseRecord `json:"record"`
			Body   string           `json:"request_body_hex"`
		} `json:"known_native_generation_initial"`
		Final struct {
			Record StorySenseRecord `json:"record"`
			Body   string           `json:"request_body_hex"`
		} `json:"fresh_native_consumed_after_real_attack"`
		Authority struct {
			Generation uint32  `json:"generation"`
			Quota      []int16 `json:"desired_member_counts"`
		} `json:"authority"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	initial, final := fixture.Initial.Record, fixture.Final.Record
	for _, row := range []struct {
		body   string
		record StorySenseRecord
	}{{fixture.Initial.Body, initial}, {fixture.Final.Body, final}} {
		body, err := hex.DecodeString(row.body)
		if err != nil {
			t.Fatal(err)
		}
		update, err := DecodeStorySense(body)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, record := range update.Records {
			if record.Sensor == row.record.Sensor {
				found = reflect.DeepEqual(record, row.record)
			}
		}
		if !found {
			t.Fatal("exact received C06 body differs from the retained native record")
		}
	}
	first, ok := initial.SquadState()
	last, lastOK := final.SquadState()
	if !ok || !lastOK || first.Generation == nil || *first.Generation != 2 || last.Generation != nil ||
		initial.Sensor != (StorySensorKey{0x62f33e56, 1, 22}) || final.Sensor != initial.Sensor ||
		!reflect.DeepEqual(first.ConsumedByTemplate, []int32{0, 0}) || !reflect.DeepEqual(last.ConsumedByTemplate, []int32{1, 1}) {
		t.Fatal("fixture lost the independently observed sparse generation/quota transition")
	}
	return initial, final, SquadSensorState{Generation: &fixture.Authority.Generation, DesiredMemberCounts: &fixture.Authority.Quota}
}

// Model only the successful commit after destinationCoreSensorFeedback's
// whole-batch ownership check. No fields are merged into retained raw senses.
func commitSquadSenseForGenerationTest(core *selectedAccountCore, records ...StorySenseRecord) {
	core.freshSquadSenseGenerations = nil
	if core.Senses == nil {
		core.Senses = map[StorySensorKey]StorySenseRecord{}
	}
	for recordIndex, record := range records {
		if !core.admitSenseSequence(record) {
			continue
		}
		core.Senses[record.Sensor] = record
		core.noteCommittedSquadSense(record, recordIndex)
	}
}

func TestAuthoredStrikeNativeSparseSquadGenerationAfterRespawn(t *testing.T) {
	t.Parallel()
	initial, final, demand := sunlessSparseGenerationFixture(t)
	key := initial.Sensor
	core := &selectedAccountCore{MissionAuthority: map[StorySensorKey]missionSensorState{key: demand}}
	definition := game.Definition{Activity: "sparse-cohort-test", Source: game.AuthoredStrikeScript(`(function(ctx) {
        ctx.on("activity.created", function() {
            AuthoredStrikeCommon.initialize(ctx.state);
            AuthoredStrikeCommon.enterScene(ctx.state, "founts");
        });
        ctx.on("strike.squad", function(event) {
            AuthoredStrikeCommon.observeSquad(ctx, event);
        });
        ctx.on("strike.observation.restarted", function() {
            AuthoredStrikeCommon.restartObservations(ctx.state);
        });
    })`), Commands: []game.CommandCapability{{Type: "encounter.activate", Names: []string{"strike.retire-cleared"}}}}
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "owner", definition, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.Dispatch(t.Context(), game.Event{ID: "created", Type: "activity.created"}); err != nil {
		t.Fatal(err)
	}
	sendFresh := func(record StorySenseRecord) {
		t.Helper()
		commitSquadSenseForGenerationTest(core, record)
		projected, fresh := core.committedStrikeSquadSenses(StorySenseUpdate{Records: []StorySenseRecord{record}}, core.MissionAuthority)[committedSquadSenseKey{record.Sensor, record.Sequence, 0}]
		if !fresh {
			t.Fatal("newly committed native record was not admitted")
		}
		kind, data, accepted := authoredStrikeSenseData(projected, demand)
		if !accepted || kind != "squad" {
			t.Fatal("native sparse quota projection was rejected")
		}
		state := runtime.Snapshot().State
		data["name"], data["scene"], data["epoch"], data["observationEpoch"] = "sq_wizard1", "founts", state["sceneEpoch"], state["observationEpoch"]
		if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprint("native/", record.Sequence), Type: "strike.squad", Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	sendFresh(initial)
	for epoch := range 5 {
		if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprint("respawn/", epoch), Type: "strike.observation.restarted"}); err != nil {
			t.Fatal(err)
		}
	}
	squad := runtime.Snapshot().State["squads"].(map[string]any)["sq_wizard1"].(map[string]any)
	if _, present := squad["generation"]; present || squad["cleared"] == true {
		t.Fatal("observation restart retained transient native generation/quota")
	}
	sendFresh(final)
	squad = runtime.Snapshot().State["squads"].(map[string]any)["sq_wizard1"].(map[string]any)
	if squad["cleared"] != true || squad["generation"] != float64(2) || squad["completedGeneration"] != float64(2) {
		t.Fatal("fresh depleted quota did not correlate with received native generation", squad)
	}
	if _, inserted := final.NativeFields[0]; inserted {
		t.Fatal("projection changed the independently received sparse record")
	}
	commitSquadSenseForGenerationTest(core, final) // A replay is not fresh after another respawn.
	if records := core.committedStrikeSquadSenses(StorySenseUpdate{Records: []StorySenseRecord{final}}, core.MissionAuthority); len(records) != 0 {
		t.Fatal("duplicate native quota was projected again")
	}
}

func TestAuthoredStrikeSquadGenerationRequiresReceivedUnchangedIdentity(t *testing.T) {
	t.Parallel()
	initial, final, demand := sunlessSparseGenerationFixture(t)
	key := initial.Sensor
	for _, test := range []struct {
		name   string
		change func(*selectedAccountCore, *StorySenseRecord)
	}{
		{"no received generation", func(_ *selectedAccountCore, record *StorySenseRecord) { delete(record.NativeFields, 0) }},
		{"different native generation", func(_ *selectedAccountCore, record *StorySenseRecord) { record.NativeFields[0] = 1 }},
		{"another sensor", func(_ *selectedAccountCore, record *StorySenseRecord) { record.Sensor.Index++ }},
	} {
		t.Run(test.name, func(t *testing.T) {
			core := &selectedAccountCore{MissionAuthority: map[StorySensorKey]missionSensorState{key: demand}}
			seed := initial
			seed.NativeFields = maps.Clone(initial.NativeFields)
			test.change(core, &seed)
			commitSquadSenseForGenerationTest(core, seed)
			commitSquadSenseForGenerationTest(core, final)
			projected := core.committedStrikeSquadSenses(StorySenseUpdate{Records: []StorySenseRecord{final}}, core.MissionAuthority)[committedSquadSenseKey{final.Sensor, final.Sequence, 0}]
			if _, present := projected.NativeFields[0]; present {
				t.Fatal("authority or unrelated/stale identity supplied an unobserved generation")
			}
		})
	}
	core := &selectedAccountCore{MissionAuthority: map[StorySensorKey]missionSensorState{key: demand}}
	commitSquadSenseForGenerationTest(core, initial)
	replacement := demand
	replacement.Generation = resourcePointer(uint32(3))
	core.retainMissionSensorState(key, replacement)
	core.retainMissionSensorState(key, demand)
	commitSquadSenseForGenerationTest(core, final)
	projected := core.committedStrikeSquadSenses(StorySenseUpdate{Records: []StorySenseRecord{final}}, core.MissionAuthority)[committedSquadSenseKey{final.Sensor, final.Sequence, 0}]
	if _, present := projected.NativeFields[0]; present {
		t.Fatal("changed authority revived old native generation evidence")
	}
}

func TestAuthoredStrikeSquadGenerationNeverReplaysRetainedQuota(t *testing.T) {
	t.Parallel()
	initial, final, demand := sunlessSparseGenerationFixture(t)
	core := &selectedAccountCore{MissionAuthority: map[StorySensorKey]missionSensorState{initial.Sensor: demand}}
	seed := final
	seed.Sequence = initial.Sequence
	seed.NativeFields = maps.Clone(initial.NativeFields)
	commitSquadSenseForGenerationTest(core, seed) // Retained consumed[1,1] is deliberately stale.
	fresh := final
	fresh.SchemaFields = maps.Clone(final.SchemaFields)
	delete(fresh.SchemaFields, 10)
	commitSquadSenseForGenerationTest(core, fresh)
	projected := core.committedStrikeSquadSenses(StorySenseUpdate{Records: []StorySenseRecord{fresh}}, core.MissionAuthority)[committedSquadSenseKey{fresh.Sensor, fresh.Sequence, 0}]
	data, accepted := squadPopulationData(projected, demand)
	if !accepted || data["generation"] != uint32(2) {
		t.Fatal("known native identity was not projected into the fresh delta")
	}
	if _, present := data["consumedByTemplate"]; present {
		t.Fatal("retained quota was replayed into a fresh generation-only delta")
	}
}

func TestAuthoredStrikePreparedAuthorityDoesNotInvalidateLiveGenerationProof(t *testing.T) {
	t.Parallel()
	initial, _, demand := sunlessSparseGenerationFixture(t)
	core := &selectedAccountCore{MissionAuthority: map[StorySensorKey]missionSensorState{initial.Sensor: demand}}
	commitSquadSenseForGenerationTest(core, initial)
	prepared := core.prepareMissionCommands()
	replacement := demand
	replacement.Generation = resourcePointer(uint32(3))
	prepared.core.retainMissionSensorState(initial.Sensor, replacement)
	if len(core.squadGenerationProofs) != 1 || len(core.freshSquadSenseGenerations) != 1 || len(prepared.core.squadGenerationProofs) != 0 {
		t.Fatal("an uncommitted authority preparation changed live native proof")
	}
}

func TestAuthoredStrikeMultipleSquadDeltasPreserveQuotaBeforeOmission(t *testing.T) {
	t.Parallel()
	initial, final, demand := sunlessSparseGenerationFixture(t)
	core := &selectedAccountCore{MissionAuthority: map[StorySensorKey]missionSensorState{initial.Sensor: demand}}
	commitSquadSenseForGenerationTest(core, initial)
	later := final
	later.Sequence++
	later.SchemaFields = maps.Clone(final.SchemaFields)
	delete(later.SchemaFields, 10)
	update := StorySenseUpdate{Records: []StorySenseRecord{final, later}}
	commitSquadSenseForGenerationTest(core, update.Records...)
	projected := core.committedStrikeSquadSenses(update, core.MissionAuthority)
	if len(projected) != 2 {
		t.Fatal("repeated sensor identity discarded a newly committed delta")
	}
	for index, record := range update.Records {
		fresh, present := projected[committedSquadSenseKey{record.Sensor, record.Sequence, index}]
		if !present {
			t.Fatal("native record order lost a distinct sequence")
		}
		data, accepted := squadPopulationData(fresh, demand)
		if !accepted || data["generation"] != uint32(2) {
			t.Fatal("ordered sparse delta lost its native generation proof")
		}
		consumed, hasQuota := data["consumedByTemplate"]
		if index == 0 && (!hasQuota || !reflect.DeepEqual(consumed, []int32{1, 1})) || index == 1 && hasQuota {
			t.Fatal("quota was discarded or replayed across consecutive sparse deltas")
		}
	}
}
