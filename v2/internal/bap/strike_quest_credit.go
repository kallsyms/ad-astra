package bap

import (
	"context"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func (a *activityInstance) creditStrikeQuest(ctx context.Context, command game.Command) error {
	ownerAccount, ownerCharacter, ownerKnown := a.ownerIdentity()
	session := a.sockets[0]
	if !ownerKnown || session == nil || session.server == nil || session.server.Store == nil || session.server.Registry == nil {
		return errStoryStreamPending
	}
	receipt, _, err := session.server.Store.ApplyStrikeQuestCredit(ctx, ownerAccount, ownerCharacter, a.id, command)
	if err != nil {
		return fmt.Errorf("strike quest credit: %w", err)
	}
	if len(receipt.RuntimeKeys) == 0 {
		return nil
	}
	changes := db.QuestVendorActionResult{CharacterID: ownerCharacter, RetiredKeys: receipt.RetiredKeys,
		GrantedKeys: receipt.GrantedKeys, Claims: receipt.Claims, NativeValuesUpdated: receipt.NativeValuesUpdated}
	for _, claim := range receipt.Claims {
		changes.RetiredKeys = append(changes.RetiredKeys, questClaimRetiredKeys(claim)...)
		changes.NativeValuesUpdated = changes.NativeValuesUpdated || claim.NativeValuesUpdated
	}
	for _, main := range session.server.Registry.sessionsForRole("main") {
		if main.registryAccountID() == ownerAccount {
			if err := main.pushPersistedQuestMutation(ctx, ownerCharacter, changes); err != nil {
				return err
			}
		}
	}
	return nil
}
