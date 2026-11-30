package investment

import (
	"sync"
	"testing"
)

func TestAllLazyCatalogsLoadCleanly(t *testing.T) {
	loaders := []struct {
		name string
		load func()
	}{
		{"api_items", func() { _ = loadAPIItems() }},
		{"talent_grids", func() { ensureTalentGridsLoaded() }},
		{"progressions", func() { ensureProgressionsLoaded() }},
		{"import_buckets", func() { _ = loadImportBuckets() }},
		{"weapon_stats", func() { _ = loadWeaponStats() }},
		{"quest_native_sources", func() { _ = loadQuestNativeSources() }},
		{"quest_objectives", func() { _ = loadQuestDefinitions() }},
		{"cryptarch_policy", func() { _ = loadCryptarchPolicy() }},
		{"customization", func() { _ = loadCustomization() }},
		{"story_rewards", func() { _ = loadStoryRewardsCatalog() }},
		{"demo_inventory", func() { _ = loadDemoInventories() }},
		{"bounty_rewards", func() { _ = loadBountyRewardCatalog() }},
		{"weapon_dismantle_catalog", func() { _ = loadWeaponDismantleCatalog() }},
		{"talent_node_upgrades", func() { _ = loadTalentNodePolicies() }},
		{"reward_policies", func() { _ = loadRewardPolicies() }},
		{"quest_progression_policies", func() { _ = loadQuestProgressionPolicies() }},
		{"quest_chains", func() { _ = loadQuestChainsByKind() }},
		{"quest_transition_index", func() { _ = loadQuestTransitionIndex() }},
		{"quest_stages", func() { _ = loadQuestStagesByKind() }},
		{"quest_acquisitions", func() { _ = loadQuestAcquisitionsByID() }},
		{"quest_progression_flags", func() { _ = loadQuestProgressionFlags() }},
		{"activity_completion_flags", func() { _ = loadActivityCompletionFlags() }},
		{"quest_objective_events", func() { _ = loadQuestObjectiveEventBindings() }},
		{"demo_account_history", func() { _ = loadDemoAccountHistory() }},
		{"relic_talent_policies", func() { _ = loadRelicTalentPolicies() }},
		{"gold_chest_rewards", func() {
			if _, err := goldChestRewardCatalog(); err != nil {
				t.Errorf("gold_chest_rewards failed: %v", err)
			}
		}},
		{"demo_native_values", func() { _ = loadDemoNativeValues() }},
		{"demo_account_offers", func() { _ = loadDemoAccountOffers() }},
		{"inventory_unlocks", func() { _ = loadInventoryUnlocks() }},
		{"unlock_flag_usages", func() { _ = loadUnlockFlagUsageCatalog() }},
		{"unlock_flags", func() { _ = loadUnlockFlagIndex() }},
		{"heroic_strike_policies", func() { validateHeroicStrikePolicies() }},
	}

	var wg sync.WaitGroup
	for _, entry := range loaders {
		for range 2 {
			wg.Add(1)
			go func(load func()) {
				defer wg.Done()
				load()
			}(entry.load)
		}
	}
	wg.Wait()
}
