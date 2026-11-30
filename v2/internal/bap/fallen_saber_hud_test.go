package bap

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func saberWarsatHUD(t *testing.T, id string, state map[string]any) storySensorCommand {
	t.Helper()
	state = maps.Clone(state)
	if state == nil {
		state = map[string]any{}
	}
	if _, present := state["warsatRevision"]; !present {
		state["warsatRevision"] = float64(1)
	}
	commands, err := fallenSaberObjective(id, state)
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range commands {
		if command.Family == 32 && command.Name == "pf_private_countdown_hive_shore.pf_preset.po_event_countdown" {
			return command
		}
	}
	t.Fatal("Warsat objective absent")
	return storySensorCommand{}
}

func TestFallenSaberHUDUsesInstalledPrivateWarsatText(t *testing.T) {
	t.Parallel()
	var fixture struct {
		Config struct {
			Category   int    `json:"category"`
			TextRowHex string `json:"text_row_hex"`
		} `json:"config"`
		Localized map[string]string `json:"localized"`
	}
	raw, err := os.ReadFile("testdata/fallen-saber-warsat-hud-source.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	row, err := hex.DecodeString(fixture.Config.TextRowHex)
	if err != nil || len(row) != 20 || fixture.Config.Category != 3 || row[18] != 6 {
		t.Fatal("invalid installed private Warsat objective row", fixture.Config)
	}
	text := func(offset int) string {
		return fixture.Localized[fmt.Sprintf("%08x", binary.BigEndian.Uint32(row[offset:offset+4]))]
	}
	if text(4) != "Defend the Warsat" || text(8) != "Stay near the Warsat to prepare it for transmat." || text(12) != "" {
		t.Fatal("selected row contains an unrelated heading or timer label")
	}
	for _, objectiveID := range []string{"warsat_deploy", "warsat", "shore_scan"} {
		state := map[string]any{"warsatRevision": float64(1), "shoreScanRevision": float64(1)}
		commands, err := fallenSaberObjective(objectiveID, state)
		if err != nil {
			t.Fatal(err)
		}
		foundPrivate, retiredScenario := false, false
		for _, command := range commands {
			if command.Family != 32 {
				continue
			}
			key, err := command.sensorKey("fallen-saber")
			if err != nil {
				t.Fatal(err)
			}
			objective := command.State.(PlayerObjectiveState)
			if key == (StorySensorKey{saberWarsat, 32, 87}) {
				wantPhase := int8(3)
				if objectiveID == "shore_scan" {
					wantPhase = 0
				}
				foundPrivate = objective.Phase == wantPhase && objective.Unknown0C != nil && *objective.Unknown0C == 0
			}
			if key == (StorySensorKey{saberScenario, 32, 6}) {
				retiredScenario = objective.Phase == 0 && objective.ShowTimer != nil && !*objective.ShowTimer
			}
		}
		if !foundPrivate || !retiredScenario {
			t.Fatal("Warsat presentation did not select and retire its authored controllers", objectiveID)
		}
	}
}

func TestFallenSaberHUDCompletionRetiresBothWarsatControllers(t *testing.T) {
	t.Parallel()
	commands, err := fallenSaberEffects(game.Command{Type: "objective.complete", Objective: "warsat"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[StorySensorKey]bool{
		{saberWarsat, 32, 87}:  false,
		{saberScenario, 32, 6}: false,
	}
	for _, command := range commands {
		key, err := command.sensorKey("fallen-saber")
		if err != nil {
			t.Fatal(err)
		}
		objective, ok := command.State.(PlayerObjectiveState)
		if _, expected := want[key]; !expected || !ok || objective.Phase != 0 ||
			objective.ShowTimer == nil || *objective.ShowTimer || objective.Timer == nil || objective.Timer.Running {
			t.Fatal("completion left an active Warsat caption or timer", key, command.State)
		}
		want[key] = true
	}
	for key, retired := range want {
		if !retired {
			t.Fatal("completion did not explicitly retire the Warsat controller", key)
		}
	}
}

func TestFallenSaberHUDTimerTracksOnlyEarnedOccupiedDownload(t *testing.T) {
	t.Parallel()
	for _, trial := range []struct {
		name, objective string
		state           map[string]any
		show, running   bool
		remaining       int32
		deadline        int64
	}{
		{"before Ghost", "warsat_deploy", map[string]any{"warsatRevision": float64(1)}, false, false, 0, 0},
		{"unoccupied after Ghost", "warsat", nil, true, false, 2050, 0},
		{"occupied", "warsat", map[string]any{"downloadMilliseconds": float64(20_000), "warsatOccupied": true, "downloadSample": float64(1_000_000)}, true, true, 1850, 1_185_000},
		{"paused", "warsat", map[string]any{"downloadMilliseconds": float64(20_000), "warsatOccupied": false}, true, false, 1850, 0},
		{"interrupted", "warsat", map[string]any{"downloadMilliseconds": float64(20_000), "warsatOccupied": true, "interrupted": true}, true, false, 1850, 0},
		{"retired", "shore_scan", map[string]any{"shoreScanRevision": float64(1)}, false, false, 0, 0},
	} {
		t.Run(trial.name, func(t *testing.T) {
			command := saberWarsatHUD(t, trial.objective, trial.state)
			objective := command.State.(PlayerObjectiveState)
			if objective.ShowTimer == nil || *objective.ShowTimer != trial.show || objective.Timer == nil ||
				objective.Timer.Running != trial.running || objective.Timer.RemainingTicks != trial.remaining ||
				command.ObjectiveTimerDeadlineUnixMilli != trial.deadline {
				t.Fatal("download lifecycle and HUD timer disagree", objective, command.ObjectiveTimerDeadlineUnixMilli)
			}
			if !reflect.DeepEqual(objective.ProgressSource, resourcePointer(nullSensorReference())) {
				t.Fatal("countdown changed the independent native capture producer")
			}
		})
	}
}

func TestFallenSaberHUDTimerUsesFinalPublicationClockAndOriginalDownloadSample(t *testing.T) {
	t.Parallel()
	command := saberWarsatHUD(t, "warsat", map[string]any{"downloadMilliseconds": float64(20_000),
		"warsatOccupied": true, "downloadSample": float64(1_000_000)})
	key, err := command.sensorKey("fallen-saber")
	if err != nil {
		t.Fatal(err)
	}
	objective := command.State.(PlayerObjectiveState)
	record, err := objective.record(false)
	if err != nil {
		t.Fatal(err)
	}
	records := []orderedInitialSensorRecord{{Key: key, initialSensorRecord: record}}
	stage := missionPublicationStage{objectiveTimers: []missionObjectiveTimerPublication{{
		index: 0, state: objective, deadlineUnixMilli: command.ObjectiveTimerDeadlineUnixMilli,
	}}}
	bound, err := stage.bindObjectiveTimerPublications(records, 4321, time.UnixMilli(1_005_000))
	if err != nil {
		t.Fatal(err)
	}
	actual := bound[key].(PlayerObjectiveState)
	if actual.Timer.SampleTick != 4321 || actual.Timer.RemainingTicks != 1800 || actual.Timer.ElapsedTicks != 250 ||
		command.ObjectiveTimerDeadlineUnixMilli != 1_185_000 {
		t.Fatal("late publication restarted or slowed the occupied defense clock", actual.Timer)
	}
}

func TestFallenSaberHUDTimerRefusesInvalidDurationsAndSamples(t *testing.T) {
	t.Parallel()
	for _, state := range []map[string]any{
		{"downloadMilliseconds": math.NaN()},
		{"downloadMilliseconds": float64(-1)},
		{"downloadMilliseconds": float64(205001)},
		{"warsatOccupied": true},
		{"warsatOccupied": true, "downloadSample": float64(1.25)},
		{"warsatOccupied": true, "downloadSample": math.Inf(1)},
		{"warsatOccupied": true, "downloadSample": float64(9007199254740991)},
	} {
		if _, err := fallenSaberObjective("warsat", state); err == nil {
			t.Fatal("invalid durable download state supplied a HUD timer", state)
		}
	}
}
