package investment

import "testing"

func TestInitialAbilityPatterns(t *testing.T) {
	for _, trial := range []struct {
		kind  uint16
		melee int8
	}{{0x82c6, 7}, {0x82c9, 16}} {
		state := InitialTalentState(trial.kind)
		got := ActiveAbilityPatterns(state)
		if got[2] != trial.melee || got[4] != 13 {
			t.Fatalf("kind %x patterns %v", trial.kind, got)
		}
		selected := state.Abilities[2]
		state.Nodes[selected[0]] = 0
		if ActiveAbilityPatterns(state)[2] != -1 {
			t.Fatal("inactive talent emitted an ability")
		}
	}
	if got := ActiveAbilityPatterns(TalentState{Grid: -1}); got != [5]int8{-1, -1, -1, -1, -1} {
		t.Fatalf("unknown grid %v", got)
	}
}

func TestActiveNativePassivePerks(t *testing.T) {
	state := InitialTalentState(0x8e0e)
	perks := ActivePassivePerks(state)
	// Native Guardian grant P0 field9: 0x81a1, biased index417.
	if len(perks) != 1 || perks[0] != 417 {
		t.Fatalf("Khvostov intrinsic: %v", perks)
	}
	state.Nodes[0] = 0
	if len(ActivePassivePerks(state)) != 0 {
		t.Fatal("inactive node kept its passive perk")
	}
}

func TestPassivePerksSkipStepsWithoutProperties(t *testing.T) {
	ensureTalentGridsLoaded()
	const hash = uint32(1)
	previous, existed := talentGrids[hash]
	talentGrids[hash] = TalentGrid{Index: 99999, Nodes: []TalentNode{{Variable: 0, Steps: []TalentStep{
		{Step: 0, Property: -1, PropertyCount: 0, PassivePerks: []int16{101}},
		{Step: 0, Property: -2, PropertyCount: -1, PassivePerks: []int16{102}},
		{Step: 0, Property: 1, PropertyCount: 2, PassivePerks: []int16{103}},
	}}}}
	t.Cleanup(func() {
		if existed {
			talentGrids[hash] = previous
		} else {
			delete(talentGrids, hash)
		}
	})
	state := TalentState{Grid: 99999, Nodes: [36]byte{1}, Rolls: [8]byte{3}}
	got := ActivePassivePerks(state)
	if len(got) != 1 || got[0] != 103 {
		t.Fatalf("invalid property counts emitted perks or hid valid roll: %v", got)
	}
}

func TestTalentHelpersGuardOutOfBoundsNodesAndAbilities(t *testing.T) {
	ensureTalentGridsLoaded()
	const hash = uint32(2)
	nodes := make([]TalentNode, 40)
	nodes[0] = TalentNode{Variable: -1, Steps: []TalentStep{
		{InitiallyUnlocked: true, Step: 0, Property: 0, PropertyCount: 1, Abilities: [][2]int{{-1, 0}, {99, 0}, {1, 0}}, PassivePerks: []int16{7}},
	}}
	nodes[38] = TalentNode{Variable: -1, Steps: []TalentStep{
		{InitiallyUnlocked: true, Step: 0, Property: 0, PropertyCount: 1, PassivePerks: []int16{9}},
	}}
	previous, existed := talentGrids[hash]
	talentGrids[hash] = TalentGrid{Hash: hash, Index: 99998, Nodes: nodes}
	t.Cleanup(func() {
		if existed {
			talentGrids[hash] = previous
		} else {
			delete(talentGrids, hash)
		}
	})
	state := TalentState{Grid: 99998, Nodes: [36]byte{1}}
	state.Abilities[0] = [3]int8{38, 0, 0}
	if perks := ActivePassivePerks(state); len(perks) != 1 || perks[0] != 7 {
		t.Fatalf("unexpected passive perks with >36 nodes: %v", perks)
	}
	if patterns := ActiveAbilityPatterns(state); patterns[0] != -1 {
		t.Fatalf("out-of-bounds ability node emitted pattern: %v", patterns)
	}
}
