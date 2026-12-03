package bap

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestROICampaignWallsPublishesAuthoredNavigation(t *testing.T) {
	var source struct {
		Navigation []struct {
			Key, Name string
			Bubble    int32
			Point     [3]float32
		}
	}
	raw, err := os.ReadFile("../../../progress_logs/ps4-port/roi-walls-route-preflight.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &source); err != nil {
		t.Fatal(err)
	}
	expected := map[string]string{
		"pursue-sepiks":       "phase_highway_gameplay.obj_goto_breach._nav_point",
		"cross-breach":        "phase_highway_gameplay.obj_goto_breach._nav_point",
		"follow-signs":        "phase_goto_graveyard.obj_goto_graveyard._nav_point",
		"investigate-pattern": "phase_scan_graveyard.nav_body",
		"find-sensor-grid":    "phase_goto_rocketyard.obj_goto_rocketyard._nav_point",
		"activate-sensors":    "phase_siva_reveal.nav_grid",
	}
	chapter := roiWallsChapter()
	for i, stage := range chapter.Stages {
		commands, err := chapter.effects(game.Command{Type: "objective.activate", Objective: stage.ID},
			map[string]any{"stageIndex": float64(i), "scene": roiCampaignSceneID(stage.Map * 8)})
		if err != nil {
			t.Fatal(stage.ID, err)
		}
		active := 0
		for _, command := range commands {
			objective, ok := command.State.(PlayerObjectiveState)
			if !ok {
				continue
			}
			if command.Name == stage.Objective && objective.Phase == 3 {
				active++
			}
			name := expected[stage.ID]
			if name == "" || command.Name != stage.Objective {
				if objective.Waypoints == nil || *objective.Waypoints != emptyObjectiveWaypoints() {
					t.Fatalf("%s retained an unassigned marker on %s", stage.ID, command.Name)
				}
				continue
			}
			if objective.Waypoints == nil {
				t.Fatalf("%s has no published waypoint", stage.ID)
			}
			got := objective.Waypoints[0]
			key := fmt.Sprintf("%08x:%d:%d", got.Target.Registry, got.Target.Family, got.Target.Index)
			matches := 0
			for _, point := range source.Navigation {
				if point.Name == name && key == point.Key && got.MapBubble == point.Bubble && got.Position == point.Point {
					matches++
				}
			}
			if matches != 1 || got.Kind != 8 || got.Source != nullSensorReference() {
				t.Fatalf("%s: waypoint %+v does not match authored point %s", stage.ID, got, name)
			}
		}
		if active != 1 {
			t.Fatalf("%s published %d active objectives", stage.ID, active)
		}
	}
}
