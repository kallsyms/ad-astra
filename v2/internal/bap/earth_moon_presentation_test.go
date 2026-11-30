package bap

import (
	"testing"
)

func TestEarthMoonRestorationOpeningNarration(t *testing.T) {
	t.Parallel()
	policy := restorationPresentationAdapter().StartupPresentation
	if policy == nil || policy.AfterPlayingTicks != 25 {
		t.Fatal("Restoration lacks its captured landing interval")
	}
	found := false
	for _, command := range policy.Commands {
		found = found || command.Registry == 0x0de80b0d && command.Family == 5 && command.Name == "seq_d_o1_s01"
	}
	if !found {
		t.Fatal("Restoration opening omitted its landing speech")
	}
}

func TestEarthMoonDarkWithinMotionWarningRetainsRetailStartup(t *testing.T) {
	t.Parallel()
	for _, effect := range []string{"activity.player-ready/dark-within", "objective.activate/dark_clear_hive"} {
		commands, err := storyEffectCommands(effect)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, command := range commands {
			found = found || command.Family == 5 && command.Name == "seq_d_o2_s04"
		}
		if found != (effect == "activity.player-ready/dark-within") {
			t.Fatal("motion warning contradicts retail45006 startup", effect)
		}
	}
}
