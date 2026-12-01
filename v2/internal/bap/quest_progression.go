package bap

import (
	"context"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
)

const QuestProgressionInitial975BTo98B4 = "initial_975b_to_98b4"
const QuestProgressionZavalaRestoration = "zavala_restoration"

// BuildQuestProgressionResources publishes owned persisted state. Quest grants,
// objectives and once-only reward receipts are mutated by their DB operations;
// requesting a resource refresh never simulates a historical quest turn-in.
func BuildQuestProgressionResources(ctx context.Context, store *db.Store, characterID string, sequence uint32, includeWorld bool) ([]byte, ResourceList, error) {
	return BuildQuestProgressionResourcesForBuild(ctx, store, characterID, sequence, includeWorld, bapwire.ClientBuildPS3)
}

func BuildQuestProgressionResourcesForBuild(ctx context.Context, store *db.Store, characterID string, sequence uint32, includeWorld bool, build bapwire.ClientBuild) ([]byte, ResourceList, error) {
	var payload []byte
	var err error
	if build == bapwire.ClientBuildPS3 {
		payload, err = BuildCharacterInvestmentResources(ctx, store, characterID, sequence, false)
	} else {
		payload, err = BuildQuestInventoryUpdateForBuild(ctx, store, characterID, sequence, nil, false, build)
	}
	if err != nil {
		return nil, ResourceList{}, err
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		return nil, ResourceList{}, err
	}
	if includeWorld {
		world, err := worldCharacterForBuild(ctx, store, characterID, build)
		if err != nil {
			return nil, ResourceList{}, err
		}
		list.Parents = append([]ResourceParent{{Type: ResourceParentWorld, Key: list.Parents[0].Key, Sequence: sequence, Children: []ResourceChild{world}}}, list.Parents...)
	}
	payload, err = list.MarshalPayload()
	return payload, list, err
}
