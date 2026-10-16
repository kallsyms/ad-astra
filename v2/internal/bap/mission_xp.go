package bap

import (
	"context"
	"fmt"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func (a *activityInstance) awardMissionXP(ctx context.Context, c game.Command) error {
	var maximum int32
	switch a.kind {
	case "dark-within", "guardian-intro":
		maximum = 200
	case "restoration":
		maximum = 250
	case "warmind":
		maximum = 55
	}
	if c.Type != "activity.xp" || c.Objective != "combat" || c.Amount <= 0 || c.Amount > maximum {
		return fmt.Errorf("invalid mission XP command")
	}
	if c.Participant != "" && c.Participant != a.owner {
		return nil // The shared outbox projects this personal award to its source.
	}
	if c.Participant == "" && len(a.missionParticipants()) > 1 {
		return fmt.Errorf("shared mission combat XP requires its source participant")
	}
	if a.sockets[0] == nil {
		return fmt.Errorf("invalid mission XP command")
	}
	server := a.sockets[0].server
	if server == nil || server.Store == nil || server.Registry == nil {
		return fmt.Errorf("mission XP services unavailable")
	}
	owner := strings.SplitN(a.owner, "/", 2)
	if len(owner) != 2 {
		return fmt.Errorf("invalid mission XP owner")
	}
	main := a.investmentSession()
	if main == nil {
		return fmt.Errorf("mission XP stream unavailable")
	}
	if err := a.validateMissionInvestment(ctx, main); err != nil {
		return err
	}
	var progressions []db.ActivityProgressionAward
	for _, progression := range investment.CharacterXPProgressions() {
		progressions = append(progressions, db.ActivityProgressionAward{Slot: progression.Slot, Amount: c.Amount})
	}
	receipt, _, err := server.Store.ApplyActivityAward(ctx, db.ActivityAward{InstanceID: a.id, EventID: c.ID, AccountID: owner[0], CharacterID: owner[1], Progressions: progressions})
	if err != nil {
		return err
	}
	return main.pushRewardProgressions(ctx, receipt)
}

// Publish current durable progression values and this award's quest changes.
// The award receipt retains automatic step removals across retries; looking up
// all historical quest claims would delete resources this client never owned.
func (main *Session) pushRewardProgressions(ctx context.Context, award db.ActivityAward) error {
	main.questSyncMu.Lock()
	defer main.questSyncMu.Unlock()
	characterID := award.CharacterID
	account, selected, err := main.accountProjectionState(ctx)
	if err != nil {
		return err
	}
	if main.role != "main" || selected.ID != characterID || account.ID != award.AccountID {
		return fmt.Errorf("reward progression requires owned selected character")
	}
	questChanges, questsChanged, err := main.reconcileCurrentQuestState(ctx, account.ID, characterID)
	if err != nil {
		return err
	}
	if award.QuestChanges != nil {
		questChanges, err = mergeQuestMutationResults(*award.QuestChanges, questChanges)
		if err != nil {
			return err
		}
	}
	questChanges, retainedClaims, err := main.currentQuestPublication(ctx, characterID, questChanges)
	if err != nil {
		return err
	}
	progress, err := main.server.Store.ListRewardProgressions(ctx, characterID)
	if err != nil {
		return err
	}
	parentKey, characterKey, err := ownedInvestmentKeys(ctx, main.server.Store, characterID)
	if err != nil {
		return err
	}
	resourceSequence, sequenceErr := main.nextResourceSeq(ctx)
	if sequenceErr != nil {
		return sequenceErr
	}
	list := ResourceList{Parents: []ResourceParent{{Type: ResourceParentInvestment, Key: parentKey, Sequence: resourceSequence, Children: []ResourceChild{{Token: selectedCharacterSummaryChildToken, Key: characterKey, Body: buildBountyProgressionDelta(progress, nil)}}}}}
	if questsChanged || retainedClaims {
		payload, err := BuildQuestInventoryUpdate(ctx, main.server.Store, characterID, resourceSequence, questChanges.RetiredKeys, questChanges.NativeValuesUpdated)
		if err != nil {
			return err
		}
		list, err = ParseResourceListPayload(payload)
		if err != nil {
			return err
		}
	}
	if err := main.appendCurrentSubclassTalent(ctx, characterID, &list); err != nil {
		return err
	}
	if err = main.appendMissionProgressionWorld(ctx, characterID, &list); err != nil {
		return err
	}
	payload, err := list.MarshalPayload()
	if err != nil {
		return err
	}
	return main.enqueueBatchAndWait(ctx, []outboundMessage{outboundEncryptedMessage(MsgResourceList, main.nextAppSeq(ctx), payload)})
}

// Positive base XP also changes the equipped subclass item's persisted talent
// XP. Publish its current item state before any Path threshold or quest claim,
// and on retries after later progression. Node acquisition remains0321-only.
func (main *Session) appendCurrentSubclassTalent(ctx context.Context, characterID string, list *ResourceList) error {
	items, err := main.server.Store.ItemsForCharacter(ctx, characterID)
	if err != nil {
		return err
	}
	wanted := map[uint64]bool{}
	for _, item := range items {
		if item.Container != "equipped" || item.Bucket != "subclass" {
			continue
		}
		key, err := parseHexUint64(item.RuntimeKeyHex)
		if err != nil {
			return err
		}
		wanted[key] = true
	}
	if len(wanted) == 0 {
		return nil
	}
	for index := range list.Parents {
		parent := &list.Parents[index]
		if parent.Type != ResourceParentInvestment {
			continue
		}
		for _, child := range parent.Children {
			if child.Token == runtimeItemChildToken && len(child.Body) != 0 {
				delete(wanted, child.Key)
			}
		}
		if len(wanted) == 0 {
			return nil
		}
		payload, err := ProjectCharacterInventory(ctx, main.server.Store, characterID, parent.Sequence)
		if err != nil {
			return err
		}
		current, err := ParseResourceListPayload(payload)
		if err != nil {
			return err
		}
		for _, source := range current.Parents {
			if source.Type != parent.Type || source.Key != parent.Key {
				continue
			}
			for _, child := range source.Children {
				if child.Token == runtimeItemChildToken && wanted[child.Key] {
					parent.Children = append(parent.Children, child)
					delete(wanted, child.Key)
				}
			}
		}
		if len(wanted) != 0 {
			return fmt.Errorf("current equipped subclass talent projection missing")
		}
		return nil
	}
	return fmt.Errorf("subclass XP requires its investment parent")
}
