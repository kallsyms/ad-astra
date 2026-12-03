package db

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

const talentUpgradesSchema = `CREATE TABLE IF NOT EXISTS item_talent_upgrades (
 account_id TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
 request_id TEXT NOT NULL,
 character_id TEXT NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
 request_json TEXT NOT NULL,
 receipt_json TEXT NOT NULL,
 PRIMARY KEY(account_id,request_id))`

type TalentNodeUpgradeRequest struct {
	AccountID   string `json:"account_id"`
	CharacterID string `json:"character_id"`
	RequestID   string `json:"request_id"`
	ItemKey     string `json:"item_key"`
	NodeIndex   int    `json:"node_index"`
	SwitchOnly  bool   `json:"switch_only,omitempty"`
}

type talentUpgradeDecision struct {
	DefinitionVersion string                  `json:"definition_version"`
	Result            QuestVendorActionResult `json:"result"`
	Rejection         string                  `json:"rejection,omitempty"`
}

// UpgradeItemTalent implements only source-qualified deterministic native node
// operations. Item XP, acquired steps and ability selections belong to the
// owned item's materialized grid; character level cannot substitute for them.
func (s *Store) UpgradeItemTalent(ctx context.Context, request TalentNodeUpgradeRequest) (QuestVendorActionResult, bool, error) {
	return retryReceipt(ctx, func(ctx context.Context) (QuestVendorActionResult, bool, error) {
		fail := func(err error) (QuestVendorActionResult, bool, error) { return QuestVendorActionResult{}, false, err }
		if request.AccountID == "" || request.CharacterID == "" || strings.TrimSpace(request.RequestID) == "" || len(request.RequestID) > 256 || request.NodeIndex < 0 || request.NodeIndex >= 36 || s.accountID != "" && s.accountID != request.AccountID {
			return fail(fmt.Errorf("invalid talent node request identity"))
		}
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return fail(err)
		}
		defer tx.Rollback()
		character, err := lockQuestCharacterTx(ctx, tx, request.AccountID, request.CharacterID)
		if err != nil {
			return fail(err)
		}
		encodedRequest, err := marshalReceiptRequest(request)
		if err != nil {
			return fail(err)
		}
		existing, found, err := loadCheckedJSONReceiptTx[talentUpgradeDecision](
			ctx, tx, encodedRequest, "talent request identity reused with different operation",
			`SELECT request_json,receipt_json FROM item_talent_upgrades WHERE account_id=? AND request_id=?`,
			request.AccountID, request.RequestID,
		)
		if err != nil {
			return fail(err)
		}
		if found {
			if existing.Rejection != "" {
				return fail(fmt.Errorf("%s", existing.Rejection))
			}
			return existing.Result, false, nil
		}
		var itemID, bucket, raw string
		var kind uint16
		var hash uint32
		if err := tx.QueryRowContext(ctx, `SELECT i.id,i.raw_bap_kind,i.public_hash,i.bucket,t.state_json FROM items i JOIN item_talent_state t ON t.item_id=i.id WHERE i.runtime_key_hex=? AND i.owner_account_id=? AND i.character_id=? AND i.container IN ('inventory','backpack','equipped')`, request.ItemKey, request.AccountID, request.CharacterID).Scan(&itemID, &kind, &hash, &bucket, &raw); err != nil {
			return fail(fmt.Errorf("current owned item talent state required: %w", err))
		}
		definition, known := investment.APIItemByRawKind(kind)
		if !known || definition.Hash != hash {
			return fail(fmt.Errorf("owned talent item source identity mismatch"))
		}
		var state investment.TalentState
		if err := json.Unmarshal([]byte(raw), &state); err != nil {
			return fail(err)
		}
		if relic, supported := investment.RelicTalentPolicyByKind(kind); supported {
			if bucket != investment.BucketName(definition.BucketHash) {
				return fail(fmt.Errorf("owned relic bucket does not match its definition"))
			}
			decision, changed, err := upgradeRelicTalentTx(ctx, tx, request, character, itemID, state, relic)
			if err != nil {
				return fail(err)
			}
			return finishTalentUpgradeTx(ctx, tx, request, encodedRequest, decision, changed)
		}
		if bucket != "subclass" && bucket != "class_ability" || definition.ClassType < 0 || definition.ClassType > 2 || []string{"titan", "hunter", "warlock"}[definition.ClassType] != character.Class {
			return fail(fmt.Errorf("owned subclass talent source identity mismatch"))
		}
		orbisSunbreaker := s.clientBuild == bapwire.ClientBuildOrbis56578 && definition.TalentGridHash == investment.OrbisSunbreakerGridHash
		if orbisSunbreaker && investment.OrbisSunbreakerRequiresTakenKing(request.NodeIndex) {
			keys, err := readPlatformOfferKeys(tx.QueryRowContext(ctx, selectPlatformOfferKeys, request.AccountID, string(s.clientBuild)))
			if err != nil {
				return fail(err)
			}
			slots, err := investment.OrbisPlatformOfferSlots(keys)
			if err != nil {
				return fail(err)
			}
			if slots[investment.OrbisTakenKingOfferSlot] != investment.OrbisAccountOfferOwnedWire {
				decision := talentUpgradeDecision{Rejection: "the owned Taken King offer is required"}
				return finishTalentUpgradeTx(ctx, tx, request, encodedRequest, decision, false)
			}
		}
		if request.SwitchOnly {
			decision, changed, err := s.switchSubclassTalentTx(ctx, tx, request, itemID, state, definition.TalentGridHash)
			if err != nil {
				return fail(err)
			}
			return finishTalentUpgradeTx(ctx, tx, request, encodedRequest, decision, changed)
		}
		policy, supported := investment.TalentNodeUpgradePolicyByGridNode(definition.TalentGridHash, request.NodeIndex)
		if orbisSunbreaker {
			policy, supported = investment.OrbisSunbreakerUpgradePolicy(request.NodeIndex)
		}
		grid, gridKnown := investment.TalentGridByHash(definition.TalentGridHash)
		if !supported || !gridKnown || policy.GridHash != grid.Hash || policy.NodeIndex != request.NodeIndex || policy.XPIndex < 0 || policy.XPIndex >= 3 || policy.MinimumXP < 0 || request.NodeIndex >= len(grid.Nodes) {
			return fail(fmt.Errorf("unsupported talent node operation"))
		}
		node := grid.Nodes[request.NodeIndex]
		if node.StepCount != 1 || policy.NativeStep != 0 || len(node.Steps) != 1 || policy.DefinitionVersion == "" {
			return fail(fmt.Errorf("talent operation is not a declared deterministic free step"))
		}
		step := node.Steps[0]
		if step.Step != policy.NativeStep || step.Property != 0 || step.PropertyCount != 1 {
			return fail(fmt.Errorf("talent step source identity mismatch"))
		}
		if state.Grid != grid.Index || state.Progression != grid.Progression || int(state.Nodes[request.NodeIndex]) > node.StepCount {
			return fail(fmt.Errorf("materialized talent grid or acquired step mismatch"))
		}
		decision := talentUpgradeDecision{DefinitionVersion: policy.DefinitionVersion, Result: QuestVendorActionResult{CharacterID: request.CharacterID, Outcome: "talent-upgraded"}}
		changed := false
		if int64(state.XP[policy.XPIndex]) < int64(policy.MinimumXP) {
			decision.Rejection = "insufficient owned item talent XP"
		} else if state.Nodes[request.NodeIndex] == 0 && !talentPrerequisitesAcquired(state, policy) {
			decision.Rejection = "required owned item talent nodes are not acquired"
		} else if state.Nodes[request.NodeIndex] == 0 {
			abilities := step.Abilities
			if orbisSunbreaker {
				if selection, sameSet := investment.OrbisSunbreakerSwitchPolicy(request.NodeIndex); sameSet {
					for _, index := range selection.SameSetNodes {
						if state.Nodes[index] != 0 {
							decision.Rejection = "use the subclass switch for an active alternative"
							return finishTalentUpgradeTx(ctx, tx, request, encodedRequest, decision, false)
						}
					}
				}
				abilities, err = selectedTalentStepAbilities(step)
				if err != nil {
					return fail(err)
				}
			}
			state.Nodes[request.NodeIndex] = byte(policy.NativeStep + 1)
			for _, ability := range abilities {
				if ability[0] < 0 || ability[0] >= len(state.Abilities) || ability[1] < -1 || ability[1] > 127 {
					return fail(fmt.Errorf("talent ability source lies outside native state"))
				}
				state.Abilities[ability[0]] = [3]int8{int8(request.NodeIndex), int8(policy.NativeStep), int8(ability[1])}
			}
			encoded, _ := json.Marshal(state)
			if _, err := tx.ExecContext(ctx, `UPDATE item_talent_state SET state_json=? WHERE item_id=?`, string(encoded), itemID); err != nil {
				return fail(err)
			}
			changes, _, err := s.reconcileQuestConditionsTx(ctx, tx, request.AccountID, request.CharacterID)
			if err != nil {
				return fail(err)
			}
			mergeQuestChanges(&decision.Result, changes)
			changed = true
		}
		return finishTalentUpgradeTx(ctx, tx, request, encodedRequest, decision, changed)
	})
}

func (s *Store) switchSubclassTalentTx(ctx context.Context, tx *transaction, request TalentNodeUpgradeRequest, itemID string, state investment.TalentState, gridHash uint32) (talentUpgradeDecision, bool, error) {
	policyForNode := func(node int) (investment.TalentNodeSwitchPolicy, bool) {
		if s.clientBuild == bapwire.ClientBuildOrbis56578 && gridHash == investment.OrbisSunbreakerGridHash {
			return investment.OrbisSunbreakerSwitchPolicy(node)
		}
		return investment.TalentNodeSwitchPolicyByGridNode(gridHash, node)
	}
	policy, supported := policyForNode(request.NodeIndex)
	grid, known := investment.TalentGridByHash(gridHash)
	decision := talentUpgradeDecision{DefinitionVersion: policy.DefinitionVersion,
		Result: QuestVendorActionResult{CharacterID: request.CharacterID, Outcome: "talent-node-selected"}}
	deny := func(reason string) (talentUpgradeDecision, bool, error) {
		decision.Rejection = reason
		return decision, false, nil
	}
	if !supported || !known || state.Grid != grid.Index || state.Progression != grid.Progression {
		return deny("subclass switch lacks a qualified source grid and step")
	}
	active := -1
	members := map[int]bool{}
	for _, index := range policy.SameSetNodes {
		members[index] = true
		if state.Nodes[index] > 1 || state.Nodes[index] != 0 && active != -1 {
			return deny("subclass switch requires one unambiguous active same-set step")
		}
		if state.Nodes[index] != 0 {
			active = index
		}
	}
	previous, supported := policyForNode(active)
	if active == -1 || !supported || previous.NodeSetHash != policy.NodeSetHash {
		return deny("subclass switch requires a qualified active alternative")
	}
	if int64(state.XP[policy.XPIndex]) < int64(policy.MinimumXP) || !talentPrerequisitesAcquired(state, policy.TalentNodeUpgradePolicy) {
		return deny("subclass switch target is not eligible at the owned item XP and prerequisites")
	}
	oldStep, newStep := grid.Nodes[active].Steps[0], grid.Nodes[request.NodeIndex].Steps[0]
	oldAbilities, err := selectedTalentStepAbilities(oldStep)
	if err != nil {
		return decision, false, err
	}
	newAbilities, err := selectedTalentStepAbilities(newStep)
	if err != nil {
		return decision, false, err
	}
	next := state
	// Remove only the declared selection of this set. An inconsistent selection
	// must not be normalized into a purchase or overwrite another set's ability.
	for slot, selection := range state.Abilities {
		if !members[int(selection[0])] {
			continue
		}
		valid := false
		for _, ability := range oldAbilities {
			valid = valid || selection == [3]int8{int8(active), 0, int8(ability[1])} && ability[0] == slot
		}
		if !valid {
			return deny("subclass switch has inconsistent active ability selections")
		}
		next.Abilities[slot] = [3]int8{-1, -1, -1}
	}
	for _, ability := range oldAbilities {
		if ability[0] < 0 || ability[0] >= len(state.Abilities) || ability[1] < 0 || ability[1] > 127 ||
			state.Abilities[ability[0]] != [3]int8{int8(active), 0, int8(ability[1])} {
			return deny("subclass switch lost the active declared ability")
		}
	}
	for _, ability := range newAbilities {
		if ability[0] < 0 || ability[0] >= len(next.Abilities) || ability[1] < 0 || ability[1] > 127 || next.Abilities[ability[0]] != [3]int8{-1, -1, -1} {
			return deny("subclass switch would overwrite another ability selection")
		}
		next.Abilities[ability[0]] = [3]int8{int8(request.NodeIndex), 0, int8(ability[1])}
	}
	next.Nodes[active], next.Nodes[request.NodeIndex] = 0, 1
	if next == state {
		return decision, false, nil
	}
	encoded, err := json.Marshal(next)
	if err != nil {
		return decision, false, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE item_talent_state SET state_json=? WHERE item_id=?`, string(encoded), itemID); err != nil {
		return decision, false, err
	}
	changes, _, err := s.reconcileQuestConditionsTx(ctx, tx, request.AccountID, request.CharacterID)
	if err != nil {
		return decision, false, err
	}
	mergeQuestChanges(&decision.Result, changes)
	return decision, true, nil
}

func selectedTalentStepAbilities(step investment.TalentStep) ([][2]int, error) {
	var selected [][2]int
	seen := map[int]bool{}
	for _, ability := range step.Abilities {
		if ability[0] < 0 || ability[0] >= 5 || ability[1] < 0 || ability[1] >= len(step.AbilityPatterns) || ability[1] > 127 {
			return nil, fmt.Errorf("unsupported subclass ability source")
		}
		// A signed -1 pattern describes no selectable active ability. The
		// captured passive-set switches update Nodes without changing triples;
		// native00c58168 likewise skips these records when building patterns.
		if step.AbilityPatterns[ability[1]] < 0 {
			continue
		}
		if seen[ability[0]] {
			return nil, fmt.Errorf("ambiguous subclass ability source")
		}
		seen[ability[0]] = true
		selected = append(selected, ability)
	}
	return selected, nil
}

func finishTalentUpgradeTx(ctx context.Context, tx *transaction, request TalentNodeUpgradeRequest, encodedRequest string, decision talentUpgradeDecision, changed bool) (QuestVendorActionResult, bool, error) {
	if err := saveJSONReceiptTx(
		ctx, tx, decision,
		`INSERT INTO item_talent_upgrades(account_id,request_id,character_id,request_json,receipt_json) VALUES(?,?,?,?,?)`,
		request.AccountID, request.RequestID, request.CharacterID, encodedRequest,
	); err != nil {
		return QuestVendorActionResult{}, false, err
	}
	if err := tx.Commit(); err != nil {
		return QuestVendorActionResult{}, false, err
	}
	if decision.Rejection != "" {
		return QuestVendorActionResult{}, false, fmt.Errorf("%s", decision.Rejection)
	}
	return decision.Result, changed, nil
}

// Native explicit prerequisites require every node, while a required node set
// accepts any acquired member. XP availability does not acquire either kind of
// prerequisite, and an ability selection is not an acquired node witness.
func talentPrerequisitesAcquired(state investment.TalentState, policy investment.TalentNodeUpgradePolicy) bool {
	for _, index := range policy.RequiredNodes {
		if index < 0 || index >= len(state.Nodes) || state.Nodes[index] == 0 {
			return false
		}
	}
	if len(policy.RequiredAnyNodes) == 0 {
		return true
	}
	for _, index := range policy.RequiredAnyNodes {
		if index >= 0 && index < len(state.Nodes) && state.Nodes[index] != 0 {
			return true
		}
	}
	return false
}
