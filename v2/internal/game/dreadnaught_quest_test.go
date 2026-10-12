package game_test

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type dreadnaughtQuestTrial struct {
	t        *testing.T
	runtime  *game.Instance
	sequence int
}

func newDreadnaughtQuestTrial(t *testing.T, definition game.Definition) *dreadnaughtQuestTrial {
	t.Helper()
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", definition, nil)
	if err != nil {
		t.Fatal(err)
	}
	return &dreadnaughtQuestTrial{t: t, runtime: runtime}
}

func (trial *dreadnaughtQuestTrial) send(kind string, data map[string]any) {
	trial.t.Helper()
	trial.sequence++
	if data == nil {
		data = map[string]any{}
	}
	state := trial.runtime.Snapshot().State
	for _, field := range []struct{ event, state string }{
		{"scene", "scene"}, {"epoch", "sceneEpoch"}, {"observationEpoch", "observationEpoch"},
	} {
		if _, exists := data[field.event]; !exists {
			data[field.event] = state[field.state]
		}
	}
	data["sequence"] = trial.sequence
	if err := trial.runtime.Dispatch(trial.t.Context(), game.Event{ID: fmt.Sprint(trial.sequence), Type: kind, Data: data}); err != nil {
		trial.t.Fatal(err)
	}
}

func (trial *dreadnaughtQuestTrial) count(kind, id string) int {
	count := 0
	for _, command := range trial.runtime.Snapshot().Pending {
		if command.Type == kind && command.Objective == id {
			count++
		}
	}
	return count
}

func (trial *dreadnaughtQuestTrial) clear(names ...string) {
	for _, name := range names {
		trial.send("strike.squad", map[string]any{"name": name, "generation": 2, "authorityGeneration": 2, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
}

func (trial *dreadnaughtQuestTrial) actor(name string, vitality int, retired bool) {
	trial.send("strike.actor", map[string]any{"name": name, "generation": 4, "authorityGeneration": 4, "bodyVitality": vitality, "shieldVitality": 0, "retired": retired})
}

func (trial *dreadnaughtQuestTrial) startSunless() {
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "founts"})
	trial.clear("sq_wizard1", "sq_wizard2", "sq_anchor_wizard")
	trial.send("strike.scene.ready", map[string]any{"id": "asylum"})
	for _, name := range []string{"rune_left", "rune_right"} {
		trial.send("strike.object", map[string]any{"name": name, "generation": 3, "authorityGeneration": 3, "authorityInteractionRevision": 1, "authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
	}
	trial.clear("sq_terrace_left", "sq_terrace_right")
	trial.clear("sq_suppress_left", "sq_suppress_right")
	trial.clear("sq_stormers_weak", "sq_stormers_strong")
	trial.clear("sq_door_bouncer", "sq_door_enforcer", "sq_door_guardian")
	trial.send("strike.scene.ready", map[string]any{"id": "crypts"})
	trial.send("strike.trigger", map[string]any{"name": "descended"})
}

func TestSunlessSwordQuestTimingAndIndependentKillProof(t *testing.T) {
	for _, test := range []struct {
		name           string
		elapsed        int64
		killGeneration int
		reportKill     bool
		wantCredit     bool
	}{
		{"inside_window", 29999, 2, true, true},
		{"exact_boundary", 30000, 2, true, true},
		{"outside_window", 30001, 2, true, false},
		{"boss_first", -1, 2, true, false},
		{"wrong_warden_generation", 1000, 3, true, false},
		{"quota_without_kill", 1000, 2, false, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			trial := newDreadnaughtQuestTrial(t, game.SunlessCellSwordQuestDefinition())
			trial.startSunless()
			trial.actor("darkblade", 11, false)
			if trial.count("encounter.activate", "warden_0") != 1 || trial.count("encounter.activate", "warden_1") != 0 {
				t.Fatal("wrong Warden admission")
			}
			trial.clear("sq_blademaster0")
			if trial.count("encounter.activate", "warden_retire_0") != 0 {
				t.Fatal("quota retired Warden before its terminal incident")
			}
			if test.reportKill {
				trial.send("strike.quest.kill", map[string]any{"name": "sq_blademaster0", "authorityGeneration": test.killGeneration, "atUnixMilli": 100000})
			}
			trial.send("strike.quest.kill", map[string]any{"name": "darkblade", "authorityGeneration": 4, "atUnixMilli": 100000 + test.elapsed, "requiresDeathWitness": true})
			trial.send("strike.actor.killed", map[string]any{"name": "darkblade", "authorityGeneration": 4, "killed": true, "requiresDeathWitness": true})
			if trial.count("strike.quest.credit", "sunless.arc") != 0 {
				t.Fatal("credit preceded the native boss death witness")
			}
			trial.actor("darkblade", 0, false)
			want := 0
			if test.wantCredit {
				want = 1
			}
			if got := trial.count("strike.quest.credit", "sunless.arc"); got != want {
				t.Fatalf("Arc credits %d, want %d", got, want)
			}
			if trial.count("strike.quest.credit", "sunless.void") != 0 || trial.count("strike.quest.credit", "sunless.solar") != 0 {
				t.Fatal("unrelated sword objective credited")
			}
			if trial.count("strike.quest.credit", "sunless.complete") != 1 {
				t.Fatal("earned strike completion did not credit its owned discovery quest")
			}
			if trial.count("activity.complete", "sunless-cell") != 1 {
				t.Fatal("quest eligibility blocked normal strike completion")
			}
		})
	}
}

func TestSunlessSwordQuestReconcilesOnlySealedEligibleQuota(t *testing.T) {
	for _, test := range []struct {
		name               string
		quotaBeforeKill    bool
		quotaBeforeBoss    bool
		resultsBeforeQuota bool
	}{
		{"quota_then_kill", true, true, false},
		{"kill_then_quota", false, true, false},
		{"quota_after_completion", false, false, false},
		{"quota_after_results", false, false, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			trial := newDreadnaughtQuestTrial(t, game.SunlessCellSwordQuestDefinition())
			trial.startSunless()
			trial.actor("darkblade", 11, false)
			if test.quotaBeforeKill {
				trial.clear("sq_blademaster0")
			}
			trial.send("strike.quest.kill", map[string]any{"name": "sq_blademaster0", "authorityGeneration": 2, "atUnixMilli": 100000})
			if !test.quotaBeforeKill && test.quotaBeforeBoss {
				trial.clear("sq_blademaster0")
			}
			trial.send("strike.quest.kill", map[string]any{"name": "darkblade", "authorityGeneration": 4, "atUnixMilli": 101000, "requiresDeathWitness": true})
			trial.send("strike.actor.killed", map[string]any{"name": "darkblade", "authorityGeneration": 4, "killed": true, "requiresDeathWitness": true})
			trial.actor("darkblade", 0, false)
			if test.resultsBeforeQuota {
				trial.send("mission.countdown.elapsed", nil)
			}
			if !test.quotaBeforeBoss {
				if trial.count("activity.complete", "sunless-cell") != 1 || trial.count("strike.quest.credit", "sunless.arc") != 0 {
					t.Fatal("completion waited for quota or credited before corroboration")
				}
				// Rejected identity/generation records must neither corroborate the
				// kill nor poison the later valid observation's sequence state.
				for _, changed := range []map[string]any{
					{"scene": "asylum"}, {"epoch": 0}, {"observationEpoch": 99},
					{"generation": 3, "authorityGeneration": 3}, {"generation": 3},
					{"name": "sq_blademaster1"},
				} {
					data := map[string]any{"name": "sq_blademaster0", "generation": 2, "authorityGeneration": 2, "quota": []int{1}, "consumedByTemplate": []int{1}}
					for key, value := range changed {
						data[key] = value
					}
					trial.send("strike.squad", data)
					if trial.count("strike.quest.credit", "sunless.arc") != 0 {
						t.Fatal("late unrelated observation credited")
					}
				}
				trial.clear("sq_blademaster0")
			}
			trial.clear("sq_blademaster0")
			if trial.count("strike.quest.credit", "sunless.arc") != 1 || trial.count("activity.complete", "sunless-cell") != 1 || trial.count("strike.quest.credit", "sunless.complete") != 1 {
				t.Fatal("ordered corroboration lost or duplicated earned credit/completion")
			}
			if got := trial.count("encounter.activate", "warden_retire_0"); got != 1 {
				t.Fatalf("corroborated Warden retired%d times, want1", got)
			}
		})
	}
}

func TestSunlessSwordQuestLateQuotaCannotAdmitNewKillsOrInvalidTimes(t *testing.T) {
	for _, test := range []struct {
		name                 string
		killBeforeBoss       bool
		elapsed              int64
		requiresDeathWitness bool
	}{
		{"kill_after_completion", false, 1000, false},
		{"boss_before_warden", true, -1, false},
		{"outside_window", true, 30001, false},
		{"missing_warden_death_witness", true, 1000, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			trial := newDreadnaughtQuestTrial(t, game.SunlessCellSwordQuestDefinition())
			trial.startSunless()
			trial.actor("darkblade", 11, false)
			kill := map[string]any{"name": "sq_blademaster0", "authorityGeneration": 2, "atUnixMilli": 100000, "requiresDeathWitness": test.requiresDeathWitness}
			if test.killBeforeBoss {
				trial.send("strike.quest.kill", kill)
			}
			trial.send("strike.quest.kill", map[string]any{"name": "darkblade", "authorityGeneration": 4, "atUnixMilli": 100000 + test.elapsed, "requiresDeathWitness": true})
			trial.send("strike.actor.killed", map[string]any{"name": "darkblade", "authorityGeneration": 4, "killed": true, "requiresDeathWitness": true})
			trial.actor("darkblade", 0, false)
			if !test.killBeforeBoss {
				trial.send("strike.quest.kill", kill)
			}
			trial.clear("sq_blademaster0")
			if trial.count("strike.quest.credit", "sunless.arc") != 0 || trial.count("activity.complete", "sunless-cell") != 1 {
				t.Fatal("late quota admitted an ineligible kill or blocked normal completion")
			}
		})
	}
}

func TestSunlessSwordQuestRetryClearsOldTimingAndOrdinaryOmitsWardens(t *testing.T) {
	for _, quest := range []bool{false, true} {
		definition := game.SunlessCellDefinition()
		if quest {
			definition = game.SunlessCellSwordQuestDefinition()
		}
		trial := newDreadnaughtQuestTrial(t, definition)
		trial.startSunless()
		trial.actor("darkblade", 2, false)
		if quest {
			for index := range 3 {
				if trial.count("encounter.activate", fmt.Sprintf("warden_%d", index)) != 1 {
					t.Fatal("rapid damage lost a Warden admission")
				}
			}
			trial.clear("sq_blademaster0")
			trial.send("strike.quest.kill", map[string]any{"name": "sq_blademaster0", "authorityGeneration": 2, "atUnixMilli": 100000})
			trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
			trial.send("strike.checkpoint.retry", map[string]any{"epoch": trial.runtime.Snapshot().State["sceneEpoch"].(float64) + 1})
			trial.send("strike.trigger", map[string]any{"name": "descended"})
		} else if trial.count("encounter.activate", "warden_0") != 0 {
			t.Fatal("ordinary strike admitted a sword Warden")
		}
		trial.send("strike.quest.kill", map[string]any{"name": "darkblade", "authorityGeneration": 4, "atUnixMilli": 110000})
		trial.send("strike.actor.killed", map[string]any{"name": "darkblade", "authorityGeneration": 4, "killed": true})
		if trial.count("strike.quest.credit", "sunless.arc") != 0 {
			t.Fatal("old attempt or ordinary variant credited sword quest")
		}
	}
}

func (trial *dreadnaughtQuestTrial) startShield() {
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "hold"})
	trial.send("strike.actor.killed", map[string]any{"name": "tank", "authorityGeneration": 4, "killed": true, "requiresDeathWitness": true})
	trial.actor("tank", 0, false)
	trial.send("strike.scene.ready", map[string]any{"id": "narthex"})
	trial.clear("sq_psions01", "sq_phalanx01", "sq_legionary01")
	trial.send("strike.object", map[string]any{"name": "scan", "generation": 3, "authorityGeneration": 3, "authorityInteractionRevision": 1, "authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
	trial.actor("melee", 7, false)
	trial.clear("sq_enforcers_lite01", "sq_legionary02")
	trial.actor("mortar", 7, false)
	trial.clear("sq_enforcers_heavy01", "sq_centurion01")
}

func TestShieldShotgunQuestCreditsEachNativeFinalBlowIndependently(t *testing.T) {
	trial := newDreadnaughtQuestTrial(t, game.ShieldBrothersShotgunQuestDefinition())
	trial.startShield()
	trial.send("strike.quest.kill", map[string]any{"name": "melee", "authorityGeneration": 4, "shotgun": true})
	trial.send("strike.actor.killed", map[string]any{"name": "melee", "authorityGeneration": 4, "killed": true, "requiresDeathWitness": true})
	trial.actor("melee", 0, true)
	if trial.count("strike.quest.credit", "shield.valus-mauual") != 0 {
		t.Fatal("retirement credited a shotgun kill")
	}
	trial.actor("melee", 0, false)
	if trial.count("strike.quest.credit", "shield.valus-mauual") != 1 {
		t.Fatal("proved melee brother shotgun kill was not credited")
	}
	trial.send("strike.quest.kill", map[string]any{"name": "mortar", "authorityGeneration": 4, "shotgun": false})
	// A later duplicate cannot relabel the first final blow as a shotgun.
	trial.send("strike.quest.kill", map[string]any{"name": "mortar", "authorityGeneration": 4, "shotgun": true})
	trial.send("strike.actor.killed", map[string]any{"name": "mortar", "authorityGeneration": 4, "killed": true, "requiresDeathWitness": true})
	trial.actor("mortar", 0, false)
	if trial.count("strike.quest.credit", "shield.valus-tluurn") != 0 {
		t.Fatal("non-shotgun final blow credited")
	}
	if trial.count("strike.quest.credit", "shield.complete") != 1 {
		t.Fatal("earned strike completion did not credit its owned discovery quest")
	}
	if trial.count("activity.complete", "shield-brothers") != 1 {
		t.Fatal("shotgun condition blocked ordinary encounter completion")
	}
}
