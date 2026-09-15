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
