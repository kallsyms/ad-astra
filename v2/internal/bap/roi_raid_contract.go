package bap

import (
	"context"
	"fmt"
	"strings"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

const (
	roiRaidCatalog          = "orbis56578_roi_raid"
	roiRaidScenarioRegistry = uint32(0x2abaeb83)
	roiRaidCommonRegistry   = uint32(0x24c67333)
	roiRaidFoundryRegistry  = uint32(0x9248431d)
	roiRaidVosikRegistry    = uint32(0x9d51e118)
	roiRaidSiegeRegistry    = uint32(0x89ee93a7)
	roiRaidGuardRegistry    = uint32(0xc51f1499)
	roiRaidAksisRegistry    = uint32(0x3b251237)
)

var roiRaidNormalSelection = DirectorSelection{ActivityHash: investment.ROIRaidNormalHash, ActivityType: 2043403989}

type roiRaidPhaseContract struct {
	Name, NativeName string
	Hash             uint32
	NativeFlags      uint32 // Unnamed second word in the authored 8080073f row.
	MapBubble        int32
	Objective        int
}

// Authored order and hashes:8179e00b+0xac0, ten8080073f rows, eight bytes
// each. Map ownership is independently joined through the placed descriptors;
// these indices are not assumed to be Director checkpoint ordinals.
var roiRaidPhases = [...]roiRaidPhaseContract{
	{"foundry", "foundry_phase", 0xa6f56bf0, 2, 21, 18},
	{"nest", "nest_phase", 0xdbecb617, 2, 24, 21},
	{"nest-boss", "nest_boss_phase", 0xe7a4a31d, 3, 24, 34},
	{"nest-exit", "nest_exit_phase", 0xe9899032, 2, 24, 47},
	{"horizon-cinematic", "horizon_cinematic_phase", 0xb2edd9f8, 2, 23, -1},
	{"horizon", "horizon_phase", 0x7ef2d836, 3, 23, 61},
	{"horizon-trench", "horizon_trench_phase", 0x4debda47, 2, 23, 67},
	{"guard-caves", "guard_caves_phase", 0x1b30ce2f, 2, 22, 178},
	{"guard", "guard_phase", 0x471ad214, 3, 9, 186},
	{"guard-boss", "guard_boss_phase", 0xecd98d98, 3, 9, 213},
}

func roiRaidPhase(name string) (int, roiRaidPhaseContract, bool) {
	for ordinal, phase := range roiRaidPhases {
		if phase.Name == name {
			return ordinal, phase, true
		}
	}
	return 0, roiRaidPhaseContract{}, false
}

// This candidate is used by the genuine native-input/projector fixtures. It
// is intentionally absent from activityDefinitions: charge/cannon, Siege and
// final-boss consumers are still required before ordinary launch is supported.
// Director380+0x58 names raid_promise.8179e001 joins that activity to
// scenario8179e00b and companion8179e00a; the initial Foundry map is21.
func roiRaidCandidateDefinition() activityDefinition {
	return activityDefinition{
		Kind: "wrath-of-the-machine", Build: bapwire.ClientBuildOrbis56578,
		Scenario: "raid_promise", Catalog: roiRaidCatalog, WorldCatalog: roiRaidCatalog,
		Destination: "plaguelands", MissionLevel: 42,
		StoryProtocol: true, PrimaryHostsPrivateAreas: true, PrimaryHostsPrivateGlobals: true,
		Completes:            true,
		MissionGroupCapacity: 6, // Installed DestinyActivityDefinition.maxParty.
		Checkpoints:          roiRaidCheckpointPolicy(), RespawnRestriction: roiRaidRespawnRestriction(),
		Global: ActivityGlobalDefinition{
			ActivityIndex: 380, ActivityIdentifier: "raid_promise", BubbleCount: 25,
			InitialInsertion: 21 << 3, InitialSpawnHash: EmptyDefinitionHash,
			PrimaryChecksum: 0xb298315e, WorldChecksum: 0x6f6109d6,
			DisabledBubbles: []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20},
		},
		Adapter: &activityAdapter{
			// Input invokes common combat accounting after physical observation,
			// so CombatInput's automatic pre-dispatch hook remains off.
			Definition: game.ROIRaidDefinition, PrepareResults: true, Cinematics: roiRaidSiegeCinematics(),
			Schedule: func(ctx context.Context, activity *activityInstance) {
				activity.scheduleROIRaidDeadline(ctx)
			},
			PostDelivery: func(ctx context.Context, activity *activityInstance) error {
				if err := activity.roiRaidSiegeCinematicPostDelivery(ctx); err != nil {
					return err
				}
				if err := activity.roiRaidAksisPostDelivery(ctx); err != nil {
					return err
				}
				if err := activity.roiRaidAksisSchedulePostDelivery(ctx); err != nil {
					return err
				}
				if err := activity.roiRaidFoundryStationPostDelivery(ctx); err != nil {
					return err
				}
				if err := activity.roiRaidVosikDispenserPostDelivery(ctx); err != nil {
					return err
				}
				return activity.roiRaidVosikRoomPostDelivery(ctx)
			},
			Input: func(ctx context.Context, activity *activityInstance, session *Session, request SelectedAccountRequest) error {
				return activity.roiRaidActivityInput(ctx, session, request)
			},
			ReconcileScene: func(ctx context.Context, activity *activityInstance, session *Session) error {
				return activity.reconcileROIRaidFoundryRequest(ctx, session)
			},
			Project: func(ctx context.Context, activity *activityInstance, command game.Command, state map[string]any) error {
				return activity.projectROIRaid(ctx, command, state)
			},
			InitializeScene: func(core *selectedAccountCore, scene packageSceneDefinition) error {
				return roiRaidInitializeScene(core, scene)
			},
		},
	}
}

func roiRaidInitializeScene(core *selectedAccountCore, scene packageSceneDefinition) error {
	var commands []storySensorCommand
	if core.Role == SelectedAccountPrimaryStream {
		// Native Ready and Started can arrive together. Retain the authored
		// initial lifetime before that report so startup can advance it through
		// the ordinary whole-write path. Existing checkpoint/playing state wins.
		life := roiRaidPhaseLifetime(0)
		life.Phase, life.MapBubble = ActivityLifetimeInitial, scene.MapBubble
		commands = append(commands, storySensorCommand{Role: 1, Registry: roiRaidCommonRegistry,
			Name: "lifetime", Family: 16, State: life})
	}
	return core.initializeMissionScene(scene, nil, commands)
}

func roiRaidPhaseCommands(command game.Command, state map[string]any) ([]storySensorCommand, bool, error) {
	ordinal, phase, exists := roiRaidPhase(command.Objective)
	if !exists || command.Type != "objective.activate" && command.Type != "objective.complete" {
		return nil, false, nil
	}
	var commands []storySensorCommand
	if phase.Objective >= 0 {
		objectivePhase := int8(3)
		if command.Type == "objective.complete" {
			objectivePhase = 2
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: roiRaidScenarioRegistry,
			Name:   phase.NativeName + ".po_" + phase.NativeName[:len(phase.NativeName)-len("_phase")] + "._player_objective",
			Family: 32, State: PlayerObjectiveState{Phase: objectivePhase, Waypoints: objectiveWaypoints()}})
	}
	if command.Type == "objective.activate" {
		life := initialActivityLifetimeState(ActivityLifetimePlaying)
		life.PhaseIndex, life.PhaseHash, life.MapBubble = int32(ordinal), phase.Hash, phase.MapBubble
		commands = append(commands, storySensorCommand{Role: 1, Registry: roiRaidCommonRegistry,
			Name: "lifetime", Family: 16, State: life})
	}
	if phase.Name == "foundry" && command.Type == "objective.complete" {
		// The placed raid_door is independent of the player exit trigger.
		// Publish both on the earned objective, including on a restored retreat.
		commands = append(commands, deviceControllerMotion(roiRaidFoundryRegistry, "d_door", true))
	}
	if trigger, found := roiRaidPhaseExitTrigger(phase.Name); found {
		// Combat exits are armed only after their earned objective. Travel's
		// own exit producer can be active when that travel phase starts.
		combat := phase.Name == "foundry" || phase.Name == "nest-boss" || phase.Name == "horizon"
		enabled := command.Type == "objective.activate" && !combat || command.Type == "objective.complete" && combat
		commands = append(commands, storySensorCommand{Role: 1, Registry: trigger.Key,
			Name: roiRaidTriggerNames[trigger], Family: 29, State: TriggerInitialState{Enabled: enabled}})
	}
	if command.Type == "objective.activate" && (phase.Name == "nest" || phase.Name == "guard-caves") {
		name := "nest_phase.pm_complete_phase"
		if phase.Name == "guard-caves" {
			name = "guard_caves_phase.pm_air_lock_3"
		}
		epoch, ok := state["sceneEpoch"].(float64)
		if !ok || epoch < 1 || epoch > 0x7fffffff || epoch != float64(int32(epoch)) {
			return nil, true, fmt.Errorf("raid monitor has no valid current scene revision")
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: roiRaidScenarioRegistry,
			Name: name, Family: 28, State: PlayerMonitorState{Filter: nullSensorReference(), Unknown08: int32(epoch)}})
	}
	return commands, true, nil
}

func (activity *activityInstance) projectROIRaid(ctx context.Context, command game.Command, state map[string]any) error {
	if command.Type == "strike.quest.credit" {
		return activity.creditStrikeQuest(ctx, command)
	}
	deliveryID := command.Type + "/" + command.Objective + "/" + command.ID
	if handled, err := activity.projectROIRaidFoundryBeaconRecovery(ctx, command, state, deliveryID); handled {
		return err
	}
	if handled, err := activity.projectROIRaidFoundryChargeRefill(ctx, command, state, deliveryID); handled {
		return err
	}
	if handled, err := activity.projectROIRaidVosikDispenser(ctx, command, state); handled {
		return err
	}
	if activity.storyApplied[deliveryID] || activity.storyPending[deliveryID] != nil {
		// Retry the original whole-write plan before consulting newer reducer
		// state. Later native observations cannot reinterpret an earned effect.
		return activity.projectStoryCommands(ctx, deliveryID, nil)
	}
	if command.Type == "results.prepare" || command.Type == "results.present" {
		present := command.Type == "results.present"
		expected := activity.kind
		if !present {
			expected = strings.ReplaceAll(expected, "-", "_")
		}
		if command.Objective != expected || activity.selection != roiRaidNormalSelection ||
			state["scene"] != "guard-boss" || state["completed"] != true || state["phaseCleared"] != true ||
			present && state["phase"] != "postgame" {
			return fmt.Errorf("raid results require its completed Normal encounter and lifecycle")
		}
		ordinal, _, _ := roiRaidPhase("guard-boss")
		life := roiRaidPhaseLifetime(int32(ordinal))
		life.Phase = ActivityLifetimeCountdown
		if present {
			life.Phase = ActivityLifetimeResults
		}
		return activity.projectStoryCommands(ctx, deliveryID, []storySensorCommand{
			primarySensorCommand(roiRaidCommonRegistry, "lifetime", 16, life),
		})
	}
	if command.Type == "activity.player-ready" || command.Type == "activity.opening-objective" {
		if command.Objective != activity.kind {
			return fmt.Errorf("raid startup command names another activity")
		}
		var commands []storySensorCommand
		if command.Type == "activity.player-ready" {
			// The ordinary startup dispatcher owns this F16 transition. Reuse
			// its retained lifetime and whole-write path; no mechanic completes.
			var err error
			commands, err = activity.authoredStrikePlayingCommands()
			if err != nil {
				return err
			}
		}
		// activity.ready follows these two startup markers and selects the
		// actual opening objective through the raid's durable script outbox.
		return activity.projectStoryCommands(ctx, deliveryID, commands)
	}
	commands, handled, err := roiRaidPhaseCommands(command, state)
	if err != nil {
		return err
	}
	for _, project := range []func(game.Command, map[string]any) ([]storySensorCommand, bool, error){
		activity.roiRaidAksisEmpowermentCommands,
		roiRaidFoundryStationPositionCommands, roiRaidFoundryBeaconRearmCommands, roiRaidFoundryCommands, roiRaidVosikCommands, roiRaidSiegeCommands, roiRaidAksisTargetCommands, roiRaidAksisCommands,
	} {
		if handled {
			break
		}
		commands, handled, err = project(command, state)
		if err != nil {
			return err
		}
	}
	if !handled {
		if command.Type == "encounter.activate" && command.Objective == "raid-player-lost" && state["phase"] != "guard-boss" {
			// Native body retirement and the common player lifecycle own this
			// departure. Personal query observers already fence the lost life.
			// Aksis must first reconcile its explicit paired empowerment
			// holders through the receiver above; it cannot use this marker ack.
			return activity.projectStoryCommands(ctx, deliveryID, nil)
		}
		// The shared checkpoint service owns the actual countdown, unload,
		// participant reset and fresh-player barrier. A reset marker follows
		// its separately emitted opening projection.
		if command.Type == "encounter.activate" && (command.Objective == "raid-wipe" || command.Objective == "raid-reset") && state["phase"] != "foundry" {
			return nil
		}
		// Do not acknowledge an unsupported effect and consume the durable
		// command. In particular this cannot silently fake a boss/repair pass.
		return fmt.Errorf("wrath native effect remains unqualified: %s/%s", command.Type, command.Objective)
	}
	monitors, err := activity.roiRaidAksisServitorCommands(commands, state, deliveryID)
	if err != nil {
		return err
	}
	commands = append(commands, monitors...)
	return activity.projectStoryCommands(ctx, deliveryID, commands)
}
