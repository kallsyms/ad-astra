package bap

import (
	"encoding/json"
	"os"
	"testing"
)

func TestROIKingDefendRetainsAmbushButRequiresOnlyLandingPadGuards(t *testing.T) {
	body, err := os.ReadFile("../../../progress_logs/ps4-port/roi-king-mountaintop-spatial.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Squads []struct {
			Name    string `json:"name"`
			Regions []struct {
				Position []float64 `json:"position"`
			} `json:"regions"`
		} `json:"squads"`
	}
	if err := json.Unmarshal(body, &source); err != nil {
		t.Fatal(err)
	}
	landingPad := map[string]bool{}
	for _, squad := range source.Squads {
		if len(squad.Regions) == 1 {
			position := squad.Regions[0].Position
			if len(position) == 3 && position[0] > 0 && position[0] < 60 && position[1] > 0 && position[1] < 100 {
				landingPad[squad.Name] = true
			}
		}
	}
	if len(landingPad) != 4 || len(source.Squads) != 14 {
		t.Fatal("incomplete independent mountaintop placement source", landingPad)
	}
	chapter := roiKingChapter()
	stage := chapter.Stages[5]
	if stage.ID != "defend-mountaintop" || len(stage.Population) != 14 || len(chapter.Cohorts) != 1 || len(chapter.Cohorts[0].Actors) != 6 {
		t.Fatal("optional ambush or later source populations were removed")
	}
	required := 0
	for _, witness := range stage.Witnesses {
		if witness.Type == "cohort" && !witness.Optional {
			t.Fatal("bypassable stealth ambush became a mandatory kill quota")
		}
		if witness.Family != 1 {
			continue
		}
		if witness.Optional == landingPad[witness.Name] {
			t.Fatal("Defend borrowed later Temple guards or omitted a landing-pad squad", witness.Name)
		}
		if !witness.Optional {
			required++
		}
	}
	if required != 4 {
		t.Fatal("Defend lost its actual combat requirement", required)
	}
	// Explicit offline reducer prefix; no native interaction or combat pass
	// is claimed. This checks the actual script gate, beyond witness flags.
	trial := newEarnedCheckpointTrial(t, chapter.definition(), chapter.spec())
	trial.send("strike.scene.ready", map[string]any{"id": "slice-8"})
	trial.send("strike.trigger", map[string]any{"name": "gondola-approach"})
	for _, name := range []string{"gondola-power", "gondola-start"} {
		revision := trial.runtime.Snapshot().State["interactionRevision"]
		trial.send("strike.ghost-link", map[string]any{"name": name, "authorityRevision": revision,
			"restartRevision": revision, "normalizedProgress": float64(1), "scanning": false})
	}
	trial.send("strike.trigger", map[string]any{"name": "escape-gondola"})
	trial.send("strike.trigger", map[string]any{"name": "ascend-mountain"})
	if trial.runtime.Snapshot().State["phase"] != "defend-mountaintop" {
		t.Fatal("offline prefix did not reach the Defend gate")
	}
	trial.clear("sq_mountain_mid_1", "sq_mountain_mid_2", "sq_mountain_mid_3", "sq_mountain_mid_4")
	trial.clear("sq_reinforce_intro", "sq_reinforce_intro_2", "sq_mountain_top_1")
	if trial.runtime.Snapshot().State["phase"] != "defend-mountaintop" {
		t.Fatal("optional or incomplete landing-pad quotas opened the route")
	}
	trial.clear("sq_mountain_top_2")
	if trial.runtime.Snapshot().State["phase"] != "reach-temple" {
		t.Fatal("exhausted landing-pad guards were blocked by optional stealth or later Temple squads")
	}
}
