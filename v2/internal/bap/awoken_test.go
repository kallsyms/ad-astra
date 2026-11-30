package bap

import (
	"testing"
)

func TestAwokenNormalTwoFilmRetirementCreditsOnlyFinalResult(t *testing.T) {
	t.Parallel()
	s, join := standaloneCinematicTrial(t, awokenSelection, awokenCatalog)
	main := s.associatedMain()
	account, character, err := main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	const key = "60000019f99998dd"
	grantKnownBAPQuest(t, main.server.Store, account, character, 39133, key)
	entry := WorldLoadReference{Unknown00: 1, Index: awokenFirstSlice, Hash: EmptyDefinitionHash}
	advanceLaterMovieRequest(t, s, NewSelectedAccountRequest(join.ServiceToken, SASendClientHeartbeat, []byte{0}, 0))
	advanceLaterMovieRequest(t, s, movieCurrentRequest(join, entry.Index, entry.Hash))
	advanceLaterMovieRequest(t, s, startupPlayerRequest(t, join, 2, 1, true, false))
	advanceLaterMovieRequest(t, s, startupLoadRequest(join, 3, entry))
	advanceLaterMovieRequest(t, s, startupLoadRequest(join, 0, entry))
	if s.activity.cinematic != nil {
		t.Fatal("Ready-only admission started first Queen film")
	}
	advanceLaterMovieRequest(t, s, startupPlayerRequest(t, join, 2, 2, true, true))
	first := s.activity.cinematic
	if first == nil {
		t.Fatal("ordinary Started did not request first Queen film")
	}
	if !first.playing {
		admitLaterMovie(t, s, join, entry)
	}
	if !first.playing || first.key != (StorySensorKey{awokenMovie, 6, 0}) {
		t.Fatal("first Queen film did not bind its exact native sensor")
	}
	advanceLaterMovieRequest(t, s, cinematicRequest(t, join, IncidentCinematicRetired, 30, first.owner, first.key))
	second := s.activity.cinematic
	claims, err := main.server.Store.ListQuestRewardClaims(t.Context(), character.ID)
	if err != nil || len(claims) != 0 || !first.completed || second == first || second == nil || second.playing || second.key != (StorySensorKey{awokenMovie, 6, 1}) {
		t.Fatal("first film skipped or completed the two-film audience", claims, err)
	}
	admitLaterMovie(t, s, join, second.definition.Scene)
	if !second.playing {
		t.Fatal("second film skipped its independent native admission")
	}
	claims, err = main.server.Store.ListQuestRewardClaims(t.Context(), character.ID)
	if err != nil || len(claims) != 0 {
		t.Fatal("second film start completed its quest before retirement", claims, err)
	}
	advanceLaterMovieRequest(t, s, cinematicRequest(t, join, IncidentCinematicRetired, 31, second.owner, first.key))
	if second.completed {
		t.Fatal("first film sensor retired the second film")
	}
	advanceLaterMovieRequest(t, s, cinematicRequest(t, join, IncidentCinematicRetired, 32, second.owner, second.key))
	claims, err = main.server.Store.ListQuestRewardClaims(t.Context(), character.ID)
	if err != nil || len(claims) != 1 || claims[0].RuntimeKeyHex != key || !second.completed ||
		s.activity.game.Snapshot().State["phase"] != "postgame" || !s.selectedCore.ActivityEvents.written["native-activity-result/second"] {
		t.Fatal("both real retirements did not produce one owned final result", claims, err)
	}
	advanceLaterMovieRequest(t, s, cinematicRequest(t, join, IncidentCinematicRetired, 32, second.owner, second.key))
	final, err := main.server.Store.ListQuestRewardClaims(t.Context(), character.ID)
	if err != nil || len(final) != 1 {
		t.Fatal("Awoken duplicate retirement changed once credit", final, err)
	}
}
