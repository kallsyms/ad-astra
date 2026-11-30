package bap

import (
	"context"
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Earlier mission objectives are explicit test setup. The production mission
// handlers earn the finale phase; the actor evidence below remains original
// native packets, independently pinned by the capture fixture.
func prepareWolvesActorFinaleForTest(t *testing.T, runtime *game.Instance) {
	t.Helper()
	serial := 0
	send := func(kind string, data map[string]any) {
		t.Helper()
		serial++
		if data == nil {
			data = map[string]any{}
		}
		state := runtime.Snapshot().State
		data["scene"], data["epoch"], data["observationEpoch"] = state["scene"], state["sceneEpoch"], state["observationEpoch"]
		data["atUnixMilli"] = 1_000_000
		if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprintf("prerequisite/%d", serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "ruins"})
	send("strike.trigger", map[string]any{"name": "ruins-arrival"})
	send("strike.scene.ready", map[string]any{"id": "vault"})
	send("strike.trigger", map[string]any{"name": "vault-arrival"})
	send("strike.trigger", map[string]any{"name": "oracle-arrival"})
	for _, squad := range []struct {
		name  string
		quota []int
	}{
		{"sq_intro_cap", []int{1}}, {"sq_intro_cap_a", []int{1}},
		{"enc_intro_wave._squad[0]", []int{1, 1}}, {"enc_intro_wave._squad[1]", []int{1}},
		{"enc_intro_wave._squad[2]", []int{1}}, {"enc_intro_wave._squad[3]", []int{1}},
		{"enc_intro_wave._squad[4]", []int{1}}, {"enc_intro_wave._squad[5]", []int{1}},
		{"enc_intro_snipe._squad[0]", []int{1}}, {"enc_intro_snipe._squad[1]", []int{1}},
	} {
		send("strike.squad", map[string]any{"name": squad.name, "sequence": 1, "generation": 1,
			"authorityGeneration": 1, "quota": squad.quota, "consumedByTemplate": squad.quota})
	}
	for _, name := range []string{"oracle-do", "oracle-ti", "oracle-fa", "oracle-re", "oracle-mi", "oracle-so"} {
		send("strike.object", map[string]any{"name": name, "sequence": 1, "generation": 1,
			"authorityGeneration": 1, "boundDead": true, "hasLiveEntity": false})
	}
	if state := runtime.Snapshot().State; state["phase"] != "finale" || state["oraclesCleared"] != true {
		t.Fatal("production mission prerequisites failed", state)
	}
}

func newWolvesColdActorTrial(t *testing.T) coldActorTrial {
	t.Helper()
	trial := newColdActorTrial(t)
	definition := game.WolvesGambitDefinition()
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "owner", definition, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.Dispatch(t.Context(), game.Event{ID: "created", Type: "activity.created"}); err != nil {
		t.Fatal(err)
	}
	prepareWolvesActorFinaleForTest(t, runtime)
	if err := runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	trial.activity.game = runtime
	trial.activity.kind, trial.activity.selection = "wolves-gambit", wolvesGambitSelection
	// This test covers native intake and the actual mission observers. Network
	// command delivery and its receipts have separate integration fixtures.
	policy := wolvesGambitDefinition()
	adapter := *policy.Adapter
	adapter.Project = func(context.Context, *activityInstance, game.Command, map[string]any) error { return nil }
	adapter.Schedule = nil
	policy.Adapter = &adapter
	trial.activity.policy = &policy
	core := trial.session.selectedCore
	core.Selection = wolvesGambitSelection
	core.PlayerCharacterKey = core.Join.Identity.CharacterKey
	core.Join.Identity.AccountKey = 11
	trial.session.resourceJoin = &core.Join
	core.MissionAuthority[core.primaryPlayerSensorKey()] = missionPlayerState{initialPlayerSensorState(core.Join.Identity.CharacterKey)}
	core.MissionAuthority[core.lifetimeSensorKey()] = initialActivityLifetimeState(ActivityLifetimePlaying)
	return trial
}

func TestWolvesGambitActualColdGenerationSpearInput(t *testing.T) {
	t.Parallel()
	trial := newWolvesColdActorTrial(t)
	trial.send(t, trial.packets[230])
	trial.enable()
	for _, frame := range []int{1386, 1521, 1522} {
		trial.send(t, trial.packets[frame])
	}
	trial.send(t, trial.terminal)
	if trial.activity.game.Snapshot().State["spearCleared"] == true {
		t.Fatal("actual Spear terminal bypassed newer retirement")
	}
	trial.send(t, trial.packets[1544])
	state := trial.activity.game.Snapshot().State
	if state["spearCleared"] != true || state["captainsCleared"] != false || state["completed"] != false || state["phase"] != "finale" {
		t.Fatal("native Spear lifecycle did not clear only its production mission gate", state)
	}
	if actor := trial.actor(); actor["boundWitness"] != true || actor["sequence"] != float64(355) {
		t.Fatal("production observer lost genuine intermediate/getter evidence", actor)
	}
}

func TestWolvesGambitActualColdGenerationCaptainCohort(t *testing.T) {
	t.Parallel()
	packets := coldActorPacketsFrom(t, "captains-cold-generation-actual-fixture.json", 26,
		"857bfb5e14f21fa5f5804eeb893a282a43067ed3026ed7681ffb945c11c61731")
	left, right := StorySensorKey{0xf300fb1f, 2, 9}, StorySensorKey{0xf300fb1f, 2, 12}
	// The tuple is repeated. These are two source-cohort terminals, never an
	// assignment of a terminal serial to either individual captain.
	for _, terminal := range []struct {
		frame  int
		serial uint32
	}{{1523, 0x258fb1c0}, {3857, 0x258fb1d2}} {
		incident, err := DecodeStoryIncident(packets[terminal.frame].request(t).Body)
		if err != nil {
			t.Fatal(err)
		}
		report, err := DecodeCombatIncident(incident)
		if err != nil || report.Context.Header.Serial != terminal.serial || !authoredStrikeOrdinaryActorKillReport(incident, report) ||
			!report.Attacker.ownedBy(report.Context.Header.Subject) || report.Victim.Identity.CombatantNameHash == nil ||
			*report.Victim.Identity.CombatantNameHash != 0x621daea9 || report.Victim.Unknown10 == nil || *report.Victim.Unknown10 != 0x19c57e65 {
			t.Fatal("actual finite-cohort terminal identity changed", report, err)
		}
	}
	for _, name := range []string{"actual-native-order", "omit-cold-seed", "omit-right-baseline", "omit-second-terminal", "disabled", "authority-restart"} {
		t.Run(name, func(t *testing.T) {
			trial := newWolvesColdActorTrial(t)
			core := trial.session.selectedCore
			for _, key := range []StorySensorKey{left, right} {
				cold, enabled := coldActorAuthority(t, packets[178], key), coldActorAuthority(t, packets[259], key)
				if cold.Generation == nil || *cold.Generation != 1 || cold.Enabled || !enabled.Enabled || enabled.Generation != nil {
					t.Fatal("actual captain disabled/enable authority boundary changed", key)
				}
				core.MissionAuthority[key] = cold
			}
			if name != "omit-cold-seed" {
				trial.send(t, packets[230])
			}
			if name != "disabled" {
				for _, key := range []StorySensorKey{left, right} {
					demand := core.MissionAuthority[key].(ActorSensorState)
					demand.Enabled = true
					core.retainMissionSensorState(key, demand)
				}
			}
			if name != "omit-right-baseline" {
				trial.send(t, packets[1508])
			}
			trial.send(t, packets[1517])
			if name == "actual-native-order" {
				actors := trial.activity.game.Snapshot().State["actors"].(map[string]any)
				for actorName, sequence := range map[string]float64{"captain-left": 363, "captain-right": 440} {
					actor, _ := actors[actorName].(map[string]any)
					if actor["generation"] != float64(1) || actor["sequence"] != sequence || actor["retired"] != false || actor["boundWitness"] == true {
						t.Fatal("actual sparse one-shot baseline lost received identity or invented damage", actorName, actor)
					}
					if _, present := actor["bodyVitality"]; present {
						t.Fatal("sparse native baseline invented a BODY pool", actor)
					}
				}
			}
			if name == "authority-restart" {
				prepared := core.prepareMissionCommands()
				if _, err := prepared.apply(right, ActorSensorState{Enabled: true}, true, 1); err != nil {
					t.Fatal(err)
				}
				prepared.commit(core)
			}
			trial.send(t, packets[1523])
			trial.send(t, packets[1544])
			if trial.activity.game.Snapshot().State["captainsCleared"] == true {
				t.Fatal("one terminal or one retirement cleared two source actors")
			}
			trial.send(t, packets[3856])
			if name != "omit-second-terminal" {
				trial.send(t, packets[3857])
			}
			if trial.activity.game.Snapshot().State["captainsCleared"] == true {
				t.Fatal("second terminal cleared before the last newer retiredzero")
			}
			trial.send(t, packets[3860])
			state := trial.activity.game.Snapshot().State
			if (state["captainsCleared"] == true) != (name == "actual-native-order") || state["completed"] != false || state["spearCleared"] != false {
				t.Fatal("captured cohort lifecycle advanced an unqualified mission gate", name, state)
			}
			stats := state["stats"].(map[string]any)
			if stats["kills"] != float64(0) || stats["deaths"] != float64(0) {
				t.Fatal("cohort observer routing fabricated personal combat statistics", stats)
			}
		})
	}
}
