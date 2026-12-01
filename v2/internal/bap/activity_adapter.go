package bap

import (
	"context"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// socialDestinationPolicy models non-scripted social destinations (Tower, Reef)
// inside the unified activityAdapter contract rather than special-casing them
// as nil-adapter selections across admission and entry handlers.
type socialDestinationPolicy struct {
	// SharedRoom opts the social destination into the shared-Tower room directory
	// and native Tower bubble lifecycle (as opposed to private social spaces).
	SharedRoom       bool
	PackageScene     func(insertion int32) (packageSceneDefinition, error)
	EntryAuthorities func(*selectedAccountCore) (map[StorySensorKey]missionSensorState, error)
	PrepareAdmission func(context.Context, *Session, *selectedAccountCore) error
}

// activityAdapter joins an activity's authored behavior (story mission, strike,
// raid, or social destination) to the shared durable runtime and publication
// lifecycle. It does not replace sensor ownership, command capabilities or
// checkpoint policy with activity-name dispatch.
type activityAdapter struct {
	// inventorySpec retains the exact computed declarations for read-only offline
	// audits. Gameplay continues to use the adapter's existing resolved closures.
	inventorySpec       *authoredStrikeSpec
	Social              *socialDestinationPolicy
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
	PostDelivery      func(context.Context, *activityInstance) error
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

func (a *activityInstance) activityAdapter() *activityAdapter {
	definition, _ := a.activityDefinition()
	return definition.Adapter
}

func (core *selectedAccountCore) activityAdapter() *activityAdapter {
	if definition, ok := activityDefinitions[core.Selection]; ok && definition.Catalog == core.Catalog {
		return definition.Adapter
	}
	if core.Catalog == "" {
		return nil
	}
	// Scene builders also operate before selection is attached. Use the
	// catalog's ordinary policy, never an arbitrary quest variant's adapter.
	if definition, ok := activityDefinitionByKind(core.Catalog); ok && definition.Catalog == core.Catalog {
		return definition.Adapter
	}
	var adapter *activityAdapter
	for _, definition := range activityDefinitions {
		if definition.Catalog == core.Catalog && definition.Adapter != nil {
			if adapter != nil {
				return nil
			}
			adapter = definition.Adapter
		}
	}
	return adapter
}

func selectionActivityAdapter(selection DirectorSelection) *activityAdapter {
	definition, ok := activityDefinitions[selection]
	if !ok {
		return nil
	}
	return definition.Adapter
}

func (d activityDefinition) isSocialDestination() bool {
	return d.Adapter != nil && d.Adapter.Social != nil
}

func (d activityDefinition) isSharedSocialDestination() bool {
	return d.Adapter != nil && d.Adapter.Social != nil && d.Adapter.Social.SharedRoom
}

func (d activityDefinition) usesSelectedAccountCore() bool {
	return d.Catalog != "" || d.isSocialDestination()
}

func isSharedSocialDestination(selection DirectorSelection) bool {
	definition, ok := activityDefinitions[selection]
	return ok && definition.isSharedSocialDestination()
}

func usesSelectedAccountCore(selection DirectorSelection) bool {
	definition, ok := activityDefinitions[selection]
	return ok && definition.usesSelectedAccountCore()
}

func (d activityDefinition) gameDefinition() (game.Definition, bool) {
	if adapter := d.Adapter; adapter != nil && adapter.Definition != nil {
		return adapter.Definition(), true
	}
	return game.BuiltinDefinition(d.Kind)
}

// The runtime holds its mutex while delivering the outbox. Capture state before
// Drain, then supply it to every projection, including completion/results.
// Adapters must never call Snapshot from their projection callback.
func (a *activityInstance) missionProjector(state map[string]any) func(context.Context, game.Command) error {
	if adapter := a.activityAdapter(); adapter != nil && adapter.StartupPresentation != nil {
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
	if adapter := a.activityAdapter(); adapter != nil && adapter.Project != nil {
		return func(ctx context.Context, command game.Command) error {
			if command.Type == "cinematic.activate" {
				return a.projectMissionCinematic(ctx, command)
			}
			return adapter.Project(ctx, a, command, state)
		}
	}
	return a.projectStoryCommand
}

func towerActivityAdapter() *activityAdapter {
	return &activityAdapter{
		Social: &socialDestinationPolicy{
			SharedRoom:   true,
			PackageScene: towerPackageScene,
			EntryAuthorities: func(core *selectedAccountCore) (map[StorySensorKey]missionSensorState, error) {
				// Solo Tower uses the same membership-slot assignment and common initializer
				// as its admission. Retained authority takes precedence over fresh defaults.
				states := activityAdmissionAuthorities(core.activeAmbientCharacters(), towerAdmissionLayout())
				for key, state := range core.MissionAuthority {
					states[key] = state
				}
				return states, nil
			},
		},
	}
}

func reefActivityAdapter() *activityAdapter {
	return &activityAdapter{
		Social: &socialDestinationPolicy{},
	}
}

func guardianActivityAdapter() *activityAdapter {
	return &activityAdapter{
		Project: func(ctx context.Context, a *activityInstance, command game.Command, _ map[string]any) error {
			if command.Type == "guardian.effect" {
				s := a.sockets[0]
				if s == nil {
					return fmt.Errorf("guardian activity stream unavailable")
				}
				s.mu.Lock()
				token := s.serviceToken
				s.mu.Unlock()
				if command.Objective == "ship-results" {
					if err := a.publishGuardianCompletionCountdown(ctx); err != nil {
						return err
					}
				}
				return a.sendGuardianEffectLocked(ctx, s, SelectedAccountRequest{ServiceToken: token}, command.Objective)
			}
			return a.projectStoryCommand(ctx, command)
		},
		PostDelivery: func(ctx context.Context, a *activityInstance) error {
			return a.resumeGuardianCompletion(ctx)
		},
	}
}

func devilsLairActivityAdapter() *activityAdapter {
	return &activityAdapter{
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

func crotasEndActivityAdapter(hard bool) *activityAdapter {
	return &activityAdapter{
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
