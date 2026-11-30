package investment

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestPackageBountyRewardsMatchNativeClaims(t *testing.T) {
	definitions := loadBountyRewardCatalog()
	if len(definitions) != 261 {
		t.Fatalf("catalog contains %d bounties", len(definitions))
	}
	for kind, want := range map[uint16][]BountyReward{
		0x96fe: {{3006793116, 2500, 3}, {3110575382, 50, 17}},
		0x96f3: {{3006793116, 3000, 3}, {3110575382, 65, 17}},
	} {
		got, ok := BountyByRawKind(kind)
		if !ok || !reflect.DeepEqual(got.Rewards, want) {
			t.Fatalf("%04x: %+v, supported=%v", kind, got, ok)
		}
	}
}

func TestClaimRewardAmountsComeFromDeclaration(t *testing.T) {
	d, _ := BountyRewardsByRawKind(0x96fe)
	d.Rewards[0].Amount = 1234
	got, ok := supportedBountyDefinition(d)
	if !ok || got.Rewards[0].Amount != 1234 {
		t.Fatalf("amount was not taken from definition: %+v", got)
	}
	original, _ := BountyRewardsByRawKind(0x96fe)
	if original.Rewards[0].Amount != 2500 {
		t.Fatal("returned declaration aliases catalog")
	}
}

func TestRewardMetadataDoesNotAuthorizeUnknownClaims(t *testing.T) {
	for kind := range loadBountyRewardCatalog() {
		if kind == 0x96fe || kind == 0x96f3 {
			continue
		}
		if _, ok := BountyByRawKind(kind); ok {
			t.Fatalf("unmapped history for %04x was accepted", kind)
		}
	}
}

func TestUnknownAndZeroRewardsRejectWholeClaim(t *testing.T) {
	for _, mutate := range []func(*BountyRewardDeclaration){
		func(d *BountyRewardDeclaration) { d.Rewards[1].Hash = 123 },
		func(d *BountyRewardDeclaration) { d.Rewards[1].Amount = 0 },
		func(d *BountyRewardDeclaration) { d.Rewards[1].Amount = -1 },
		func(d *BountyRewardDeclaration) { d.PublicHash++ },
		func(d *BountyRewardDeclaration) { d.Rewards = nil },
	} {
		d, _ := BountyRewardsByRawKind(0x96fe)
		mutate(&d)
		got, ok := supportedBountyDefinition(d)
		if ok || len(got.Rewards) != 0 {
			t.Fatalf("unsupported declaration produced partial award: %+v", got)
		}
	}
}

func TestMalformedBountyCatalogRejected(t *testing.T) {
	original, _ := BountyRewardsByRawKind(0x96fe)
	for _, mutate := range []func(*BountyRewardDeclaration){
		func(d *BountyRewardDeclaration) { d.RawKind = 0 },
		func(d *BountyRewardDeclaration) { d.Rewards[0].Amount = -1 },
		func(d *BountyRewardDeclaration) { d.Rewards = append(d.Rewards, d.Rewards[0]) },
	} {
		d := original
		d.Rewards = append([]PackageReward(nil), d.Rewards...)
		mutate(&d)
		data, _ := json.Marshal(map[string]any{"schema": "80801908", "bounties": []BountyRewardDeclaration{d}})
		if _, err := loadBountyRewardDefinitions(data); err == nil {
			t.Fatal("invalid catalog accepted")
		}
	}
	data, _ := json.Marshal(map[string]any{"schema": "80801908", "bounties": []BountyRewardDeclaration{original, original}})
	if _, err := loadBountyRewardDefinitions(data); err == nil {
		t.Fatal("duplicate bounty accepted")
	}
}
