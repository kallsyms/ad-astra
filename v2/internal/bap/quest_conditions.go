package bap

import (
	"context"
	"fmt"
	"log/slog"
	"reflect"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Current level and equipment are persisted conditions, not historical events.
// A newly acquired level step can therefore observe an already earned level.
// Callers serialize quest publication with questSyncMu.
func (s *Session) reconcileCurrentQuestState(ctx context.Context, accountID, characterID string) (db.QuestVendorActionResult, bool, error) {
	conditions, changed, err := s.server.Store.ReconcileQuestConditions(ctx, accountID, characterID)
	if err != nil {
		return db.QuestVendorActionResult{}, false, err
	}
	transitions, advanced, err := s.server.Store.ReconcileQuestTransitions(ctx, accountID, characterID)
	if err != nil {
		return db.QuestVendorActionResult{}, false, err
	}
	result, err := mergeQuestMutationResults(conditions, transitions)
	if err == nil {
		err = s.warnQuestParentConflicts(ctx, accountID, characterID)
	}
	return result, changed || advanced, err
}

func (s *Session) warnQuestParentConflicts(ctx context.Context, accountID, characterID string) error {
	conflicts, err := s.server.Store.ListQuestParentConflicts(ctx, accountID, characterID)
	if err != nil {
		return err
	}
	for _, conflict := range conflicts {
		key := fmt.Sprintf("%s/%d", characterID, conflict.ParentHash)
		if _, reported := s.questConflictWarnings.LoadOrStore(key, struct{}{}); reported {
			continue
		}
		slog.Warn("quest parent quarantined; explicit migration required",
			"character_id", characterID, "parent_hash", conflict.ParentHash, "items", conflict.Items,
			"action", "preserve conflicting items and receipts; resolve the authoritative active step before mutation")
	}
	return nil
}

func mergeQuestMutationResults(first, second db.QuestVendorActionResult) (db.QuestVendorActionResult, error) {
	if first.CharacterID != "" && second.CharacterID != "" && first.CharacterID != second.CharacterID {
		return db.QuestVendorActionResult{}, fmt.Errorf("quest mutation character mismatch")
	}
	if first.CharacterID == "" {
		first.CharacterID = second.CharacterID
	}
	if first.Outcome == "" {
		first.Outcome = second.Outcome
	}
	first.RetiredKeys = append(first.RetiredKeys, second.RetiredKeys...)
	first.GrantedKeys = append(first.GrantedKeys, second.GrantedKeys...)
	first.NativeValuesUpdated = first.NativeValuesUpdated || second.NativeValuesUpdated
	first.LootUpdated = first.LootUpdated || second.LootUpdated
	if first.AcquiredKey == "" {
		first.AcquiredKey = second.AcquiredKey
	}
	first.Claims = append(first.Claims, second.Claims...)
	first.Acquisitions = append(first.Acquisitions, second.Acquisitions...)
	if len(first.Claims) == 1 {
		first.Claim = &first.Claims[0]
	} else if len(first.Claims) > 1 {
		first.Claim = nil
	}
	return first, nil
}

// A previous transaction may have committed before its transport write failed.
// Keep qualified scalar publication in subsequent current-state updates, even
// when reconciliation has no new work to apply. Removals belong to the current
// mutation or its retained receipt: unrelated historical claims may reference
// resources that this client has never received. Current selected references
// publish membership without replaying those old resource deletions.
func (s *Session) currentQuestPublication(ctx context.Context, characterID string, changes db.QuestVendorActionResult) (db.QuestVendorActionResult, bool, error) {
	claims, err := s.server.Store.ListQuestRewardClaims(ctx, characterID)
	if err != nil {
		return db.QuestVendorActionResult{}, false, err
	}
	for _, claim := range claims {
		changes.NativeValuesUpdated = changes.NativeValuesUpdated || claim.NativeValuesUpdated
	}
	acquisitions, err := s.server.Store.ListQuestAcquisitions(ctx, characterID)
	if err != nil {
		return db.QuestVendorActionResult{}, false, err
	}
	for _, acquisition := range acquisitions {
		changes.NativeValuesUpdated = changes.NativeValuesUpdated || acquisition.NativeValuesUpdated
	}
	stage, err := s.hasCurrentQualifiedQuestStage(ctx, characterID)
	if err != nil {
		return db.QuestVendorActionResult{}, false, err
	}
	changes.NativeValuesUpdated = changes.NativeValuesUpdated || stage
	return changes, len(claims) != 0 || len(acquisitions) != 0 || stage, nil
}

// A stage-only repair can commit before its transport fails without creating
// a reward claim. After reconciliation, its exact current owned definition,
// policy version and trusted scalar value qualify a current-state retry.
func (s *Session) hasCurrentQualifiedQuestStage(ctx context.Context, characterID string) (bool, error) {
	character, err := s.server.Store.Character(ctx, characterID)
	if err != nil {
		return false, err
	}
	values, err := investment.CharacterNativeValues(character.ProgressionJSON)
	if err != nil || values == nil {
		return false, err
	}
	progress, err := s.server.Store.ListQuestProgress(ctx, characterID)
	if err != nil {
		return false, err
	}
	for _, state := range progress {
		definition, known := investment.QuestByRawKind(state.Definition.RawKind)
		transition, supported := investment.QuestStepTransitionByKind(state.Definition.RawKind)
		stage, qualified := investment.QuestStageByKind(state.Definition.RawKind)
		if !known || !supported || !qualified || !reflect.DeepEqual(definition, state.Definition) ||
			transition.StepHash != definition.PublicHash || state.DefinitionVersion != transition.DefinitionVersion {
			continue
		}
		if stage.SourceSlot >= 0 && stage.SourceSlot < len(values) && values[stage.SourceSlot] == stage.Value {
			return true, nil
		}
	}
	return false, nil
}

// Called only after the primary's actual current-scene Ready/Started handshake.
// Replacement admission does not replay this new-activity acquisition boundary.
func (a *activityInstance) acquireActivityStartQuests(ctx context.Context, primary *Session) error {
	matched := false
	for _, policy := range investment.QuestAcquisitions() {
		for _, binding := range policy.ActivityBindings {
			if (binding.Kind == "" || binding.Kind == a.kind) && (binding.ActivityHash == 0 || binding.ActivityHash == a.selection.ActivityHash) {
				matched = true
			}
		}
	}
	if !matched {
		return nil
	}
	ownerAccount, ownerCharacter, ownerKnown := a.ownerIdentity()
	if !ownerKnown || primary == nil || primary.server == nil || primary.server.Store == nil || a.sockets[0] != primary {
		return fmt.Errorf("quest activity start requires the owned primary")
	}
	changes, _, err := primary.server.Store.ApplyQuestActivityStart(ctx, ownerAccount, ownerCharacter, a.id)
	if err != nil {
		return err
	}
	if len(changes.GrantedKeys) == 0 && !changes.NativeValuesUpdated {
		return nil
	}
	main := primary.associatedMain()
	if main == nil || main.missionInstance() != a {
		return errStoryStreamPending
	}
	return main.publishCurrentQuestMutation(ctx, ownerAccount, ownerCharacter, changes)
}
