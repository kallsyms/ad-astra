package bap

// These predicates select guide-supported story intervals, independently of
// checkpoint reconstruction. Exact source scene/phase identities and the
// remaining retail boundary qualifications are retained in
// progress_logs/2026-10-17-darkness-implementation/venus-mars-story/contracts.json.
// Shared publication checks actual Current, lifetime-map equality, ownership
// and fresh readiness; these callbacks never grant admission or write F34 bits.

func aStrangersCallRespawnRestriction(view missionRespawnRestrictionContext) (int32, bool) {
	state := view.State
	if state["completed"] != true && view.SceneIndex == 64 &&
		state["phase"] == "defense" && state["confluxComplete"] == true {
		return 64, true
	}
	return -1, false
}

func ishtarCollectiveRespawnRestriction(view missionRespawnRestrictionContext) (int32, bool) {
	state := view.State
	if state["completed"] == true || view.SceneIndex != 168 || state["coreRecovered"] != true {
		return -1, false
	}
	switch state["phase"] {
	case "clear_site", "analyze", "defense", "return_ghost":
		return 168, true
	}
	return -1, false
}

func theArchiveRespawnRestriction(view missionRespawnRestrictionContext) (int32, bool) {
	state := view.State
	if state["completed"] == true {
		return -1, false
	}
	if view.SceneIndex == 0 {
		switch state["phase"] {
		case "clear-hall", "access":
			return 0, true
		}
		// Retail clears the Hall restriction once Ghost opens the door,
		// before the separate Archive Darkness Zone. Recovery remains
		// available during this earned travel interval.
	} else if view.SceneIndex == 208 && state["accessOpened"] == true {
		switch state["phase"] {
		case "core", "defend", "repair-1", "repair-2", "extract":
			return 208, true
		}
	}
	return -1, false
}

func scourgeRespawnRestriction(view missionRespawnRestrictionContext) (int32, bool) {
	state := view.State
	if state["completed"] == true {
		return -1, false
	}
	if view.SceneIndex == 48 && state["guardsCleared"] == true {
		switch state["phase"] {
		case "find-draksis", "storm-ketch", "assault-throne":
			return 48, true
		}
	} else if view.SceneIndex == 88 && state["boardingCleared"] == true {
		switch state["phase"] {
		case "assault-throne", "kill-draksis":
			return 88, true
		}
	}
	return -1, false
}

func gateLordRespawnRestriction(view missionRespawnRestrictionContext) (int32, bool) {
	state := view.State
	if state["completed"] == true {
		return -1, false
	}
	if view.SceneIndex == 168 && state["scanned"] == true {
		switch state["phase"] {
		case "clear-campus", "find-steps":
			return 168, true
		}
	} else if view.SceneIndex == 104 && state["campusCleared"] == true {
		switch state["phase"] {
		case "ascend-steps", "summon", "kill-gate-lord":
			return 104, true
		}
	}
	return -1, false
}

func exclusionZoneRespawnRestriction(view missionRespawnRestrictionContext) (int32, bool) {
	state := view.State
	if state["completed"] == true {
		return -1, false
	}
	if view.SceneIndex == 144 {
		switch state["phase"] {
		case "vent", "control", "assault":
			return 144, true
		}
	} else if view.SceneIndex == 24 && state["assaultComplete"] == true {
		switch state["phase"] {
		case "console", "bracus":
			return 24, true
		}
	}
	return -1, false
}

func buriedCityRespawnRestriction(view missionRespawnRestrictionContext) (int32, bool) {
	state := view.State
	if state["completed"] == true || state["feedScanned"] != true {
		return -1, false
	}
	if view.SceneIndex == 0 {
		switch state["phase"] {
		case "enter-atrium", "office", "atrium":
			return 0, true
		}
	} else if view.SceneIndex == 136 && state["officeCleared"] == true && state["atriumTraversed"] == true {
		switch state["phase"] {
		case "reach-overwatch", "recon", "room-1", "reach-room-2", "room-2", "reach-room-3", "wave-1", "wave-2", "wave-3", "await-major", "machine":
			return 136, true
		}
	}
	return -1, false
}

func gardensSpireRespawnRestriction(view missionRespawnRestrictionContext) (int32, bool) {
	state := view.State
	if state["completed"] == true {
		return -1, false
	}
	if view.SceneIndex == 72 && state["towerScanned"] == true && state["gateScanned"] != true {
		switch state["phase"] {
		case "gatehouse", "wall", "ambush-1", "ambush-2", "ambush-3", "gate":
			return 72, true
		}
	} else if view.SceneIndex == 224 && state["gateScanned"] == true {
		switch state["phase"] {
		case "warbase", "preboss", "ascend", "wake", "primus", "claim":
			return 224, true
		}
	}
	return -1, false
}

func risingTideRespawnRestriction(view missionRespawnRestrictionContext) (int32, bool) {
	state := view.State
	if state["completed"] == true || state["scanScanned"] != true {
		return -1, false
	}
	if view.SceneIndex == 96 {
		switch state["phase"] {
		case "lobby", "reach-south", "south", "north", "reach-subway":
			return 96, true
		}
	} else if view.SceneIndex == 176 {
		switch state["phase"] {
		case "reach-subway", "subway", "clear-vex", "claim":
			return 176, true
		}
	}
	return -1, false
}

func blackGardenRespawnRestriction(view missionRespawnRestrictionContext) (int32, bool) {
	state := view.State
	if state["completed"] == true {
		return -1, false
	}
	if view.SceneIndex == 200 && state["catacombsReached"] == true {
		switch state["phase"] {
		case "upper", "cyclops", "reach-pit", "hydra":
			return 200, true
		}
	} else if view.SceneIndex == 104 && state["hydraDefeated"] == true && state["lowerReached"] == true {
		// The upper Hydra clear opens an unrestricted descent. Retail
		// reenters a Darkness Zone at the lower cluster approach, represented
		// by its existing source objective volume. The movie itself is off.
		switch state["phase"] {
		case "clusters", "conflux", "heart":
			return 104, true
		case "worshippers":
			if state["movieRetired"] == true {
				return 104, true
			}
		case "reach-boss", "progeny-a", "progeny-b", "progeny-c":
			if state["movieRetired"] == true && state["worshippersCleared"] == true {
				return 104, true
			}
		}
	}
	return -1, false
}

func aKellRisingRespawnRestriction(view missionRespawnRestrictionContext) (int32, bool) {
	state := view.State
	if state["completed"] == true || view.SceneIndex != 184 ||
		state["summitCleared"] != true || state["dockSkolasRemoved"] != true {
		return -1, false
	}
	switch state["phase"] {
	case "den-approach", "den-intro", "den-captains", "defense-1", "defense-2", "defense-3":
		return 184, true
	}
	return -1, false
}

func silentFangRespawnRestriction(view missionRespawnRestrictionContext) (int32, bool) {
	state := view.State
	if state["completed"] == true || view.SceneIndex != 112 || state["breachReached"] != true {
		return -1, false
	}
	switch state["phase"] {
	case "reach-highway", "captain", "wave-1", "wave-2", "wave-3":
		return 112, true
	}
	return -1, false
}

func rulingHouseRespawnRestriction(view missionRespawnRestrictionContext) (int32, bool) {
	state := view.State
	if state["completed"] == true || view.SceneIndex != 32 ||
		state["servitorACleared"] != true || state["servitorBCleared"] != true {
		return -1, false
	}
	switch state["phase"] {
	case "reach-barons", "barons":
		return 32, true
	}
	return -1, false
}

func wolvesGambitRespawnRestriction(view missionRespawnRestrictionContext) (int32, bool) {
	state := view.State
	if state["completed"] == true || view.SceneIndex != 128 || state["vaultReached"] != true {
		return -1, false
	}
	switch state["phase"] {
	case "opening-approach", "opening", "oracle-approach", "oracles", "finale":
		return 128, true
	}
	return -1, false
}

func queensRansomRespawnRestriction(view missionRespawnRestrictionContext) (int32, bool) {
	state := view.State
	if state["completed"] == true {
		return -1, false
	}
	if view.SceneIndex == 32 && state["phase"] == "approach" {
		return 32, true
	}
	if view.SceneIndex == 96 {
		switch state["phase"] {
		case "approach", "lower-clear", "lift":
			return 96, true
		}
	} else if view.SceneIndex == 192 && state["liftActivated"] == true {
		switch state["phase"] {
		case "ascend", "chasm", "upper-clear", "boss-approach", "servitors", "damage-skolas", "capture":
			return 192, true
		}
	}
	return -1, false
}
