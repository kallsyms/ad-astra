package bap

import (
	"context"
	"encoding/binary"
	"testing"
)

// Use the existing leased startup handlers with the exact272 definition. The
// typed client inputs are order fixtures, not a native129/128 admission claim.
func TestTheDreadnaughtNormalIntroWaitsForFreshPlayableStarted(t *testing.T) {
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	ctx, cancel := context.WithCancel(t.Context())
	main.lifetime, main.outbound = ctx, make(chan outboundBatch, 8)
	main.conn, main.cryptoReady, main.crypto = &storyPartialWriteConn{}, true,
		newSessionCryptoFromPlaintext(sessionPlaintext())
	writerDone := make(chan struct{})
	go func() {
		defer close(writerDone)
		for {
			select {
			case <-ctx.Done():
				return
			case batch := <-main.outbound:
				err := main.writeMessages(batch.messages)
				if batch.done != nil {
					batch.done <- err
				}
			}
		}
	}()
	t.Cleanup(func() { cancel(); <-writerDone })
	account, character, err := main.accountProjectionState(ctx)
	if err != nil {
		t.Fatal(err)
	}
	// This mission follows an existing character's completed Guardian intro.
	if _, err := main.server.Store.UpdateCharacterProgression(ctx, character.ID,
		map[string]any{"guardian_intro": false}); err != nil {
		t.Fatal(err)
	}
	if _, err := main.resourceActivity.selectActivity(theDreadnaughtSelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(ctx, true, 4321, theDreadnaughtSelection); err != nil {
		t.Fatal(err)
	}
	accountKey, _ := parseHexUint64(account.ParentKeyHex)
	characterKey, _ := parseHexUint64(character.RuntimeKeyHex)
	s := &Session{id: "the-dreadnaught-startup-primary", role: "activity", server: main.server,
		authenticatedAccountID: main.authenticatedAccountID, lifetime: ctx, outbound: make(chan outboundBatch, 8)}
	main.server.Registry.register(s)
	if err := s.issueActivityServiceLease(nil); err != nil {
		t.Fatal(err)
	}
	token := s.currentServiceToken()
	join := SelectedAccountJoin{ServiceToken: binary.BigEndian.Uint64(token[:]), Identity: SelectedAccountJoinIdentity{
		AccountKey: accountKey, CharacterKey: characterKey, HardwareID: [8]byte{9, 8, 7, 6, 5, 4, 3, 2}, ConnectionIdentity: 981234,
	}}
	body, err := join.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	request := NewSelectedAccountRequest(token, SAJoinRequest, body, 0)
	if err := s.observeResourceJoin(ctx, request.Marshal()); err != nil {
		t.Fatal(err)
	}
	if s.selectedCore != nil {
		t.Fatal("cold C03 was pre-admitted")
	}
	t.Cleanup(func() {
		cancel()
		s.mu.Lock()
		defer s.mu.Unlock()
		s.stopSensorIdle()
		if s.selectedCore != nil {
			s.selectedCore.Publication.stop()
		}
	})
	advanceLaterMovieRequest(t, s, request)
	core := s.selectedCore
	startup := core.Startup
	if core.Catalog != "the-dreadnaught" || s.activity != main.missionInstance() ||
		startup == nil || startup.CinematicKey == nil || *startup.CinematicKey != (StorySensorKey{theDreadnaughtMission, 6, 0}) ||
		core.Load.Goal.Index != 129 || core.Story.Ready || core.Story.Started || startup.Complete {
		t.Fatal("normal leased272 constructor substituted or started its intro")
	}
	hasDemand := func(squad SquadSensorState) bool {
		if squad.DesiredMemberCounts != nil {
			for _, count := range *squad.DesiredMemberCounts {
				if count > 0 {
					return true
				}
			}
		}
		return false
	}
	noLandingPopulation := func() {
		t.Helper()
		if s.activity.game.Snapshot().State["phase"] != "loading" {
			t.Fatal("unadmitted playable state advanced mission policy", s.activity.game.Snapshot().State)
		}
		for key, state := range core.MissionAuthority {
			if highlight, ok := state.(GhostLinkState); ok && key.Key == theDreadnaughtChasm && highlight.Enabled {
				t.Fatal("chasm highlight preceded fresh playable Started")
			}
			if squad, ok := state.(SquadSensorState); ok && key.Key == theDreadnaughtLanding && hasDemand(squad) {
				t.Fatal("landing population preceded fresh playable Started", key, squad)
			}
		}
	}
	noLandingPopulation()
	advanceLaterMovieRequest(t, s, NewSelectedAccountRequest(token, SASendClientHeartbeat, []byte{0}, 0))
	initial := WorldLoadReference{Unknown00: 1, Index: 129, Hash: EmptyDefinitionHash}
	advanceLaterMovieRequest(t, s, movieCurrentRequest(request, 129, EmptyDefinitionHash))
	advanceLaterMovieRequest(t, s, startupPlayerSensorRequest(t, request, core.primaryPlayerSensorKey(), 16, 1, true, false))
	advanceLaterMovieRequest(t, s, startupLoadRequest(request, 3, initial))
	advanceLaterMovieRequest(t, s, startupLoadRequest(request, 0, initial))
	if startup.Cinematic.Phase != CinematicIdle || startup.PlayableRequested {
		t.Fatal("intro Ready-only feedback started or retired the film")
	}
	noLandingPopulation()
	advanceLaterMovieRequest(t, s, startupPlayerSensorRequest(t, request, core.primaryPlayerSensorKey(), 16, 2, true, true))
	if startup.Cinematic.Phase != CinematicPlaying || core.Story.Started {
		t.Fatal("intro Started did not play its movie or started gameplay early")
	}
	noLandingPopulation()
	advanceLaterMovieRequest(t, s, cinematicRequest(t, request, IncidentCinematicStarted, 10, characterKey, *startup.CinematicKey))
	advanceLaterMovieRequest(t, s, cinematicRequest(t, request, IncidentCinematicRetired, 11, characterKey, *startup.CinematicKey))
	if !startup.PlayableRequested || core.Load.Goal.Index != 128 || core.Load.GoalPhase != 2 || core.Story.Started {
		t.Fatal("owned intro retirement did not request playable128")
	}
	noLandingPopulation()
	advanceLaterMovieRequest(t, s, movieCurrentRequest(request, 128, EmptyDefinitionHash))
	if _, found := core.Senses[core.primaryPlayerSensorKey()]; found {
		t.Fatal("intro player sequence survived the playable scene reset")
	}
	playable := startup.Playable
	advanceLaterMovieRequest(t, s, startupLoadRequest(request, 3, playable))
	advanceLaterMovieRequest(t, s, startupLoadRequest(request, 0, playable))
	advanceLaterMovieRequest(t, s, startupPlayerSensorRequest(t, request, core.primaryPlayerSensorKey(), 16, 1, true, false))
	if !core.Story.Ready || core.Story.Started {
		t.Fatal("playable Ready-only feedback bypassed Started")
	}
	noLandingPopulation()
	advanceLaterMovieRequest(t, s, startupPlayerSensorRequest(t, request, core.primaryPlayerSensorKey(), 16, 2, true, true))
	state := s.activity.game.Snapshot().State
	if !startup.Complete || !core.Story.Ready || !core.Story.Started || s.towerBubble.current.Index != 128 ||
		state["scene"] != "landing" || state["phase"] != "infiltrate" {
		t.Fatal("fresh playable Started did not admit the exact landing policy", core.Story, state)
	}
	population := 0
	for key, authority := range core.MissionAuthority {
		if squad, ok := authority.(SquadSensorState); ok && key.Key == theDreadnaughtLanding && hasDemand(squad) {
			population++
		}
	}
	if population != len(theDreadnaughtEncounters["infiltrate"].Groups) {
		t.Fatal("fresh Started did not allocate exactly the finite landing groups", population)
	}
	key := StorySensorKey{theDreadnaughtChasm, 63, 0}
	if demand := core.MissionAuthority[key].(GhostLinkState); !demand.Enabled || demand.RestartRevision != 1 {
		t.Fatal("leased playable admission did not publish its own chasm scanner", demand)
	}
	for _, index := range []int{4, 5} {
		monitor := core.MissionAuthority[StorySensorKey{theDreadnaughtChasm, 28, index}].(PlayerMonitorState)
		if monitor.Filter != nullSensorReference() || monitor.Unknown08 != 1 {
			t.Fatal("leased playable admission lost its authored monitor challenge", monitor)
		}
	}
	advanceLaterMovieRequest(t, s, NewSelectedAccountRequest(token, SAKind06,
		saberShoreSenseBody(key, 3, 1, 1.05), 0))
	advanceLaterMovieRequest(t, s, NewSelectedAccountRequest(token, SAKind06,
		dreadnaughtMonitorSenseBody(StorySensorKey{theDreadnaughtChasm, 28, 4}, 3, 1, 1), 0))
	state = s.activity.game.Snapshot().State
	if len(state["traversalReports"].(map[string]any)) != 2 || state["phase"] != "infiltrate" ||
		len(state["coreScanned"].(map[string]any)) != 0 || len(state["coreDead"].(map[string]any)) != 0 {
		t.Fatal("actual leased Input lost traversal reports or granted future core credit", state)
	}
}
