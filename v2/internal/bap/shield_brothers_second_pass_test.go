package bap

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"
	"testing/synctest"
)

// Counterfactual native-schema inputs reuse the independently decoded trigger
// and quota layouts. Their Shield identity/serial fields are reconstructed;
// these are not original retail Shield packets.
func shieldSecondPassInput(t *testing.T, trial *shieldMusicTrial, request SelectedAccountRequest) {
	t.Helper()
	session := trial.sessions[1]
	if request.Kind == SAKind06 {
		if _, err := session.destinationCoreSensorFeedback(request); err != nil {
			t.Fatal(err)
		}
	}
	trial.activity.mu.Lock()
	defer trial.activity.mu.Unlock()
	if err := trial.activity.input(trial.ctx, session, request); err != nil {
		t.Fatal(err)
	}
}

func shieldSecondPassQuota(t *testing.T, trial *shieldMusicTrial, key StorySensorKey, generation, sequence uint32, consumed []int32) {
	t.Helper()
	session := trial.sessions[1]
	body := queensRansomHydraQuotaRequest(t, key, generation, sequence, consumed)
	writeMSBUintBits(body, 0, 10, uint64(session.restorationWire().sensorEpoch)<<1)
	shieldSecondPassInput(t, trial, NewSelectedAccountRequest(session.serviceToken, SAKind06, body, 0))
}

func shieldSecondPassPublishedObjective(t *testing.T, trial *shieldMusicTrial, reveal bool) {
	t.Helper()
	session := trial.sessions[1]
	active, inactive := 3, 6
	phase := int32(1)
	if reveal {
		active, inactive, phase = inactive, active, 2
	}
	published := func(key StorySensorKey) missionSensorState {
		return trial.activity.publishedStrikeCaptureAuthority(session, session.selectedCore, key)
	}
	current, ok := published(StorySensorKey{shieldMission, 32, active}).(PlayerObjectiveState)
	other, otherOK := published(StorySensorKey{shieldMission, 32, inactive}).(PlayerObjectiveState)
	life, lifeOK := published(earnedCheckpointSensor(t, "shield-brothers", strikeCommonRegistry, "lifetime", 16)).(ActivityLifetimeState)
	if !ok || !otherOK || current.Phase != 3 || other.Phase == 3 || !lifeOK || life.PhaseIndex != phase || life.MapBubble != 12 {
		t.Fatal("successful selected writer has wrong reveal-relative objective/lifetime", reveal, current, other, life)
	}
}

func TestShieldBrothersSecondPassHoldObjectiveUsesNativeReveal(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newShieldMusicTrial(t)
		trial.send(t, "activity.ready", nil)
		trial.scene(t, 96, "hold")
		shieldSecondPassPublishedObjective(t, trial, false)
		session := trial.sessions[1]
		core := session.selectedCore
		tankKey := StorySensorKey{shieldHold, 2, 29}
		tank := core.MissionAuthority[tankKey].(ActorSensorState)
		if !tank.Enabled || tank.Generation == nil {
			t.Fatal("objective staging removed the previously allocated hidden tank")
		}
		doorKey := earnedCheckpointSensor(t, "shield-brothers", shieldHoldDoors, "bay1_door_device", 22)
		door := core.MissionAuthority[doorKey]
		populationMark := trial.PopulationMark()
		trigger := StorySensorKey{shieldMission, 29, 28}
		request := gateLordOptionalTriggerRequest(t, session, trigger, 700)
		shieldSecondPassInput(t, trial, request)
		shieldSecondPassPublishedObjective(t, trial, true)
		trial.authority(t, 16)
		if !reflect.DeepEqual(tank, core.MissionAuthority[tankKey]) || !reflect.DeepEqual(door, core.MissionAuthority[doorKey]) {
			t.Fatal("navigation phase changed fixed tank lifetime or physical door")
		}
		for _, row := range trial.PopulationObservations()[populationMark:] {
			if row.Key == tankKey && !row.Refresh {
				t.Fatal("reveal unnecessarily republished the hidden tank allocation", row)
			}
		}
		voiceMark := trial.Mark()
		shieldSecondPassInput(t, trial, request)
		trial.AssertNone(t, voiceMark, StorySensorKey{shieldBrothersMusicRegistry, 5, 5})
		trial.scene(t, 152, "mausoleum")
		trial.scene(t, 96, "hold")
		shieldSecondPassPublishedObjective(t, trial, true)
		trial.send(t, "combat.report", map[string]any{"kind": "death", "solo": true})
		trial.retainedRefresh(t, 16)
		trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": true})
		trial.retainedRefresh(t, 16)
		trial.send(t, "combat.report", map[string]any{"kind": "death", "solo": true})
		epoch := trial.activity.game.Snapshot().State["sceneEpoch"].(float64)
		retryMark := trial.MusicMark()
		trial.send(t, "strike.checkpoint.retry", map[string]any{"scene": "hold", "epoch": epoch + 1})
		shieldSecondPassPublishedObjective(t, trial, true)
		trial.retainedRefresh(t, 16)
		var closeHeader, restoredHeader uint32
		for _, row := range trial.MusicObservations()[retryMark:] {
			if row.Key != shieldMusicKey || row.Refresh {
				continue
			}
			if slices.Equal(row.State.Arguments, []uint32{0}) {
				closeHeader = row.Header
			}
			if slices.Equal(row.State.Arguments, []uint32{16}) {
				restoredHeader = row.Header
			}
		}
		if closeHeader == 0 || restoredHeader <= closeHeader {
			t.Fatal("tank retry omitted close/reselect writer ordering", closeHeader, restoredHeader)
		}
		body, err := json.Marshal(map[string]any{"initial_phase": 1, "reveal_phase": 2, "tank_generation": *tank.Generation,
			"limits": "Native-schema trigger through registered adapter and successful writer; hidden tank allocation remains unchanged, no audible/physical trial"})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("D1_SHIELD_SECOND_PASS_OBJECTIVE_JSON=%s", body)
	})
}

func TestShieldBrothersSecondPassSupportSurvivorsKeepPublishedLives(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newShieldMusicTrial(t)
		trial.send(t, "activity.ready", nil)
		trial.arena(t)
		core := trial.sessions[1].selectedCore
		key := earnedCheckpointSensor(t, "shield-brothers", shieldNarthex, "sq_psions01", 1)
		before := core.MissionAuthority[key].(SquadSensorState)
		if before.Generation == nil || before.SpawnSeed == nil || before.DesiredMemberCounts == nil {
			t.Fatal("missing cold cohort")
		}
		shieldSecondPassQuota(t, trial, key, *before.Generation, 20, []int32{2})
		squads := trial.activity.game.Snapshot().State["squads"].(map[string]any)
		if squads["sq_psions01"] == nil {
			t.Fatal("native partial quota was not admitted")
		}
		if trial.activity.game.Snapshot().State["phase"] != "arena" {
			t.Fatal("partial quota earned scan")
		}
		trial.scene(t, 88, "deck")
		mark := trial.PopulationMark()
		trial.scene(t, 80, "narthex")
		after := core.MissionAuthority[key].(SquadSensorState)
		if after.Generation == nil || *after.Generation != *before.Generation || after.SpawnSeed == nil || *after.SpawnSeed != *before.SpawnSeed ||
			!slices.Equal(*after.DesiredMemberCounts, *before.DesiredMemberCounts) {
			t.Fatal("ordinary arena return recreated living support", before, after)
		}
		found := false
		for _, row := range trial.PopulationObservations()[mark:] {
			if row.Key != key || row.Refresh {
				continue
			}
			found = true
			generation, seed, _ := wolvesGambitSquadWireIdentity(t, row.Record)
			if generation != nil || seed != nil {
				t.Fatal("actual restore writer reallocated support", generation, seed)
			}
		}
		if !found {
			t.Fatal("no successful support restore write")
		}
		shieldSecondPassQuota(t, trial, key, *before.Generation, 21, []int32{2})
		if trial.activity.game.Snapshot().State["phase"] != "arena" {
			t.Fatal("retained partial quota became completion")
		}
		shieldSecondPassQuota(t, trial, key, *before.Generation, 22, []int32{4})
		trial.clear(t, "sq_phalanx01", "sq_legionary01")
		if trial.activity.game.Snapshot().State["phase"] != "scan" {
			t.Fatal("retained native quota could not earn scan")
		}
	})
}

func TestShieldBrothersSecondPassCommittedTankCheckpointDoesNotNeedNewCrossing(t *testing.T) {
	trial := newEarnedCheckpointTrial(t, shieldBrothersDefinition(), shieldBrothersSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "hold"})
	if trial.runtime.Snapshot().State["tankRevealed"] != false {
		t.Fatal("fresh ordinary Hold did not begin before the reveal")
	}
	trial.death()
	core, _ := trial.resetRetry(96)
	state := trial.runtime.Snapshot().State
	key := earnedCheckpointSensor(t, "shield-brothers", shieldMission, "overlord_hold_tank_phase.pf_destroy_tank._player_objective", 32)
	objective := core.MissionAuthority[key].(PlayerObjectiveState)
	if state["tankRevealed"] != true || state["phase"] != "tank" || objective.Phase != 3 {
		t.Fatal("committed authored tank insertion waited for a prior volume", state, objective)
	}
}

func TestShieldBrothersSecondPassRevealRejectsUnwrittenEnable(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newShieldMusicTrial(t)
		trial.send(t, "activity.ready", nil)
		trial.scene(t, 96, "hold")
		key := StorySensorKey{shieldMission, 29, 28}
		command := func(enabled bool) []storySensorCommand {
			return []storySensorCommand{primarySensorCommand(shieldMission, "overlord_hold_tank_phase.pt_tank", 29, TriggerInitialState{Enabled: enabled})}
		}
		if err := trial.activity.projectStoryCommands(trial.ctx, "shield-reveal-off", command(false)); err != nil {
			t.Fatal(err)
		}
		trial.connections[1].fail.Store(true)
		if err := trial.activity.projectStoryCommands(trial.ctx, "shield-reveal-on", command(true)); err == nil {
			t.Fatal("control did not fail actual write")
		}
		session := trial.sessions[1]
		request := gateLordOptionalTriggerRequest(t, session, key, 801)
		trial.activity.mu.Lock()
		_ = trial.activity.input(trial.ctx, session, request)
		trial.activity.cancelMissionDeadline()
		trial.activity.mu.Unlock()
		if trial.activity.game.Snapshot().State["tankRevealed"] != false {
			t.Fatal("prepared-only trigger earned tank objective")
		}
		shieldSecondPassPublishedObjective(t, trial, false)
		trial.connections[1].fail.Store(false)
		if err := trial.activity.projectStoryCommands(trial.ctx, "shield-reveal-on", command(true)); err != nil {
			t.Fatal(err)
		}
		shieldSecondPassInput(t, trial, request)
		shieldSecondPassPublishedObjective(t, trial, true)
	})
}
