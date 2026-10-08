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
	if c.Type != "activity.xp" || c.Objective != "combat" || c.Amount <= 0 || c.Amount > maximum || a.sockets[0] == nil {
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
	var main *Session
	for _, s := range server.Registry.sessionsForRole("main") {
		if s.missionInstance() == a && !s.closed.Load() {
			if main != nil {
				return fmt.Errorf("ambiguous XP stream")
			}
			main = s
		}
	}
	if main == nil {
		return fmt.Errorf("mission XP stream unavailable")
	}
	var progressions []db.ActivityProgressionAward
	for _, progression := range investment.CharacterXPProgressions() {
		progressions = append(progressions, db.ActivityProgressionAward{Slot: progression.Slot, Amount: c.Amount})
	}
	_, _, err := server.Store.ApplyActivityAward(ctx, db.ActivityAward{InstanceID: a.id, EventID: c.ID, AccountID: owner[0], CharacterID: owner[1], Progressions: progressions})
	if err != nil {
		return err
	}
	return main.pushRewardProgressions(ctx, owner[1])
}

// Publish current durable progression values without replaying login state.
func (main *Session) pushRewardProgressions(ctx context.Context, characterID string) error {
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
	if err = main.appendMissionProgressionWorld(ctx, characterID, &list); err != nil {
		return err
	}
	payload, err := list.MarshalPayload()
	if err != nil {
		return err
	}
	return main.enqueueBatchAndWait(ctx, []outboundMessage{outboundEncryptedMessage(MsgResourceList, main.nextAppSeq(ctx), payload)})
}
