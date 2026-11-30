package investment

import (
	"encoding/json"
	"testing"
)

func TestProgressionThresholdsCannotBeChangedByCatalogCallers(t *testing.T) {
	level, ok := ProgressionByHash(ProgressionCharacterLevel)
	if !ok || len(level.Steps) < 2 {
		t.Fatal("character level thresholds missing")
	}
	level.Steps[1] = 1
	definitions := ProgressionDefinitions()
	for _, d := range definitions {
		if d.Hash == ProgressionCharacterLevel {
			d.Steps[1] = 2
		}
	}
	fresh, _ := ProgressionByHash(ProgressionCharacterLevel)
	if rank, _, _ := fresh.Rank(899); rank != 1 {
		t.Fatalf("caller changed level eligibility: rank %d at 899 XP", rank)
	}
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

func TestRewardsResolveProgressionSlotsFromCatalog(t *testing.T) {
	ensureProgressionsLoaded()
	original := progressionDefinitions
	progressionDefinitions = ProgressionDefinitions()
	defer func() { progressionDefinitions = original }()
	// Moving the catalog slots must move both mission and bounty reward targets;
	// public reward hashes are a different namespace from progression hashes.
	relocated := map[int]int{3: 23, 23: 3, 5: 25, 25: 5, 17: 37, 37: 17}
	for i := range progressionDefinitions {
		if slot, ok := relocated[progressionDefinitions[i].Slot]; ok {
			progressionDefinitions[i].Slot = slot
		}
	}
	xp := CharacterXPProgressions()
	if xp[0].Slot != 23 || xp[1].Slot != 25 {
		t.Fatalf("mission XP ignored catalog relocation: %+v", xp)
	}
	bounty, ok := BountyByRawKind(BountyKindInvincible)
	if !ok || len(bounty.Rewards) != 2 || bounty.Rewards[0].ProgressionSlot != 23 || bounty.Rewards[1].ProgressionSlot != 37 {
		t.Fatalf("bounty ignored catalog relocation: %+v", bounty)
	}
}
