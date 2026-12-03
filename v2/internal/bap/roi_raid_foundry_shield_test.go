package bap

import (
	"errors"
	"fmt"
	"io"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func setFoundryShieldPublication(core *selectedAccountCore) {
	core.MissionAuthority[StorySensorKey{roiRaidFoundryRegistry, 33, 86}] = ObjectFilterState{
		Predicates: []ObjectFilterPredicate{ActorFilterPredicate{Actor: SensorReference{roiRaidFoundryRegistry, 2, 50}}},
	}
	core.MissionAuthority[StorySensorKey{roiRaidFoundryRegistry, 24, 73}] = HolderSensorState{
		Filter: SensorReference{roiRaidFoundryRegistry, 33, 86},
	}
	core.MissionAuthority[StorySensorKey{roiRaidFoundryRegistry, 24, 74}] = HolderSensorState{Filter: nullSensorReference()}
}

func TestROIRaidFoundryShieldPublishedAuthorityRequiresBothExactHolders(t *testing.T) {
	activity, session, connection, written := resumeAllocationFixture(t)
	definition := roiRaidCandidateDefinition()
	activity.kind, activity.policy, activity.selection = definition.Kind, &definition, roiRaidNormalSelection
	session.selectedCore.Catalog = roiRaidCatalog
	session.selectedCore.Admission = &ActivityAdmissionLayout{Registry: roiRaidCommonRegistry, FirstPlayer: 4, PlayerSlots: 16}
	state := map[string]any{"phase": "foundry", "sceneEpoch": float64(1)}
	if err := activity.projectROIRaid(t.Context(), game.Command{
		ID: "prior-immune-opening", Type: "encounter.activate", Objective: "foundry-opening",
	}, state); err != nil {
		t.Fatal(err)
	}
	<-written
	published := func() bool {
		t.Helper()
		session.mu.Lock()
		defer session.mu.Unlock()
		return activity.roiRaidFoundrySelectiveShieldPublished(session, session.selectedCore)
	}
	if published() {
		t.Fatal("ordinary opening still has invulnerability")
	}
	gate := game.Command{ID: "real-selective-shield", Type: "encounter.activate", Objective: "foundry-charge-gate"}
	connection.fail = true
	if err := activity.projectROIRaid(t.Context(), gate, state); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("failed selective gate did not exercise whole publication", err)
	}
	<-written
	if published() {
		t.Fatal("staged holder withdrawal supplied shield permission")
	}
	connection.fail = false
	if err := activity.projectROIRaid(t.Context(), gate, state); err != nil {
		t.Fatal(err)
	}
	<-written
	if !published() {
		t.Fatal("successfully written selective shield was unqualified")
	}
	invulnerability := StorySensorKey{roiRaidFoundryRegistry, 24, 74}
	session.selectedCore.MissionAuthority[invulnerability] = HolderSensorState{
		Filter: nullSensorReference(), Targets: AllPlayerHolderTargets{},
	}
	if published() {
		t.Fatal("null filter with a target collection counted as a withdrawn holder")
	}
	session.selectedCore.MissionAuthority[invulnerability] = HolderSensorState{Filter: nullSensorReference()}
	filter := StorySensorKey{roiRaidFoundryRegistry, 33, 86}
	session.selectedCore.MissionAuthority[filter] = ObjectFilterState{Predicates: []ObjectFilterPredicate{
		ActorFilterPredicate{Unknown00: 1, Actor: SensorReference{roiRaidFoundryRegistry, 2, 50}},
	}}
	if published() {
		t.Fatal("boss exclusion counted as the one installed include predicate")
	}
}

func TestROIRaidFoundryShieldTranslatesSparseCommittedNativeFields(t *testing.T) {
	activity, session := roiRaidInputFixture(t, "foundry")
	roiRaidAdmitPlayerFixture(activity, session)
	session.resourceJoinGeneration = 7
	core := session.selectedCore
	// World simulation persists after the reporting Guardian's death.
	core.Senses[core.primaryPlayerSensorKey()].PlayerState.Core.Unknown0A = true
	probe := game.Definition{Activity: "foundry-shield-observer", Source: `(function(ctx) {
		ctx.on("roi.foundry.shield",function(event) {
			var shields=ctx.state.shields || (ctx.state.shields=[]);
			shields.push(event);
		});
		ctx.on("roi.actor.spawned",function(event) {
			var spawns=ctx.state.spawns || (ctx.state.spawns=[]);
			spawns.push(event);
		});
		ctx.on("roi.foundry.shield.retired",function(event) {
			var retired=ctx.state.retirements || (ctx.state.retirements=[]);
			retired.push(event);
		});
	})`}
	observer, err := game.OpenDefinition(t.Context(), t.Name()+"/observer", "raid-owner", probe, nil)
	if err != nil {
		t.Fatal(err)
	}
	activity.game = observer
	setFoundryShieldPublication(core)
	key := StorySensorKey{roiRaidFoundryRegistry, 2, 50}
	core.MissionAuthority[key] = ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(1))}
	_, phase, _ := roiRaidPhase("foundry")
	state := map[string]any{"phase": "foundry", "sceneEpoch": float64(1)}
	push := func(load byte, records ...StorySenseRecord) {
		t.Helper()
		body := aKellRisingNativeActorBatch(t, records...)
		writeMSBUintBits(body, 0, 10, uint64(load)<<1)
		update, err := decodeStorySenseForBuild(body, bapwire.ClientBuildOrbis56578)
		if err != nil {
			t.Fatal(err)
		}
		commitActorRecordsForTest(core, update.Records...)
		activity.roiRaidCollectActorSenses(session, update)
		defer clearActivityExtension[roiRaidActorInputBatch](&activity.extensions)
		if err := activity.roiRaidBossSenseInput(t.Context(), session, update, state, phase); err != nil {
			t.Fatal(err)
		}
	}
	report := func(sequence uint32, shield *uint64, retired uint64) StorySenseRecord {
		fields := map[int]uint64{6: 0, 10: retired, 11: 0}
		if shield != nil {
			fields[9] = *shield
		}
		return StorySenseRecord{Sensor: key, Sequence: sequence, NativeFields: fields}
	}
	seed := report(1, nil, 0)
	seed.NativeFields[0] = 1
	push(3, seed)
	positive := report(2, resourcePointer(uint64(10)), 0)
	omitted, zero := report(3, nil, 0), report(4, resourcePointer(uint64(0)), 0)
	push(3, positive, omitted, zero)
	snapshot := observer.Snapshot().State
	spawns, _ := snapshot["spawns"].([]any)
	shields, _ := snapshot["shields"].([]any)
	if len(spawns) != 1 || len(shields) != 2 {
		t.Fatalf("expected one bound actor and two explicit shield results, got %+v, %+v", spawns, shields)
	}
	for i, raw := range shields {
		event := raw.(map[string]any)
		wantCodes := []float64{10, 0}
		wantSequences := []float64{2, 4}
		if event["nativeShield"] != true || event["retired"] != false || event["selectiveOnlyPublished"] != true ||
			event["shieldCode"] != wantCodes[i] || event["sequence"] != wantSequences[i] ||
			event["source"] != "9248431d:2:50" || event["actorGeneration"] != float64(1) || event["loadEpoch"] != float64(3) ||
			event["sourceJoin"] != "0000000000000007" || event["sourceAdmission"] != fmt.Sprintf("%x", core.combatAdmissionIdentity) ||
			event["depleted"] != (i == 1) || event["bodyCode"] != nil || event["nativeImpact"] != nil {
			t.Fatal("sparse shield lost its owned provenance or inferred another observation", event)
		}
	}
	foreignLoad := report(5, resourcePointer(uint64(7)), 0)
	push(2, foreignLoad)
	push(3, report(6, nil, 1))
	contradiction := report(7, resourcePointer(uint64(0)), 0)
	contradiction.NativeFields[8] = 0
	push(3, contradiction)
	snapshot = observer.Snapshot().State
	if actual := snapshot["shields"].([]any); len(actual) != len(shields) {
		t.Fatal("foreign load, retirement or contradicted living actor supplied shield proof", actual)
	}
	retirements, _ := snapshot["retirements"].([]any)
	if len(retirements) != 1 {
		t.Fatal("explicit sparse retirement failed to invalidate its scope", retirements)
	}
	exit := retirements[0].(map[string]any)
	if exit["nativeRetirement"] != true || exit["retired"] != true || exit["shieldCode"] != nil ||
		exit["nativeShield"] != nil || exit["sourceJoin"] != "0000000000000007" || exit["sequence"] != float64(6) {
		t.Fatal("retirement was altered or forwarded as shield depletion", exit)
	}
	session.resourceJoinGeneration++
	push(3, positive, zero) // The previous source's records are already consumed.
	if actual := observer.Snapshot().State["shields"].([]any); len(actual) != len(shields) {
		t.Fatal("a repeat of the old received rows gained fresh shield proof", actual)
	}
}
