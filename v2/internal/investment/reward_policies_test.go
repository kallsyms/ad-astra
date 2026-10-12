package investment

import "testing"

func TestRewardPoliciesCoverResearchAndNativeBindings(t *testing.T) {
	activityHashes := make(map[uint32]bool)
	for _, policy := range rewardPolicies.Activities {
		if policy.ActivityHash == 0 || activityHashes[policy.ActivityHash] || policy.Kind == "" || policy.XP <= 0 || policy.Basis == "" || len(policy.Sources) == 0 {
			t.Fatalf("ambiguous or unsupported reward policy: %+v", policy)
		}
		activityHashes[policy.ActivityHash] = true
	}
	seen := map[[4]int]bool{}
	marks, vendors := 0, 0
	for _, p := range rewardPolicies.Steps {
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
