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
	result, applied, err := main.server.Store.ApplyMissionQuestProgress(ctx, owner[0], owner[1], a.id)
	if err != nil {
		return err
	}
	if result.Progress == nil {
		return nil
	}
	// A quest can advance while its activity is still active. Send inventory
	// membership and counters, not login participation/Director initialization.
	resourceSequence, sequenceErr := main.nextResourceSeq(ctx)
	if sequenceErr != nil {
		return sequenceErr
	}
	payload, err := BuildAPIInventoryUpdate(ctx, main.server.Store, cid, resourceSequence)
	if err != nil {
		return err
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		return err
	}
	progressions, err := main.server.Store.ListRewardProgressions(ctx, cid)
	if err != nil {
		return err
	}
	if len(list.Parents) != 1 || list.Parents[0].Type != ResourceParentInvestment {
		return fmt.Errorf("invalid mission quest inventory parent")
	}
	_, characterKey, err := ownedInvestmentKeys(ctx, main.server.Store, cid)
	if err != nil {
		return err
	}
	list.Parents[0].Children = append(list.Parents[0].Children, ResourceChild{
		Token: selectedCharacterSummaryChildToken, Key: characterKey,
		Body: buildBountyProgressionDelta(progressions, nil),
	})
	if err = main.appendMissionProgressionWorld(ctx, cid, &list); err != nil {
		return err
	}
	payload, err = list.MarshalPayload()
	if err != nil {
		return err
	}
	message := outboundEncryptedMessage(MsgResourceList, main.nextAppSeq(ctx), payload)
	if result.Claim != nil {
		// Tombstones must be retried too: the transaction may have committed
		// before a failed transport delivery. The key is durably retired.
		message.bountyClaimKey, err = parseHexUint64(result.Claim.RuntimeKeyHex)
		if err != nil {
			return err
		}
	}
	slog.Info("mission quest progress", "instance_id", a.id, "outcome", result.Outcome, "applied", applied, "quest_xp", result.XP)
	return main.enqueueBatchAndWait(ctx, []outboundMessage{message})
}
