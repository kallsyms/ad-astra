package bap

import "testing"

func TestROIRaidSharedCheckpointOwnsNativeReloadWithoutDirectorOrdinalClaims(t *testing.T) {
	definition := roiRaidCandidateDefinition()
	policy := definition.Checkpoints
	if len(policy.DirectorScenes) != 0 || policy.RetryType != "roi.checkpoint.reloaded" || policy.Roster != checkpointAdmittedRoster {
		t.Fatal("raid checkpoint bypasses party admission or invents Director ordinals")
	}
	for _, ordinal := range []int{2, 5, 8, 9} {
		phase := roiRaidPhases[ordinal]
		t.Run(phase.Name, func(t *testing.T) {
			checkpoint, err := checkpointDefinitionFor(definition, phase.Name, phase.Name)
			if err != nil {
				t.Fatal(err)
			}
			if checkpoint.Wipe != (StorySensorKey{roiRaidCommonRegistry, 34, 1}) || checkpoint.Admission.FirstPlayer != 4 || checkpoint.Scene.Index != phase.MapBubble<<3 {
				t.Fatalf("foreign native checkpoint controls: %+v", checkpoint)
			}
			blob, err := policy.Generate(phase.Name)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := checkpoint.lifecycle(blob, false); err != nil {
				t.Fatal(err)
			}
			view := missionRespawnRestrictionContext{State: map[string]any{"phase": phase.Name}, SceneIndex: phase.MapBubble << 3}
			if index, enabled := definition.RespawnRestriction.Evaluate(view); !enabled || index != view.SceneIndex {
				t.Fatal("live combat phase has no owned restriction")
			}
			view.State["phaseCleared"] = true
			if _, enabled := definition.RespawnRestriction.Evaluate(view); enabled {
				t.Fatal("earned exit retained the combat restriction")
			}
		})
	}
	if policy.supports("foundry", "foundry") || policy.supports("nest-boss", "nest-exit") {
		t.Fatal("open-air foundry or earned travel became a combat wipe")
	}
}
