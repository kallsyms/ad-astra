package db

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// The caller holds the character lock and records this decision in the common
// talent request receipt. Replayed submissions cannot replace a second item.
func upgradeRelicTalentTx(ctx context.Context, tx *transaction, request TalentNodeUpgradeRequest, character questCharacter, itemID string, state investment.TalentState, policy investment.RelicTalentPolicy) (talentUpgradeDecision, bool, error) {
	decision := talentUpgradeDecision{
		DefinitionVersion: "ps3-1.24-relic-talents-v1",
		Result:            QuestVendorActionResult{CharacterID: request.CharacterID, Outcome: "relic-node-selected"},
	}
	grid, known := investment.TalentGridByHash(policy.GridHash)
	if !known || state.Grid != grid.Index || state.Progression != grid.Progression || request.NodeIndex >= len(policy.Nodes) {
		return decision, false, fmt.Errorf("relic talent state does not match its source grid")
	}
	for index, value := range state.Nodes {
		if value > 1 || index >= len(policy.Nodes) && value != 0 {
			return decision, false, fmt.Errorf("invalid acquired relic node state")
		}
		if value == 1 {
			for _, excluded := range policy.Nodes[index].ExclusiveNodes {
				if state.Nodes[excluded] != 0 {
					return decision, false, fmt.Errorf("conflicting acquired relic choices")
				}
			}
		}
	}
	node := policy.Nodes[request.NodeIndex]
	if request.SwitchOnly && (len(node.ExclusiveNodes) == 0 || node.SuccessorKind != 0) {
		decision.Rejection = "this relic node cannot be switched"
		return decision, false, nil
	}
	for _, required := range node.RequiredNodes {
		if state.Nodes[required] != 1 {
			decision.Rejection = "relic puzzle is incomplete or incorrect"
			return decision, false, nil
		}
	}
	for _, runtimeID := range node.HistoryFlags {
		definition, known := investment.QuestNativeFlagDefinitionByRuntimeID(runtimeID)
		if !known {
			return decision, false, fmt.Errorf("unknown relic component history")
		}
		value, available, err := questNativeFlagValueTx(ctx, tx, request.AccountID, character, investment.QuestNativeFlag{
			RuntimeID: runtimeID, Scope: definition.Scope, SourceSlot: definition.SourceSlot, Value: 3,
		})
		if err != nil {
			return decision, false, err
		}
		if !available || value != 3 {
			decision.Rejection = "relic component has not been earned"
			return decision, false, nil
		}
	}
	if node.SuccessorKind != 0 {
		// Delete only the locked, owned source identity. Inventory capacity and
		// the replacement grant participate in this same transaction.
		if _, err := tx.ExecContext(ctx, `DELETE FROM items WHERE id=?`, itemID); err != nil {
			return decision, false, err
		}
		replacement, err := grantQuestRelicTx(ctx, tx, request.AccountID, request.CharacterID, node.SuccessorKind)
		if err != nil {
			return decision, false, err
		}
		decision.Result.Outcome = "relic-transformed"
		decision.Result.RetiredKeys = []string{request.ItemKey}
		decision.Result.GrantedKeys = []string{replacement}
		return decision, true, nil
	}
	before := state.Nodes
	for _, excluded := range node.ExclusiveNodes {
		state.Nodes[excluded] = 0
	}
	state.Nodes[node.Index] = 1
	if before == state.Nodes {
		return decision, false, nil
	}
	encoded, err := json.Marshal(state)
	if err != nil {
		return decision, false, err
	}
	_, err = tx.ExecContext(ctx, `UPDATE item_talent_state SET state_json=? WHERE item_id=?`, string(encoded), itemID)
	return decision, err == nil, err
}
