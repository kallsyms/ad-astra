package bap

import (
	"context"
	"fmt"
	"log/slog"
)

// advanceMissionQuests runs after the durable mission award exists, including
// on completion retries. The caller holds the activity lock. Always project
// current DB state; an old mission receipt must never restore old counters.
func (a *activityInstance) advanceMissionQuests(ctx context.Context, main *Session) error {
	ownerAccount, ownerCharacter, _ := a.ownerIdentity()
	if err := a.validateMissionInvestment(ctx, main); err != nil {
		return err
	}
	cid := ownerCharacter
	main.questSyncMu.Lock()
	defer main.questSyncMu.Unlock()
	result, applied, err := main.server.Store.ApplyMissionQuestProgress(ctx, ownerAccount, ownerCharacter, a.id)
	if err != nil {
		return err
	}
	award, found, err := main.server.Store.ActivityAwardReceipt(ctx, a.id, "mission-complete", cid)
	if err != nil {
		return err
	}
	if !found {
		return fmt.Errorf("mission quest requires the committed completion award")
	}
	current, changed, err := main.reconcileCurrentQuestState(ctx, ownerAccount, cid)
	if err != nil {
		return err
	}
	mutations := current
	if award.QuestChanges != nil {
		mutations, err = mergeQuestMutationResults(*award.QuestChanges, current)
		if err != nil {
			return err
		}
	}
	if result.Progress == nil && !changed && len(mutations.Claims) == 0 {
		return nil
	}
	// A quest can advance while its activity is still active. Send inventory
	// membership and counters, not login participation/Director initialization.
	resourceSequence, sequenceErr := main.nextResourceSeq(ctx)
	if sequenceErr != nil {
		return sequenceErr
	}
	retiredKeys := mutations.RetiredKeys
	nativeValuesUpdated := mutations.NativeValuesUpdated
	if result.Claim != nil {
		retiredKeys = append(retiredKeys, questClaimRetiredKeys(*result.Claim)...)
		nativeValuesUpdated = nativeValuesUpdated || result.Claim.NativeValuesUpdated
	}
	payload, err := BuildQuestInventoryUpdateForBuild(ctx, main.server.Store, cid, resourceSequence, retiredKeys, nativeValuesUpdated, main.activityBuild())
	if err != nil {
		return err
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		return err
	}
	if err = main.appendMissionProgressionWorld(ctx, cid, &list); err != nil {
		return err
	}
	payload, err = list.MarshalPayload()
	if err != nil {
		return err
	}
	message := outboundEncryptedMessage(MsgResourceList, main.nextAppSeq(ctx), payload)
	slog.Info("mission quest progress", "instance_id", a.id, "outcome", result.Outcome, "applied", applied, "quest_xp", result.XP)
	return main.enqueueBatchAndWait(ctx, []outboundMessage{message})
}

// Sharing a gameplay runtime never shares the selected investment context.
// Check the current private facade and selected account/character before any
// mutation; a reconnect or a new selection cannot redirect an old completion.
func (a *activityInstance) validateMissionInvestment(ctx context.Context, main *Session) error {
	ownerAccount, ownerCharacter, ownerKnown := a.ownerIdentity()
	if !ownerKnown || a.retired || main == nil || main.closed.Load() || main.role != "main" ||
		main.server == nil || main.server.Store == nil || main.missionInstance() != a {
		return fmt.Errorf("mission progression requires the owned main session")
	}
	account, character, err := main.accountProjectionState(ctx)
	if err != nil {
		return err
	}
	if account.ID != ownerAccount || character.ID != ownerCharacter || character.AccountID != account.ID {
		return fmt.Errorf("mission progression selected character mismatch")
	}
	return nil
}
