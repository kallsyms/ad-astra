package bap

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// These are native-shaped observations admitted by the registered script, not
// a retail capture. The selected writer below tests the resulting allocation.
func saberSecondPassCarryTrial(t *testing.T) *earnedCheckpointTrial {
	t.Helper()
	trial := newEarnedCheckpointTrial(t, fallenSaberDefinition(), fallenSaberSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "warsat"})
	trial.send("strike.object", map[string]any{"name": "warsat_ghost", "atUnixMilli": 1000,
		"generation": 4, "authorityGeneration": 4, "authorityInteractionRevision": 1,
		"authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
	earnSaberCheckpointCapture(trial)
	trial.send("strike.ghost-link", map[string]any{"name": "shore_ghost", "restartRevision": 1,
		"authorityRevision": 1, "scanning": false, "normalizedProgress": 1.05})
	trial.send("strike.scene.ready", map[string]any{"id": "bunker"})
	trial.clear("sq_mind_a_fodder", "sq_mind_a_fallen", "sq_mind_a_fallen_1", "sq_mind_a_fallen_anchor")
	trial.send("strike.object", map[string]any{"name": "coolant", "generation": 4,
		"authorityGeneration": 4, "hasLiveEntity": false, "boundDead": true})
	if trial.runtime.Snapshot().State["phase"] != "carry" {
		t.Fatal("earned prerequisites did not expose the charge")
	}
	// Setup earns the ordinary preconditions; the experiment below starts at
	// the first pickup publication rather than replaying earlier native travel.
	if err := trial.runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	return trial
}

func saberSecondPassPrimary(t *testing.T, trial *earnedCheckpointTrial, index int32) (*activityInstance, *Session) {
	t.Helper()
	selection := installedStrikeActivities[285].Selection
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	if _, err := main.resourceActivity.selectActivity(selection); err != nil {
		t.Fatal(err)
	}
	activity := &activityInstance{kind: "fallen-saber", id: t.Name(), selection: selection,
		game: trial.runtime, policy: &trial.activity}
	main.activity = activity
	primary, _ := admitGeneratedMissionForTest(t, main, t.Name()+"-primary", selection)
	if err := primary.attachGeneratedMission("fallen-saber"); err != nil {
		t.Fatal(err)
	}
	scene, err := destinationPackageScene("fallen-saber", index)
	if err != nil {
		t.Fatal(err)
	}
	if err := trial.activity.Adapter.InitializeScene(primary.selectedCore, scene); err != nil {
		t.Fatal(err)
	}
	primary.selectedCore.Published, primary.selectedCore.ClientSceneInitialized = true, true
	primary.towerBubble.current = resourcePointer(phaseSceneReferenceForTest(t, "fallen-saber", index))
	admitStrikePresentationSceneForTest(t, primary)
	primary.outbound = make(chan outboundBatch, 8)
	primary.conn = &storyPartialWriteConn{}
	primary.cryptoReady, primary.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
	return activity, primary
}

func saberSecondPassPending(t *testing.T, trial *earnedCheckpointTrial, after int, objective string) game.Command {
	t.Helper()
	var result game.Command
	count := 0
	for _, command := range trial.runtime.Snapshot().Pending[after:] {
		if command.Type == "encounter.activate" && command.Objective == objective {
			result, count = command, count+1
		}
	}
	if count != 1 {
		t.Fatalf("wanted one real %s producer, got %d", objective, count)
	}
	return result
}

func saberSecondPassWriterEvidence(t *testing.T, stage string, records []orderedInitialSensorRecord) {
	t.Helper()
	data, err := json.Marshal(map[string]any{"stage": stage, "records": records})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("SABER_SECOND_PASS_WRITER %s", data)
}

func TestFallenSaberSecondPassArcHallReentryPreservesLivingGeneration(t *testing.T) {
	trial := saberSecondPassCarryTrial(t)
	before := len(trial.runtime.Snapshot().Pending)
	saberMusicCarry(trial, 4, true)
	first := saberSecondPassPending(t, trial, before, "arc_hall")
	activity, primary := saberSecondPassPrimary(t, trial, 128)
	project := func(command game.Command) []orderedInitialSensorRecord {
		t.Helper()
		records, err := runEchoOptionalPublication(t, primary, func(ctx context.Context) error {
			return trial.activity.Adapter.Project(ctx, activity, command, trial.runtime.Snapshot().State)
		})
		if err != nil {
			t.Fatal(err)
		}
		return records
	}
	saberSecondPassWriterEvidence(t, "first-pickup", project(first))
	if err := trial.runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	keys := []StorySensorKey{{saberBunker, 1, 71}, {saberBunker, 1, 74}}
	initial := make(map[StorySensorKey]SquadSensorState)
	for _, key := range keys {
		state := primary.selectedCore.MissionAuthority[key].(SquadSensorState)
		if state.Generation == nil || *state.Generation == 0 || state.SpawnSeed == nil {
			t.Fatal("cold pickup did not allocate the source cohort", key, state)
		}
		initial[key] = state
	}
	// The canonical C06 encoder supplies the native squad schema. Actual outer
	// ingress derives quota from the successfully published authority; the
	// request does not supply its own desired count or pre-cleared script flag.
	input := func(key StorySensorKey, generation, sequence uint32, consumed int32) {
		t.Helper()
		request := rulingHouseSquadInput(t, primary, key, generation, sequence, consumed)
		t.Logf("SABER_SECOND_PASS_C06 key=%+v body=%x", key, request.Body)
		_, err := runEchoOptionalPublication(t, primary, func(ctx context.Context) error {
			return primary.handleGeneratedStory(ctx, request)
		})
		if err != nil {
			t.Fatal("actual squad ingress", err)
		}
	}
	input(keys[0], *initial[keys[0]].Generation+1, 1, 4)
	cleared, _ := trial.runtime.Snapshot().State["arcHallCleared"].(map[string]any)
	if cleared["sq_mind_a_arc_hall"] == true {
		t.Fatal("wrong generation earned a clear")
	}
	// One cohort is exhausted; the other still has two unconsumed members.
	input(keys[0], *initial[keys[0]].Generation, 2, 4)
	cleared, _ = trial.runtime.Snapshot().State["arcHallCleared"].(map[string]any)
	if cleared["sq_mind_a_arc_hall"] != true {
		t.Fatal("actual published squad quota did not earn the clear")
	}
	live := initial[keys[1]]
	input(keys[1], *live.Generation, 1, 2)
	for attempt := 0; attempt < 2; attempt++ {
		var records []orderedInitialSensorRecord
		for _, index := range []int32{88, 128} {
			// This fixture supplies admitted Current/Started, then invokes the
			// actual registered scene reconciler and durable outbox writer.
			primary.towerBubble.current = resourcePointer(phaseSceneReferenceForTest(t, "fallen-saber", index))
			admitStrikePresentationSceneForTest(t, primary)
			var err error
			records, err = runEchoOptionalPublication(t, primary, func(ctx context.Context) error {
				return trial.activity.Adapter.ReconcileScene(ctx, activity, primary)
			})
			if err != nil {
				t.Fatal("registered scene reentry", index, err)
			}
			saberSecondPassWriterEvidence(t, fmt.Sprintf("reentry-%d-scene-%d", attempt, index), records)
		}
		for i, key := range keys {
			state := primary.selectedCore.MissionAuthority[key].(SquadSensorState)
			if state.Generation == nil || state.SpawnSeed == nil || state.DesiredMemberCounts == nil {
				t.Fatal("reentry omitted finite authority", key, state)
			}
			t.Logf("SABER_REENTRY attempt=%d key=%+v generation=%d previous=%d seed=%d previousSeed=%d demand=%v",
				attempt, key, *state.Generation, *initial[key].Generation, *state.SpawnSeed, *initial[key].SpawnSeed, *state.DesiredMemberCounts)
			if state.Generation == nil || *state.Generation != *initial[key].Generation ||
				state.SpawnSeed == nil || *state.SpawnSeed != *initial[key].SpawnSeed {
				t.Error("ordinary reentry replaced a finite cohort", key)
			}
			want := int16(4)
			if i == 0 {
				want = 0
			}
			if !reflect.DeepEqual(*state.DesiredMemberCounts, []int16{want}) {
				t.Fatal("reentry lost clear proof or remaining demand", key, state)
			}
			found := false
			for _, record := range records {
				if record.Key == key {
					found = true
					generation, seed, _ := wolvesGambitSquadWireIdentity(t, record.initialSensorRecord)
					if generation != nil || seed != nil {
						t.Error("actual selected writer resent allocation identity on restore", key)
					}
				}
			}
			if !found {
				t.Error("actual selected writer omitted restored cohort", key)
			}
		}
	}
}

func TestFallenSaberSecondPassArcHallColdFailedWriteRetriesFrozenAllocation(t *testing.T) {
	trial := saberSecondPassCarryTrial(t)
	before := len(trial.runtime.Snapshot().Pending)
	saberMusicCarry(trial, 4, true)
	command := saberSecondPassPending(t, trial, before, "arc_hall")
	activity, primary := saberSecondPassPrimary(t, trial, 128)
	connection := primary.conn.(*storyPartialWriteConn)
	connection.fail = true
	failed, err := runEchoOptionalPublication(t, primary, func(ctx context.Context) error {
		return trial.activity.Adapter.Project(ctx, activity, command, trial.runtime.Snapshot().State)
	})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("cold first write did not fail", err)
	}
	saberSecondPassWriterEvidence(t, "failed-cold-pickup", failed)
	key := StorySensorKey{saberBunker, 1, 74}
	planned := primary.selectedCore.MissionAuthority[key].(SquadSensorState)
	connection.fail = false
	retried, err := runEchoOptionalPublication(t, primary, func(ctx context.Context) error {
		return trial.activity.Adapter.Project(ctx, activity, command, trial.runtime.Snapshot().State)
	})
	saberSecondPassWriterEvidence(t, "retried-cold-pickup", retried)
	if err != nil || !reflect.DeepEqual(failed, retried) ||
		!reflect.DeepEqual(planned, primary.selectedCore.MissionAuthority[key]) {
		t.Fatal("retry changed frozen source allocation", err, fmt.Sprint(failed), fmt.Sprint(retried))
	}
}
