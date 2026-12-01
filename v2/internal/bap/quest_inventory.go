package bap

import (
	"context"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// BuildQuestInventoryUpdate publishes current membership, objectives, currency,
// progressions and history without replaying login or activity initialization.
// Retired keys come from committed transactions, including on delivery retries.
// Native scalar state is sent only for a source-qualified persisted stage change;
// its fixed array must retain the rest of the current trusted baseline.
func BuildQuestInventoryUpdate(ctx context.Context, store *db.Store, characterID string, sequence uint32, retiredKeys []string, nativeValuesUpdated bool) ([]byte, error) {
	payload, err := BuildAPIInventoryUpdate(ctx, store, characterID, sequence)
	if err != nil {
		return nil, err
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		return nil, err
	}
	if len(list.Parents) != 1 || list.Parents[0].Type != ResourceParentInvestment {
		return nil, fmt.Errorf("invalid quest inventory parent")
	}
	parent := &list.Parents[0]
	tombstones, err := questRetirementChildren(ctx, store, retiredKeys, runtimeItemChildToken)
	if err != nil {
		return nil, err
	}
	parent.Children = append(tombstones, parent.Children...)
	_, characterKey, err := ownedInvestmentKeys(ctx, store, characterID)
	if err != nil {
		return nil, err
	}
	progressions, err := store.ListRewardProgressions(ctx, characterID)
	if err != nil {
		return nil, err
	}
	if len(progressions) > 0 {
		parent.Children = append(parent.Children, ResourceChild{
			Token: selectedCharacterSummaryChildToken, Key: characterKey,
			Body: buildBountyProgressionDelta(progressions, nil),
		})
	}
	inventory, err := ProjectCharacterInventory(ctx, store, characterID, sequence)
	if err != nil {
		return nil, err
	}
	history, err := selectedHistoryDeltaFromInventory(inventory, nil)
	if err != nil {
		return nil, err
	}
	parent.Children = append(parent.Children, ResourceChild{
		Token: selectedCharacterSummaryChildToken, Key: characterKey, Body: history,
	})
	character, err := store.Character(ctx, characterID)
	if err != nil {
		return nil, err
	}
	accountStore, err := store.WithAccount(ctx, character.AccountID)
	if err != nil {
		return nil, err
	}
	accountHistory, err := accountStore.AccountHistory(ctx)
	if err != nil {
		return nil, err
	}
	accountBody, err := buildAccountHistoryDelta(accountHistory)
	if err != nil {
		return nil, err
	}
	parent.Children = append(parent.Children, ResourceChild{
		Token: accountSummaryChildToken, Key: parent.Key, Body: accountBody,
	})
	offers, err := accountStore.AccountOffers(ctx)
	if err != nil {
		return nil, err
	}
	if offers != nil {
		body, err := buildAccountOffersDelta(offers)
		if err != nil {
			return nil, err
		}
		parent.Children = append(parent.Children, ResourceChild{
			Token: accountSummaryChildToken, Key: parent.Key, Body: body,
		})
	}
	if nativeValuesUpdated {
		values, err := investment.CharacterNativeValues(character.ProgressionJSON)
		if err != nil {
			return nil, fmt.Errorf("quest native values require a trusted stored baseline: %w", err)
		}
		if values == nil {
			return nil, fmt.Errorf("quest native values require a trusted stored baseline")
		}
		var body SchemaBitWriter
		for field := 0; field < 18; field++ {
			body.WriteBit(field == 12)
			if field == 12 {
				for _, value := range values {
					body.WriteUint(uint64(uint32(value)^0x80000000), 32)
				}
			}
		}
		parent.Children = append(parent.Children, ResourceChild{
			Token: selectedCharacterSummaryChildToken, Key: characterKey, Body: body.Bytes(),
		})
	}
	return list.MarshalPayload()
}

func questRetirementChildren(ctx context.Context, store *db.Store, retiredKeys []string, token uint32) ([]ResourceChild, error) {
	items, err := store.ListItems(ctx)
	if err != nil {
		return nil, err
	}
	live := make(map[string]bool, len(items))
	for _, item := range items {
		live[item.RuntimeKeyHex] = true
	}
	seen := make(map[uint64]bool, len(retiredKeys))
	var tombstones []ResourceChild
	for _, retired := range retiredKeys {
		key, err := parseHexUint64(retired)
		if err != nil || key>>60 != 6 {
			return nil, fmt.Errorf("invalid retired quest item %q", retired)
		}
		if live[fmt.Sprintf("%016x", key)] {
			return nil, fmt.Errorf("retired quest item is still owned: %016x", key)
		}
		if !seen[key] {
			tombstones = append(tombstones, ResourceChild{Token: token, Key: key})
			seen[key] = true
		}
	}
	return tombstones, nil
}

func questClaimRetiredKeys(claim db.QuestRewardClaim) []string {
	if len(claim.RetiredKeys) > 0 {
		return claim.RetiredKeys
	}
	// Historical receipts predate cost-stack retirement journals. Only their
	// explicit old quest identity is known; never infer old material stack keys.
	return []string{claim.RuntimeKeyHex}
}
