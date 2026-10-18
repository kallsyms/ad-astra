package bap

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestSummoningPitsIndependentCampingDeadlines(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newEarnedCheckpointTrial(t, summoningPitsDefinition(), summoningPitsSpec())
		trial.send("strike.scene.ready", map[string]any{"id": "gatehouse"})
		trial.send("strike.interaction", map[string]any{"name": "gate-ghost"})
		trial.clear("sq_wave_left01", "sq_wave_left_sustain01", "sq_wave_right01", "sq_wave_right_sustain01",
			"sq_wave_left03", "sq_wave_right03", "sq_wave_rear03", "sq_wave_boss")
		trial.send("strike.scene.ready", map[string]any{"id": "pits"})
		trial.send("strike.monitor", map[string]any{"name": "pm_anti_camp", "count": 1})
		// Earlier effects are already delivered. This case isolates the actual
		// shared scheduler's selection and publication of equal-time cohorts.
		if err := trial.runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
			t.Fatal(err)
		}
		at := time.Now().UnixMilli()
		for _, name := range []string{"sq_anti_camp", "sq_anti_camp_2"} {
			trial.send("strike.squad", map[string]any{"name": name, "generation": 4, "authorityGeneration": 4,
				"quota": []int{1}, "consumedByTemplate": []int{1}, "atUnixMilli": at})
		}
		if err := trial.runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
			t.Fatal(err)
		}
		published := map[string]int{}
		policy := activityDefinition{Kind: "summoning-pits", Mission: &missionAdapter{
			Project: func(_ context.Context, _ *activityInstance, command game.Command, _ map[string]any) error {
				published[command.Objective]++
				return nil
			},
			Schedule: func(ctx context.Context, a *activityInstance) { a.scheduleSummoningPitsDeadline(ctx) },
		}}
		activity := &activityInstance{kind: policy.Kind, policy: &policy, game: trial.runtime}
		activity.sockets[0] = &Session{}
		activity.mu.Lock()
		activity.scheduleSummoningPitsDeadline(t.Context())
		activity.mu.Unlock()
		time.Sleep(29 * time.Second)
		synctest.Wait()
		if len(published) != 0 {
			t.Fatal("camping spawned before its deadline")
		}
		time.Sleep(2 * time.Second)
		synctest.Wait()
		if published["phogoth-anti-camp"] != 1 || published["phogoth-anti-camp-2"] != 1 || len(published) != 2 {
			t.Fatal("equal-time independent camping deadlines did not each publish once", published)
		}
		activity.mu.Lock()
		activity.cancelMissionDeadline()
		activity.mu.Unlock()
	})
}
