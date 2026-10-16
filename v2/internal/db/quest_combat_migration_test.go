package db

import (
	"fmt"
	"reflect"
	"testing"
)

func TestQuestCombatUpgradePreservesOriginalDropAndEmptyDecisions(t *testing.T) {
	for _, owned := range []bool{false, true} {
		t.Run(fmt.Sprintf("quest-owned-%t", owned), func(t *testing.T) {
			store, account, character, path, request, quest := questLootFixture(t, owned)
			original, _, err := store.RecordQuestPersonalKill(t.Context(), request)
			if err != nil {
				t.Fatal(err)
			}
			before, err := store.ListQuestLootState(t.Context(), account, character, request.InstanceID, request.LifetimeID)
			if err != nil || original.LootUpdated != owned {
				t.Fatal("unexpected original decision", original, err)
			}
			// Pre-upgrade stores have event receipts and allocations, but no
			// occurrence receipts. Keep all original decisions and earned state.
			if _, err := store.db.ExecContext(t.Context(), `DELETE FROM quest_fact_receipts WHERE character_id=? AND event_id LIKE 'native-combat-occurrence/%'`, character); err != nil {
				t.Fatal(err)
			}
			if _, err := store.db.ExecContext(t.Context(), `DELETE FROM schema_migrations WHERE version>=(SELECT version FROM schema_migrations WHERE name='quest-combat-occurrence-receipts')`); err != nil {
				t.Fatal(err)
			}
			if !owned {
				// Acquiring the quest later must not turn the old EMPTY decision
				// into a drop during migration or an alias's delivery.
				grantShiplinkQuest(t, store, account, character, quest)
			}
			if err := store.Close(); err != nil {
				t.Fatal(err)
			}
			upgraded, err := openBackendStore(t, t.Context(), path, "none")
			if err != nil {
				t.Fatal(err)
			}
			defer upgraded.Close()
			// The alias can arrive before the original event is replayed.
			alias := request
			alias.EventID = "ambient/old-native-kill"
			result, applied, err := upgraded.RecordQuestPersonalKill(t.Context(), alias)
			if err != nil || applied || result.LootUpdated || len(result.GrantedKeys) != 0 {
				t.Fatal("alias reevaluated a pre-upgrade occurrence", result, applied, err)
			}
			replayed, applied, err := upgraded.RecordQuestPersonalKill(t.Context(), request)
			if err != nil || applied || !reflect.DeepEqual(replayed, original) {
				t.Fatal("upgrade changed the original receipt", replayed, applied, err)
			}
			after, err := upgraded.ListQuestLootState(t.Context(), account, character, request.InstanceID, request.LifetimeID)
			if err != nil || !reflect.DeepEqual(after, before) {
				t.Fatal("upgrade or replay changed original allocations", before, after, err)
			}
		})
	}
}
