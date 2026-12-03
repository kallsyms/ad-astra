package bap

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestROIStrikeEachSiloNodeRequiresDeliveredNativeObjectLife(t *testing.T) {
	prefix, err := game.OpenDefinition(t.Context(), t.Name()+"/prefix", "fixture", game.WretchedEyeDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	prepareROIStrikePrefix(t, prefix, "silo-nodes")
	trial := newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "wretched-eye", Selection: roiWretchedEyeSelection, Scenes: map[int]int32{1: 128},
		CutoffState:    prefix.Snapshot().State,
		CutoffEvidence: []string{"explicit reducer-only Bunker prefix; installed six named F4 node placements in roi-strike-source.json.gz"},
	})
	primary, activity := trial.sessions[1], trial.activity
	if err := primary.handleGeneratedStory(t.Context(), roiStrikeNativePlayerFeedback(t, primary, 1)); err != nil {
		t.Fatal(err)
	}
	for _, objective := range []string{"restore-silos"} {
		if err := activity.activityAdapter().Project(t.Context(), activity,
			game.Command{Type: "encounter.activate", Objective: objective}, activity.game.Snapshot().State); err != nil {
			t.Fatal(err)
		}
	}
	sequence := uint32(1)
	bound := []StoryValue{{Schema: 0x80800478, BoundEntity: &ObjectBoundEntitySenseState{}}}
	for index, node := range roiStrikeNodes[3:] {
		key := StorySensorKey{node.Registry, 4, int(node.Index)}
		authority, ok := activity.publishedStrikeCaptureAuthority(primary, primary.selectedCore, key).(ObjectInitialState)
		if !ok || !authority.Enabled || authority.Generation <= 0 || len(authority.Arguments) != 1 || !authority.Arguments[0].ReportBoundEntity {
			t.Fatal("selected native node request was never delivered", node.Letter, authority)
		}
		send := func(generation int32, live bool, values []StoryValue) {
			t.Helper()
			sequence++
			body := carryRecoverySenseBatch(StorySenseRecord{Sensor: key, State: generation, Enabled: live, Sequence: sequence, Values: values})
			if err := primary.handleGeneratedStory(t.Context(), NewSelectedAccountRequest(primary.serviceToken, SAKind06, body, 0)); err != nil {
				t.Fatal("native F4 ingress", err)
			}
		}
		assertUnearned := func() {
			t.Helper()
			if activity.game.Snapshot().State["nodes"].(map[string]any)[node.Letter] == true {
				t.Fatal("missing or stale native node life earned progress", node.Letter)
			}
		}
		send(authority.Generation, false, bound)
		assertUnearned()
		// A positive without the requested bound value cannot arm either the
		// generic bound-dead path or the source-qualified native retirement.
		send(authority.Generation, true, nil)
		send(authority.Generation, false, nil)
		assertUnearned()
		send(authority.Generation+1, false, bound)
		assertUnearned()
		send(authority.Generation, true, bound)
		send(authority.Generation, false, bound)
		state := activity.game.Snapshot().State
		if state["nodes"].(map[string]any)[node.Letter] != true {
			t.Fatal("exact installed node life did not earn its own letter", node.Letter, state["objects"])
		}
		want := "silo-nodes"
		if index == 2 {
			want = "boss-room"
		}
		if state["phase"] != want || len(activity.game.Snapshot().Pending) != 0 {
			t.Fatal("three distinct native nodes did not control the final barrier", state["phase"])
		}
	}
}
