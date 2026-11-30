package bap

import (
	"context"
	"fmt"
	"hash/fnv"
	"strconv"
	"strings"
	"sync"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// An authored strike binds package controllers to events. Its script owns the
// encounter rules; this adapter neither infers kill gates from squad names nor
// turns package candidate arrays into population counts.
type authoredStrikeSpec struct {
	Catalog           string
	Definition        func() game.Definition
	Scenes            []authoredStrikeScene
	Carries           []authoredStrikeCarryBinding
	ActorCohorts      []authoredStrikeActorCohort
	ResultsPhaseIndex int32
	Effects           func(game.Command, map[string]any) ([]storySensorCommand, error)
	Initialize        func(packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error)
	InitializeCore    func(*selectedAccountCore, packageSceneDefinition) error
	SceneGlobals      func(packageSceneDefinition) (packageSceneDefinition, error)
	Schedule          func(context.Context, *activityInstance)
	CompletionRewards func(instanceID, characterID, className string, level int) ([]uint16, error)
}

type authoredStrikeScene struct {
	ID       string
	Index    int32 // Authored map slice * 8 + state index.
	Bindings []authoredStrikeBinding
}

type authoredStrikeBinding struct {
	ID                      string
	Role                    int    // 0/1 is the mission stream; 2 is its current world stream.
	Catalog                 string // Required for a world binding, whose roster is independent.
	ReportRole              int    // Family29/35: explicit reporting service, independent of controller ownership.
	Registry                uint32
	Name                    string
	Family                  int
	InteractionToken        uint32                     // Family4: authored interaction token, not object hash.
	Collectible             *authoredStrikeCollectible // Family4: placed collectible, reported by incident1504.
	PickupToken             uint32                     // Family35: source definition+50, copied to the drop-consume report target.
	ObjectDestructionReport bool                       // Family4: opt into the captured named-object terminal report.
	ObjectSourceIdentity    bool                       // Family4: retain authenticated character/join ownership for source-only recovery.
	CaptureFilter           *StorySensorKey            // Family4: exact authored capture receiver's filter; enables qualified feedback.
	QuestTerminalAfterQuota bool                       // Family1: accept a later named terminal only with durable current-generation quota completion.
	QuestCombatantHash      uint32                     // Family1: unique authored quest combatant, independent of quota completion.
	CombatantHash           uint32                     // Family2: specialized combat identity from its entity.
	RequireDeathWitness     bool                       // Resolved fixed actors require current-generation vitality corroboration.
	TrackActorAvailability  bool                       // Family2: retain passive published-life observations through a pending checkpoint.
}

type authoredStrikeCollectible struct {
	Target   uint32
	Position [3]float32
}

func (binding authoredStrikeBinding) sourceRole() int {
	if binding.Role == 0 {
		return 1
	}
	return binding.Role
}

type resolvedStrikeBinding struct {
	authoredStrikeBinding
	key            StorySensorKey
	MemberNameHash uint32 // Native fixed-actor definition+34, reported at combat actor+10.
	ObjectToken    uint32 // Family4 descriptor token, independently reported at combat actor+10.
}

type resolvedStrikeScene struct {
	authoredStrikeScene
	bindings     map[StorySensorKey]resolvedStrikeBinding
	actorCohorts []resolvedStrikeActorCohort
}

func (spec authoredStrikeSpec) resolve() (map[int32]resolvedStrikeScene, error) {
	out := make(map[int32]resolvedStrikeScene, len(spec.Scenes))
	ids := make(map[string]bool, len(spec.Scenes))
	for _, definition := range spec.Scenes {
		if _, exists := out[definition.Index]; exists || definition.ID == "" || ids[definition.ID] {
			return nil, fmt.Errorf("%s has duplicate or unnamed strike scene", spec.Catalog)
		}
		ids[definition.ID] = true
		scene, err := destinationPackageScene(spec.Catalog, definition.Index)
		if err != nil {
			return nil, err
		}
		if spec.SceneGlobals != nil {
			scene, err = spec.SceneGlobals(scene)
			if err != nil {
				return nil, err
			}
		}
		resolved := resolvedStrikeScene{authoredStrikeScene: definition, bindings: map[StorySensorKey]resolvedStrikeBinding{}}
		names, tokens, pickups := map[string]bool{}, map[uint32]bool{}, map[uint32]bool{}
		for _, binding := range definition.Bindings {
			role := binding.sourceRole()
			if binding.ObjectSourceIdentity && (binding.Family != 4 || role != 1) {
				return nil, fmt.Errorf("object source identity requires a primary family4 binding %s/%s", definition.ID, binding.ID)
			}
			if binding.QuestTerminalAfterQuota && (binding.Family != 1 || binding.QuestCombatantHash == 0 || binding.QuestCombatantHash == EmptyDefinitionHash || role != 1) {
				return nil, fmt.Errorf("post-quota terminal requires a primary named family1 binding %s/%s", definition.ID, binding.ID)
			}
			if binding.Collectible != nil && !validAuthoredStrikeCollectible(binding) {
				return nil, fmt.Errorf("invalid placed collectible binding %s/%s", definition.ID, binding.ID)
			}
			validReportRole := binding.ReportRole == 0
			if role == 1 {
				switch binding.ReportRole {
				case 1:
					validReportRole = binding.Family == 35 && binding.PickupToken != 0
				case 2:
					validReportRole = binding.Family == 29 || binding.Family == 35 && binding.PickupToken != 0
				}
			}
			validPickup := binding.PickupToken == 0 || binding.Family == 35 && role == 1 &&
				(binding.ReportRole == 1 || binding.ReportRole == 2) &&
				binding.PickupToken != EmptyDefinitionHash && !pickups[binding.PickupToken]
			if binding.ID == "" || names[binding.ID] || role < 1 || role > 2 || role == 2 && binding.Catalog == "" ||
				!validReportRole || !validPickup ||
				binding.InteractionToken != 0 && (binding.Family != 4 || tokens[binding.InteractionToken]) || binding.CombatantHash != 0 && binding.Family != 2 || binding.QuestCombatantHash != 0 && binding.Family != 1 || binding.ObjectDestructionReport && binding.Family != 4 {
				return nil, fmt.Errorf("invalid or ambiguous strike binding %s/%s", definition.ID, binding.ID)
			}
			names[binding.ID] = true
			tokens[binding.InteractionToken] = true
			pickups[binding.PickupToken] = true
			bindingScene := scene
			if role == 2 {
				bindingScene, err = destinationPackageScene(binding.Catalog, definition.Index)
				if err != nil {
					return nil, err
				}
			}
			controller, err := bindingScene.sensorNamed(fmt.Sprintf("%08x", binding.Registry), binding.Name, binding.Family)
			if err != nil {
				return nil, err
			}
			if binding.CaptureFilter != nil {
				if binding.Family != 4 || role != 1 || binding.CaptureFilter.Variant != 33 {
					return nil, fmt.Errorf("invalid capture binding %s/%s", definition.ID, binding.ID)
				}
				present := false
				for _, definition := range bindingScene.Sensors {
					key, err := definition.sensorKey()
					if err == nil && key == *binding.CaptureFilter {
						present = true
					}
				}
				if !present {
					return nil, fmt.Errorf("capture binding has no authored filter %s/%s", definition.ID, binding.ID)
				}
			}
			if role == 2 && !sensorResourceScopeAllows(controller, SelectedAccountCurrentWorldStream) {
				return nil, fmt.Errorf("world strike binding addresses another service's sensor %s", binding.Name)
			}
			// The observed public Last Array trigger is authorized by the
			// primary resource group, but its owned incident arrives on the
			// current world socket. Reporting never changes resource ownership.
			if binding.ReportRole == 2 && (scene.Public == nil || !*scene.Public ||
				!sensorResourceScopeAllows(controller, SelectedAccountPrimaryStream)) {
				return nil, fmt.Errorf("world controller report requires a public primary-owned sensor %s", binding.Name)
			}
			// The observed private key callback uses its primary manager. This
			// opt-in neither creates a world reporter nor moves its authority.
			if binding.ReportRole == 1 && (scene.Public == nil || *scene.Public ||
				!sensorResourceScopeAllows(controller, SelectedAccountPrimaryStream)) {
				return nil, fmt.Errorf("primary pickup report requires a private primary-owned sensor %s", binding.Name)
			}
			if binding.PickupToken != 0 && (controller.AuthSchema == nil || *controller.AuthSchema != "80802317") {
				return nil, fmt.Errorf("pickup binding requires the authored loot authority %s", binding.Name)
			}
			key, err := controller.sensorKey()
			if err != nil {
				return nil, err
			}
			if _, exists := resolved.bindings[key]; exists {
				return nil, fmt.Errorf("strike controller has multiple bindings: %+v", key)
			}
			// A combat incident names the authored actor, not its allocation
			// generation. Even a unique actor can be replaced during retry or
			// re-entry, so its current native getter must corroborate death.
			// Family1 quest candidates instead correlate terminal and quota
			// evidence; they have no fixed-actor vitality getter.
			var memberNameHash uint32
			if binding.Family == 2 && binding.CombatantHash != 0 {
				binding.RequireDeathWitness = true
				catalog := spec.Catalog
				if role == 2 {
					catalog = binding.Catalog
				}
				memberNameHash, err = authoredStrikeFixedMember(catalog, bindingScene, binding.Registry, controller.Name)
				if err != nil {
					return nil, err
				}
			}
			if binding.TrackActorAvailability && (binding.Family != 2 || role != 1 ||
				!binding.RequireDeathWitness || memberNameHash == 0 || memberNameHash == EmptyDefinitionHash) {
				return nil, fmt.Errorf("passive actor availability requires a primary fixed actor: %s/%s", definition.ID, binding.ID)
			}
			var objectToken uint32
			if binding.ObjectDestructionReport {
				objectToken, err = authoredObjectToken([]packageSceneDefinition{bindingScene}, fmt.Sprintf("%08x", binding.Registry), controller.Name)
				if err != nil || objectToken == 0 || objectToken == EmptyDefinitionHash {
					return nil, fmt.Errorf("missing named-object destruction identity for %s", binding.ID)
				}
			}
			resolved.bindings[key] = resolvedStrikeBinding{authoredStrikeBinding: binding, key: key, MemberNameHash: memberNameHash, ObjectToken: objectToken}
		}
		out[definition.Index] = resolved
	}
	carryIDs := map[string]bool{}
	for _, carry := range spec.Carries {
		if carry.ID == "" || carryIDs[carry.ID] || !ids[carry.Scene] {
			return nil, fmt.Errorf("invalid or duplicate strike carry %s/%s", carry.Scene, carry.ID)
		}
		carryIDs[carry.ID] = true
		if carry.RecoveryOnly && (carry.HolderFilter != "" || carry.Interaction != "") {
			return nil, fmt.Errorf("recovery-only strike carry %s declares a deposit interaction", carry.ID)
		}
		for _, resolved := range out {
			if resolved.ID != carry.Scene {
				continue
			}
			pickupMatches, interactionFound := 0, false
			for _, binding := range resolved.bindings {
				if binding.sourceRole() != 1 || binding.Registry != carry.Registry || binding.Family != 4 {
					continue
				}
				if binding.ID == carry.ID && binding.Name == carry.Object {
					pickupMatches++
				}
				interactionFound = interactionFound || binding.Name == carry.Interaction
			}
			if pickupMatches != 1 || !carry.RecoveryOnly && !interactionFound {
				return nil, fmt.Errorf("strike carry %s lacks its pickup or acknowledgement binding", carry.ID)
			}
			if carry.RecoveryOnly {
				continue
			}
			scene, err := destinationPackageScene(spec.Catalog, resolved.Index)
			if err != nil {
				return nil, err
			}
			if _, err := scene.sensorNamed(fmt.Sprintf("%08x", carry.Registry), carry.HolderFilter, 33); err != nil {
				return nil, fmt.Errorf("strike carry %s: %w", carry.ID, err)
			}
		}
	}
	if err := resolveAuthoredStrikeActorCohorts(spec, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Normalized fixed-actor names use squad__member, with member names resolved
// from their native FNV1 hashes. Confirm that name against the independent raw
// candidate roster rather than admitting a guessed combat identity. Native
// 00212aa8 -> 00212964 reports this exact definition+34 at combat actor+10.
func authoredStrikeFixedMember(catalog string, scene packageSceneDefinition, registry uint32, actorName string) (uint32, error) {
	separator := strings.LastIndex(actorName, "__")
	if separator <= 0 || separator+2 == len(actorName) {
		return 0, fmt.Errorf("fixed actor lacks its authored member name: %s/%s", catalog, actorName)
	}
	members, err := missionSquadMembers(catalog, scene, registry, actorName[:separator])
	if err != nil {
		return 0, err
	}
	name := fnv.New32()
	_, _ = name.Write([]byte(actorName[separator+2:]))
	wanted := name.Sum32()
	var result uint32
	matches := 0
	for _, member := range members {
		hash, err := strconv.ParseUint(member.NameHash, 16, 32)
		if err != nil {
			return 0, fmt.Errorf("invalid fixed member hash %s/%s: %w", catalog, actorName, err)
		}
		if uint32(hash) == wanted {
			result = uint32(hash)
			matches++
		}
	}
	if matches != 1 {
		return 0, fmt.Errorf("fixed actor lacks an unambiguous authored member: %s/%s", catalog, actorName)
	}
	return result, nil
}

func (spec authoredStrikeSpec) adapter() *activityAdapter {
	bindings := sync.OnceValues(spec.resolve)
	return &activityAdapter{
		inventorySpec: &spec,
		Definition:    spec.Definition, CombatInput: true, PrepareResults: true,
		CompletionRewards: spec.CompletionRewards, SceneGlobals: spec.SceneGlobals, Schedule: spec.Schedule,
		WorldSceneRole: func(core *selectedAccountCore, index int32) int {
			if core == nil || core.Role != SelectedAccountCurrentWorldStream {
				return 0
			}
			// Both resource owners and incident reporters must belong to
			// this selected mission and its declared current-world catalog.
			// Matching a world sensor alone cannot attach a foreign mission.
			definition, selected := activityDefinitions[core.Selection]
			if !selected || definition.Catalog != spec.Catalog || definition.WorldCatalog == "" || definition.WorldCatalog != core.Catalog {
				return 0
			}
			for _, scene := range spec.Scenes {
				if scene.Index != index {
					continue
				}
				for _, binding := range scene.Bindings {
					if binding.sourceRole() == 2 && binding.Catalog == core.Catalog {
						return 2
					}
					if binding.ReportRole != 2 {
						continue
					}
					// A primary-owned trigger can report on the authenticated
					// public manager. Its reporter needs a mission socket even
					// though it never receives that trigger's authority.
					resolved, err := bindings()
					if err != nil {
						return 0
					}
					for _, candidate := range resolved[index].bindings {
						if candidate.ReportRole == 2 {
							return 2
						}
					}
				}
			}
			return 0
		},
		Input: func(ctx context.Context, activity *activityInstance, session *Session, request SelectedAccountRequest) error {
			scenes, err := bindings()
			if err != nil {
				return err
			}
			return activity.authoredStrikeInput(ctx, session, request, scenes)
		},
		ReconcileScene: func(ctx context.Context, activity *activityInstance, session *Session) error {
			scenes, err := bindings()
			if err != nil {
				return err
			}
			return activity.reconcileAuthoredStrikeScene(ctx, session, scenes)
		},
		Project: func(ctx context.Context, activity *activityInstance, command game.Command, snapshot map[string]any) error {
			if handled, err := activity.preflightMissionPresentation(command, snapshot, spec.Scenes); handled || err != nil {
				return err
			}
			var commands []storySensorCommand
			var err error
			if command.Type == "strike.quest.credit" {
				return activity.creditStrikeQuest(ctx, command)
			} else if command.Type == "activity.player-ready" {
				commands, err = activity.authoredStrikePlayingCommands()
			} else if command.Type == "activity.opening-objective" {
				// The following activity.ready event lets the mission script
				// select its first objective through the durable outbox.
			} else if command.Type == "encounter.activate" && command.Objective == "strike.retire-cleared" {
				var scenes map[int32]resolvedStrikeScene
				scenes, err = bindings()
				if err == nil {
					commands, err = activity.authoredStrikeRetireCommands(snapshot, scenes)
				}
			} else if command.Type == "encounter.activate" && command.Objective == "strike.cohort.recover" {
				var scenes map[int32]resolvedStrikeScene
				scenes, err = bindings()
				if err == nil {
					commands, err = activity.authoredStrikeCohortRecoveryCommands(snapshot, scenes)
				}
			} else if command.Type == "encounter.activate" && command.Objective == "strike.carry.changed" {
				// The common carry projection below owns authorization updates.
			} else if command.Type == "encounter.activate" && command.Objective == "strike.carry.recover" {
				var scenes map[int32]resolvedStrikeScene
				scenes, err = bindings()
				if err == nil {
					commands, err = activity.authoredStrikeCarryRecoveryCommands(snapshot, spec.Carries, scenes)
				}
			} else if command.Type == "results.prepare" || command.Type == "results.present" {
				if snapshot["completed"] != true {
					return fmt.Errorf("strike results require completed encounter state")
				}
				commands, err = spec.resultCommands(command.Type == "results.present")
			} else if spec.Effects != nil {
				commands, err = spec.Effects(command, snapshot)
			}
			if err != nil {
				return err
			}
			if len(spec.Carries) != 0 && !(command.Type == "encounter.activate" && strings.HasPrefix(command.Objective, "presentation/")) {
				scenes, err := bindings()
				if err != nil {
					return err
				}
				carryCommands, err := activity.authoredStrikeCarryCommands(snapshot, spec.Carries, scenes, commands)
				if err != nil {
					return err
				}
				commands = append(commands, carryCommands...)
			}
			return activity.projectMissionPresentationCommands(ctx, command, snapshot, commands, spec.Scenes)
		},
		InitializeScene: spec.initializeScene,
		Resume: func(ctx context.Context, activity *activityInstance, transportID string) error {
			return activity.resumeMissionScene(ctx, game.Event{ID: "strike/observation/restart/" + transportID,
				Type: "strike.observation.restarted"})
		},
	}
}

func (activity *activityInstance) authoredStrikePlayingCommands() ([]storySensorCommand, error) {
	session := activity.sockets[0]
	if session == nil {
		return nil, errStoryStreamPending
	}
	session.mu.Lock()
	defer session.mu.Unlock()
	core := session.selectedCore
	if core == nil {
		return nil, errStoryStreamPending
	}
	key := core.lifetimeSensorKey()
	lifetime, exists := core.MissionAuthority[key].(ActivityLifetimeState)
	if !exists {
		return nil, fmt.Errorf("strike startup has no authored lifetime authority")
	}
	lifetime.Phase = ActivityLifetimePlaying
	return []storySensorCommand{{Role: 1, Registry: key.Key, Name: "lifetime", Family: 16, State: lifetime}}, nil
}

func (spec authoredStrikeSpec) resultCommands(present bool) ([]storySensorCommand, error) {
	if len(spec.Scenes) == 0 || spec.ResultsPhaseIndex < 0 {
		return nil, fmt.Errorf("strike has no authored results phase")
	}
	scene, err := destinationPackageScene(spec.Catalog, spec.Scenes[0].Index)
	if err != nil {
		return nil, err
	}
	layout, err := destinationAdmissionLayout(scene)
	if err != nil {
		return nil, err
	}
	lifetime := initialActivityLifetimeState(ActivityLifetimeCountdown)
	if present {
		lifetime.Phase = ActivityLifetimeResults
	}
	lifetime.Unknown01, lifetime.Unknown02, lifetime.PhaseIndex = 0, false, spec.ResultsPhaseIndex
	return []storySensorCommand{{Role: 1, Registry: layout.Registry, Name: "lifetime", Family: 16, State: lifetime}}, nil
}

// Cold admission and checkpoint reconstruction share the same entry policy.
// The optional owned initializer runs after the ordinary annotations/commands.
func (spec authoredStrikeSpec) initializeScene(core *selectedAccountCore, scene packageSceneDefinition) error {
	if spec.Initialize != nil {
		annotations, commands, err := spec.Initialize(scene)
		if err != nil {
			return err
		}
		if err := core.initializeMissionScene(scene, annotations, commands); err != nil {
			return err
		}
	}
	if spec.InitializeCore != nil {
		return spec.InitializeCore(core, scene)
	}
	return nil
}
