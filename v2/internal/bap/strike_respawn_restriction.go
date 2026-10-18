package bap

import "slices"

// These policies name encounter and earned travel boundaries independently of
// checkpoint coverage. Primary retail evidence and reconstruction limits are
// recorded in progress_logs/2026-10-17-darkness-implementation/strikes/.
// Source-supported current-map corrections live in the individual adapters;
// this callback does not normalize target maps or infer zones from privacy.
//
// Readiness, actual native Current, admission generations and reset suppression
// are enforced by the shared runtime. An interrupted encounter still describes
// its intended restriction; the reset lifecycle decides when it can rearm.
func strikeRespawnRestrictionPolicy(evaluate func(missionRespawnRestrictionContext) (int32, bool)) *missionRespawnRestrictionPolicy {
	return &missionRespawnRestrictionPolicy{Evaluate: func(view missionRespawnRestrictionContext) (int32, bool) {
		state := view.State
		phase, _ := state["phase"].(string)
		if state["completed"] == true || phase == "" || phase == "loading" ||
			phase == "mission_complete" || phase == "postgame" || phase == "results" {
			return -1, false
		}
		return evaluate(view)
	}}
}

func strikeRestrictionPhase(state map[string]any, phases ...string) bool {
	phase, _ := state["phase"].(string)
	return slices.Contains(phases, phase)
}

func devilsLairRespawnRestrictionPolicy() *missionRespawnRestrictionPolicy {
	return strikeRespawnRestrictionPolicy(func(view missionRespawnRestrictionContext) (int32, bool) {
		state := view.State
		switch view.SceneIndex {
		case 152:
			// The ordinary retail recording shows a plain shield bar on the
			// earned route to the Blast, then a new Darkness entry at its yard.
			return 152, strikeRestrictionPhase(state, "barrier", "refinery_wave_1", "refinery_wave_2", "refinery_wave_3")
		case 16:
			return 16, strikeRestrictionPhase(state, "walker")
		case 168:
			return 168, strikeRestrictionPhase(state, "sepiks_guards", "sepiks")
		default:
			return -1, false
		}
	})
}

func willOfCrotaRespawnRestrictionPolicy() *missionRespawnRestrictionPolicy {
	return strikeRespawnRestrictionPolicy(func(view missionRespawnRestrictionContext) (int32, bool) {
		state := view.State
		switch view.SceneIndex {
		case 72:
			return 72, strikeRestrictionPhase(state, "indoor", "outdoor")
		case 80:
			return 80, strikeRestrictionPhase(state, "jovian_door", "pursuit", "omnigul")
		default:
			// In particular route-6/Current48 is the installed public
			// Skywatch route, not a retained Terrestrial encounter.
			return -1, false
		}
	})
}

func fallenSaberRespawnRestrictionPolicy() *missionRespawnRestrictionPolicy {
	return strikeRespawnRestrictionPolicy(func(view missionRespawnRestrictionContext) (int32, bool) {
		state := view.State
		switch view.SceneIndex {
		case 120:
			return 120, strikeRestrictionPhase(state, "warsat_await_ghost", "warsat", "shore_scan", "reach_bunker")
		case 128:
			return 128, strikeRestrictionPhase(state, "bunker_defense", "coolant", "carry", "reach_arena")
		case 40:
			return 40, strikeRestrictionPhase(state, "arena_guards", "boss")
		default:
			return -1, false
		}
	})
}

func shadowThiefRespawnRestrictionPolicy() *missionRespawnRestrictionPolicy {
	return strikeRespawnRestrictionPolicy(func(view missionRespawnRestrictionContext) (int32, bool) {
		state := view.State
		switch view.SceneIndex {
		case 24:
			return 24, strikeRestrictionPhase(state, "approach")
		case 64:
			return 64, strikeRestrictionPhase(state, "warrens", "warrens-taniks", "board")
		case 56:
			return 56, strikeRestrictionPhase(state, "eye", "walker", "chase", "final")
		default:
			return -1, false
		}
	})
}

func blightedChaliceRespawnRestrictionPolicy() *missionRespawnRestrictionPolicy {
	return strikeRespawnRestrictionPolicy(func(view missionRespawnRestrictionContext) (int32, bool) {
		state := view.State
		switch view.SceneIndex {
		case 112:
			return 112, strikeRestrictionPhase(state, "opening-taken", "hive-wave", "husk-deposit", "hunt")
		case 40:
			// The retail Circle banner uses its geographic subtitle while
			// retaining the restriction skull beside the shield bar.
			return 40, strikeRestrictionPhase(state, "hunt")
		case 104:
			return 104, strikeRestrictionPhase(state, "hunt")
		case 72:
			return 72, strikeRestrictionPhase(state, "outer-blight", "acolytes", "malok")
		default:
			return -1, false
		}
	})
}

func nexusRespawnRestrictionPolicy() *missionRespawnRestrictionPolicy {
	return strikeRespawnRestrictionPolicy(func(view missionRespawnRestrictionContext) (int32, bool) {
		state := view.State
		switch view.SceneIndex {
		case nexusEngineeringScene:
			return nexusEngineeringScene, strikeRestrictionPhase(state, "servitors", "travel")
		case nexusRuinsScene:
			return nexusRuinsScene, strikeRestrictionPhase(state, "guards", "boss")
		default:
			return -1, false
		}
	})
}

func summoningPitsRespawnRestrictionPolicy() *missionRespawnRestrictionPolicy {
	return strikeRespawnRestrictionPolicy(func(view missionRespawnRestrictionContext) (int32, bool) {
		state := view.State
		switch view.SceneIndex {
		case 96:
			return 96, strikeRestrictionPhase(state, "gate-defense", "reach-phogoth")
		case 40:
			return 40, strikeRestrictionPhase(state, "reach-phogoth")
		case 112:
			return 112, strikeRestrictionPhase(state, "phogoth-chained", "phogoth")
		default:
			return -1, false
		}
	})
}

func wintersRunRespawnRestrictionPolicy(taken bool) *missionRespawnRestrictionPolicy {
	return strikeRespawnRestrictionPolicy(func(view missionRespawnRestrictionContext) (int32, bool) {
		state := view.State
		switch view.SceneIndex {
		case 184:
			// Retail's first cave fight shows the restriction tutorial/skull;
			// the incoming tunnel still has a fully visible plain shield bar.
			return 184, state["dockComplete"] != true && strikeRestrictionPhase(state, "approach")
		case 48:
			return 48, strikeRestrictionPhase(state, "dock_clear", "terminal", "defense")
		case 8:
			return 8, strikeRestrictionPhase(state, "travel")
		case 176:
			boss := "aksor"
			if taken {
				boss = "nixis"
			}
			return 176, strikeRestrictionPhase(state, "arena_clear", "arena_taken", "arena_reinforcements", "summon", boss)
		default:
			return -1, false
		}
	})
}

func echoChamberRespawnRestrictionPolicy() *missionRespawnRestrictionPolicy {
	return strikeRespawnRestrictionPolicy(func(view missionRespawnRestrictionContext) (int32, bool) {
		state := view.State
		switch view.SceneIndex {
		case 168:
			return 168, strikeRestrictionPhase(state, "guards", "southern_charge")
		case 104:
			return 104, strikeRestrictionPhase(state, "north_charge")
		case 200:
			return 200, strikeRestrictionPhase(state, "arena", "initial_charge", "boss")
		default:
			return -1, false
		}
	})
}

func dustPalaceRespawnRestrictionPolicy() *missionRespawnRestrictionPolicy {
	return strikeRespawnRestrictionPolicy(func(view missionRespawnRestrictionContext) (int32, bool) {
		state := view.State
		switch view.SceneIndex {
		case 0:
			// Travel is the earned second-door exit: retail LY4brD02Xbc
			// loses the skull on the atrium stairs (423–430s), then regains
			// it at Overwatch entry (451s). First-door postclear (225s)
			// retains the skull and remains clear-approach here.
			return 0, strikeRestrictionPhase(state, "deploy-ghost", "defend-gate", "clear-approach")
		case 136:
			return 136, strikeRestrictionPhase(state, "deploy-ghost", "defend-gate", "clear-approach")
		case 40:
			return 40, strikeRestrictionPhase(state, "deploy-ghost", "clear-approach", "flayers")
		default:
			return -1, false
		}
	})
}

func cerberusRespawnRestrictionPolicy(taken bool) *missionRespawnRestrictionPolicy {
	return strikeRespawnRestrictionPolicy(func(view missionRespawnRestrictionContext) (int32, bool) {
		state := view.State
		switch view.SceneIndex {
		case 80:
			if taken {
				return 80, strikeRestrictionPhase(state, "outpost-wave-1", "outpost-wave-2", "outpost-console", "arena-lure-1", "arena-wave-1", "arena-lure-2", "arena-wave-2", "arena-lure-3", "arena-wave-3", "gate-lord")
			}
			return 80, strikeRestrictionPhase(state, "guards", "goliath")
		case 184:
			return 184, strikeRestrictionPhase(state, "taken-corridor", "clear-arena", "valus")
		default:
			// The public Mesa/garage is excluded even though its first HUD
			// objective historically selected the same map in the lifetime.
			return -1, false
		}
	})
}

func undyingMindRespawnRestrictionPolicy(taken bool) *missionRespawnRestrictionPolicy {
	return strikeRespawnRestrictionPolicy(func(view missionRespawnRestrictionContext) (int32, bool) {
		state := view.State
		// Retail explicitly ends the zone at the corroborated Oculator
		// terminal. A private upper scene or retained checkpoint is not
		// permission to keep it restricted after that earned clear.
		switch view.SceneIndex {
		case 104:
			if state["upperCleared"] == true {
				return -1, false
			}
			if taken {
				return 104, strikeRestrictionPhase(state, "lower-initial", "lower-polyps", "lower-taken-boss", "travel")
			}
			return 104, strikeRestrictionPhase(state, "lower-initial", "lower-wave-1", "lower-wave-2", "lower-wave-3", "travel")
		case 200:
			if state["upperCleared"] == true {
				return -1, false
			}
			if taken {
				return 200, strikeRestrictionPhase(state, "upper-residents", "upper-polyps", "upper-necro", "cyclops")
			}
			return 200, strikeRestrictionPhase(state, "upper-residents", "cyclops")
		case 88:
			// The installed Hypogeum entry admits the preboss Vex encounter.
			// Do not wait for the later boss-start volume after those guards.
			return 88, state["upperCleared"] == true && strikeRestrictionPhase(state, "boss-entry", "boss")
		default:
			return -1, false
		}
	})
}

func sunlessCellRespawnRestrictionPolicy() *missionRespawnRestrictionPolicy {
	return strikeRespawnRestrictionPolicy(func(view missionRespawnRestrictionContext) (int32, bool) {
		state := view.State
		switch view.SceneIndex {
		case 0:
			return 0, strikeRestrictionPhase(state, "founts", "approach")
		case 136:
			return 136, strikeRestrictionPhase(state, "runes", "defense", "travel")
		case 24:
			return 24, strikeRestrictionPhase(state, "cell_intro", "darkblade")
		default:
			return -1, false
		}
	})
}

func shieldBrothersRespawnRestrictionPolicy() *missionRespawnRestrictionPolicy {
	return strikeRespawnRestrictionPolicy(func(view missionRespawnRestrictionContext) (int32, bool) {
		state := view.State
		switch view.SceneIndex {
		case 96:
			return 96, strikeRestrictionPhase(state, "tank", "travel")
		case 88:
			return 88, strikeRestrictionPhase(state, "travel")
		case 80:
			return 80, strikeRestrictionPhase(state, "arena", "scan", "melee", "intermission_1", "mortar", "intermission_2", "joint")
		default:
			return -1, false
		}
	})
}
