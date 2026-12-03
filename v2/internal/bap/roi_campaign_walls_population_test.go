package bap

import (
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestROICampaignBreachArrivalPreservesSquadsUntilGraveyard(t *testing.T) {
	chapter := roiWallsChapter()
	collect := func(stage int, scene string) map[string]SquadSensorState {
		t.Helper()
		commands, err := chapter.effects(game.Command{Type: "encounter.activate", Objective: "current"},
			map[string]any{"stageIndex": float64(stage), "scene": scene, "interactionRevision": float64(1)})
		if err != nil {
			t.Fatal(err)
		}
		groups := map[string]SquadSensorState{}
		for _, command := range commands {
			if command.Registry != 0xe5211e7b || command.Family != 1 {
				continue
			}
			quota, ok := command.State.(SquadSensorState)
			if !ok || quota.DesiredMemberCounts == nil || !command.ResumeAllocation || command.Restart {
				t.Fatalf("unexpected Breach allocation for %s", command.Name)
			}
			groups[command.Name] = quota
		}
		return groups
	}

	arrival := collect(1, "slice-16")
	transit := collect(2, "slice-16")
	if len(arrival) != 14 || !reflect.DeepEqual(arrival, transit) {
		t.Fatalf("Breach arrival changed live squad demand: before %d, after %d", len(arrival), len(transit))
	}
	if groups := collect(3, "slice-56"); len(groups) != 0 {
		t.Fatalf("carried %d Breach squads into the Graveyard", len(groups))
	}
}
