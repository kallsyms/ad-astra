package bap

import (
	"errors"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestROIRaidSiegeCinematicUsesItsExactSourceAdmission(t *testing.T) {
	core := &selectedAccountCore{Catalog: roiRaidCatalog, Selection: roiRaidNormalSelection}
	definition := roiRaidCandidateDefinition()
	// Resolve through the same adapter lookup as a real selected core.
	prior, existed := activityDefinitions[roiRaidNormalSelection]
	activityDefinitions[roiRaidNormalSelection] = definition
	t.Cleanup(func() {
		if existed {
			activityDefinitions[roiRaidNormalSelection] = prior
		} else {
			delete(activityDefinitions, roiRaidNormalSelection)
		}
	})
	movie, key, err := resolveMissionCinematic(core, "siege-intro")
	if err != nil || key != (StorySensorKey{roiRaidSiegeRegistry, 6, 96}) || movie.Scene.Index != 184 ||
		movie.Admission == nil || movie.Admission.Registry != roiRaidCommonRegistry || movie.Admission.FirstPlayer != 4 {
		t.Fatal("raid movie did not retain its installed source common/F6 binding", key, err)
	}
	wrong := *movie.Admission
	wrong.FirstPlayer = 5
	definition.Adapter.Cinematics[0].Admission = &wrong
	if _, _, err := resolveMissionCinematic(core, "siege-intro"); err == nil {
		t.Fatal("campaign player offset replaced the raid's exact native layout")
	}
}

func TestROIRaidSiegeEntryUsesNativeCrossingFreshPlaybackAndOwnedRetirement(t *testing.T) {
	definition := roiRaidCandidateDefinition()
	prior, existed := activityDefinitions[roiRaidNormalSelection]
	activityDefinitions[roiRaidNormalSelection] = definition
	t.Cleanup(func() {
		if existed {
			activityDefinitions[roiRaidNormalSelection] = prior
		} else {
			delete(activityDefinitions, roiRaidNormalSelection)
		}
	})
	prefix, err := game.OpenDefinition(t.Context(), t.Name()+"/cutoff", "fixture", game.ROIRaidDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := prefix.Dispatch(t.Context(), game.Event{ID: "created", Type: "activity.created"}); err != nil {
		t.Fatal(err)
	}
	cutoff := prefix.Snapshot().State
	cutoff["started"], cutoff["phase"], cutoff["sceneEpoch"] = true, "nest-exit", float64(4)
	trial := newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: definition.Kind, Selection: roiRaidNormalSelection, Scenes: map[int]int32{1: 24 << 3}, MainWriter: true,
		OwnerCharacterKey: 0x2000000011f35ec8, CutoffState: cutoff,
		CutoffEvidence: []string{"explicit offline earned prior Nest combat cutoff; actual Nest-exit crossing and Siege F6 lifecycle are tested"},
	})
	activity, primary := trial.activity, trial.sessions[1]
	input := func(request SelectedAccountRequest) {
		t.Helper()
		if err := primary.handleSelectedAccount(t.Context(), Plaintext{Payload: request.Marshal()}); err != nil {
			t.Fatal("ordinary movie ingress", request.Kind, err)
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
	input(roiCampaignNativePlayerFeedback(t, primary, 24, 1, true))
	if err := activity.projectROIRaid(t.Context(), game.Command{ID: "earned-nest-exit", Type: "objective.activate", Objective: "nest-exit"}, activity.game.Snapshot().State); err != nil {
		t.Fatal(err)
	}
	trigger, err := toOrbisIncident.translate(triggerIncidentBody(t, primary.selectedCore.Join.Identity.CharacterKey,
		StorySensorKey{roiRaidScenarioRegistry, 29, 229}))
	if err != nil {
		t.Fatal(err)
	}
	input(NewSelectedAccountRequest(primary.serviceToken, SAIncident, trigger, 0))
	movie := activity.cinematic
	if movie == nil || movie.key != (StorySensorKey{roiRaidSiegeRegistry, 6, 96}) || movie.playing || movie.completed ||
		activity.game.Snapshot().State["phase"] != "horizon-cinematic" {
		t.Fatalf("actual Nest exit did not request a separate source Siege movie admission: movie=%v phase=%v story=%+v owned=%v wire=%+v trigger=%+v", movie, activity.game.Snapshot().State["phase"], primary.selectedCore.Story, primary.selectedCoreOwned, primary.restorationWire().current, primary.selectedCore.MissionAuthority[StorySensorKey{roiRaidScenarioRegistry, 29, 229}])
	}
	join := NewSelectedAccountRequest(primary.serviceToken, SAJoinRequest, nil, 0)
	input(roiFilmIncidentRequest(t, join, IncidentCinematicRetired, 10, movie.owner, movie.key))
	if activity.game.Snapshot().State["phase"] != "horizon-cinematic" {
		t.Fatal("unplayed retirement bypassed fresh native movie admission")
	}
	input(movieCurrentRequest(join, 184, EmptyDefinitionHash))
	input(roiCampaignNativePlayerFeedback(t, primary, 23, 1, false))
	if movie.playing {
		t.Fatal("Ready-only feedback borrowed the previous playable Started")
	}
	input(roiCampaignNativePlayerFeedback(t, primary, 23, 2, true))
	input(startupLoadRequest(join, 3, movie.definition.Scene))
	input(startupLoadRequest(join, 0, movie.definition.Scene))
	if !movie.playing {
		t.Fatal("fresh source raid Current/Ready/Started failed to publish playback")
	}
	input(roiFilmIncidentRequest(t, join, IncidentCinematicRetired, 20, movie.owner+1, movie.key))
	input(roiFilmIncidentRequest(t, join, IncidentCinematicStarted, 30, movie.owner, movie.key))
	input(roiFilmIncidentRequest(t, join, IncidentCinematicRetired, 29, movie.owner, movie.key))
	if activity.game.Snapshot().State["phase"] != "horizon-cinematic" {
		t.Fatal("foreign owner or older retirement advanced the shared phase")
	}
	retired := roiFilmIncidentRequest(t, join, IncidentCinematicRetired, 31, movie.owner, movie.key)
	input(retired)
	state := activity.game.Snapshot().State
	if !movie.completed || state["phase"] != "horizon" || state["siege"].(map[string]any)["stage"] != "turrets" || state["completed"] == true {
		t.Fatal("owned real retirement did not reach only the Siege opening", state["phase"])
	}
	rig, published := primary.selectedCore.MissionAuthority[StorySensorKey{roiRaidSiegeRegistry, 4, 0}].(ObjectInitialState)
	if !published || !rig.Enabled || rig.Generation <= 0 || len(rig.Arguments) != 1 || !rig.Arguments[0].ReportBoundEntity {
		t.Fatal("owned movie handoff did not publish the actual source engine allocation", rig)
	}
	for index, living := range []bool{true, false} {
		record := StorySenseRecord{Sensor: StorySensorKey{roiRaidSiegeRegistry, 4, 0}, State: rig.Generation,
			Sequence: uint32(10 + index), Enabled: living,
			Values: []StoryValue{{Schema: 0x80800478, BoundEntity: &ObjectBoundEntitySenseState{}}}}
		body := carryRecoverySenseBatch(record)
		writeMSBUintBits(body, 0, 10, uint64(primary.selectedCore.Load.Epoch)<<1)
		input(NewSelectedAccountRequest(primary.serviceToken, SAKind06, body, 0))
		retained := primary.selectedCore.Senses[record.Sensor]
		if retained.Sequence != record.Sequence || retained.Enabled != living {
			t.Fatal("ordinary rig C06 fixture was not actually committed")
		}
		if activity.game.Snapshot().State["siege"].(map[string]any)["stage"] != "turrets" {
			t.Fatal("a whole-rig header was promoted to an individual weak-point outcome")
		}
	}
	epoch := state["sceneEpoch"]
	input(retired)
	if activity.game.Snapshot().State["sceneEpoch"] != epoch {
		t.Fatal("duplicate movie retirement advanced another raid phase")
	}
}

func TestROIRaidSiegeSharedIntroWaitsForEveryRetiredCurrentParticipant(t *testing.T) {
	var members []*activityInstance
	for range 2 {
		member, session := roiRaidInputFixture(t, "horizon-cinematic")
		session.conn.(*storyPartialWriteConn).fail = false
		// Per-member playback/retirement is a disclosed internal fixture in
		// this aggregate test; the preceding test owns its real wire path.
		scene := roiRaidSiegeCinematics()[0]
		serial := uint32(31)
		member.cinematic = &missionCinematicState{definition: scene, commandID: "shared-intro", key: StorySensorKey{roiRaidSiegeRegistry, 6, 96},
			core: session.selectedCore, owner: session.selectedCore.Join.Identity.CharacterKey, playing: true, completed: true,
			delivered: &serial, feedback: cinematicFeedback{Lifecycle: cinematicRetired, LastSerial: &serial}}
		session.selectedCore.Load.Goal = scene.Scene
		members = append(members, member)
	}
	host := members[0]
	group := &missionGroup{host: host, participants: members, admitted: map[*activityInstance]bool{}}
	for _, member := range members {
		member.group, member.game = group, host.game
		group.admitted[member] = true
	}
	if err := host.game.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	members[1].cinematic.completed = false
	if err := host.roiRaidSiegeCinematicPostDelivery(t.Context()); err != nil || host.game.Snapshot().State["phase"] != "horizon-cinematic" {
		t.Fatal("the first native retirement advanced an unretired peer", err)
	}
	members[1].cinematic.completed = true
	members[1].sockets[0].selectedCore.Senses[members[1].sockets[0].selectedCore.primaryPlayerSensorKey()].PlayerState.Core.Unknown09 = false
	if err := host.roiRaidSiegeCinematicPostDelivery(t.Context()); err != nil || host.game.Snapshot().State["phase"] != "horizon-cinematic" {
		t.Fatal("retired but unready peer borrowed another player's admission", err)
	}
	members[1].sockets[0].selectedCore.Senses[members[1].sockets[0].selectedCore.primaryPlayerSensorKey()].PlayerState.Core.Unknown09 = true
	if err := host.roiRaidSiegeCinematicPostDelivery(t.Context()); err != nil {
		t.Fatal(err)
	}
	if host.game.Snapshot().State["phase"] != "horizon" {
		t.Fatal("the whole retired/current party did not hand off to the actual opening")
	}
}
