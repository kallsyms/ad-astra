package bap

import (
	"context"
	"fmt"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
)

// BuildQuestInventoryUpdateForBuild keeps mutation publication on the same
// schema dialect as initial subscription. Public hashes select native indices;
// canonical persisted RawKinds are never used as Orbis compact indices.
func BuildQuestInventoryUpdateForBuild(ctx context.Context, store *db.Store, characterID string, sequence uint32, retiredKeys []string, nativeValuesUpdated bool, build bapwire.ClientBuild) ([]byte, error) {
	switch build {
	case bapwire.ClientBuildPS3:
		return BuildQuestInventoryUpdate(ctx, store, characterID, sequence, retiredKeys, nativeValuesUpdated)
	case bapwire.ClientBuildOrbis56578:
		return buildOrbisInventoryUpdate(ctx, store, characterID, sequence, retiredKeys)
	default:
		return nil, fmt.Errorf("unsupported quest inventory build %q", build)
	}
}

func BuildAPIInventoryUpdateForBuild(ctx context.Context, store *db.Store, characterID string, sequence uint32, build bapwire.ClientBuild) ([]byte, error) {
	switch build {
	case bapwire.ClientBuildPS3:
		return BuildAPIInventoryUpdate(ctx, store, characterID, sequence)
	case bapwire.ClientBuildOrbis56578:
		return buildOrbisInventoryUpdate(ctx, store, characterID, sequence, nil)
	default:
		return nil, fmt.Errorf("unsupported inventory build %q", build)
	}
}

func buildOrbisInventoryUpdate(ctx context.Context, store *db.Store, characterID string, sequence uint32, retiredKeys []string) ([]byte, error) {
	accountKey, characterKey, err := ownedInvestmentKeys(ctx, store, characterID)
	if err != nil {
		return nil, err
	}
	// The shared mutation receipt can refer to a legacy scalar change. Publish
	// item retirement/membership even without a qualified native scalar vector;
	// orbisCharacterRows omits field 12 in that case.
	retired, err := questRetirementChildren(ctx, store, retiredKeys, orbisItemChecksum)
	if err != nil {
		return nil, err
	}
	rows, err := orbisCharacterRows(ctx, store, characterKey)
	if err != nil {
		return nil, err
	}
	parent := ResourceParent{Type: ResourceParentInvestment, Key: accountKey, Sequence: sequence,
		Children: append(retired, rows...)}
	return (ResourceList{Parents: []ResourceParent{parent}}).MarshalPayload()
}
