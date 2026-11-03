package destinyapi

import (
	"context"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func publicDyes(dyes []db.ItemDye) []any {
	out := []any{}
	for _, dye := range dyes {
		channel, a := investment.DyeChannelHash(dye.PaletteLookupIndex)
		color, b := investment.CustomizationHash(dye.Color, false)
		if a && b {
			out = append(out, map[string]any{"channelHash": channel, "dyeHash": color})
		}
	}
	return out
}

// Overlay local mutable state after retaining unmapped provider metadata.
func storedItemView(ctx context.Context, store *db.Store, item db.Item, def investment.APIItemDefinition, view map[string]any) map[string]any {
	eligibility, eligibilityErr := store.ItemEquipEligibility(ctx, item)
	view["canEquip"] = eligibilityErr == nil && eligibility.Reason == 0
	view["cannotEquipReason"] = eligibility.Reason
	if eligibilityErr != nil {
		// This API compatibility flag reports unavailable local eligibility;
		// the failed read supplies no native resource-loading evidence.
		view["cannotEquipReason"] = db.EquipNotLoaded
	}

	// Provider-time derived bars and talent views can become stale after a
	// local grant/roll change. Unsupported aggregation is an empty view.
	view["stats"] = []any{}
	view["nodes"] = []any{}
	view["progression"] = nil
	view["talentGridHash"] = def.TalentGridHash
	view["itemLevel"], view["qualityLevel"], view["equipRequiredLevel"] = 0, 0, 0
	view["dyes"] = publicDyes(item.Dyes)
	view["useCustomDyes"] = len(item.Dyes) > 0
	stat := investment.StatDefense
	if def.ItemType == investment.ItemTypeWeapon {
		stat = investment.StatAttack
	}
	view["primaryStat"] = nil
	if def.ContributesToLight() {
		view["primaryStat"] = map[string]any{"statHash": stat, "value": item.PowerLevel, "maximumValue": 0}
	}
	talent, err := store.ItemTalents(ctx, item.ID)
	if err != nil {
		return view
	}
	view["itemLevel"], view["qualityLevel"], view["equipRequiredLevel"] = talent.ItemLevel, talent.QualityLevel, talent.RequiredLevel
	grid, ok := investment.TalentGridByHash(def.TalentGridHash)
	if !ok || grid.Index != talent.Grid {
		return view
	}
	view["talentGridHash"] = grid.Hash
	nodes := []any{}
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
			nodes = append(nodes, map[string]any{"nodeHash": node.Hash, "stepIndex": publicIndex, "isActivated": activated})
			break
		}
	}
	view["nodes"] = nodes
	if grid.Progression >= 0 {
		progress := map[string]any{"progressionHash": grid.ProgressionHash, "currentProgress": talent.XP[0], "dailyProgress": talent.XP[1], "weeklyProgress": talent.XP[2]}
		if d, ok := investment.ProgressionByHash(grid.ProgressionHash); ok {
			level, current, next := d.Rank(int64(talent.XP[0]))
			progress["level"], progress["progressToNextLevel"], progress["nextLevelAt"] = level, current, next
		}
		view["progression"] = progress
	}
	return view
}
