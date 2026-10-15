package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Unknown baselines remain unknown through negation. Otherwise a missing
// account-offer baseline could accidentally satisfy a native false predicate.
type questPredicate struct{ matches, known bool }

func questCompletedTx(ctx context.Context, tx *transaction, cid string, parent uint32) (bool, error) {
	var raw string
	err := tx.QueryRowContext(ctx, `SELECT source_json FROM imported_quest_history WHERE character_id=? AND public_hash=?`, cid, parent).Scan(&raw)
	if err == nil {
		var history struct {
			Completed bool `json:"completed"`
		}
		if err := json.Unmarshal([]byte(raw), &history); err != nil {
			return false, err
		}
		if history.Completed {
			return true, nil
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return false, err
	}
	for _, transition := range investment.QuestStepTransitions() {
		if transition.QuestHash != parent || transition.SuccessorHash != 0 {
			continue
		}
		var found int
		err := tx.QueryRowContext(ctx, `SELECT 1 FROM quest_reward_claims WHERE character_id=? AND step_hash=?`, cid, transition.StepHash).Scan(&found)
		if err == nil {
			return true, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return false, err
		}
	}
	return false, nil
}

func activeQuestParentTx(ctx context.Context, tx *transaction, account, cid string, parent uint32) (bool, error) {
	rows, err := tx.QueryContext(ctx, `SELECT i.raw_bap_kind FROM items i JOIN selected_item_references r ON r.runtime_key_hex=i.runtime_key_hex AND r.character_id=i.character_id AND r.raw_bap_kind=i.raw_bap_kind WHERE i.character_id=? AND i.owner_account_id=? AND i.bucket='quest'`, cid, account)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	active := false
	for rows.Next() {
		var kind uint16
		if err := rows.Scan(&kind); err != nil {
			return false, err
		}
		definition, known := investment.APIItemByRawKind(kind)
		active = active || known && definition.QuestlineHash == parent
	}
	return active, rows.Err()
}

func questEligibilityTx(ctx context.Context, tx *transaction, account, cid string, character questCharacter, condition investment.QuestEligibility, depth int) (questPredicate, error) {
	if depth > 8 || condition.MinLevel < 0 {
		return questPredicate{}, fmt.Errorf("invalid quest eligibility")
	}
	result := questPredicate{matches: true, known: true}
	and := func(next questPredicate) {
		if next.known && !next.matches {
			result = questPredicate{known: true}
			return
		}
		if result.known && !result.matches {
			return
		}
		result.matches = result.matches && next.matches
		result.known = result.known && next.known
	}
	if condition.NotBeforeUnixSeconds < 0 {
		return questPredicate{}, fmt.Errorf("invalid quest time prerequisite")
	}
	if condition.NotBeforeUnixSeconds != 0 {
		and(questPredicate{matches: time.Now().UTC().Unix() >= condition.NotBeforeUnixSeconds, known: true})
	}
	and(questPredicate{matches: character.Level >= condition.MinLevel, known: true})
	if len(condition.UnresolvedRuntimeFlags) != 0 {
		// Preserve the native predicate's uncertainty. A known true sibling in
		// AnyOf can satisfy it, but negation or omission cannot invent authority.
		and(questPredicate{})
	}
	if condition.Class != nil {
		classes := []string{"titan", "hunter", "warlock"}
		if int(*condition.Class) >= len(classes) {
			return questPredicate{}, fmt.Errorf("invalid quest class requirement")
		}
		and(questPredicate{matches: character.Class == classes[*condition.Class], known: true})
	}
	for _, requirement := range condition.Progressions {
		rank, known, err := questProgressionRankTx(ctx, tx, cid, character, requirement.Hash)
		if err != nil {
			return questPredicate{}, err
		}
		and(questPredicate{matches: known && rank >= requirement.MinRank, known: known})
	}
	for _, requirement := range condition.Talents {
		matches, err := questTalentRequirementTx(ctx, tx, account, cid, character, requirement)
		if err != nil {
			return questPredicate{}, err
		}
		and(questPredicate{matches: matches, known: true})
	}
	for _, requirement := range condition.AvailableTalents {
		matches, err := questTalentAvailabilityTx(ctx, tx, account, cid, character, requirement)
		if err != nil {
			return questPredicate{}, err
		}
		and(questPredicate{matches: matches, known: true})
	}
	for _, step := range condition.CompletedSteps {
		var found int
		err := tx.QueryRowContext(ctx, `SELECT 1 FROM quest_reward_claims WHERE character_id=? AND step_hash=?`, cid, step).Scan(&found)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return questPredicate{}, err
		}
		and(questPredicate{matches: err == nil, known: true})
	}
	for _, parent := range condition.CompletedQuests {
		completed, err := questCompletedTx(ctx, tx, cid, parent)
		if err != nil {
			return questPredicate{}, err
		}
		and(questPredicate{matches: completed, known: true})
	}
	for _, requirement := range condition.History {
		definition, known := investment.DefinitionByRuntimeID(requirement.RuntimeID)
		if !known || requirement.Value > 3 {
			return questPredicate{}, fmt.Errorf("unknown quest character history prerequisite")
		}
		history, err := investment.StoredCharacterHistory(character.ProgressionJSON)
		if err != nil || definition.SourceSlot < 0 || definition.SourceSlot >= len(history) {
			return questPredicate{}, fmt.Errorf("invalid quest character history baseline: %w", err)
		}
		and(questPredicate{matches: history[definition.SourceSlot] == requirement.Value, known: true})
	}
	for _, requirement := range condition.NativeValues {
		source, known := investment.QuestNativeScalarDefinitionByRuntimeID(requirement.RuntimeID)
		if !known || source.Scope != "character_values" || source.SourceSlot != requirement.SourceSlot {
			return questPredicate{}, fmt.Errorf("quest scalar prerequisite source identity mismatch")
		}
		values, err := investment.CharacterNativeValues(character.ProgressionJSON)
		if err != nil {
			return questPredicate{}, err
		}
		if values == nil {
			and(questPredicate{})
			continue
		}
		if requirement.SourceSlot < 0 || requirement.SourceSlot >= len(values) {
			return questPredicate{}, fmt.Errorf("quest scalar prerequisite lies outside baseline")
		}
		matches, err := compareQuestScalar(values[requirement.SourceSlot], requirement.Value, requirement.Comparison)
		if err != nil {
			return questPredicate{}, err
		}
		and(questPredicate{matches: matches, known: true})
	}
	for _, flag := range condition.NativeFlags {
		value, known, err := questNativeFlagValueTx(ctx, tx, account, character, flag)
		if err != nil {
			return questPredicate{}, err
		}
		if known && value != 3 && flag.RuntimeID == 5080 {
			ready, err := relicCoreReadyTx(ctx, tx, cid, time.Now().UTC())
			if err != nil {
				return questPredicate{}, err
			}
			if ready {
				value = 3
			}
		}
		and(questPredicate{matches: known && value == flag.Value, known: known})
	}
	for _, child := range condition.AllOf {
		next, err := questEligibilityTx(ctx, tx, account, cid, character, child, depth+1)
		if err != nil {
			return questPredicate{}, err
		}
		and(next)
	}
	if len(condition.AnyOf) != 0 {
		any := questPredicate{known: true}
		unknown := false
		for _, child := range condition.AnyOf {
			next, err := questEligibilityTx(ctx, tx, account, cid, character, child, depth+1)
			if err != nil {
				return questPredicate{}, err
			}
			if next.known && next.matches {
				any = next
				break
			}
			unknown = unknown || !next.known
		}
		if !any.matches && unknown {
			any.known = false
		}
		and(any)
	}
	if condition.Not != nil {
		next, err := questEligibilityTx(ctx, tx, account, cid, character, *condition.Not, depth+1)
		if err != nil {
			return questPredicate{}, err
		}
		next.matches = next.known && !next.matches
		and(next)
	}
	return result, nil
}

func compareQuestScalar(actual, expected int32, comparison string) (bool, error) {
	switch comparison {
	case "", "equal":
		return actual == expected, nil
	case "not-equal":
		return actual != expected, nil
	case "less":
		return actual < expected, nil
	case "less-or-equal":
		return actual <= expected, nil
	case "greater":
		return actual > expected, nil
	case "greater-or-equal":
		return actual >= expected, nil
	default:
		return false, fmt.Errorf("unknown quest scalar comparison")
	}
}

func questProgressionRankTx(ctx context.Context, tx *transaction, cid string, character questCharacter, hash uint32) (int, bool, error) {
	definition, known := investment.ProgressionByHash(hash)
	if !known {
		return 0, false, fmt.Errorf("unknown quest progression prerequisite")
	}
	var total int64
	err := tx.QueryRowContext(ctx, `SELECT value0 FROM reward_progressions WHERE character_id=? AND slot=?`, cid, definition.Slot).Scan(&total)
	if errors.Is(err, sql.ErrNoRows) {
		var profile struct {
			Initial   [][3]int32 `json:"initial_progressions"`
			CreatedBy string     `json:"created_by"`
		}
		if err := json.Unmarshal([]byte(character.ProgressionJSON), &profile); err != nil {
			return 0, false, err
		}
		if definition.Slot < len(profile.Initial) {
			total = int64(profile.Initial[definition.Slot][0])
		} else if profile.CreatedBy != "bap-0x01f5" {
			return 0, false, nil
		}
	} else if err != nil {
		return 0, false, err
	}
	if total < 0 {
		return 0, false, fmt.Errorf("negative quest progression baseline")
	}
	rank, _, _ := definition.Rank(total)
	return rank, true, nil
}
