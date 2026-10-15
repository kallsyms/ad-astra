package bap

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
)

// advanceMissionQuests runs after the durable mission award exists, including
// on completion retries. The caller holds the activity lock. Always project
// current DB state; an old mission receipt must never restore old counters.
func (a *activityInstance) advanceMissionQuests(ctx context.Context, main *Session) error {
	owner := strings.SplitN(a.owner, "/", 2)
	if len(owner) != 2 || main == nil || main.role != "main" || main.server == nil || main.server.Store == nil || main.missionInstance() != a {
		return fmt.Errorf("mission quest requires the owned main session")
	}
	cid, err := main.selectedCharacterID(ctx)
	if err != nil {
		return err
	}
	if cid != owner[1] {
		return fmt.Errorf("mission quest selected character mismatch")
	}
	main.questSyncMu.Lock()
	defer main.questSyncMu.Unlock()
	result, applied, err := main.server.Store.ApplyMissionQuestProgress(ctx, owner[0], owner[1], a.id)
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
	current, changed, err := main.reconcileCurrentQuestState(ctx, owner[0], cid)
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
	payload, err := BuildQuestInventoryUpdate(ctx, main.server.Store, cid, resourceSequence, retiredKeys, nativeValuesUpdated)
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
