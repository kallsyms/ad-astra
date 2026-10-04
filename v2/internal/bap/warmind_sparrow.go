package bap

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func (a *activityInstance) awardWarmindSparrow(ctx context.Context) error {
	primary := a.sockets[0]
	if a.kind != "warmind" || primary == nil || primary.server == nil || primary.server.Store == nil || primary.server.Registry == nil {
		return fmt.Errorf("warmind Sparrow services unavailable")
	}
	owner := strings.SplitN(a.owner, "/", 2)
	if len(owner) != 2 {
		return fmt.Errorf("invalid Warmind owner")
	}
	var main *Session
	for _, s := range primary.server.Registry.sessionsForRole("main") {
		if s.missionInstance() == a && !s.closed.Load() {
			if main != nil {
				return fmt.Errorf("ambiguous Warmind investment stream")
			}
			main = s
		}
	}
	if main == nil {
		return fmt.Errorf("warmind investment stream unavailable")
	}
	if _, err := primary.server.Store.GrantWarmindSparrow(ctx, a.id, owner[0], owner[1]); err != nil {
		return err
	}
	// Project current DB state even on retry; never restore captured gear/keys.
	payload, _ := json.Marshal(map[string]string{"character_id": owner[1]})
	if err := main.pushAPIInventory(ctx, DebugEvent{Type: "api_inventory_sync", Payload: payload}); err != nil {
		return err
	}
	sequence, err := main.nextResourceSeq(ctx)
	if err != nil {
		return err
	}
	inventory, err := ProjectCharacterInventory(ctx, primary.server.Store, owner[1], sequence)
	if err != nil {
		return err
	}
	slots, err := investment.WarmindSparrowLinkHistory()
	if err != nil {
		return err
	}
	history, err := selectedHistoryDeltaFromInventory(inventory, slots)
	if err != nil {
		return err
	}
	parentKey, characterKey, err := ownedInvestmentKeys(ctx, primary.server.Store, owner[1])
	if err != nil {
		return err
	}
	update, err := (ResourceList{Parents: []ResourceParent{{Type: ResourceParentInvestment, Key: parentKey, Sequence: sequence, Children: []ResourceChild{{Token: selectedCharacterSummaryChildToken, Key: characterKey, Body: history}}}}}).MarshalPayload()
	if err != nil {
		return err
	}
	return main.enqueueBatchAndWait(ctx, []outboundMessage{outboundEncryptedMessage(MsgResourceList, main.nextAppSeq(ctx), update)})
}
