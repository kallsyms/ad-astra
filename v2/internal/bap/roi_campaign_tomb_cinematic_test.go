package bap

import (
	"errors"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// All pre-escape state is an explicit bounded offline cutoff. The terminal
// itself passes through the real native codec, owned movie admission, whole
// authority publication and ordinary persistent completion/drain.
func TestROICampaignTombSameSliceEndingRequiresFreshPlaybackAndRetirement(t *testing.T) {
	chapter := roiTombChapter()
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
		Kind: chapter.Kind, Selection: chapter.Selection, Scenes: map[int]int32{1: 152}, MainWriter: true,
		OwnerCharacterKey: 0x2000000011f35ec8, CutoffState: cutoff,
		CutoffEvidence: []string{"explicit offline earned escape cutoff, all source stages prior to ending; not a gameplay acceptance claim"},
	})
	activity, primary := trial.activity, trial.sessions[1]
	activity.startedAt = trial.origin
	defer activity.cancelMissionDeadline()
	input := func(request SelectedAccountRequest) {
		t.Helper()
		if err := primary.handleSelectedAccount(t.Context(), Plaintext{Payload: request.Marshal()}); err != nil {
			t.Fatal("native campaign cinematic ingress", err)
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
	// Current player admission restores the retained earned ending stage,
	// which emits cinematic.activate through the real script outbox/drain.
	input(roiCampaignNativePlayerFeedback(t, primary, 19, 1, true))
	movie := activity.cinematic
	if movie == nil || movie.key != (StorySensorKey{roiTombMission, 6, 42}) || movie.definition.Scene.Index != 152 || movie.playing {
		t.Fatal("same-slice ending borrowed predecessor playback readiness", movie)
	}
	join := NewSelectedAccountRequest(primary.serviceToken, SAJoinRequest, nil, 0)
	_, character, err := trial.main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	unawarded := func() {
		t.Helper()
		_, found, err := primary.server.Store.ActivityAwardReceipt(t.Context(), activity.id, "mission-complete", character.ID)
		if err != nil || found || activity.game.Snapshot().State["completed"] == true || trial.main.resourceActivity.Activity.Activated {
			t.Fatal("unretired Tomb ending awarded completion", found, err)
		}
	}
	input(roiFilmIncidentRequest(t, join, IncidentCinematicRetired, 10, movie.owner, movie.key))
	unawarded()
	input(movieCurrentRequest(join, 152, EmptyDefinitionHash))
	input(roiCampaignNativePlayerFeedback(t, primary, 19, 1, false))
	if movie.playing {
		t.Fatal("same-slice Ready-only started final movie")
	}
	unawarded()
	input(roiCampaignNativePlayerFeedback(t, primary, 19, 2, true))
	input(startupLoadRequest(join, 3, movie.definition.Scene))
	input(startupLoadRequest(join, 0, movie.definition.Scene))
	if !movie.playing {
		t.Fatal("fresh same-slice Current/Ready/Started did not publish ending playback")
	}
	input(roiFilmIncidentRequest(t, join, IncidentCinematicRetired, 20, movie.owner+1, movie.key))
	unawarded()
	input(roiFilmIncidentRequest(t, join, IncidentCinematicStarted, 30, movie.owner, movie.key))
	input(roiFilmIncidentRequest(t, join, IncidentCinematicRetired, 29, movie.owner, movie.key))
	unawarded()
	retired := roiFilmIncidentRequest(t, join, IncidentCinematicRetired, 31, movie.owner, movie.key)
	input(retired)
	receipt, found, err := primary.server.Store.ActivityAwardReceipt(t.Context(), activity.id, "mission-complete", character.ID)
	if err != nil || !found || receipt.ActivityHash != chapter.Selection.ActivityHash || !movie.completed ||
		activity.game.Snapshot().State["completed"] != true || len(activity.game.Snapshot().Pending) != 0 || !trial.main.resourceActivity.Activity.Activated {
		t.Fatal("native final ending retirement did not commit Tomb completion", receipt, found, err)
	}
	input(retired)
	after, found, err := primary.server.Store.ActivityAwardReceipt(t.Context(), activity.id, "mission-complete", character.ID)
	if err != nil || !found || !reflect.DeepEqual(receipt, after) {
		t.Fatal("duplicate ending retirement changed Tomb award", after, err)
	}
}
