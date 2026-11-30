package bap

import (
	"context"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Four independent retail startup batches separate the landing controller
// from initial Playing by 25 native ticks. Their original S02 interval is 100 ms.
// These mission opt-ins preserve that presentation interval; gameplay objective
// publication remains independent. The original retail server code is unknown.
func restorationPresentationAdapter() *activityAdapter {
	adapter := legacyEarthCheckpointAdapter("restoration")
	adapter.Input = func(ctx context.Context, a *activityInstance, s *Session, req SelectedAccountRequest) error {
		return a.restorationMissionInput(ctx, s, req)
	}
	adapter.Schedule = func(ctx context.Context, a *activityInstance) {
		a.scheduleRestorationScan(ctx)
	}
	adapter.InitializeScene = earlyEarthPresentationInitializer(0x0de80b0d, "", "seq_m_intro", "seq_d_o1_s01")
	adapter.StartupPresentation = &missionStartupPresentationPolicy{AfterPlayingTicks: 25,
		Commands: []storySensorCommand{primarySequenceCommand(0x0de80b0d, "seq_d_o1_s01", 0)}}
	return adapter
}

func darkWithinPresentationAdapter() *activityAdapter {
	adapter := legacyEarthCheckpointAdapter("dark-within")
	adapter.CombatInput = true
	adapter.Input = func(ctx context.Context, a *activityInstance, s *Session, req SelectedAccountRequest) error {
		return a.darkWithinObjectiveInput(ctx, s, req)
	}
	adapter.InitializeScene = earlyEarthPresentationInitializer(0x8bd80dbe, "seq_m_cue1",
		"seq_d_o1_s015", "seq_d_o1_s018", "seq_d_o1_s02", "seq_d_o2_s015",
		"seq_d_o2_s04", "seq_d_o3_s016", "seq_m_intro", "seq_m_cue1")
	adapter.StartupPresentation = &missionStartupPresentationPolicy{AfterPlayingTicks: 25,
		Commands: []storySensorCommand{primarySequenceCommand(0x8bd80dbe, "seq_d_o1_s015", 0)}}
	return adapter
}

func warmindPresentationAdapter() *activityAdapter {
	adapter := legacyEarthCheckpointAdapter("warmind")
	adapter.CombatInput = true
	adapter.Input = func(ctx context.Context, a *activityInstance, s *Session, req SelectedAccountRequest) error {
		return a.warmindObjectiveInput(ctx, s, req)
	}
	adapter.Project = func(ctx context.Context, a *activityInstance, command game.Command, state map[string]any) error {
		if command.Type == "objective.activate" && command.Objective == "warmind_reach_shore" {
			if err := a.awardWarmindSparrow(ctx); err != nil {
				return err
			}
		}
		if isWarmindAmplifierCommand(command) {
			return a.projectWarmindAmplifier(ctx, command, state)
		}
		return a.projectStoryCommand(ctx, command)
	}
	adapter.Schedule = func(ctx context.Context, a *activityInstance) {
		a.scheduleWarmindScan(ctx)
	}
	adapter.InitializeScene = earlyEarthPresentationInitializer(0x82945a01, "",
		"seq_d_o1_s01", "seq_d_o1_s011", "seq_d_o1_s014", "seq_m_intro")
	adapter.StartupPresentation = &missionStartupPresentationPolicy{AfterPlayingTicks: 25,
		Commands: []storySensorCommand{primarySequenceCommand(0x82945a01, "seq_d_o1_s01", 0)}}
	return adapter
}

// These explicit controllers are stopped in the original startup constructors.
// The legacy gameplay annotations remain owned by their existing initializer;
// initializeMissionScene only adopts absent authority, preserving live age.
func earlyEarthPresentationInitializer(registry uint32, zeroArgumentName string, names ...string) func(*selectedAccountCore, packageSceneDefinition) error {
	return func(core *selectedAccountCore, scene packageSceneDefinition) error {
		if err := core.initializeLegacyStoryScene(scene); err != nil {
			return err
		}
		if scene.StateIndex != 0 {
			return nil
		}
		commands, err := stoppedSequenceInitialCommands(scene, registry, names...)
		if err != nil {
			return err
		}
		for index, command := range commands {
			if command.Name == zeroArgumentName {
				commands[index] = primarySequenceCommand(registry, command.Name, SequenceStoppedMarker, 0)
			}
		}
		return core.initializeMissionScene(scene, nil, commands)
	}
}
