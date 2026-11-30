package investment

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestCatalogLookupsReturnIsolatedCopies(t *testing.T) {
	t.Run("progressions", func(t *testing.T) {
		level, ok := ProgressionByHash(ProgressionCharacterLevel)
		if !ok || len(level.Steps) < 2 {
			t.Fatal("character level thresholds missing")
		}
		level.Steps[1] = 1
		for _, d := range ProgressionDefinitions() {
			if d.Hash == ProgressionCharacterLevel {
				d.Steps[1] = 2
			}
		}
		fresh, _ := ProgressionByHash(ProgressionCharacterLevel)
		if rank, _, _ := fresh.Rank(899); rank != 1 {
			t.Fatalf("caller changed level eligibility: rank %d at 899 XP", rank)
		}
	})

	t.Run("demo catalog", func(t *testing.T) {
		for _, intro := range []bool{false, true} {
			original := DemoInventory(intro)
			changed := DemoInventory(intro)
			changed.UnlockFlags[99999] = 3
			changed.History[0] ^= 1
			changed.Progressions[0][0]++
			changed.Items[0].Key = "caller-owned"
			changed.Items[0].Talents.Nodes[0]++
			changed.Items[0].Talents.Abilities[0][0]++
			if got := DemoInventory(intro); !reflect.DeepEqual(got, original) {
				t.Fatal("caller mutated cached inventory or nested talents")
			}
			for _, load := range []func(bool) []uint8{DemoAccountHistory, DemoAccountOffers} {
				origAcc := load(intro)
				modAcc := load(intro)
				modAcc[0] ^= 1
				if got := load(intro); !reflect.DeepEqual(got, origAcc) {
					t.Fatal("caller mutated cached account state")
				}
			}
			origValues := DemoNativeValues(intro)
			modValues := DemoNativeValues(intro)
			modValues[0]++
			if got := DemoNativeValues(intro); !reflect.DeepEqual(got, origValues) {
				t.Fatal("caller mutated cached native values")
			}
		}
	})

	t.Run("reward policies", func(t *testing.T) {
		p, ok := QuestRewardByKind(38705)
		if !ok {
			t.Fatal("missing quest reward 38705")
		}
		hash := p.Choices[0].Hash
		cost := p.Choices[0].Costs[0].Quantity
		p.Choices[0].Hash = 1
		p.Choices[0].Costs[0].Quantity = 999
		p.VendorBindings[0].EventIndex = 999
		again, _ := QuestRewardByKind(38705)
		if again.Choices[0].Hash != hash || again.Choices[0].Costs[0].Quantity != cost || again.VendorBindings[0].EventIndex == 999 {
			t.Fatal("mutable reward policy")
		}
	})

	t.Run("bounty rewards", func(t *testing.T) {
		d, ok := BountyRewardsByRawKind(0x96fe)
		if !ok {
			t.Fatal("missing bounty 0x96fe")
		}
		origAmount := d.Rewards[0].Amount
		d.Rewards[0].Amount = origAmount + 999
		again, _ := BountyRewardsByRawKind(0x96fe)
		if again.Rewards[0].Amount != origAmount {
			t.Fatal("bounty declaration aliases catalog")
		}
	})

	t.Run("weapon dismantle rewards", func(t *testing.T) {
		reward, err := WeaponDismantlePolicy(34853, InitialTalentState(34853))
		if err != nil {
			t.Fatal(err)
		}
		reward.Items[0].Quantity = 999
		reward.Items[1].Hash = 0
		again, err := WeaponDismantlePolicy(34853, InitialTalentState(34853))
		if err != nil || again.Items[0].Quantity != 1 || again.Items[1].Hash != 452597397 {
			t.Fatal("caller changed shared salvage policy", again, err)
		}
	})

	t.Run("quest step transitions", func(t *testing.T) {
		before, ok := QuestStepTransitionByKind(38743)
		if !ok || before.Reward == nil || len(before.Reward.Items) != 1 || before.Reward.Items[0].RequiredLevel == nil {
			t.Fatal("captured Titan cache recipe missing")
		}
		copied, _ := QuestStepTransitionByKind(38743)
		*copied.Reward.Items[0].RequiredLevel = 40
		copied.Reward.Items[0].Hash = 1
		copied.VendorBindings[0].Eligibility.Not.NativeFlags[0].Value = 0
		copied.NativeValues[0].Value = 999
		after, _ := QuestStepTransitionByKind(38743)
		if !reflect.DeepEqual(before, after) {
			t.Fatal("mutating a returned quest policy changed subsequent authorization")
		}
	})

	t.Run("talent upgrade policies", func(t *testing.T) {
		policy, known := TalentNodeUpgradePolicyByGridNode(4027063972, 20)
		if !known || !reflect.DeepEqual(policy.RequiredAnyNodes, []int{0}) {
			t.Fatal("Striker Super requires its actual Lift set")
		}
		policy.RequiredAnyNodes[0] = 15
		current, _ := TalentNodeUpgradePolicyByGridNode(4027063972, 20)
		if !reflect.DeepEqual(current.RequiredAnyNodes, []int{0}) {
			t.Fatal("caller changed shared upgrade eligibility")
		}
	})

	t.Run("talent switch policies", func(t *testing.T) {
		policy, known := TalentNodeSwitchPolicyByGridNode(4027063972, 27)
		if !known || len(policy.SameSetNodes) == 0 || len(policy.RequiredAnyNodes) == 0 {
			t.Fatal("missing Striker switch policy", policy)
		}
		origSame := policy.SameSetNodes[0]
		origReq := policy.RequiredAnyNodes[0]
		policy.SameSetNodes[0] = 0
		policy.RequiredAnyNodes[0] = 0
		current, _ := TalentNodeSwitchPolicyByGridNode(4027063972, 27)
		if current.SameSetNodes[0] != origSame || current.RequiredAnyNodes[0] != origReq {
			t.Fatal("caller changed shared switch metadata")
		}
	})

	t.Run("unlock flag definitions", func(t *testing.T) {
		definition, ok := DefinitionBySourceSlot(70)
		if !ok || len(definition.Usages) == 0 {
			t.Fatalf("source slot 70 = %+v, %v", definition, ok)
		}
		definition.Usages[0].Description = "mutated"
		again, _ := DefinitionBySourceSlot(70)
		if again.Usages[0].Description == "mutated" {
			t.Fatal("DefinitionBySourceSlot exposed the registry usage slice")
		}
	})

	t.Run("story rewards", func(t *testing.T) {
		step, ok := StoryQuestStepByRawKind(0x98c1)
		if !ok || len(step.Declarations) == 0 {
			t.Fatal("missing story quest step 0x98c1")
		}
		step.Declarations[0].DeclaredValue = 99
		if fresh, _ := StoryQuestStepByRawKind(0x98c1); fresh.Declarations[0].DeclaredValue != 0 {
			t.Fatal("story step lookup aliases catalog")
		}

		activity, ok := StoryActivityRewardsByHash(3120351937)
		if !ok || len(activity.Declarations) == 0 {
			t.Fatal("missing story activity 3120351937")
		}
		activity.Declarations[0].DeclaredValue = 99
		if fresh, _ := StoryActivityRewardsByHash(3120351937); fresh.Declarations[0].DeclaredValue != 0 {
			t.Fatal("story activity lookup aliases catalog")
		}

		offers := StoryVendorOffers(570929315, 3414827906, ClassTitan)
		if len(offers) == 0 || len(offers[0].Costs) == 0 {
			t.Fatal("missing gunsmith writ offers")
		}
		offers[0].Costs[0].Quantity = 99
		if StoryVendorOffers(570929315, 3414827906, ClassTitan)[0].Costs[0].Quantity != 1 {
			t.Fatal("story vendor offer aliases catalog")
		}

		documented := DocumentedStoryRewardsByQuestHash(1072035740)
		if len(documented) == 0 || len(documented[0].Sources) == 0 {
			t.Fatal("missing documented story rewards")
		}
		documented[0].Sources[0] = "changed"
		if DocumentedStoryRewardsByQuestHash(1072035740)[0].Sources[0] == "changed" {
			t.Fatal("documented story reward aliases catalog")
		}
	})
}

func TestLegacyHistoryValuesRemainDistinctInStorage(t *testing.T) {
	values := map[int]uint8{}
	for raw := uint8(0); raw < 8; raw++ {
		values[int(raw)] = raw
	}
	encoded, err := EncodeCharacterUnlockFlags(values)
	if err != nil {
		t.Fatal(err)
	}
	profile, err := json.Marshal(map[string]any{UnlockFlagProgressionKey: encoded})
	if err != nil {
		t.Fatal(err)
	}
	persisted, err := CharacterUnlockFlags(string(profile))
	if err != nil || len(persisted) != len(values) {
		t.Fatalf("history round trip: %v %v", persisted, err)
	}
	// The low bit belongs to the following presence bit in the old probe;
	// paired values intentionally address the same native two-bit flag.
	wantNative := [...]uint8{0, 0, 1, 1, 2, 2, 3, 3}
	for index, raw := range values {
		got, ok := persisted[index]
		if !ok || got != raw || NativeHistoryFromLegacyProbe(got) != wantNative[raw] {
			t.Fatalf("legacy index%d raw%d lost stored or native semantics", index, raw)
		}
	}
}

func TestRewardsMatchCatalogProgressionSlots(t *testing.T) {
	displayXPDef, ok := ProgressionByHash(ProgressionDisplayXP)
	if !ok {
		t.Fatal("display XP progression missing")
	}
	levelDef, ok := ProgressionByHash(ProgressionCharacterLevel)
	if !ok {
		t.Fatal("character level progression missing")
	}
	vanguardDef, ok := ProgressionByHash(ProgressionVanguardReputation)
	if !ok {
		t.Fatal("vanguard reputation progression missing")
	}

	xp := CharacterXPProgressions()
	if xp[0].Slot != displayXPDef.Slot || xp[1].Slot != levelDef.Slot {
		t.Fatalf("XP progression slots = (%d, %d), want catalog slots (%d, %d)", xp[0].Slot, xp[1].Slot, displayXPDef.Slot, levelDef.Slot)
	}

	bounty, ok := BountyByRawKind(BountyKindInvincible)
	if !ok || len(bounty.Rewards) != 2 {
		t.Fatalf("unexpected bounty rewards: %+v (ok=%v)", bounty, ok)
	}
	if bounty.Rewards[0].ProgressionSlot != displayXPDef.Slot {
		t.Fatalf("bounty XP slot = %d, want catalog slot %d", bounty.Rewards[0].ProgressionSlot, displayXPDef.Slot)
	}
	if bounty.Rewards[1].ProgressionSlot != vanguardDef.Slot {
		t.Fatalf("bounty Vanguard slot = %d, want catalog slot %d", bounty.Rewards[1].ProgressionSlot, vanguardDef.Slot)
	}
}
