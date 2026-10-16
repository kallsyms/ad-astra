package bap

import (
	"context"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func (a *activityInstance) awardWarmindSparrow(ctx context.Context) error {
	primary := a.sockets[0]
	if a.kind != "warmind" || primary == nil || primary.server == nil || primary.server.Store == nil || primary.server.Registry == nil {
		return fmt.Errorf("warmind Sparrow services unavailable")
	}
	ownerAccount, ownerCharacter, ownerKnown := a.ownerIdentity()
	if !ownerKnown {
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
	if _, err := primary.server.Store.GrantWarmindSparrow(ctx, a.id, ownerAccount, ownerCharacter); err != nil {
		return err
	}
	slots, err := investment.WarmindSparrowLinkHistory()
	if err != nil {
		return err
	}
	return main.pushInventoryAndHistory(ctx, ownerCharacter, slots)
}
