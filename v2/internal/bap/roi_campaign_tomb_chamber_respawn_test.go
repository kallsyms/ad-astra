package bap

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestROITombIntermediateRespawnMatchesInstalledChamberGroup(t *testing.T) {
	body, err := os.ReadFile("../../../progress_logs/ps4-port/roi-tomb-site6-respawn-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Map   int `json:"map_bubble"`
		Slice int `json:"slice"`
		Spawn struct {
			Map   string `json:"map"`
			Table string `json:"spawn_table"`
		} `json:"spawn_source"`
		Other []struct {
			Groups    []string    `json:"groups"`
			Positions [][]float64 `json:"sample_positions"`
		} `json:"other_authored_groups"`
	}
	if err := json.Unmarshal(body, &source); err != nil {
		t.Fatal(err)
	}
	if source.Map != 19 || source.Slice != 152 || source.Spawn.Map != "817e49a2" || source.Spawn.Table != "817e49c1" {
		t.Fatal("chamber recovery lost its installed map join")
	}
	found := false
	for _, group := range source.Other {
		if !slices.Contains(group.Groups, "3e774ad3") {
			continue
		}
		if len(group.Positions) != 2 || len(group.Positions[0]) != 3 {
			t.Fatal("chamber source points are incomplete")
		}
		p := group.Positions[0]
		if p[0] < 24.58 || p[0] > 24.60 || p[1] < 1054.63 || p[1] > 1054.64 || p[2] < -297.19 || p[2] > -297.17 {
			t.Fatal("chamber recovery borrowed the lower shaft or escape success point", p)
		}
		found = true
	}
	if !found || roiTombChamberRespawn != 0x3e774ad3 {
		t.Fatal("recovery does not use the independent authored chamber group")
	}
}

func TestROITombIntermediateChamberRespawnNeedsItsEarnedPredecessor(t *testing.T) {
	chapter := roiTombChapter()
	for _, sample := range []struct {
		stage, prerequisite string
		phase               int32
		hash                uint32
	}{
		{"access-replicator", "enter-siva-chamber", 5, 0xcd69a187},
		{"start-self-destruct", "access-replicator", 6, 0xd43da7c1},
		{"take-iron-axe", "start-self-destruct", 6, 0xd43da7c1},
		{"defeat-felwinter", "take-iron-axe", 6, 0xd43da7c1},
		{"defeat-remaining-iron-lords", "defeat-felwinter", 6, 0xd43da7c1},
	} {
		t.Run(sample.stage, func(t *testing.T) {
			stageIndex := slices.IndexFunc(chapter.Stages, func(stage roiCampaignStage) bool { return stage.ID == sample.stage })
			if stageIndex < 0 {
				t.Fatal("missing retained chamber stage")
			}
			for _, trial := range []struct {
				name, scene string
				earned      map[string]any
				allow       bool
			}{
				{"earned", "slice-152", map[string]any{sample.prerequisite: true}, true},
				{"missing", "slice-152", map[string]any{}, false},
				{"false", "slice-152", map[string]any{sample.prerequisite: false}, false},
				{"unrelated", "slice-152", map[string]any{"descend-iron-tomb": true}, false},
				{"foreign-map", "slice-64", map[string]any{sample.prerequisite: true}, false},
			} {
				t.Run(trial.name, func(t *testing.T) {
					state := map[string]any{"stageIndex": float64(stageIndex), "phase": sample.stage,
						"scene": trial.scene, "earnedStages": trial.earned}
					commands, err := chapter.effects(game.Command{Type: "objective.activate", Objective: sample.stage}, state)
					if err != nil {
						t.Fatal(err)
					}
					life, ok := commands[0].State.(ActivityLifetimeState)
					if !ok || life.PhaseIndex != sample.phase || life.PhaseHash != sample.hash {
						t.Fatal("chamber recovery borrowed a later phase", life)
					}
					if trial.allow {
						if life.SpawnOverrideSlice != 152 || life.SpawnGroupName != roiTombChamberRespawn {
							t.Fatal("earned chamber stage retained the distant shaft spawn", life)
						}
					} else if life.SpawnOverrideSlice != -1 || life.SpawnGroupName != EmptyDefinitionHash {
						t.Fatal("unearned or foreign-map stage selected a chamber spawn", life)
					}
					if len(trial.earned) > 1 || state["phase"] != sample.stage {
						t.Fatal("respawn selection granted a new outcome")
					}
				})
			}
			definition := chapter.definition()
			checkpoint, err := checkpointDefinitionFor(definition, "slice-152", sample.stage)
			if err != nil {
				t.Fatal(err)
			}
			initial, err := definition.Checkpoints.Generate("slice-152")
			if err != nil {
				t.Fatal(err)
			}
			for _, playing := range []bool{false, true} {
				service := checkpointSession{definition: checkpoint,
					generate: func(string, byte) ([]byte, error) { return initial, nil }}
				generate := service.ownedGenerator
				if playing {
					generate = service.resumeGenerator
				}
				body, err := generate("slice-152", 2)
				if err != nil {
					t.Fatal(err)
				}
				batch, err := parseSensorInitializationRecords(body)
				if err != nil {
					t.Fatal(err)
				}
				matched := false
				for _, record := range batch.Records {
					if record.Key != (StorySensorKey{checkpoint.Admission.Registry, 16, checkpoint.Admission.Lifetime}) {
						continue
					}
					life, err := readActivityLifetimeRecord(record.initialSensorRecord)
					if err != nil || life.MapBubble != 19 || life.PhaseIndex != sample.phase || life.PhaseHash != sample.hash ||
						life.SpawnOverrideSlice != 152 || life.SpawnGroupName != roiTombChamberRespawn {
						t.Fatal("encoded checkpoint lost current phase or authored chamber group", life, err)
					}
					wantPhase := ActivityLifetimeInitial
					if playing {
						wantPhase = ActivityLifetimePlaying
					}
					if life.Phase != wantPhase {
						t.Fatal("respawn changed the native lifecycle state", life)
					}
					matched = true
				}
				if !matched {
					t.Fatal("checkpoint omitted its native lifetime")
				}
			}
		})
	}
}
