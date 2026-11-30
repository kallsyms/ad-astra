package bap

import (
	"errors"
	"testing"
	"testing/synctest"
)

// Exercise the already-admitted production consumer with receiver feedback.
// The general startup wrapper can reject pending output before reaching this
// consumer; that separate outer admission policy remains unchanged.
func currentGhostLinkConsumerInput(t *testing.T, trial *prometheanCodeAVServing, request SelectedAccountRequest) error {
	t.Helper()
	session := trial.sessions[1]
	request.ServiceToken = session.serviceToken
	if _, err := session.destinationCoreSensorFeedback(request); err != nil {
		return err
	}
	scenes, err := prometheanCodeSpec().resolve()
	if err != nil {
		return err
	}
	trial.activity.mu.Lock()
	defer trial.activity.mu.Unlock()
	return trial.activity.authoredStrikeInput(trial.ctx, session, request, scenes)
}

// Promethean's independently source-qualified final F63 provides a real
// registered consumer. Inputs and failed writes are generated fixtures; no
// gameplay admission, scanner time or audible dialogue is inferred.
func TestAuthoredStrikeGhostLinkPreparedAuthorityCannotAcknowledgeFailedWrite(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		trial := newPrometheanCodeAVServing(t, nil, 88)
		trial.codes(t)
		activity, session := trial.activity, trial.sessions[1]
		key := StorySensorKey{prometheanCodeMission, 63, 16}
		revision := session.selectedCore.MissionAuthority[key].(GhostLinkState).RestartRevision
		commands := func(enabled bool) []storySensorCommand {
			return []storySensorCommand{primarySensorCommand(prometheanCodeMission,
				"open_door_mind_a_phase.get_codes_ghost_link", 63, GhostLinkState{Enabled: enabled, RestartRevision: revision})}
		}
		if err := activity.projectStoryCommands(trial.ctx, "ghost-link-disabled", commands(false)); err != nil {
			t.Fatal(err)
		}
		trial.connections[1].fail.Store(true)
		if err := activity.projectStoryCommands(trial.ctx, "ghost-link-unwritten", commands(true)); err == nil {
			t.Fatal("negative did not freeze a failed scanner write")
		}
		if err := currentGhostLinkConsumerInput(t, trial, trial.scanRequest(true, 0.25, revision)); err != nil && !errors.Is(err, errStoryStreamPending) {
			t.Fatal("unexpected acknowledgement error", err)
		}
		if activity.game.Snapshot().State["codesAnalysisStarted"] == true {
			t.Fatal("prepared scanner borrowed an unwritten enable")
		}
		trial.connections[1].fail.Store(false)
		if err := activity.projectStoryCommands(trial.ctx, "ghost-link-unwritten", commands(true)); err != nil {
			t.Fatal(err)
		}
		if err := activity.drain(trial.ctx); err != nil {
			t.Fatal(err)
		}
		trial.scan(t, true, 0.3, revision)
		if activity.game.Snapshot().State["codesAnalysisStarted"] != true {
			t.Fatal("written current scanner failed acknowledgement")
		}
	})
}

func TestAuthoredStrikeGhostLinkRetainedAuthoritySurvivesUnrelatedFrozenOutput(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		trial := newPrometheanCodeAVServing(t, nil, 88)
		trial.codes(t)
		activity, session := trial.activity, trial.sessions[1]
		key := StorySensorKey{prometheanCodeMission, 63, 16}
		revision := session.selectedCore.MissionAuthority[key].(GhostLinkState).RestartRevision
		unrelated := []storySensorCommand{primarySensorCommand(prometheanCodeMine,
			"taken_fx_controller_mind_a.taken_area_fx_object", 4, ObjectInitialState{})}
		trial.connections[1].fail.Store(true)
		if err := activity.projectStoryCommands(trial.ctx, "ghost-link-unrelated", unrelated); err == nil {
			t.Fatal("negative did not freeze unrelated output")
		}
		err := currentGhostLinkConsumerInput(t, trial, trial.scanRequest(true, 0.25, revision))
		if err != nil && !errors.Is(err, errStoryStreamPending) {
			t.Fatal("unexpected delivery error", err)
		}
		if activity.game.Snapshot().State["codesAnalysisStarted"] != true {
			t.Fatal("unrelated frozen output discarded committed scan")
		}
		trial.connections[1].fail.Store(false)
		if err := activity.projectStoryCommands(trial.ctx, "ghost-link-unrelated", unrelated); err != nil {
			t.Fatal(err)
		}
		if err := activity.drain(trial.ctx); err != nil {
			t.Fatal(err)
		}
		voice := session.selectedCore.MissionAuthority[StorySensorKey{prometheanCodeAudio, 5, 9}].(SequenceSensorState)
		if voice.Marker == 255 {
			t.Fatal("durably earned scan never reached selected writer")
		}
	})
}
