package bap

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Encode the independently recovered808005d9 F2 schema. Registry, generation
// and vitality below are labelled test values, never a captured211 report.
func aKellRisingActorSense(t *testing.T, key StorySensorKey, generation, sequence uint32, vitality uint64, retired bool) []byte {
	t.Helper()
	var writer SchemaBitWriter
	writer.WriteUint(0, 10)
	writer.WriteBit(true)
	writer.WriteUint(uint64(key.Key), 32)
	writer.WriteUint(uint64(key.Variant+1), 7)
	writer.WriteUint(uint64(key.Index+32768), 16)
	writer.WriteBit(true)
	fields := selectedSchemas[0x808005d9].Fields
	if len(fields) != 12 || !fields[0].Presence || fields[0].Width != 31 ||
		!fields[8].Presence || fields[8].Width != 4 || fields[10].Presence || fields[10].Width != 1 {
		t.Fatal("independent native actor schema changed")
	}
	values := map[int]uint64{0: uint64(generation), 8: vitality, 9: 15}
	if retired {
		values[10] = 1
	}
	for index, field := range fields {
		value, present := values[index]
		if field.Presence {
			writer.WriteBit(present)
			if !present {
				continue
			}
		}
		if field.Nested != 0 || field.Dynamic {
			t.Fatal("selected actor field requires unsupported nested encoding", index)
		}
		writer.WriteUint(value, field.Width)
	}
	writer.WriteUint(uint64(sequence), 32)
	writer.WriteBit(false)
	body := writer.Bytes()
	decoded, err := DecodeStorySense(body)
	if err != nil || len(decoded.Records) != 1 || decoded.Records[0].Sensor != key ||
		decoded.Records[0].NativeFields[0] != uint64(generation) || decoded.Records[0].NativeFields[8] != vitality ||
		decoded.Records[0].Sequence != sequence {
		t.Fatal("encoded native F2 framing/values changed", err)
	}
	return body
}

// Earlier earned policy events are trusted scaffolding. Authentication, scene
// handoff, publication, Ready/Started and Skolas F2 ingress use normal handlers.
func aKellRisingDockPrimary(t *testing.T) (*activityInstance, *Session, SelectedAccountRequest) {
	t.Helper()
	activity, primary, join := aKellRisingPrimary(t)
	runTriggerAdmissionRequest(t, primary, movieCurrentRequest(join, 8, aKellRisingInitialSpawn))
	core := primary.selectedCore
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 1, 1, true, false))
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 1, 2, true, true))
	send := func(kind string, data map[string]any) {
		t.Helper()
		state := activity.game.Snapshot().State
		data["scene"], data["epoch"], data["observationEpoch"] = state["scene"], state["sceneEpoch"], state["observationEpoch"]
		if err := activity.game.Dispatch(t.Context(), game.Event{ID: fmt.Sprintf("earned/%d/%s", activity.game.Snapshot().Revision, kind), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	send("strike.trigger", map[string]any{"name": "pool"})
	send("strike.actor", map[string]any{"name": "walker", "sequence": 1, "generation": 1,
		"authorityGeneration": 1, "bodyVitality": 14, "retired": false})
	send("strike.actor.killed", map[string]any{"name": "walker", "authorityGeneration": 1,
		"killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true})
	send("strike.actor", map[string]any{"name": "walker", "sequence": 2, "generation": 1,
		"authorityGeneration": 1, "bodyVitality": 0, "retired": true})
	for _, name := range []string{"deck_servitor_major_squads[0]", "deck_shank_shock_turret_squads[0]", "deck_shank_shock_turret_squads[1]"} {
		send("strike.squad", map[string]any{"name": name, "sequence": 1, "generation": 1,
			"authorityGeneration": 1, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
	if err := activity.game.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	var requested SchemaBitWriter
	requested.WriteBit(true)
	writeWorldDelta(&requested, worldAuthority{Requested: &worldReference{bubbleReference: bubbleReference{
		Ordinal: 48, Index: 48, Hash: EmptyDefinitionHash}}, State: resourcePointer(int8(2))})
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SAClientAuthoritativeDataUpdate, requested.Bytes(), 0))
	var arrived SchemaBitWriter
	arrived.WriteBit(true)
	writeWorldDelta(&arrived, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{
		Ordinal: 48, Index: 48, Hash: EmptyDefinitionHash}}, Requested: &worldReference{bubbleReference: bubbleReference{
		Ordinal: -1, Index: -1, Hash: EmptyDefinitionHash}}, State: resourcePointer(int8(0))})
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SAClientAuthoritativeDataUpdate, arrived.Bytes(), 0))
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 6, 3, true, false))
	if activity.game.Snapshot().State["scene"] == "dock" {
		t.Fatal("Dock Ready-only acquired Started eligibility")
	}
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 6, 4, true, true))
	if activity.game.Snapshot().State["scene"] != "dock" || activity.game.Snapshot().State["phase"] != "dock-approach" {
		t.Fatal("ordinary private48 admission did not settle")
	}
	send("strike.trigger", map[string]any{"name": "skolas-approach"})
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	return activity, primary, join
}

func TestAKellRisingRealEncodedSkolasDamageAndDuplicate(t *testing.T) {
	activity, primary, _ := aKellRisingDockPrimary(t)
	key := StorySensorKey{aKellRisingDock, 2, 11}
	demand, ok := primary.selectedCore.MissionAuthority[key].(ActorSensorState)
	if !ok || !demand.Enabled || demand.Generation == nil {
		t.Fatal("normal current48 publication did not allocate Skolas authority")
	}
	sense := func(sequence uint32, vitality uint64, generation uint32) {
		t.Helper()
		body := aKellRisingActorSense(t, key, generation, sequence, vitality, false)
		runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SAKind06, body, 0))
	}
	sense(1, 15, *demand.Generation)
	if activity.game.Snapshot().State["skolasDamaged"] == true {
		t.Fatal("actual-handler full default became nonlethal damage")
	}
	sense(2, 14, *demand.Generation)
	state := activity.game.Snapshot().State
	if state["skolasDamaged"] != true || state["phase"] != "awaiting-escape" || state["completed"] == true {
		t.Fatal("actual-handler bound damage did not request only the escape")
	}
	performance := primary.selectedCore.MissionAuthority[StorySensorKey{aKellRisingDock, 40, 31}].(PerformanceSensorState)
	if performance.Command.Task != 0xd5b8056c {
		t.Fatal("real ingress failed to commit the exact escape task")
	}
	revision := activity.game.Snapshot().Revision
	sense(2, 14, *demand.Generation)
	if activity.game.Snapshot().Revision != revision {
		t.Fatal("duplicate native damage emitted a second transition")
	}
	retired := aKellRisingActorSense(t, key, *demand.Generation, 3, 0, true)
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SAKind06, retired, 0))
	state = activity.game.Snapshot().State
	if state["dockSkolasRemoved"] != true || state["phase"] != "pursuit" {
		t.Fatal("real encoded newer retirement did not release pursuit")
	}
}
