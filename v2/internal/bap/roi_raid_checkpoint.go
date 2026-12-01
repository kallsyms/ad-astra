package bap

import "time"

// Same-map recovery uses the shared admitted-party/death/reload barrier. The
// authored lifetime phases are independent of Director checkpoint ordinals;
// no DirectorScenes are advertised. Named checkpoint spawn groups remain
// unresolved, so native selection retains the authored map's default group.
func roiRaidCheckpointPolicy() *missionCheckpointPolicy {
	encounters := map[string]checkpointEncounter{}
	for _, ordinal := range []int{2, 5, 8, 9} {
		phase := roiRaidPhases[ordinal]
		encounters[phase.Name] = checkpointEncounter{
			Scene:  checkpointScenePolicy{Index: phase.MapBubble << 3, Registry: roiRaidCommonRegistry, EntryPhaseIndex: int32(ordinal)},
			Phases: []string{phase.Name},
		}
	}
	spec := authoredStrikeSpec{Catalog: roiRaidCatalog,
		InitializeCore: func(core *selectedAccountCore, scene packageSceneDefinition) error {
			return core.initializeMissionScene(scene, nil, nil)
		}}
	// Four seconds is explicit recovery policy, not a recovered retail timer.
	policy := spec.checkpointPolicy(roiRaidNormalSelection, encounters, 4*time.Second, roiRaidPhaseLifetime)
	policy.RetryType = "roi.checkpoint.reloaded"
	return policy
}

func roiRaidPhaseLifetime(ordinal int32) ActivityLifetimeState {
	state := initialActivityLifetimeState(ActivityLifetimePlaying)
	if ordinal >= 0 && ordinal < int32(len(roiRaidPhases)) {
		phase := roiRaidPhases[ordinal]
		state.PhaseIndex, state.PhaseHash, state.MapBubble = ordinal, phase.Hash, phase.MapBubble
	}
	return state
}

func roiRaidRespawnRestriction() *missionRespawnRestrictionPolicy {
	return strikeRespawnRestrictionPolicy(func(view missionRespawnRestrictionContext) (int32, bool) {
		phase, _ := view.State["phase"].(string)
		encounter, supported := roiRaidCheckpointPolicy().Scenes[phase]
		if !supported {
			return -1, false
		}
		return encounter.Scene.Index, view.SceneIndex == encounter.Scene.Index && view.State["phaseCleared"] != true
	})
}
