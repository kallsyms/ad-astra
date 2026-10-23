package bap

import (
	"context"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// missionAdapter joins an activity's authored behavior to the shared durable
// runtime and publication lifecycle. It does not replace sensor ownership,
// command capabilities or checkpoint policy with activity-name dispatch.
type missionAdapter struct {
	// inventorySpec retains the exact computed declarations for read-only offline
	// audits. Gameplay continues to use the adapter's existing resolved closures.
	inventorySpec       *authoredStrikeSpec
	Definition          func() game.Definition
	Startup             *destinationStartupDefinition
	StartupPresentation *missionStartupPresentationPolicy
	// PassengerSquads opts exact source-qualified F1s into native carrier
	// identity. Ordinary squad generation admission remains unchanged.
	PassengerSquads   []missionPassengerSquadBinding
	Cinematics        []missionCinematicDefinition
	CombatInput       bool
	Input             func(context.Context, *activityInstance, *Session, SelectedAccountRequest) error
	ReconcileScene    func(context.Context, *activityInstance, *Session) error
	WorldSceneRole    func(*selectedAccountCore, int32) int
	Project           func(context.Context, *activityInstance, game.Command, map[string]any) error
	Schedule          func(context.Context, *activityInstance)
	Resume            func(context.Context, *activityInstance, string) error
	PrepareResults    bool
	CompletionRewards func(instanceID, characterID, className string, level int) ([]uint16, error)
	SceneGlobals      func(packageSceneDefinition) (packageSceneDefinition, error)
	InitializeScene   func(*selectedAccountCore, packageSceneDefinition) error
}

func (a *activityInstance) activityDefinition() (activityDefinition, bool) {
	if a.policy != nil {
		return *a.policy, true
	}
	// Pre-admission construction uses the explicit default for this kind.
	// Launches bind their exact Director selection before opening the runtime.
	return activityDefinitionByKind(a.kind)
}

func (a *activityInstance) missionAdapter() *missionAdapter {
	definition, _ := a.activityDefinition()
	return definition.Mission
}

func (core *selectedAccountCore) missionAdapter() *missionAdapter {
	if definition, ok := activityDefinitions[core.Selection]; ok && definition.Catalog == core.Catalog {
		return definition.Mission
	}
	// Scene builders also operate before selection is attached. Use the
	// catalog's ordinary policy, never an arbitrary quest variant's adapter.
	if definition, ok := activityDefinitionByKind(core.Catalog); ok && definition.Catalog == core.Catalog {
		return definition.Mission
	}
	var adapter *missionAdapter
	for _, definition := range activityDefinitions {
		if definition.Catalog == core.Catalog && definition.Mission != nil {
			if adapter != nil {
				return nil
			}
			adapter = definition.Mission
		}
	}
	return adapter
}

func (d activityDefinition) gameDefinition() (game.Definition, bool) {
	if adapter := d.Mission; adapter != nil && adapter.Definition != nil {
		return adapter.Definition(), true
	}
	return game.BuiltinDefinition(d.Kind)
}

// The runtime holds its mutex while delivering the outbox. Capture state before
// Drain, then supply it to every projection, including completion/results.
// Adapters must never call Snapshot from their projection callback.
func (a *activityInstance) missionProjector(state map[string]any) func(context.Context, game.Command) error {
	if adapter := a.missionAdapter(); adapter != nil && adapter.StartupPresentation != nil {
		return func(ctx context.Context, command game.Command) error {
			if command.Type == "encounter.activate" && command.Objective == "presentation/startup-landing" {
				return a.projectStartupPresentation(ctx, command, state, adapter.StartupPresentation)
			}
			if command.Type == "cinematic.activate" {
				return a.projectMissionCinematic(ctx, command)
			}
			if adapter.Project != nil {
				return adapter.Project(ctx, a, command, state)
			}
			return a.projectStoryCommand(ctx, command)
		}
	}
	if adapter := a.missionAdapter(); adapter != nil && adapter.Project != nil {
		return func(ctx context.Context, command game.Command) error {
			if command.Type == "cinematic.activate" {
				return a.projectMissionCinematic(ctx, command)
			}
			return adapter.Project(ctx, a, command, state)
		}
	}
	return a.projectStoryCommand
}

func devilsLairMissionAdapter() *missionAdapter {
	return &missionAdapter{
		Definition: game.DevilsLairDefinition, CombatInput: true,
		Input: func(ctx context.Context, a *activityInstance, s *Session, req SelectedAccountRequest) error {
			return a.devilsObjectiveInput(ctx, s, req)
		},
		Project: func(ctx context.Context, a *activityInstance, command game.Command, state map[string]any) error {
			return a.projectDevilsLairState(ctx, command, state)
		},
		Resume: func(ctx context.Context, a *activityInstance, transportID string) error {
			if a == nil || a.game == nil {
				return nil
			}
			return a.game.Dispatch(ctx, game.Event{ID: "devils-lair/observation/" + transportID,
				Type: "strike.observation.restarted"})
		},
		PrepareResults: true, CompletionRewards: investment.DevilsLairRewards,
		SceneGlobals: devilsLairSceneWithGlobals, InitializeScene: (*selectedAccountCore).initializeDevilsLairScene,
	}
}

func crotasEndMissionAdapter(hard bool) *missionAdapter {
	return &missionAdapter{
		Definition:  func() game.Definition { return game.CrotasEndDefinition(hard) },
		CombatInput: true,
		Input: func(ctx context.Context, a *activityInstance, s *Session, req SelectedAccountRequest) error {
			return a.crotasEndInput(ctx, s, req)
		},
		Project: func(ctx context.Context, a *activityInstance, command game.Command, _ map[string]any) error {
			return a.projectCrotasEnd(ctx, command)
		},
		Schedule: func(ctx context.Context, a *activityInstance) { a.scheduleCrotasEndDeadline(ctx) },
		Resume: func(ctx context.Context, a *activityInstance, transportID string) error {
			return a.restartCrotasEndObservations(ctx, transportID)
		},
		PrepareResults: true,
		InitializeScene: func(core *selectedAccountCore, scene packageSceneDefinition) error {
			var annotations []namedSensorInitialState
			var filters []storySensorCommand
			switch scene.MapBubble {
			case 2:
				annotations = crotasEndEntranceAnnotations()
			case 0:
				annotations, filters = crotasEndAbyssAnnotations(), crotasEndAbyssFilters()
			case 4:
				annotations, filters = crotasEndBridgeAnnotations(), crotasEndSwordFilter()
			}
			return core.initializeMissionScene(scene, annotations, filters)
		},
	}
}
