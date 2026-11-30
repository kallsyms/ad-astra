package bap

import (
	"testing"
)

func TestSpeakerNormalReadyStartedResultAndRetirement(t *testing.T) {
	t.Parallel()
	s, join := standaloneCinematicTrial(t, speakerSelection, speakerCatalog)
	main := s.associatedMain()
	account, character, err := main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	const key = "60000019f99998c0"
	grantKnownBAPQuest(t, main.server.Store, account, character, 0x98c0, key)
	entry := WorldLoadReference{Unknown00: 1, Index: speakerEntry, Hash: EmptyDefinitionHash}
	advanceLaterMovieRequest(t, s, NewSelectedAccountRequest(join.ServiceToken, SASendClientHeartbeat, []byte{0}, 0))
	advanceLaterMovieRequest(t, s, movieCurrentRequest(join, entry.Index, entry.Hash))
	advanceLaterMovieRequest(t, s, startupPlayerRequest(t, join, 1, 1, true, false))
	advanceLaterMovieRequest(t, s, startupLoadRequest(join, 3, entry))
	advanceLaterMovieRequest(t, s, startupLoadRequest(join, 0, entry))
	if claims, err := main.server.Store.ListQuestRewardClaims(t.Context(), character.ID); err != nil || len(claims) != 0 || s.activity.cinematic != nil {
		t.Fatal("initial Ready-only admission credited or started Speaker", claims, err)
	}
	advanceLaterMovieRequest(t, s, startupPlayerRequest(t, join, 1, 2, true, true))
	state := s.activity.cinematic
	if state == nil || state.playing || state.definition.Scene.Index != 1 {
		t.Fatal("Speaker skipped its separate movie scene")
	}
	target := state.definition.Scene
	advanceLaterMovieRequest(t, s, movieCurrentRequest(join, target.Index, target.Hash))
	advanceLaterMovieRequest(t, s, startupPlayerRequest(t, join, 0, 1, true, false))
	advanceLaterMovieRequest(t, s, startupLoadRequest(join, 3, target))
	advanceLaterMovieRequest(t, s, startupLoadRequest(join, 0, target))
	if claims, err := main.server.Store.ListQuestRewardClaims(t.Context(), character.ID); err != nil || len(claims) != 0 || state.playing {
		t.Fatal("movie Ready-only admission credited or started Speaker", claims, err)
	}
	advanceLaterMovieRequest(t, s, startupPlayerRequest(t, join, 0, 2, true, true))
	advanceLaterMovieRequest(t, s, NewSelectedAccountRequest(join.ServiceToken, SAActivityClientKeepaliveRequest, nil, 0))
	claims, err := main.server.Store.ListQuestRewardClaims(t.Context(), character.ID)
	if err != nil || len(claims) != 1 || claims[0].RuntimeKeyHex != key || claims[0].CompletedProgress.Definition.RawKind != 0x98c0 ||
		!state.playing || state.movie.Revision != cinematicStartRevision || !s.selectedCore.ActivityEvents.written["native-activity-result/speaker"] {
		t.Fatal("actual admitted result did not advance Speaker before playback", claims, state, err)
	}
	advanceLaterMovieRequest(t, s, cinematicRequest(t, join, IncidentCinematicRetired, 10, state.owner+1, state.key))
	if state.completed {
		t.Fatal("foreign owner retired Speaker")
	}
	advanceLaterMovieRequest(t, s, cinematicRequest(t, join, IncidentCinematicRetired, 11, state.owner, state.key))
	if !state.completed || s.activity.game.Snapshot().State["phase"] != "postgame" {
		t.Fatal("actual Speaker retirement did not reach postgame")
	}
	final, err := main.server.Store.ListQuestRewardClaims(t.Context(), character.ID)
	if err != nil || len(final) != 1 {
		t.Fatal("Speaker retirement repeated its earlier result credit", final, err)
	}
}
