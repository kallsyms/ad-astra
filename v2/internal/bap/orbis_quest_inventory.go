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
	// The account owns vault membership and currencies independently of the
	// selected profile. Rebuild its shared references on withdrawals as well
	// as deposits so that emptied slots are cleared on a connected client.
	state, err := loadCharacterInvestmentState(ctx, store, characterID)
	if err != nil {
		return nil, err
	}
	scoped, err := store.WithAccount(ctx, state.Character.AccountID)
	if err != nil {
		return nil, err
	}
	rows, err := orbisInventoryRows(ctx, scoped, characterKey, state)
	if err != nil {
		return nil, err
	}
	currencies, err := scoped.AccountCurrencies(ctx)
	if err != nil {
		return nil, err
	}
	var account SchemaBitWriter
	account.WriteUint(0, 6)
	if err := writeAccountInventoryReferences(&account, state.Items, currencies, bapwire.ClientBuildOrbis56578); err != nil {
		return nil, err
	}
	account.WriteUint(0, orbisAccountFields-7)
	rows = append(rows, ResourceChild{Token: orbisAccountChecksum, Key: accountKey, Body: account.Bytes()})
	parent := ResourceParent{Type: ResourceParentInvestment, Key: accountKey, Sequence: sequence,
		Children: append(retired, rows...)}
	return (ResourceList{Parents: []ResourceParent{parent}}).MarshalPayload()
}
