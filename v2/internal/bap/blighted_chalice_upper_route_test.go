package bap

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Exercise the production script and adapter for every alias. Native proof of
// this policy is retained separately; these controls do not simulate combat.
func TestBlightedChaliceWaveTwoPublishesArenaRouteWithoutChangingQuota(t *testing.T) {
	t.Parallel()
	for _, node := range []int16{87, 327, 335, 336} {
		t.Run(fmt.Sprint(node), func(t *testing.T) {
			trial, activity, _, project := newChaliceActorProjectionTrial(t, node)
			core := activity.sockets[0].selectedCore
			trial.send("strike.scene.ready", map[string]any{"id": "pits"})
			project()
			trial.clear("opening-taken-left", "opening-taken-right")
			project()
			trial.clear("hive-thrall-1", "hive-floor-1")
			project()
			trial.send("strike.object", map[string]any{
				"name": "husk-lock-1", "generation": 4, "authorityGeneration": 4,
				"authorityInteractionRevision": 1, "authorityInteractionActive": false,
				"interactionRevision": 1, "interactionActive": true,
			})
			commands := project()
			key := StorySensorKey{Key: blightedChalicePits, Variant: 1, Index: 29}
			state, ok := core.MissionAuthority[key].(SquadSensorState)
			if !ok || state.Generation == nil || *state.Generation != 1 ||
				state.AIObjective == nil || *state.AIObjective != (SensorReference{blightedChalicePits, 3, 1}) ||
				state.Unknown68 == nil || *state.Unknown68 != 8 ||
				state.ObjectiveAttachment == nil || *state.ObjectiveAttachment != 6 ||
				state.DesiredMemberCounts == nil || !reflect.DeepEqual(*state.DesiredMemberCounts, []int16{2}) ||
				state.MemberSelection == nil || state.MemberSelection.CandidateSet != 0 {
				t.Fatal("wave2 changed the cohort or omitted its supported movement policy", state)
			}
			for _, command := range commands {
				if command.Type == "encounter.activate" && command.Objective == "chalice-hive-2" {
					if err := trial.activity.Adapter.Project(t.Context(), activity, command, trial.runtime.Snapshot().State); err != nil {
						t.Fatal(err)
					}
				}
			}
			if got := core.MissionAuthority[key].(SquadSensorState); !reflect.DeepEqual(got, state) {
				t.Fatal("repeated publication replaced or changed the admitted cohort", got)
			}
			if trial.runtime.Snapshot().State["locksOpened"] != float64(1) || trial.runtime.Snapshot().State["huskReady"] == true {
				t.Fatal("route publication granted a kill or deposit", trial.runtime.Snapshot().State)
			}
			// Wave3 retains its independently authored member group and quota.
			// Its separate native comparison now supports the same movement route.
			batch, err := blightedChaliceEffects(game.Command{Type: "encounter.activate", Objective: "chalice-hive-3"}, nil)
			if err != nil {
				t.Fatal(err)
			}
			upperCount := 0
			for _, command := range batch {
				if command.Name != "sq_upper_anchor[1]" {
					continue
				}
				upperCount++
				upper := command.State.(SquadSensorState)
				if *upper.Unknown68 != 8 || *upper.ObjectiveAttachment != 6 || !reflect.DeepEqual(*upper.DesiredMemberCounts, []int16{2}) {
					t.Fatal("wave3 omitted its supported route or changed its quota", upper)
				}
			}
			if upperCount != 1 {
				t.Fatalf("wave3 must publish its upper cohort exactly once, got %d", upperCount)
			}
			trial.clear("hive-thrall-2", "hive-floor-2", "hive-upper-2")
			project()
			trial.send("strike.object", map[string]any{
				"name": "husk-lock-2", "generation": 4, "authorityGeneration": 4,
				"authorityInteractionRevision": 1, "authorityInteractionActive": false,
				"interactionRevision": 1, "interactionActive": true,
			})
			commands = project()
			upperKey := StorySensorKey{Key: blightedChalicePits, Variant: 1, Index: 30}
			upper, ok := core.MissionAuthority[upperKey].(SquadSensorState)
			if !ok || upper.Generation == nil || *upper.Generation != 1 ||
				upper.AIObjective == nil || *upper.AIObjective != *state.AIObjective ||
				upper.Unknown68 == nil || *upper.Unknown68 != 8 ||
				upper.ObjectiveAttachment == nil || *upper.ObjectiveAttachment != 6 ||
				upper.DesiredMemberCounts == nil || !reflect.DeepEqual(*upper.DesiredMemberCounts, []int16{2}) ||
				upper.MemberSelection == nil || upper.MemberSelection.CandidateSet != 0 {
				t.Fatal("wave3 publication changed its lifetime, member selection or quota", upper)
			}
			for _, command := range commands {
				if command.Type == "encounter.activate" && command.Objective == "chalice-hive-3" {
					if err := trial.activity.Adapter.Project(t.Context(), activity, command, trial.runtime.Snapshot().State); err != nil {
						t.Fatal(err)
					}
				}
			}
			if got := core.MissionAuthority[upperKey].(SquadSensorState); !reflect.DeepEqual(got, upper) {
				t.Fatal("repeated wave3 publication replaced the admitted cohort", got)
			}
			if trial.runtime.Snapshot().State["locksOpened"] != float64(2) || trial.runtime.Snapshot().State["huskReady"] == true {
				t.Fatal("wave3 route publication granted a kill or the third deposit", trial.runtime.Snapshot().State)
			}
		})
	}
}
