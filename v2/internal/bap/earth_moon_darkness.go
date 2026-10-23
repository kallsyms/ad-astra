package bap

// These ordinary-story boundaries join the contemporary route descriptions to
// named mission phases. Current/Ready/Playing, map matching and checkpoint
// suppression are enforced by the common restriction publisher, not by this
// mission policy. Cinematics and public travel never inherit a private map's
// restriction just because a checkpoint exists there.
func earthMoonRespawnRestriction(kind string) *missionRespawnRestrictionPolicy {
	return &missionRespawnRestrictionPolicy{Evaluate: func(view missionRespawnRestrictionContext) (int32, bool) {
		state := view.State
		if state["completed"] == true {
			return -1, false
		}
		phase, _ := state["phase"].(string)
		switch kind {
		case "guardian-intro":
			// Both retained hardware introductions keep restriction disabled.
			// The tutorial's dark corridor is a lighting sequence, not a zone.
			return -1, false
		case "restoration":
			if view.SceneIndex == 104 && (phase == "find_warp_drive" || phase == "dock_combat" || phase == "archon_combat") {
				return 104, true
			}
		case "dark-within":
			// Original Current64 arrives before the Ghost door interaction;
			// native map matching starts restriction on owned Lunar entry.
			if view.SceneIndex == 64 && (phase == "reach_skywatch" || phase == "deploy_ghost" || phase == "enter_hive" || phase == "combat") {
				return 64, true
			}
		case "warmind":
			if view.SceneIndex == 72 && (phase == "infiltrate_skywatch" || phase == "defend_wave_1" || phase == "defend_wave_2" || phase == "defend_wave_3") {
				return 72, true
			}
		case "last-array":
			if view.SceneIndex == 72 && (phase == "station" || phase == "terminal" || phase == "defense") {
				return 72, true
			}
		case "dark-beyond":
			if view.SceneIndex == 24 && (phase == "temple-hive" || phase == "temple-court" || phase == "collect-ghost") {
				return 24, true
			}
		case "worlds-grave":
			if view.SceneIndex == 40 && (phase == "kranox" || phase == "reach-grave") {
				return 40, true
			}
			if view.SceneIndex == 88 && (phase == "console" || phase == "defend") {
				return 88, true
			}
		case "sword-crota":
			if view.SceneIndex == 96 && (phase == "clear-gatehouse" || phase == "claim-sword" || phase == "practice" || phase == "princes") {
				return 96, true
			}
		case "chamber-night":
			if view.SceneIndex == 24 && phase == "reach-grave" {
				return 24, true
			}
			if view.SceneIndex == 88 && (phase == "find-ritual" || phase == "kill-witches" || phase == "destroy-hive" || phase == "investigate-shard") {
				return 88, true
			}
		case "shrine-oryx":
			if view.SceneIndex == 104 && phase == "find-shrine" {
				return 104, true
			}
			if view.SceneIndex == 72 && (phase == "find-shrine" || phase == "take-out-hive" || phase == "weaken-shrine" || phase == "kill-sardok" || phase == "destroy-shrine") {
				return 72, true
			}
		case "fist-of-crota":
			if view.SceneIndex == 120 && (phase == "approach" || phase == "boss") {
				return 120, true
			}
		case "siege-warmind":
			if view.SceneIndex == 136 && (phase == "hall" || phase == "control" || phase == "console" || phase == "intro" || phase == "wave-1" || phase == "wave-2" || phase == "wave-3" || phase == "boss") {
				return 136, true
			}
		case "the-wakening":
			// The guide explicitly qualifies Chamber entry. Earlier Temple and
			// Grave checkpoint registrations do not establish restriction there.
			if view.SceneIndex == 80 && (phase == "twist" || phase == "cave" || phase == "hall" || phase == "ogre" || phase == "wakers" || phase == "soul") {
				return 80, true
			}
		}
		return -1, false
	}}
}
