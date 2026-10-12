package game_test

import "testing"

func (h *undyingTrial) commandCount(kind, objective string) int {
	count := 0
	for _, command := range h.runtime.Snapshot().Pending {
		if command.Type == kind && command.Objective == objective {
			count++
		}
	}
	return count
}

func hungerBossTrial(t *testing.T) *undyingTrial {
	t.Helper()
	h := newUndyingTrial(t, true, true)
	h.send("strike.scene.ready", map[string]any{"id": "lower"})
	h.clear("sq_initial_vex_left_1", "sq_initial_vex_left_2", "sq_initial_vex_right_1", "sq_initial_vex_right_2", "sq_initial_vex_sniper",
		"sq_initial_taken_base", "sq_initial_taken_center", "sq_initial_taken_left", "sq_initial_taken_right")
	for _, name := range []string{"lower-polyp-a", "lower-polyp-b1", "lower-polyp-b2", "lower-polyp-b3"} {
		h.send("strike.object", map[string]any{"name": name, "sequence": 1, "generation": 2, "authorityGeneration": 2, "boundDead": true})
	}
	h.clear("sq_taken_blight_boss_1", "sq_taken_blight_boss_2")
	h.send("strike.scene.ready", map[string]any{"id": "upper"})
	h.clear("sq_initial_taken_1", "sq_initial_taken_2", "sq_initial_vex_1", "sq_initial_vex_2")
	for _, name := range []string{"upper-polyp-1", "upper-polyp-2"} {
		h.send("strike.object", map[string]any{"name": name, "sequence": 1, "generation": 2, "authorityGeneration": 2, "boundDead": true})
	}
	h.kill("necromancer")
	h.kill("cyclops")
	h.send("strike.scene.ready", map[string]any{"id": "boss-room"})
	h.clear("sq_hypo_vex_intro", "sq_hypo_vex_gate")
	h.send("strike.trigger", map[string]any{"name": "boss-start"})
	h.send("strike.actor", map[string]any{"name": "undying-mind", "sequence": 1, "generation": 2,
		"authorityGeneration": 2, "bodyVitality": 7, "retired": false})
	h.phase("boss")
	return h
}

func (h *undyingTrial) morgathKill(fields map[string]any) {
	data := map[string]any{"name": "sq_named_knight", "authorityGeneration": 2,
		"combatantHash": uint32(0x915f60d2), "requiresDeathWitness": false}
	for key, value := range fields {
		data[key] = value
	}
	h.send("strike.quest.kill", data)
}

func TestHungerPangsCreditsMorgathInEitherNativeObservationOrder(t *testing.T) {
	for _, quotaFirst := range []bool{false, true} {
		name := "kill_first"
		if quotaFirst {
			name = "quota_first"
		}
		t.Run(name, func(t *testing.T) {
			h := hungerBossTrial(t)
			retirements := h.commandCount("encounter.activate", "strike.retire-cleared")
			if quotaFirst {
				h.clear("sq_named_knight")
			} else {
				h.morgathKill(nil)
			}
			if h.commandCount("strike.quest.credit", "undying.morgath") != 0 ||
				h.commandCount("encounter.activate", "strike.retire-cleared") != retirements {
				t.Fatal("one witness credited or retired the named knight")
			}
			if quotaFirst {
				h.morgathKill(nil)
			} else {
				h.clear("sq_named_knight")
			}
			if h.commandCount("strike.quest.credit", "undying.morgath") != 1 {
				t.Fatal("matching terminal/quota witnesses did not credit the owned quest")
			}
			h.phase("boss") // Credit does not depend on killing the Undying Mind.
			h.morgathKill(nil)
			h.clear("sq_named_knight")
			if h.commandCount("strike.quest.credit", "undying.morgath") != 1 {
				t.Fatal("duplicate witness credited twice")
			}
			h.kill("undying-mind")
			h.phase("boss") // The earlier sequence1 vitality getter is stale.
			h.send("strike.actor", map[string]any{"name": "undying-mind", "sequence": 2,
				"generation": 2, "authorityGeneration": 2, "bodyVitality": 0, "retired": false})
			h.phase("mission_complete")
		})
	}
}

func TestHungerPangsRejectsUnrelatedAndStaleTerminalWitnesses(t *testing.T) {
	for name, fields := range map[string]map[string]any{
		"other_combatant":       {"combatantHash": uint32(0x98628da9)},
		"secondary_ai_identity": {"combatantHash": uint32(0x3699bd3d)},
		"other_actor":           {"name": "undying-mind"},
		"other_generation":      {"authorityGeneration": 3},
		"other_scene":           {"scene": "upper"},
		"old_scene_epoch":       {"epoch": 0},
		"old_observation_epoch": {"observationEpoch": 999},
		"fixed_actor_witness":   {"requiresDeathWitness": true},
	} {
		t.Run(name, func(t *testing.T) {
			h := hungerBossTrial(t)
			h.clear("sq_named_knight")
			h.morgathKill(fields)
			if h.commandCount("strike.quest.credit", "undying.morgath") != 0 {
				t.Fatal("unrelated or stale terminal witness credited Morgath")
			}
			h.morgathKill(nil)
			if h.commandCount("strike.quest.credit", "undying.morgath") != 1 {
				t.Fatal("invalid witness prevented later matching proof")
			}
		})
	}
}

func TestHungerPangsRetryDropsUncorroboratedTerminalWitness(t *testing.T) {
	h := hungerBossTrial(t)
	h.morgathKill(nil)
	epoch := h.runtime.Snapshot().State["sceneEpoch"].(float64)
	h.send("combat.report", map[string]any{"kind": "death", "solo": true})
	h.send("strike.checkpoint.retry", map[string]any{"epoch": epoch + 1})
	h.clear("sq_hypo_vex_intro", "sq_hypo_vex_gate")
	h.send("strike.trigger", map[string]any{"name": "boss-start"})
	h.send("strike.actor", map[string]any{"name": "undying-mind", "sequence": 1, "generation": 2,
		"authorityGeneration": 2, "bodyVitality": 7, "retired": false})
	h.clear("sq_named_knight")
	if h.commandCount("strike.quest.credit", "undying.morgath") != 0 {
		t.Fatal("old attempt terminal witness credited the replacement knight")
	}
	h.morgathKill(nil)
	if h.commandCount("strike.quest.credit", "undying.morgath") != 1 {
		t.Fatal("new attempt proof did not credit Morgath")
	}
}

func TestHungerPangsObservationRestartRetainsProofOnlyForSameAuthority(t *testing.T) {
	for _, quotaFirst := range []bool{false, true} {
		for _, replacement := range []bool{false, true} {
			name := "terminal_first_same_authority"
			if quotaFirst {
				name = "quota_first_same_authority"
			}
			if replacement {
				name += "_replacement"
			}
			t.Run(name, func(t *testing.T) {
				h := hungerBossTrial(t)
				if quotaFirst {
					h.clear("sq_named_knight")
				} else {
					h.morgathKill(nil)
				}
				h.send("strike.observation.restarted", nil)
				generation := 2
				if replacement {
					generation = 3
				}
				quota := func() {
					h.send("strike.squad", map[string]any{"name": "sq_named_knight", "sequence": 1,
						"generation": generation, "authorityGeneration": generation,
						"quota": []int{1}, "consumedByTemplate": []int{1}})
				}
				terminal := func() {
					h.morgathKill(map[string]any{"authorityGeneration": generation})
				}
				if quotaFirst {
					terminal()
				} else {
					quota()
				}
				if replacement {
					if h.commandCount("strike.quest.credit", "undying.morgath") != 0 {
						t.Fatal("replacement authority correlated old partial proof")
					}
					if quotaFirst {
						quota()
					} else {
						terminal()
					}
				}
				if h.commandCount("strike.quest.credit", "undying.morgath") != 1 {
					t.Fatal("same authority proof did not survive observation restart")
				}
			})
		}
	}
}

func TestHungerPangsOrdinaryReentryRetainsTerminalButRefreshesQuota(t *testing.T) {
	for _, quotaFirst := range []bool{false, true} {
		name := "terminal_first"
		if quotaFirst {
			name = "quota_first"
		}
		t.Run(name, func(t *testing.T) {
			h := hungerBossTrial(t)
			if quotaFirst {
				h.clear("sq_named_knight")
			} else {
				h.morgathKill(nil)
			}
			h.send("strike.scene.ready", map[string]any{"id": "route-11"})
			h.send("strike.scene.ready", map[string]any{"id": "boss-room"})
			if quotaFirst {
				h.morgathKill(nil)
				if h.commandCount("strike.quest.credit", "undying.morgath") != 0 {
					t.Fatal("departed scene's quota credited without fresh scoped getter")
				}
			}
			h.clear("sq_named_knight")
			if h.commandCount("strike.quest.credit", "undying.morgath") != 1 {
				t.Fatal("ordinary reentry lost admitted terminal proof for unchanged authority")
			}
			h.phase("boss")
		})
	}
}
