package bap

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestROICampaignInstalledSceneClosures(t *testing.T) {
	// Counts come from the registered Orbis source exports, before normalization
	// or mission policy. A filtered quest-only roster must fail this preflight.
	for _, contract := range []struct {
		catalog string
		scenes  int
	}{
		{"orbis56578_roi_king_of_the_mountain", 4},
		{"orbis56578_roi_the_walls_come_down", 26},
		{"orbis56578_roi_the_plaguelands", 25},
		{"orbis56578_roi_download_complete", 29},
		{"orbis56578_roi_the_iron_tomb", 25},
	} {
		t.Run(contract.catalog, func(t *testing.T) {
			scenes, err := loadPackageSceneCatalog(contract.catalog)
			if err != nil || len(scenes) != contract.scenes {
				t.Fatalf("installed scene closure: count=%d error=%v", len(scenes), err)
			}
			for _, scene := range scenes {
				if scene.Public == nil || len(scene.Sensors) == 0 {
					t.Fatalf("source state %s lost metadata or full roster", scene.StateHash)
				}
			}
		})
	}
}

func TestROIKingSourceBindingsAndColdConstructors(t *testing.T) {
	chapter := roiKingChapter()
	definition := chapter.definition()
	old, exists := activityDefinitions[chapter.Selection]
	activityDefinitions[chapter.Selection] = definition
	t.Cleanup(func() {
		if exists {
			activityDefinitions[chapter.Selection] = old
		} else {
			delete(activityDefinitions, chapter.Selection)
		}
	})
	spec := chapter.spec()
	resolved, err := spec.resolve()
	if err != nil {
		t.Fatal("installed binding resolution", err)
	}
	if len(resolved) != 4 || len(resolved[8].actorCohorts) != 1 || len(resolved[8].actorCohorts[0].Actors) != 6 {
		t.Fatal("opening lost its complete scenes or six-actor finite cohort")
	}
	for _, index := range []int32{0, 8, 9, 10} {
		scene, err := destinationPackageScene(chapter.Catalog, index)
		if err != nil {
			t.Fatal(err)
		}
		core := &selectedAccountCore{Role: SelectedAccountPrimaryStream, Selection: chapter.Selection, Catalog: chapter.Catalog, Definition: definition.Global}
		if err := spec.initializeScene(core, scene); err != nil {
			t.Fatalf("cold scene %d: %v", index, err)
		}
		for _, authority := range core.MissionAuthority {
			if scanner, ok := authority.(GhostLinkState); ok && scanner.Enabled {
				t.Fatalf("cold scene %d enabled unearned scanner", index)
			}
		}
	}
	core := &selectedAccountCore{Role: SelectedAccountPrimaryStream, Selection: chapter.Selection, Catalog: chapter.Catalog, Definition: definition.Global}
	startup, err := newConfiguredDestinationStartup(core, *definition.Adapter.Startup)
	if err != nil || startup.CinematicKey == nil || *startup.CinematicKey != (StorySensorKey{roiKingMission, 6, 0}) || startup.Playable.Index != 8 {
		t.Fatalf("source-owned cinematic/playable startup: %#v %v", startup, err)
	}
	if _, _, err := resolveMissionCinematic(core, "outro"); err != nil {
		t.Fatal("distinct native ending cinematic", err)
	}
}

func TestROIKingEveryStageProjectionUsesInstalledResources(t *testing.T) {
	chapter := roiKingChapter()
	for index, stage := range chapter.Stages {
		if stage.Cinematic != "" {
			continue
		}
		t.Run(stage.ID, func(t *testing.T) {
			state := map[string]any{"scene": "slice-8", "stageIndex": float64(index), "interactionRevision": float64(7),
				"stageProofs": map[string]any{}, "earnedStages": map[string]any{}}
			if _, err := chapter.effects(game.Command{Type: "objective.activate", Objective: stage.ID}, state); err != nil {
				t.Fatal(err)
			}
			commands, err := chapter.effects(game.Command{Type: "encounter.activate", Objective: "current"}, state)
			if err != nil || len(commands) == 0 {
				t.Fatalf("stage source composition: commands=%d error=%v", len(commands), err)
			}
		})
	}
}

func TestROICampaignChapterAdaptersResolveAndConstructEveryScene(t *testing.T) {
	for _, chapter := range []roiCampaignChapter{roiKingChapter(), roiWallsChapter(), roiDownloadChapter(), roiPlaguelandsChapter(), roiTombChapter()} {
		t.Run(chapter.Kind, func(t *testing.T) {
			definition := chapter.definition()
			old, exists := activityDefinitions[chapter.Selection]
			activityDefinitions[chapter.Selection] = definition
			t.Cleanup(func() {
				if exists {
					activityDefinitions[chapter.Selection] = old
				} else {
					delete(activityDefinitions, chapter.Selection)
				}
			})
			spec := chapter.spec()
			if _, err := spec.resolve(); err != nil {
				t.Fatal("source bindings", err)
			}
			scenes, err := loadPackageSceneCatalog(chapter.Catalog)
			if err != nil {
				t.Fatal(err)
			}
			for _, scene := range scenes {
				core := &selectedAccountCore{Role: SelectedAccountPrimaryStream, Selection: chapter.Selection, Catalog: chapter.Catalog, Definition: definition.Global}
				if err := spec.initializeScene(core, scene); err != nil {
					t.Fatalf("cold source map %d/state %d: %v", scene.MapBubble, scene.StateIndex, err)
				}
			}
			for index, stage := range chapter.Stages {
				if stage.Cinematic != "" {
					continue
				}
				state := map[string]any{"scene": roiCampaignSceneID(stage.Map * 8), "stageIndex": float64(index),
					"interactionRevision": float64(3), "stageProofs": map[string]any{}, "earnedStages": map[string]any{}}
				for _, command := range []game.Command{{Type: "objective.activate", Objective: stage.ID}, {Type: "encounter.activate", Objective: "current"}} {
					if _, err := chapter.effects(command, state); err != nil {
						t.Fatalf("stage %s %s: %v", stage.ID, command.Type, err)
					}
				}
			}
		})
	}
}

func TestROICampaignLaterMapCheckpointRestoresItsMapAndRetainedPhase(t *testing.T) {
	chapter := roiDownloadChapter()
	definition := chapter.definition()
	old, exists := activityDefinitions[chapter.Selection]
	activityDefinitions[chapter.Selection] = definition
	t.Cleanup(func() {
		if exists {
			activityDefinitions[chapter.Selection] = old
		} else {
			delete(activityDefinitions, chapter.Selection)
		}
	})
	if len(definition.Checkpoints.DirectorScenes) != 0 {
		t.Fatal("unqualified Director checkpoint ordinals advertised")
	}
	body, err := definition.Checkpoints.Generate("slice-0")
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := parseSensorInitializationRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, record := range parsed.Records {
		if record.Key != (StorySensorKey{storyCommonRegistry, 16, 3}) {
			continue
		}
		life, err := readActivityLifetimeRecord(record.initialSensorRecord)
		if err != nil || life.MapBubble != 0 || life.PhaseIndex != 2 || life.PhaseHash != 0x69e9e122 {
			t.Fatalf("later-map constructor borrowed first map or last phase: %#v %v", life, err)
		}
		found = true
	}
	if !found {
		t.Fatal("later-map constructor omitted lifetime")
	}
	state := map[string]any{"scene": "slice-0", "stageIndex": float64(8), "interactionRevision": float64(2),
		"stageProofs": map[string]any{}, "earnedStages": map[string]any{}}
	commands, err := chapter.effects(game.Command{Type: "objective.activate", Objective: "repel-cabal-two"}, state)
	if err != nil {
		t.Fatal(err)
	}
	life := commands[0].State.(ActivityLifetimeState)
	if life.MapBubble != 0 || life.PhaseIndex != 4 || life.PhaseHash != 0x29190cc3 {
		t.Fatal("retained current phase was not restored in its admitted map", life)
	}
}

func TestROICampaignPreviousMapRetryKeepsEarnedForwardStage(t *testing.T) {
	chapter := roiWallsChapter()
	definition := chapter.definition()
	policy, present := definition.Checkpoints.Scenes["slice-88"]
	if !present {
		t.Fatal("previous admitted map has no controlled retry")
	}
	found := false
	for _, phase := range policy.Phases {
		found = found || phase == "cross-breach"
	}
	if !found {
		t.Fatal("forward stage invalidated previous-map retry eligibility")
	}
	state := map[string]any{"scene": "slice-88", "stageIndex": float64(1), "interactionRevision": float64(4),
		"stageProofs": map[string]any{}, "earnedStages": map[string]any{"pursue-sepiks": true}}
	commands, err := chapter.effects(game.Command{Type: "encounter.activate", Objective: "current"}, state)
	if err != nil {
		t.Fatal(err)
	}
	opened := false
	for _, command := range commands {
		if command.Name == "d_ketch_door" && len(command.DeviceTargets) == 1 && command.DeviceTargets[0].Target == 1 {
			opened = true
		}
	}
	if !opened {
		t.Fatal("earned crossing did not restore previous map's physical opening")
	}
}

func TestROICampaignTombTransitPopulationUsesActualAdmittedMap(t *testing.T) {
	chapter := roiTombChapter()
	for _, contract := range []struct {
		index, stage int32
	}{{40, 2}, {144, 3}, {64, 3}} {
		state := map[string]any{"scene": roiCampaignSceneID(contract.index), "stageIndex": float64(contract.stage),
			"interactionRevision": float64(4), "stageProofs": map[string]any{}, "earnedStages": map[string]any{"reset-reactor": true}}
		commands, err := chapter.effects(game.Command{Type: "encounter.activate", Objective: "current"}, state)
		if err != nil {
			t.Fatal("source transit projection", contract, err)
		}
		populated := false
		for _, command := range commands {
			if squad, ok := command.State.(SquadSensorState); ok && squad.DesiredMemberCounts != nil && len(*squad.DesiredMemberCounts) != 0 {
				populated = true
			}
		}
		if !populated {
			t.Fatal("retail transit encounter omitted from actual current map", contract)
		}
	}
}
