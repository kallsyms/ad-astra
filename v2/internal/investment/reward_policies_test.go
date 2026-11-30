package investment

import "testing"

func TestRewardPoliciesCoverResearchAndNativeBindings(t *testing.T) {
	policies := loadRewardPolicies()
	activityHashes := make(map[uint32]bool)
	for _, policy := range policies.Activities {
		if policy.ActivityHash == 0 || activityHashes[policy.ActivityHash] || policy.Kind == "" || policy.XP <= 0 || policy.Basis == "" || len(policy.Sources) == 0 {
			t.Fatalf("ambiguous or unsupported reward policy: %+v", policy)
		}
		activityHashes[policy.ActivityHash] = true
	}
	seen := map[[4]int]bool{}
	marks, vendors := 0, 0
	for _, p := range policies.Steps {
		if p.VendorTurnIn {
			vendors++
			if len(p.VendorBindings) == 0 {
				t.Fatalf("unwired turn-in %d", p.RawKind)
			}
		} else {
			marks++
			if p.Marks != 20 && p.Marks != 25 {
				t.Fatal("marks quantity")
			}
		}
		s, parent, ok := QuestChainStepByKind(p.RawKind)
		if !ok || parent != p.QuestHash || s.PublicHash != p.StepHash {
			t.Fatal("quest chain mismatch")
		}
		for _, b := range p.VendorBindings {
			key := [4]int{b.VendorIndex, b.EventIndex, b.ActionIndex, b.SaleIndex}
			if seen[key] || b.CompletionFlag == 0 || len(b.PackageSHA256) != 64 {
				t.Fatal("bad vendor binding", b)
			}
			seen[key] = true
			q, got, ok := QuestRewardByVendorEvent(key[0], key[1], key[2], key[3])
			if !ok || q.RawKind != p.RawKind || got != b {
				t.Fatal("binding lookup")
			}
		}
	}
	if marks != 7 || vendors != 9 {
		t.Fatal(marks, vendors)
	}
	p, _ := MissionRewardByActivity(3120351938)
	if p.XP != 3500 || p.Basis != "hardware-capture" {
		t.Fatal("overwrote stronger XP evidence")
	}
	if _, _, ok := QuestRewardByVendorEvent(9, 12, 1, 143); ok {
		t.Fatal("unknown action allowed")
	}
	// The public Eris sales index is 10 for Murmur. The PS3 request uses 16.
	if _, _, ok := QuestRewardByVendorEvent(30, 7, 0, 10); ok {
		t.Fatal("public sale index treated as native")
	}
}
func TestShrineOryxRewardPolicyIsNormalXPOnly(t *testing.T) {
	policy, ok := MissionRewardByActivity(0xdd37b123)
	if !ok || policy.Kind != "shrine-oryx" || policy.XP != 2000 || policy.Basis != "historical-guide-fallback" ||
		policy.QuestObjective != nil || len(policy.Sources) != 2 {
		t.Fatal("normal179 historical XP-only policy", policy)
	}
	if alias, exists := MissionRewardByActivity(0xce7e8743); exists {
		t.Fatal("normal179 admitted heroic180 reward", alias)
	}
}

func TestRisingMissionsRewardPoliciesAreExactNormalXPOnly(t *testing.T) {
	for _, trial := range []struct {
		hash, alias uint32
		kind        string
	}{
		{0x53ad8483, 0xb62fc123, "rising-tide"}, {0xaec1f80e, 0x057b90ac, "a-kell-rising"},
	} {
		policy, ok := MissionRewardByActivity(trial.hash)
		if !ok || policy.Kind != trial.kind || policy.XP != 4000 || policy.Basis != "historical-guide-fallback" || policy.QuestObjective != nil || len(policy.Sources) != 1 {
			t.Fatal("normal historical XP policy inferred quest or higher difficulty rewards", policy)
		}
		if alias, exists := MissionRewardByActivity(trial.alias); exists {
			t.Fatal("normal policy enabled excluded alias", alias)
		}
	}
}

func TestRegicideNumericRewardsRemainUnqualified(t *testing.T) {
	for _, hash := range []uint32{0xc280b997, 0xdb0a4c07} {
		if reward, found := MissionRewardByActivity(hash); found {
			t.Fatal("unqualified270 XP or alias reward inferred", reward)
		}
	}
}

func TestRewardPolicyLookupsDoNotMutateCatalog(t *testing.T) {
	p, _ := QuestRewardByKind(38705)
	hash := p.Choices[0].Hash
	cost := p.Choices[0].Costs[0].Quantity
	p.Choices[0].Hash = 1
	p.Choices[0].Costs[0].Quantity = 999
	p.VendorBindings[0].EventIndex = 999
	again, _ := QuestRewardByKind(38705)
	if again.Choices[0].Hash != hash || again.Choices[0].Costs[0].Quantity != cost || again.VendorBindings[0].EventIndex == 999 {
		t.Fatal("mutable policy")
	}
}

func TestSilentFangRewardPolicyKeepsHistoricalNormalFallbackSeparate(t *testing.T) {
	policy, ok := MissionRewardByActivity(0x22915411)
	if !ok || policy.Kind != "the-silent-fang" || policy.XP != 4000 || policy.Basis != "historical-guide-fallback" || policy.QuestObjective != nil || len(policy.Sources) != 1 {
		t.Fatal("normal217 historical XP policy inferred quest, item or another mission", policy)
	}
	if alias, found := MissionRewardByActivity(0x9369a39d); found {
		t.Fatal("ordinary217 enabled excluded218 rewards", alias)
	}
}

func TestGardenAndRulingHouseNumericRewardBoundaries(t *testing.T) {
	policy, found := MissionRewardByActivity(0x53ad8482)
	if !found || policy.Kind != "black-garden" || policy.XP != 4000 || policy.Basis != "historical-guide-fallback" || policy.QuestObjective != nil || len(policy.Sources) != 1 {
		t.Fatal("existing201 historical normal XP policy changed", policy)
	}
	for _, hash := range []uint32{0xaa18b4c0, 0xa64dc3f8, 0x6a4f0712} {
		if reward, found := MissionRewardByActivity(hash); found {
			t.Fatal("difficulty alias or unqualified213 numeric reward inferred", reward)
		}
	}
}

func TestQueensRansomRewardPolicyKeepsHistoricalNormalFallbackSeparate(t *testing.T) {
	policy, found := MissionRewardByActivity(0x60391bdf)
	if !found || policy.Kind != "queens-ransom" || policy.XP != 4000 || policy.Basis != "historical-guide-fallback" || policy.QuestObjective != nil || len(policy.Sources) != 1 {
		t.Fatal("normal215 historical guide fallback changed", policy)
	}
	if alias, found := MissionRewardByActivity(0xd335e95f); found {
		t.Fatal("normal215 reward enabled its excluded difficulty alias", alias)
	}
}

func TestWolvesGambitNumericRewardsRemainUnqualified(t *testing.T) {
	for _, hash := range []uint32{0xd5230014, 0x4e0d9a1e} {
		if reward, found := MissionRewardByActivity(hash); found {
			t.Fatal("unqualified normal220 or alias221 numeric reward inferred", reward)
		}
	}
}
