package bap

import (
	"context"
	"fmt"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func (a *activityInstance) creditStrikeQuest(ctx context.Context, command game.Command) error {
	owner := strings.SplitN(a.owner, "/", 2)
	session := a.sockets[0]
	if len(owner) != 2 || session == nil || session.server == nil || session.server.Store == nil || session.server.Registry == nil {
		return errStoryStreamPending
	}
	receipt, _, err := session.server.Store.ApplyStrikeQuestCredit(ctx, owner[0], owner[1], a.id, command)
	if err != nil {
		return fmt.Errorf("strike quest credit: %w", err)
	}
	if len(receipt.RuntimeKeys) == 0 {
		return nil
	}
	changes := db.QuestVendorActionResult{CharacterID: owner[1], RetiredKeys: receipt.RetiredKeys,
		GrantedKeys: receipt.GrantedKeys, Claims: receipt.Claims, NativeValuesUpdated: receipt.NativeValuesUpdated}
	for _, claim := range receipt.Claims {
		changes.RetiredKeys = append(changes.RetiredKeys, questClaimRetiredKeys(claim)...)
		changes.NativeValuesUpdated = changes.NativeValuesUpdated || claim.NativeValuesUpdated
	}
	for _, main := range session.server.Registry.sessionsForRole("main") {
		if main.registryAccountID() == owner[0] {
			if err := main.pushPersistedQuestMutation(ctx, owner[1], changes); err != nil {
				return err
			}
		}
	}
	return nil
}
