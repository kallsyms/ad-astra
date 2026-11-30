package bap

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func laterMoonCinematicTrial(t *testing.T, returning bool, beforeMovie ...func(*Session, SelectedAccountRequest)) (*Session, SelectedAccountRequest) {
	t.Helper()
	session, join, native := cinematicStoryTrial(t, func(adapter *activityAdapter) {
		adapter.Cinematics = []missionCinematicDefinition{{
			Name: "guardian", Registry: 0x7029bd3d,
			SensorName:   "phase_4_launchtubes.pf_cine_110_mst._cinematic",
			Scene:        WorldLoadReference{Unknown00: 1, Index: 25, Hash: EmptyDefinitionHash},
			RetiredEvent: "test.movie.retired", PhaseIndex: 5, PhaseHash: 0xe9c9f974,
		}}
		if returning {
			adapter.Cinematics[0].Return = &WorldLoadReference{Unknown00: 1, Index: 24, Hash: 0x80bdf2c3}
		}
		adapter.Definition = func() game.Definition {
			return game.Definition{Activity: "cinematic-story-order-test", Commands: []game.CommandCapability{{Type: "cinematic.activate", Names: []string{"guardian"}}},
				Source: `(function(ctx) {
					ctx.on("activity.created", function() { ctx.state.starts = 0; ctx.state.retirements = 0; });
					ctx.on("activity.ready", function() { ctx.state.starts++; });
					ctx.on("test.movie.request", function() { ctx.emit("cinematic.activate", {id: "guardian"}); });
					ctx.on("test.movie.retired", function() { ctx.state.retirements++; });
				})`}
		}
	})
	if _, err := runCinematicStoryRequest(t, session, NewSelectedAccountRequest(join.ServiceToken, SASendClientHeartbeat, []byte{0}, 0), false); err != nil {
		t.Fatal(err)
	}
	advanceCapturedMoon(t, session, native, 140, 142, 165, 169, 172, 186, 188, 190, 192, 198, 202, 208, 210, 217, 229, 234, 276,
		281, 285, 287, 289, 293, 304, 310, 312, 318, 323)
	if !session.selectedCore.Story.Started {
		t.Fatal("independent captured startup did not finish")
	}
	for _, prepare := range beforeMovie {
		prepare(session, join)
	}
	if err := session.activity.game.Dispatch(session.lifetime, game.Event{ID: "movie-request", Type: "test.movie.request"}); err != nil {
		t.Fatal(err)
	}
	return session, join
}

func drainLaterMovie(t *testing.T, s *Session, fail bool) ([]outboundBatch, error) {
	t.Helper()
	return runCinematicStoryOperation(t, s, func(ctx context.Context) error {
		s.activity.mu.Lock()
		defer s.activity.mu.Unlock()
		return s.activity.drain(ctx)
	}, fail)
}

// This is a typed order/reset invariant for the source-qualified later movie,
// not a claim that native Moon later-movie traffic has already been captured.
func movieCurrentRequest(join SelectedAccountRequest, index int32, hash uint32) SelectedAccountRequest {
	var writer SchemaBitWriter
	writer.WriteBit(true)
	writeWorldDelta(&writer, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{
		Ordinal: index >> 3, Index: index, Hash: hash, Kind: 1, Mode: 0,
	}}})
	return NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, writer.Bytes(), 0)
}

func advanceLaterMovieRequest(t *testing.T, s *Session, request SelectedAccountRequest) {
	t.Helper()
	if _, err := runCinematicStoryRequest(t, s, request, false); err != nil {
		t.Fatal(err)
	}
	if _, err := runCinematicStoryOperation(t, s, func(ctx context.Context) error {
		return s.flushSelectedAccountPublication(ctx, s.selectedCore)
	}, false); err != nil {
		t.Fatal(err)
	}
}

func admitLaterMovie(t *testing.T, s *Session, join SelectedAccountRequest, target WorldLoadReference) {
	t.Helper()
	advanceLaterMovieRequest(t, s, movieCurrentRequest(join, target.Index, target.Hash))
	advanceLaterMovieRequest(t, s, startupPlayerRequest(t, join, target.Index>>3, 1, true, true))
	advanceLaterMovieRequest(t, s, startupLoadRequest(join, 3, target))
	advanceLaterMovieRequest(t, s, startupLoadRequest(join, 0, target))
	if _, err := drainLaterMovie(t, s, false); err != nil {
		t.Fatal(err)
	}
}

func TestMissionCinematicLoadMovieAndRetirement(t *testing.T) {
	s, join := laterMoonCinematicTrial(t, false)
	if _, err := drainLaterMovie(t, s, false); !errors.Is(err, errStoryStreamPending) {
		t.Fatal("movie bypassed its new native scene admission", err)
	}
	state := s.activity.cinematic
	if state == nil || state.playing || s.selectedCore.Load.GoalPhase != 2 || s.selectedCore.Load.Goal.Index != 25 {
		t.Fatal("movie load request invented playback")
	}
	// The old playable manager is Ready/Started, but its ordinal1 cannot
	// acknowledge later map3 and the movie load is still pending.
	if s.activity.missionCinematicSceneReady(s, state, state.definition.Scene) {
		t.Fatal("predecessor readiness admitted a movie")
	}
	admitLaterMovie(t, s, join, state.definition.Scene)
	if !state.playing || state.movie.Revision != cinematicStartRevision || s.selectedCore.Senses[s.selectedCore.primaryPlayerSensorKey()].Sequence != 1 {
		t.Fatal("actual movie admission did not publish one typed activation")
	}
	// Bootstrap publication must not undo a later scripted cinematic lifetime.
	if _, err := runCinematicStoryOperation(t, s, func(ctx context.Context) error { return s.publishDestinationStartup(ctx) }, false); err != nil {
		t.Fatal(err)
	}
	life := s.selectedCore.MissionAuthority[s.selectedCore.lifetimeSensorKey()].(ActivityLifetimeState)
	if life.Phase != ActivityLifetimeCinematic || life.PhaseIndex != 5 || life.PhaseHash != 0xe9c9f974 {
		t.Fatal("finished bootstrap rewound later movie lifetime", life)
	}
	wrong := cinematicRequest(t, join, IncidentCinematicRetired, 10, state.owner+1, state.key)
	advanceLaterMovieRequest(t, s, wrong)
	if state.completed || s.activity.game.Snapshot().State["retirements"] != float64(0) {
		t.Fatal("another character retired the movie")
	}
	correct := cinematicRequest(t, join, IncidentCinematicRetired, 11, state.owner, state.key)
	advanceLaterMovieRequest(t, s, correct)
	if !state.completed || s.activity.game.Snapshot().State["retirements"] != float64(1) {
		t.Fatal("owned typed retirement did not dispatch policy exactly once")
	}
	advanceLaterMovieRequest(t, s, correct)
	if s.activity.game.Snapshot().State["retirements"] != float64(1) {
		t.Fatal("duplicate native retirement restarted policy")
	}
}

func TestMissionCinematicFailedLoadAndReturnReset(t *testing.T) {
	s, join := laterMoonCinematicTrial(t, true)
	before := s.selectedCore.Load
	failed, err := drainLaterMovie(t, s, true)
	if !errors.Is(err, io.ErrClosedPipe) || len(failed) == 0 || s.selectedCore.Load != before || s.activity.cinematic.playing {
		t.Fatal("partial scene-load write committed the movie", err)
	}
	retried, err := drainLaterMovie(t, s, false)
	if !errors.Is(err, errStoryStreamPending) || len(retried) == 0 {
		t.Fatal("failed load was not retained until native admission", err)
	}
	for i, message := range failed[0].messages {
		if !bytes.Equal(message.payload, retried[0].messages[i].payload) || message.context != retried[0].messages[i].context {
			t.Fatal("failed load retry changed frozen bytes/context")
		}
	}
	state := s.activity.cinematic
	admitLaterMovie(t, s, join, state.definition.Scene)
	// A current positive high sequence must be reset when an explicitly
	// requested return replaces map3's movie manager with its gameplay manager.
	advanceLaterMovieRequest(t, s, startupPlayerRequest(t, join, 3, 8, true, true))
	retire := cinematicRequest(t, join, IncidentCinematicRetired, 21, state.owner, state.key)
	advanceLaterMovieRequest(t, s, retire)
	if state.completed || !state.returned || s.selectedCore.Load.Goal != *state.definition.Return ||
		s.activity.game.Snapshot().State["retirements"] != float64(0) {
		t.Fatal("retirement bypassed the pending return scene")
	}
	advanceLaterMovieRequest(t, s, movieCurrentRequest(join, 24, state.definition.Return.Hash))
	if _, exists := s.selectedCore.Senses[s.selectedCore.primaryPlayerSensorKey()]; exists {
		t.Fatal("cinematic sequence8 survived return-scene construction")
	}
	advanceLaterMovieRequest(t, s, startupPlayerRequest(t, join, 3, 1, true, true))
	if state.completed {
		t.Fatal("return player readiness bypassed its load completion")
	}
	advanceLaterMovieRequest(t, s, startupLoadRequest(join, 3, *state.definition.Return))
	advanceLaterMovieRequest(t, s, startupLoadRequest(join, 0, *state.definition.Return))
	// Ordinary admitted traffic observes the completed load; no timer advances
	// the movie or script. A keepalive is sufficient to retry retained intent.
	advanceLaterMovieRequest(t, s, NewSelectedAccountRequest(join.ServiceToken, SAActivityClientKeepaliveRequest, nil, 0))
	if !state.completed || s.selectedCore.Senses[s.selectedCore.primaryPlayerSensorKey()].Sequence != 1 ||
		s.activity.game.Snapshot().State["retirements"] != float64(1) {
		t.Fatal("return-scene admission lost retained retirement")
	}
}

func TestMissionCinematicCurrentBeforeLoadCommitResetsPlayer(t *testing.T) {
	// The later movie replaces playable24 with movie25 inside map3. Its old
	// high player sequence cannot own the newly constructed movie manager.
	s, join := laterMoonCinematicTrial(t, false, func(s *Session, join SelectedAccountRequest) {
		advanceLaterMovieRequest(t, s, movieCurrentRequest(join, 24, 0x80bdf2c3))
		advanceLaterMovieRequest(t, s, startupPlayerRequest(t, join, 3, 8, true, true))
	})
	if got := s.selectedCore.Senses[s.selectedCore.primaryPlayerSensorKey()].Sequence; got != 8 {
		t.Fatal("predecessor player sequence was not established", got)
	}
	before := s.selectedCore.Load
	if _, err := drainLaterMovie(t, s, true); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("scene load did not stop at the partial writer", err)
	}
	if s.selectedCore.Load != before {
		t.Fatal("partial scene load committed authority")
	}
	// A client can observe the first global/load prefix before the complete
	// compound write succeeds. Reproduce its Current before the retry commit.
	if _, err := runCinematicStoryRequest(t, s, movieCurrentRequest(join, 25, EmptyDefinitionHash), true); err != nil && !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if _, exists := s.selectedCore.Senses[s.selectedCore.primaryPlayerSensorKey()]; exists {
		t.Fatal("old player sequence survived Current before load commit")
	}
	if _, err := drainLaterMovie(t, s, false); err != nil && !errors.Is(err, errStoryStreamPending) {
		t.Fatal(err)
	}
	state := s.activity.cinematic
	admitLaterMovie(t, s, join, state.definition.Scene)
	if !state.playing || s.selectedCore.Senses[s.selectedCore.primaryPlayerSensorKey()].Sequence != 1 {
		t.Fatal("fresh movie manager failed admission after prefix/retry")
	}
}

func TestMissionCinematicRetirementAfterFailedActivationPrefix(t *testing.T) {
	s, join := laterMoonCinematicTrial(t, false)
	if _, err := drainLaterMovie(t, s, false); !errors.Is(err, errStoryStreamPending) {
		t.Fatal(err)
	}
	state := s.activity.cinematic
	advanceLaterMovieRequest(t, s, movieCurrentRequest(join, 25, EmptyDefinitionHash))
	advanceLaterMovieRequest(t, s, startupPlayerRequest(t, join, 3, 1, true, true))
	advanceLaterMovieRequest(t, s, startupLoadRequest(join, 3, state.definition.Scene))
	advanceLaterMovieRequest(t, s, startupLoadRequest(join, 0, state.definition.Scene))
	if _, err := drainLaterMovie(t, s, true); !errors.Is(err, io.ErrClosedPipe) || state.playing {
		t.Fatal("partial activation claimed a complete movie publication", err)
	}
	retirement := cinematicRequest(t, join, IncidentCinematicRetired, 31, state.owner, state.key)
	if _, err := runCinematicStoryRequest(t, s, retirement, true); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("prefix retirement did not retain its failed activation", err)
	}
	if state.movie.Revision != cinematicClearRevision || state.feedback.LastSerial == nil || state.completed {
		t.Fatal("native prefix feedback was lost or credited before delivery")
	}
	ordinary := NewSelectedAccountRequest(join.ServiceToken, SAActivityClientKeepaliveRequest, nil, 0)
	advanceLaterMovieRequest(t, s, ordinary)
	advanceLaterMovieRequest(t, s, ordinary)
	if !state.completed || s.activity.game.Snapshot().State["retirements"] != float64(1) {
		t.Fatal("ordinary retry lost the already observed retirement")
	}
}

func TestMissionCinematicUnresolvedDefinitionChangesNoAuthority(t *testing.T) {
	s, _ := laterMoonCinematicTrial(t, false)
	core := s.selectedCore
	before := core.Load
	definition := core.activityAdapter().Cinematics[0]
	core.activityAdapter().Cinematics[0].SensorName = "not_authored"
	if _, _, err := resolveMissionCinematic(core, "guardian"); err == nil || core.Load != before {
		t.Fatal("unresolved cinematic changed its load authority")
	}
	core.activityAdapter().Cinematics[0] = definition
	if _, _, err := resolveMissionCinematic(core, "ungranted"); err == nil || core.Load != before {
		t.Fatal("unknown cinematic operation was admitted")
	}
}

func TestMissionCinematicRejectsForeignSceneAndFreshReplacement(t *testing.T) {
	s, join := laterMoonCinematicTrial(t, false)
	if _, err := drainLaterMovie(t, s, false); !errors.Is(err, errStoryStreamPending) {
		t.Fatal(err)
	}
	state := s.activity.cinematic
	admitLaterMovie(t, s, join, state.definition.Scene)
	advanceLaterMovieRequest(t, s, movieCurrentRequest(join, 24, EmptyDefinitionHash))
	advanceLaterMovieRequest(t, s, cinematicRequest(t, join, IncidentCinematicRetired, 41, state.owner, state.key))
	if state.movie.Revision != cinematicStartRevision || state.feedback.LastSerial != nil || state.completed {
		t.Fatal("foreign committed scene supplied a movie retirement")
	}
	old := s.selectedCore
	replacement := *old
	story := *old.Story
	replacement.Story = &story
	s.selectedCore = &replacement
	// This checks only the replacement identity fence. The separate service
	// reconnect tests provide normal leased replacement/baseline construction.
	if err := s.activity.advanceMissionCinematic(t.Context(), s); !errors.Is(err, errStoryStreamPending) || state.core != old {
		t.Fatal("fresh pointer inherited an active movie without readmission", err)
	}
	story.PlayerReadmission, story.Started = true, false
	if err := s.activity.advanceMissionCinematic(t.Context(), s); !errors.Is(err, errStoryStreamPending) || state.core != old {
		t.Fatal("pending replacement player inherited movie feedback", err)
	}
	story.Started = true
	replacement.MissionAuthority = make(map[StorySensorKey]missionSensorState)
	if err := s.activity.advanceMissionCinematic(t.Context(), s); !errors.Is(err, errStoryStreamPending) || state.core != old {
		t.Fatal("replacement constructor default recovered no exact movie", err)
	}
	s.selectedCore = old
}
