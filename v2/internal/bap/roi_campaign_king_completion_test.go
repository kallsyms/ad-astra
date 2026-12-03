package bap

import (
	"errors"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// The earned pre-ending route is explicit offline scaffolding. The last F6
// retirement, native publication and ordered King-to-Walls claim are real
// production paths; no completion fact or successor item is inserted here.
func TestROIKingEndingRetirementCommitsOwnedWallsSuccessorOnce(t *testing.T) {
	for _, sample := range []struct {
		name     string
		baseline bool
	}{{"unknown-native-profile", false}, {"qualified-local-native-profile", true}} {
		t.Run(sample.name, func(t *testing.T) {
			testROIKingEndingRetirement(t, sample.baseline)
		})
	}
}

func testROIKingEndingRetirement(t *testing.T, baseline bool) {
	t.Helper()
	chapter := roiKingChapter()
	prefix, err := game.OpenDefinition(t.Context(), t.Name()+"/cutoff", "fixture", chapter.gameDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := prefix.Dispatch(t.Context(), game.Event{ID: "create", Type: "activity.created"}); err != nil {
		t.Fatal(err)
	}
	cutoff := prefix.Snapshot().State
	ending := chapter.Stages[len(chapter.Stages)-1]
	cutoff["stageIndex"], cutoff["phase"], cutoff["scene"] = float64(len(chapter.Stages)-1), ending.ID, ""
	earned := map[string]any{}
	for _, stage := range chapter.Stages[:len(chapter.Stages)-1] {
		earned[stage.ID] = true
	}
	cutoff["earnedStages"] = earned
	trial := newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: chapter.Kind, Selection: chapter.Selection, Scenes: map[int]int32{1: 8}, MainWriter: true,
		OwnerCharacterKey: 0x2000000011f35ec8, CutoffState: cutoff,
		CutoffEvidence: []string{"explicit offline pre-ending earned King route; actual native ending and quest handoff are under test"},
	})
	activity, primary := trial.activity, trial.sessions[1]
	activity.startedAt = trial.origin
	defer activity.cancelMissionDeadline()
	// This obtains the owned initial King step through ordinary acquisition;
	// zero preceding claims are permitted. It supplies no activity completion.
	earnROICampaignPrerequisitesForTest(t, trial.main, 0)
	_, character, err := trial.main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if baseline {
		if applied, err := primary.server.Store.AdoptLocalROICampaignNativeDefaults(t.Context(), character.ID,
			"explicit offline locally-created fixture with owned King step"); err != nil || !applied {
			t.Fatal("qualified current King profile was not initialized", applied, err)
		}
	}
	input := func(request SelectedAccountRequest) {
		t.Helper()
		if err := primary.handleSelectedAccount(t.Context(), Plaintext{Payload: request.Marshal()}); err != nil {
			t.Fatal(err)
		}
		if err := primary.flushSelectedAccountPublication(t.Context(), primary.selectedCore); err != nil {
			t.Fatal(err)
		}
		activity.mu.Lock()
		err := activity.advanceMissionCinematic(t.Context(), primary)
		if err == nil || errors.Is(err, errStoryStreamPending) {
			err = activity.drain(t.Context())
		}
		activity.mu.Unlock()
		if err != nil && !errors.Is(err, errStoryStreamPending) {
			t.Fatal(err)
		}
	}
	roiCampaignPublishNativeWorld(t, trial)
	input(roiCampaignNativePlayerFeedback(t, primary, 1, 1, true))
	movie := activity.cinematic
	if movie == nil || movie.key != (StorySensorKey{roiKingMission, 6, 91}) || movie.definition.Scene.Index != 10 || movie.playing {
		t.Fatal("King ending did not request its distinct source F6")
	}
	join := NewSelectedAccountRequest(primary.serviceToken, SAJoinRequest, nil, 0)
	_, character, err = trial.main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	input(roiFilmIncidentRequest(t, join, IncidentCinematicRetired, 1, movie.owner, movie.key))
	if claims, err := primary.server.Store.ListQuestRewardClaims(t.Context(), character.ID); err != nil || len(claims) != 0 {
		t.Fatal("unplayed ending advanced King", claims, err)
	}
	input(movieCurrentRequest(join, 10, EmptyDefinitionHash))
	input(roiCampaignNativePlayerFeedback(t, primary, 1, 1, false))
	input(roiCampaignNativePlayerFeedback(t, primary, 1, 2, true))
	input(startupLoadRequest(join, 3, movie.definition.Scene))
	input(startupLoadRequest(join, 0, movie.definition.Scene))
	if !movie.playing {
		t.Fatal("fresh native ending did not start")
	}
	retired := roiFilmIncidentRequest(t, join, IncidentCinematicRetired, 2, movie.owner, movie.key)
	input(retired)
	claims, err := primary.server.Store.ListQuestRewardClaims(t.Context(), character.ID)
	if err != nil || len(claims) != 1 || claims[0].StepHash != 3731538857 || !trial.main.resourceActivity.Activity.Activated {
		t.Fatal("earned ending did not hand off owned King to Walls", claims, err)
	}
	next, err := primary.server.Store.ItemByRuntimeKey(t.Context(), claims[0].SuccessorKey)
	if err != nil || next.PublicHash != 581887669 || next.Bucket != "quest" {
		t.Fatal("Walls successor was not retained", next, err)
	}
	character, err = primary.server.Store.Character(t.Context(), character.ID)
	if err != nil {
		t.Fatal(err)
	}
	values, err := investment.OrbisCharacterNativeValues(character.ProgressionJSON)
	if err != nil || baseline && (len(values) != 1024 || values[159] != 200) || !baseline && values != nil {
		t.Fatal("quest handoff lost owned native stage or invented an unknown baseline", values, err)
	}
	payload, err := BuildQuestInventoryUpdateForBuild(t.Context(), primary.server.Store, character.ID, 70,
		questClaimRetiredKeys(claims[0]), claims[0].NativeValuesUpdated, bapwire.ClientBuildOrbis56578)
	if err != nil {
		t.Fatal("current King-to-Walls inventory projection", err)
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		t.Fatal(err)
	}
	publishedNative := false
	for _, parent := range list.Parents {
		for _, child := range parent.Children {
			if child.Token != orbisProfileChecksum {
				continue
			}
			span := orbisInvestmentSpans(t, child.Body, SchemaSelectedCharacter)[12]
			if !span.Present {
				continue
			}
			publishedNative = true
			if !baseline || span.End-span.Start != 1+1024*32 {
				t.Fatal("King-to-Walls native profile invented or sparsified its scalar vector", span)
			}
			reader := newBubbleReader(child.Body)
			reader.Position = span.Start + 1
			for slot, want := range values {
				if value := int32(uint32(reader.u(32)) ^ 0x80000000); value != want {
					t.Fatal("King-to-Walls native profile changed another owned scalar", slot, value, want)
				}
			}
		}
	}
	if publishedNative != baseline {
		t.Fatal("King-to-Walls native stage publication did not follow its qualified baseline", publishedNative)
	}
	input(retired)
	after, err := primary.server.Store.ListQuestRewardClaims(t.Context(), character.ID)
	if err != nil || !reflect.DeepEqual(after, claims) {
		t.Fatal("duplicate ending duplicated King handoff", after, err)
	}
}
