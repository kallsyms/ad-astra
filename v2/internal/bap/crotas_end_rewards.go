package bap

import (
	"context"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Called only for committed objective-completion commands, never a client
// incident or checkpoint reconstruction. The existing ActivityAward receipt is
// the idempotency boundary; weekly credits and generated inventory commit in
// that same transaction. This currently awards the activity owner, like the
// shared mission-completion path; it does not claim party-wide loot support.
func (a *activityInstance) awardCrotaEncounter(ctx context.Context, command game.Command) error {
	if command.Type != "objective.complete" || !investment.CrotaRewardEncounter(command.Objective) {
		return nil
	}
	primary := a.sockets[0]
	if primary == nil || primary.server == nil || primary.server.Store == nil {
		return fmt.Errorf("raid award persistence unavailable")
	}
	main := primary.associatedMain()
	if main == nil || main.missionInstance() != a {
		return fmt.Errorf("raid award investment stream unavailable")
	}
	ownerAccount, ownerCharacter, ownerKnown := a.ownerIdentity()
	if !ownerKnown {
		return fmt.Errorf("raid award owner unavailable")
	}
	store := primary.server.Store
	eventID := "encounter-reward/" + command.Objective
	receipt, found, err := store.ActivityAwardReceipt(ctx, a.id, eventID, ownerCharacter)
	if err != nil {
		return err
	}
	if !found {
		// An old outbox without a persisted earned time cannot safely decide which
		// week it belongs to. Never silently turn delayed historical work into a new
		// week's entitlement. Current Dispatch stamps this before saving commands.
		if command.IssuedAtUnixMilli <= 0 {
			return fmt.Errorf("raid reward command lacks durable earned time")
		}
		character, err := store.Character(ctx, ownerCharacter)
		if err != nil {
			return err
		}
		credits, err := investment.CrotaEncounterRewards(a.id, ownerCharacter, character.Class, command.Objective, a.kind == "crotas-end-hard")
		if err != nil {
			return err
		}
		award := db.ActivityAward{InstanceID: a.id, EventID: eventID, AccountID: ownerAccount, CharacterID: ownerCharacter, CompletedAtUnixMilli: command.IssuedAtUnixMilli, QueueStacksOnOverflow: true}
		for _, credit := range credits {
			bundle := db.WeeklyAward{PolicySlot: credit.Slot}
			for _, item := range credit.Items {
				definition, _ := investment.APIItemByHash(item.Hash)
				power := 0
				if definition.Equippable {
					// Match the existing collectible/Cryptarch preservation policy.
					// Retail raid drop power is unrecovered; the immutable receipt
					// retains this decision across overflow and publication retries.
					power = character.Level
				}
				bundle.Stacks = append(bundle.Stacks, db.StackAward{ItemHash: item.Hash, Quantity: item.Quantity, PowerLevel: power})
			}
			award.Weekly = append(award.Weekly, bundle)
		}
		receipt, _, err = store.ApplyActivityAward(ctx, award)
		if err != nil {
			return err
		}
	}
	return main.pushInventoryAndHistory(ctx, ownerCharacter, receipt.CompletedHistory)
}
