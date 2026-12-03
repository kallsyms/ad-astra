package bap

import (
	"maps"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestROIRaidOrdinaryPlayerLossMarkerRetainsNativeAuthority(t *testing.T) {
	for _, phase := range []string{"foundry", "nest-boss", "horizon"} {
		t.Run(phase, func(t *testing.T) {
			activity, session := roiRaidInputFixture(t, phase)
			before := maps.Clone(session.selectedCore.MissionAuthority)
			command := game.Command{ID: "lost-current-life", Type: "encounter.activate", Objective: "raid-player-lost"}
			for range 2 {
				if err := activity.projectROIRaid(t.Context(), command, activity.game.Snapshot().State); err != nil {
					t.Fatal("ordinary lifecycle reconciliation marker blocked later delivery", err)
				}
			}
			if !activity.storyApplied[command.Type+"/"+command.Objective+"/"+command.ID] ||
				!reflect.DeepEqual(before, session.selectedCore.MissionAuthority) {
				t.Fatal("player loss marker changed native authority or lost its delivery receipt")
			}
		})
	}
}
