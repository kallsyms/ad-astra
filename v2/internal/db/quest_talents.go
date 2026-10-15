package db

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Ownership alone is insufficient: the source Super node must actually have
// been acquired in this character's matching materialized subclass grid.
func questTalentRequirementTx(ctx context.Context, tx *transaction, account, cid string, character questCharacter, requirement investment.QuestTalentRequirement) (bool, error) {
	grid, known := investment.TalentGridByHash(requirement.GridHash)
	if !known || requirement.NodeIndex < 0 || requirement.NodeIndex >= len(grid.Nodes) || requirement.NodeIndex >= 36 || requirement.MinAcquiredStep < 1 || requirement.MinAcquiredStep > grid.Nodes[requirement.NodeIndex].StepCount {
		return false, fmt.Errorf("invalid quest talent prerequisite")
	}
	states, err := ownedQuestTalentStatesTx(ctx, tx, account, cid, character, requirement.GridHash)
	if err != nil {
		return false, err
	}
	for _, state := range states {
		acquired := int(state.Nodes[requirement.NodeIndex])
		if acquired > grid.Nodes[requirement.NodeIndex].StepCount {
			return false, fmt.Errorf("owned quest talent step exceeds source node")
		}
		if acquired >= requirement.MinAcquiredStep {
			return true, nil
		}
	}
	return false, nil
}

func questTalentAvailabilityTx(ctx context.Context, tx *transaction, account, cid string, character questCharacter, requirement investment.QuestTalentAvailabilityRequirement) (bool, error) {
	policy, known := investment.TalentNodeUpgradePolicyByGridNode(requirement.GridHash, requirement.NodeIndex)
	if !known || policy.XPIndex < 0 || policy.XPIndex >= 3 || policy.MinimumXP < 0 {
		return false, fmt.Errorf("quest talent availability has no qualified source policy")
	}
	states, err := ownedQuestTalentStatesTx(ctx, tx, account, cid, character, requirement.GridHash)
	if err != nil {
		return false, err
	}
	for _, state := range states {
		if state.XP[policy.XPIndex] < 0 {
			return false, fmt.Errorf("negative owned talent XP baseline")
		}
		if state.XP[policy.XPIndex] >= policy.MinimumXP {
			return true, nil
		}
	}
	return false, nil
}

func ownedQuestTalentStatesTx(ctx context.Context, tx *transaction, account, cid string, character questCharacter, gridHash uint32) ([]investment.TalentState, error) {
	grid, known := investment.TalentGridByHash(gridHash)
	if !known {
		return nil, fmt.Errorf("quest talent grid is not qualified")
	}
	rows, err := tx.QueryContext(ctx, `SELECT i.raw_bap_kind,i.public_hash,t.state_json FROM items i JOIN item_talent_state t ON t.item_id=i.id WHERE i.owner_account_id=? AND i.character_id=? AND i.bucket IN ('subclass','class_ability') AND i.container IN ('inventory','backpack','equipped')`, account, cid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var states []investment.TalentState
	for rows.Next() {
		var kind uint16
		var hash uint32
		var raw string
		if err := rows.Scan(&kind, &hash, &raw); err != nil {
			return nil, err
		}
		definition, known := investment.APIItemByRawKind(kind)
		if !known || definition.Hash != hash || definition.TalentGridHash != gridHash || definition.ClassType < 0 || definition.ClassType > 2 || []string{"titan", "hunter", "warlock"}[definition.ClassType] != character.Class {
			continue
		}
		var state investment.TalentState
		if err := json.Unmarshal([]byte(raw), &state); err != nil {
			return nil, fmt.Errorf("invalid owned quest talent state: %w", err)
		}
		if state.Grid != grid.Index || state.Progression != grid.Progression {
			continue
		}
		states = append(states, state)
	}
	return states, rows.Err()
}
