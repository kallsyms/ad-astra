package destinyapi

import (
	"context"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

type dyeDTO struct {
	ChannelHash uint32 `json:"channelHash"`
	DyeHash     uint32 `json:"dyeHash"`
}

type talentNodeDTO struct {
	NodeHash    uint32 `json:"nodeHash"`
	StepIndex   int    `json:"stepIndex"`
	IsActivated bool   `json:"isActivated"`
}

type itemProgressionDTO struct {
	ProgressionHash     uint32 `json:"progressionHash"`
	CurrentProgress     int32  `json:"currentProgress"`
	DailyProgress       int32  `json:"dailyProgress"`
	WeeklyProgress      int32  `json:"weeklyProgress"`
	Level               *int   `json:"level,omitempty"`
	ProgressToNextLevel *int64 `json:"progressToNextLevel,omitempty"`
	NextLevelAt         *int64 `json:"nextLevelAt,omitempty"`
}

func publicDyes(dyes []db.ItemDye) []dyeDTO {
	out := make([]dyeDTO, 0, len(dyes))
	for _, dye := range dyes {
		channel, a := investment.DyeChannelHash(dye.PaletteLookupIndex)
		color, b := investment.CustomizationHash(dye.Color, false)
		if a && b {
			out = append(out, dyeDTO{ChannelHash: channel, DyeHash: color})
		}
	}
	return out
}

// Project the current item, talent grid and equip eligibility.
func storedItemView(ctx context.Context, store *db.Store, item db.Item, def investment.APIItemDefinition, view itemViewDTO) itemViewDTO {
	eligibility, eligibilityErr := store.ItemEquipEligibility(ctx, item)
	view.CanEquip = eligibilityErr == nil && eligibility.Reason == 0
	view.CannotEquipReason = eligibility.Reason
	if eligibilityErr != nil {
		// This API compatibility flag reports unavailable local eligibility;
		// the failed read supplies no native resource-loading evidence.
		view.CannotEquipReason = db.EquipNotLoaded
	}

	// Provider-time derived bars and talent views can become stale after a
	// local grant/roll change. Unsupported aggregation is an empty view.
	view.Stats = []any{}
	view.Nodes = []talentNodeDTO{}
	view.Progression = nil
	view.TalentGridHash = def.TalentGridHash
	view.ItemLevel, view.QualityLevel, view.EquipRequiredLevel = 0, 0, 0
	if item.Dyes != nil {
		view.Dyes = publicDyes(item.Dyes)
		view.UseCustomDyes = len(view.Dyes) != 0
	} else if view.Dyes == nil {
		view.Dyes = []dyeDTO{}
	}
	if view.Objectives == nil {
		view.Objectives = []objectiveDTO{}
	}

	stat := investment.StatDefense
	if def.ItemType == investment.ItemTypeWeapon {
		stat = investment.StatAttack
	}
	view.PrimaryStat = nil
	if def.ContributesToLight() {
		view.PrimaryStat = &statDTO{StatHash: stat, Value: item.PowerLevel, MaximumValue: 0}
	}

	talent, err := store.ItemTalents(ctx, item.ID)
	if err != nil {
		return view
	}
	view.ItemLevel = talent.ItemLevel
	view.QualityLevel = talent.QualityLevel
	view.EquipRequiredLevel = talent.RequiredLevel
	grid, ok := investment.TalentGridByHash(def.TalentGridHash)
	if !ok || grid.Index != talent.Grid {
		return view
	}
	view.TalentGridHash = grid.Hash
	nodes := make([]talentNodeDTO, 0, len(grid.Nodes))
	for index, node := range grid.Nodes {
		acquired := int(talent.Nodes[index])
		step, activated := max(0, acquired-1), acquired > 0
		if node.StepCount > 1 && node.Variable < 0 && acquired < node.StepCount {
			step, activated = acquired, false // next sequential upgrade
		} else if node.Variable >= 0 && node.StepCount > 1 {
			step = int(talent.Rolls[node.Variable]) % node.StepCount
		}
		for publicIndex, candidate := range node.Steps {
			property := candidate.PropertyCount - 1
			if node.Variable >= 0 && candidate.PropertyCount > 0 {
				property = int(talent.Rolls[node.Variable]) % candidate.PropertyCount
			}
			if candidate.Step != step || candidate.Property != property {
				continue
			}
			nodes = append(nodes, talentNodeDTO{
				NodeHash:    node.Hash,
				StepIndex:   publicIndex,
				IsActivated: activated,
			})
			break
		}
	}
	view.Nodes = nodes
	if grid.Progression >= 0 {
		progress := &itemProgressionDTO{
			ProgressionHash: grid.ProgressionHash,
			CurrentProgress: talent.XP[0],
			DailyProgress:   talent.XP[1],
			WeeklyProgress:  talent.XP[2],
		}
		if d, ok := investment.ProgressionByHash(grid.ProgressionHash); ok {
			level, current, next := d.Rank(int64(talent.XP[0]))
			progress.Level = &level
			progress.ProgressToNextLevel = &current
			progress.NextLevelAt = &next
		}
		view.Progression = progress
	}
	return view
}
