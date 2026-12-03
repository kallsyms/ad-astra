package bap

import (
	"slices"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestROITombEscapePublishesInstalledWaypointTimerAndBlastVolume(t *testing.T) {
	chapter := roiTombChapter()
	escapeIndex := slices.IndexFunc(chapter.Stages, func(stage roiCampaignStage) bool { return stage.ID == "escape-explosion" })
	if escapeIndex < 0 || chapter.spec().Schedule == nil {
		t.Fatal("missing timed Iron Tomb escape")
	}
	stage := &chapter.Stages[escapeIndex]
	state := map[string]any{"stageIndex": float64(escapeIndex), "scene": "slice-152", "escapeDeadline": float64(160_000)}
	commands, err := chapter.effects(game.Command{Type: "objective.activate", Objective: stage.ID}, state)
	if err != nil {
		t.Fatal(err)
	}
	active := slices.IndexFunc(commands, func(command storySensorCommand) bool { return command.Name == stage.Objective })
	if active < 0 {
		t.Fatal("missing installed F32 escape objective")
	}
	command := commands[active]
	objective := command.State.(PlayerObjectiveState)
	if command.ObjectiveTimerDeadlineUnixMilli != 160_000 || objective.ShowTimer == nil || !*objective.ShowTimer ||
		objective.Timer == nil || !objective.Timer.Running || objective.Timer.MaxElapsedTicks != int32(roiTombEscapeDuration/sensorClockTick) {
		t.Fatal("escape objective omitted its running countdown", objective)
	}
	marker := objective.Waypoints[0]
	if marker.Target != (SensorReference{roiTombMission, 44, 79}) || marker.MapBubble != 19 ||
		marker.Position != [3]float32{199.53355, 879.901, -296.63678} {
		t.Fatal("escape objective point does not match the installed route exit", marker)
	}

	for _, sample := range []struct {
		label   string
		stage   *roiCampaignStage
		expired bool
		mode    int8
	}{
		{"active", stage, false, 0},
		{"expired", stage, true, 1},
		{"retry", &chapter.Stages[escapeIndex-1], false, 0},
	} {
		t.Run(sample.label, func(t *testing.T) {
			commands, err := chapter.Mechanics(sample.stage, map[string]any{"escapeExpired": sample.expired}, 152)
			if err != nil {
				t.Fatal(err)
			}
			index := slices.IndexFunc(commands, func(command storySensorCommand) bool {
				return command.Name == "replicator_explosion_killvolume_toggle"
			})
			if index < 0 || commands[index].Registry != roiTombSiteSix || commands[index].Family != 30 ||
				commands[index].State != (TriggerGroupState{Source: SensorReference{roiTombSiteSix, 58, 280}, Unknown08: sample.mode}) {
				t.Fatal("incorrect installed blast volume publication")
			}
		})
	}

	definition := chapter.definition()
	encoded, err := definition.Checkpoints.Generate("slice-152")
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := parseSensorInitializationRecords(encoded)
	if err != nil {
		t.Fatal(err)
	}
	clear, err := roiTombEscapeKillVolume(false).State.(TriggerGroupState).record(true)
	if err != nil {
		t.Fatal(err)
	}
	for _, record := range parsed.Records {
		if record.Key == (StorySensorKey{roiTombSiteSix, 30, 147}) {
			if record.Bits != clear.Bits || !slices.Equal(record.Data, clear.Data) {
				t.Fatal("Site 6 reset retained an active blast volume")
			}
			return
		}
	}
	t.Fatal("Site 6 reset omitted explicit blast volume retirement")
}

func TestROITombEscapeClosesOuterVaultOnlyAfterSafeSide(t *testing.T) {
	chapter := roiTombChapter()
	finish := game.Command{Type: "encounter.activate", Objective: "finished"}
	state := map[string]any{"phase": "replicator-destroyed", "scene": "slice-152", "earnedStages": map[string]any{}}
	if commands, err := chapter.effects(finish, state); err != nil || len(commands) != 0 {
		t.Fatal("unearned escape changed the exit", commands, err)
	}
	state["earnedStages"] = map[string]any{"escape-explosion": true}
	commands, err := chapter.effects(finish, state)
	if err != nil || len(commands) != 2 {
		t.Fatal("earned escape did not clear its clock and close the outer vault", commands, err)
	}
	objective, valid := commands[0].State.(PlayerObjectiveState)
	if !valid || commands[0].Name != roiTombEscapeObjective || objective.ShowTimer == nil || *objective.ShowTimer ||
		objective.Timer == nil || objective.Timer.Running {
		t.Fatal("ending retained the running escape timer", commands[0])
	}
	door := commands[1]
	if door.Registry != roiTombSiteSix || door.Name != "seraph_giant_door1_object" || door.Family != 4 ||
		!slices.Equal(door.DeviceTargets, []DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: 0}}) {
		t.Fatal("ending closure addressed another door or channel", door)
	}
}
