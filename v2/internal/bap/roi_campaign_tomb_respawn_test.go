package bap

import (
	"slices"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestROITombSiteSixRespawnRequiresEarnedProgress(t *testing.T) {
	chapter := roiTombChapter()
	for _, sample := range []struct {
		name, stage, scene, earned string
		slice, phaseIndex          int32
		group                      uint32
	}{
		{"site-six-entry", "reach-siva-complex", "slice-152", "", -1, 3, EmptyDefinitionHash},
		{"scan-pending", "unlock-elevator", "slice-152", "reach-siva-complex", -1, 3, EmptyDefinitionHash},
		{"missing-scan-credit", "descend-iron-tomb", "slice-152", "reach-siva-complex", -1, 4, EmptyDefinitionHash},
		{"unlocked-elevator", "descend-iron-tomb", "slice-152", "unlock-elevator", 152, 4, 0x52e15803},
		{"unlock-in-another-map", "descend-iron-tomb", "slice-64", "unlock-elevator", -1, 4, EmptyDefinitionHash},
		{"missing-descent-credit", "open-outer-vault", "slice-152", "unlock-elevator", -1, 5, EmptyDefinitionHash},
		{"earned-descent", "open-outer-vault", "slice-152", "descend-iron-tomb", 152, 5, 0x23b316d7},
		{"inner-vault-approach", "open-inner-vault", "slice-152", "descend-iron-tomb", 152, 5, 0x23b316d7},
		{"chamber-door-approach", "open-chamber-door", "slice-152", "descend-iron-tomb", 152, 5, 0x23b316d7},
		{"open-chamber-passage", "enter-siva-chamber", "slice-152", "descend-iron-tomb", 152, 5, 0x23b316d7},
		{"repeat-final-scan", "resume-self-destruct", "slice-152", "defeat-remaining-iron-lords", 152, 7, roiTombChamberRespawn},
		{"escape-still-pending", "escape-explosion", "slice-152", "resume-self-destruct", 152, 7, roiTombChamberRespawn},
	} {
		t.Run(sample.name, func(t *testing.T) {
			index := slices.IndexFunc(chapter.Stages, func(stage roiCampaignStage) bool {
				return stage.ID == sample.stage
			})
			if index < 0 {
				t.Fatal("missing Tomb objective", sample.stage)
			}
			earned := make(map[string]any)
			if sample.earned != "" {
				earned[sample.earned] = true
			}
			state := map[string]any{"stageIndex": float64(index), "scene": sample.scene, "earnedStages": earned}
			commands, err := chapter.effects(game.Command{Type: "objective.activate", Objective: sample.stage}, state)
			if err != nil {
				t.Fatal(err)
			}
			life, ok := commands[0].State.(ActivityLifetimeState)
			if !ok || life.PhaseIndex != sample.phaseIndex || life.PhaseHash != chapter.Phases[sample.phaseIndex] ||
				life.SpawnOverrideSlice != sample.slice || life.SpawnGroupName != sample.group {
				t.Fatal("unexpected Tomb lifetime or respawn group", life)
			}
			objective := chapter.Stages[index].Objective
			if !slices.ContainsFunc(commands, func(command storySensorCommand) bool {
				projected, ok := command.State.(PlayerObjectiveState)
				return command.Registry == roiTombMission && command.Name == objective && ok && projected.Phase == 3
			}) {
				t.Fatal("respawn policy omitted the current objective", objective)
			}
		})
	}
}
