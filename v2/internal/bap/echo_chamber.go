package bap

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

const (
	echoCommon      uint32 = 0x4786c0e0
	echoMission     uint32 = 0x14d36b1a
	echoSouthern    uint32 = 0x8e24a7e8
	echoNorthern    uint32 = 0xebdaafc6
	echoTracker     uint32 = 0x9a907e17
	echoTrackerDoor uint32 = 0x2b7394fe
	echoBossCombat  uint32 = 0xeee69b93
)

func echoChamberDefinition() activityDefinition {
	return echoChamberActivityDefinition(294, 36)
}

func echoChamberActivityDefinition(node int16, level uint8) activityDefinition {
	spec := echoChamberSpec()
	return activityDefinition{
		Kind: "echo-chamber", Catalog: "echo-chamber", WorldCatalog: "venus_world", Destination: "venus",
		MissionLevel: level, StoryProtocol: true, PrimaryHostsPrivateGlobals: true, PrimaryHostsPrivateAreas: true,
		Completes: true, Mission: spec.adapter(),
		Global: ActivityGlobalDefinition{
			ActivityIdentifier: "strike_tracker", BubbleCount: 29, DisabledBubbles: []int{14, 19},
			InitialInsertion: 28 * 8, InitialSpawnHash: EmptyDefinitionHash,
			PrimaryChecksum: 0xb56278e4, WorldChecksum: 0xe24950ec, InitialVariables: missionObjectiveVariables(),
		},
		Checkpoints: spec.checkpointPolicy(installedStrikeActivities[node].Selection, map[string]checkpointEncounter{
			"campus":  {Scene: checkpointScenePolicy{Index: 21 * 8, Registry: echoCommon, EntryPhaseIndex: 1}, Phases: []string{"guards", "southern_charge", "travel"}},
			"steps":   {Scene: checkpointScenePolicy{Index: 13 * 8, Registry: echoCommon, EntryPhaseIndex: 2}, Phases: []string{"north_charge", "travel"}},
			"tracker": {Scene: checkpointScenePolicy{Index: 25 * 8, Registry: echoCommon, EntryPhaseIndex: 4}, Phases: []string{"arena", "initial_charge", "boss"}},
		}, 4*time.Second, echoChamberLifetime),
	}
}

func echoChamberSpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{
		Catalog: "echo-chamber", Definition: game.EchoChamberDefinition, ResultsPhaseIndex: 5,
		Initialize: echoChamberInitialize, Effects: echoChamberEffects,
		Schedule: func(ctx context.Context, instance *activityInstance) {
			instance.scheduleEchoChamberWindow(ctx)
		},
		CompletionRewards: func(instance, character, class string, level int) ([]uint16, error) {
			return investment.OrdinaryStrikeRewards("echo-chamber", instance, character, class, level)
		},
	}
	var effects []string
	for effect := range echoChamberEncounters {
		effects = append(effects, effect)
	}
	sort.Strings(effects)
	for _, route := range []struct {
		id    string
		index int32
	}{{"waking_ruins", 224}, {"campus", 168}, {"steps", 104}, {"tracker", 200}} {
		scene := authoredStrikeScene{ID: route.id, Index: route.index, Bindings: []authoredStrikeBinding{
			{ID: "player", Registry: echoCommon, Name: "players[0]", Family: 12},
		}}
		seen := map[string]bool{}
		for _, effect := range effects {
			encounter := echoChamberEncounters[effect]
			if encounter.MapBubble*8 != route.index {
				continue
			}
			for _, group := range encounter.Groups {
				if seen[group.Name] {
					continue
				}
				seen[group.Name] = true
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{
					ID: group.Name, Registry: encounter.Registry, Name: group.Name, Family: 1,
				})
			}
		}
		for chargeIndex, charge := range echoChamberAllCharges() {
			if charge.MapBubble*8 != route.index {
				continue
			}
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{
				ID: charge.ID, Registry: charge.Registry, Name: charge.Name + ".interact_object", Family: 4,
			}, authoredStrikeBinding{
				ID: charge.ID + "_carry", Registry: charge.Registry, Name: charge.Name + ".carry_object", Family: 4,
			})
			spec.Carries = append(spec.Carries, authoredStrikeCarryBinding{
				ID: charge.ID + "_carry", Scene: route.id, Registry: charge.Registry,
				Object: charge.Name + ".carry_object", HolderFilter: charge.Name + ".carry_holder_filter",
				Interaction: charge.Name + ".interact_object",
				Active: func(state map[string]any) bool {
					switch chargeIndex {
					case 0, 1, 2:
						return state["phase"] == "southern_charge" && state["southernGate"] == float64(chargeIndex)
					case 3:
						return state["phase"] == "north_charge"
					case 4:
						return state["phase"] == "initial_charge"
					default:
						return state["phase"] == "boss" && state["bossRoute"] == float64(chargeIndex-5)
					}
				},
			})
		}
		if route.id == "tracker" {
			for index := range 2 {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{
					ID: fmt.Sprintf("wall_%d_object", index), Registry: echoTracker, Name: fmt.Sprintf("o_wall[%d]", index), Family: 4,
				})
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{
					ID: fmt.Sprintf("wall_%d", index), Registry: echoTracker, Name: fmt.Sprintf("d_wall[%d]", index), Family: 22,
				})
			}
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{
				ID: "restorative_mind", Registry: echoTracker, Name: "sq_boss__ultra_harpy", Family: 2,
				CombatantHash: echoBossCombat, RequireDeathWitness: true,
			})
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	return spec
}

func echoChamberLifetime(phase int32) ActivityLifetimeState {
	state := initialActivityLifetimeState(ActivityLifetimePlaying)
	state.PhaseIndex = phase
	phases := []struct {
		name   string
		bubble int32
	}{
		{"goto_southerntides_phase", 21}, {"gates_southerntides_phase", 21},
		{"fallen_northerntides_phase", 13}, {"goto_tracker_phase", 13},
		{"boss_tracker_phase", 25},
	}
	if phase >= 0 && int(phase) < len(phases) {
		state.PhaseHash = authoredPhaseHash(phases[phase].name)
		state.MapBubble = phases[phase].bubble
	}
	return state
}

func echoChamberCommand(registry uint32, name string, family int, state missionSensorState) storySensorCommand {
	return storySensorCommand{Role: 1, Registry: registry, Name: name, Family: family, State: state}
}

func echoChamberDevice(registry uint32, name string, open bool) storySensorCommand {
	target := float32(0)
	if open {
		target = 1
	}
	return storySensorCommand{Role: 1, Registry: registry, Name: name, Family: 22,
		DeviceTargets: []DeviceChannelTarget{{Channel: deviceControllerMotionChannel, Target: target}}}
}

type echoChamberCharge struct {
	ID             string
	Registry       uint32
	Name           string
	FilterIndex    int
	MapBubble      int32
	Pickup, Socket [3]float32
}

// Each southern gate offers multiple authored locations. Choosing location0
// is deterministic reconstruction policy; it is not a recovered retail lottery.
var echoChamberCharges = []echoChamberCharge{
	{"southern_deposit_0", echoSouthern, "pf_carry_object0", 240, 21, [3]float32{380.56506, -388.41046, -5.521831}, [3]float32{426.21716, -435.6001, -6.6439505}},
	{"southern_deposit_1", echoSouthern, "pf_carry_object1[0]", 241, 21, [3]float32{448.48636, -450.92218, 3.384056}, [3]float32{477.89923, -305.87476, -1.0356258}},
	{"southern_deposit_2", echoSouthern, "pf_carry_object2[0]", 245, 21, [3]float32{499.47833, -306.19418, 7.828911}, [3]float32{597.5, -200.35143, 14.123589}},
	{"north_deposit", echoNorthern, "pf_carry_object", 113, 13, [3]float32{736.2385, -128.54326, 17.18876}, [3]float32{729.8941, 30.54364, 15.150702}},
	{"initial_deposit", echoMission, "boss_tracker_phase.pf_carry_initial", 39, 25, [3]float32{592.6214, 71.71493, -4.3198013}, [3]float32{594.2254, 82.791885, -4.4158516}},
}

// The native six directed arena pairs permit several routes. This finite
// reconstruction cycles 90→270→180→90, so each socket leads to the next pickup.
// It does not reconstruct the retail route lottery or AI attack phase numbers.
var echoChamberArenaCharges = []echoChamberCharge{
	{"boss_deposit_0", echoTracker, "pf_carry_90_270", 107, 25, [3]float32{576.9188, 53.47143, -4.344014}, [3]float32{551.08124, 104.16366, -4.454805}},
	{"boss_deposit_1", echoTracker, "pf_carry_270_180", 112, 25, [3]float32{550.7369, 103.95002, -4.330102}, [3]float32{593.36316, 91.87619, -4.426528}},
	{"boss_deposit_2", echoTracker, "pf_carry_180_90", 109, 25, [3]float32{587.8937, 97.87651, -4.345025}, [3]float32{577.31146, 53.60049, -4.464303}},
}

func echoChamberAllCharges() []echoChamberCharge {
	charges := append([]echoChamberCharge(nil), echoChamberCharges...)
	return append(charges, echoChamberArenaCharges...)
}

func echoChamberChargeCommands(charge echoChamberCharge, enabled bool) []storySensorCommand {
	var commands []storySensorCommand
	for _, suffix := range []string{"carry_object", "o_receptacle_start", "o_receptacle_end"} {
		state := ObjectInitialState{Enabled: enabled}
		if suffix == "carry_object" {
			state.Arguments = []ObjectInitialArgument{{ReportBoundEntity: true}}
		}
		commands = append(commands, echoChamberCommand(charge.Registry, charge.Name+"."+suffix, 4,
			state))
	}
	filter := StorySensorKey{charge.Registry, 33, charge.FilterIndex}
	deposit := initialFilteredInteraction(filter)
	deposit.Arguments[0].Filter.Field2 = 1
	// Start inactive. Common carry projection supplies the exact current parent
	// player's filter and acknowledgement revision after a requested native report.
	deposit.Enabled = false
	commands = append(commands, echoChamberCommand(charge.Registry, charge.Name+".interact_object", 4, deposit))
	return commands
}

func echoChamberRetireChargeCommands(charge echoChamberCharge) []storySensorCommand {
	commands := echoChamberChargeCommands(charge, false)
	// The managed pickup does not consume its attached entity on disable.
	// Advance only this earned charge's lifetime to retire the native entity.
	commands[0].Restart = true
	return commands
}

func echoChamberInitialize(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{echoCommon, echoMission, echoSouthern, echoNorthern, echoTracker, echoTrackerDoor},
		Lifetime:   echoChamberLifetime(0), EnableTriggers: true,
	})
	if err != nil {
		return nil, nil, err
	}
	for _, charge := range echoChamberAllCharges() {
		if charge.MapBubble == scene.MapBubble {
			commands = append(commands, echoChamberChargeCommands(charge, false)...)
		}
	}
	device := func(registry uint32, name string, open bool) {
		target := float32(0)
		if open {
			target = 1
		}
		motion := DeviceControllerChannel{Target: target, Revision: 1}
		if registry == echoTracker && name == "d_wall[1]" {
			// Fresh native initialization selects the other endpoint of the
			// mirrored clip. Actual bound pose must be qualified before carry;
			// retained-lifetime boss reentry does not replay this initializer.
			motion.Target, motion.Immediate = 1, true
		}
		commands = append(commands, echoChamberCommand(registry, name, 22,
			DeviceControllerState{Channels: [3]DeviceControllerChannel{
				motion, {Target: 1, Revision: 1}, {},
			}}))
	}
	switch scene.MapBubble {
	case 21:
		for index := range 3 {
			device(echoSouthern, fmt.Sprintf("d_door[%d]", index), false)
		}
	case 13:
		device(echoTrackerDoor, "d_tracker_door", false)
	case 25:
		commands = append(commands, echoChamberInitialArenaSafety()...)
		commands = append(commands, echoChamberCommand(echoTracker, "sq_boss__ultra_harpy", 2, ActorSensorState{}),
			echoChamberCommand(echoTracker, "of_boss", 33, ObjectFilterState{Predicates: []ObjectFilterPredicate{
				ActorFilterPredicate{Actor: SensorReference{echoTracker, 2, 7}},
			}}), echoChamberCommand(echoTracker, "ho_boss_invulnerability", 24, HolderSensorState{Filter: nullSensorReference()}))
		for _, name := range []string{"d_center[0]", "d_center[1]", "d_wall[0]", "d_wall[1]", "d_exit_door", "d_beam", "d_pit_floor"} {
			device(echoTracker, name, false)
		}
	}
	return annotations, commands, nil
}

func echoChamberEffects(command game.Command, state map[string]any) ([]storySensorCommand, error) {
	switch command.Type {
	case "objective.activate":
		return echoChamberObjective(command.Objective, state)
	case "encounter.activate":
		return echoChamberPopulation(command.Objective, state)
	default:
		return nil, fmt.Errorf("unsupported Echo Chamber projection %s/%s", command.Type, command.Objective)
	}
}

func echoChamberObjective(id string, mission map[string]any) ([]storySensorCommand, error) {
	type presentation struct {
		id, name string
		phase    int32
		point    int16
		bubble   int32
		position [3]float32
	}
	objectives := []presentation{
		{"campus", "goto_southerntides_phase.pf_obj_goto_southerntides._player_objective", 0, 62, 21, [3]float32{292.1589, -472.76678, 14.1497345}},
		{"find_charge", "gates_southerntides_phase.pf_find_charge._player_objective", 1, 46, 21, [3]float32{354.25162, -449.50854, -5.764689}},
		{"bring_charge", "gates_southerntides_phase.pf_bring_charge._player_objective", 1, -1, 21, [3]float32{}},
		{"steps", "fallen_northerntides_phase.pf_obj_goto_northerntides._player_objective", 2, 50, 13, [3]float32{663.1207, -154.32741, 27.985346}},
		{"tracker_door", "fallen_northerntides_phase.pf_tracker_door_obj._player_objective", 2, -1, 13, [3]float32{729.8941, 30.54364, 15.150702}},
		{"tracker", "goto_tracker_phase.pf_obj_goto_tracker._player_objective", 3, 66, 13, [3]float32{619.1258, 66.29498, -0.8576126}},
		{"arena", "boss_tracker_phase.pf_obj_enter_tracker._player_objective", 4, 71, 25, [3]float32{567.38007, 79.58597, 0.44812012}},
		{"disrupt", "boss_tracker_phase.pf_obj_disrupt_power._player_objective", 4, 42, 25, [3]float32{594.2424, 82.38669, -3.25}},
		{"boss", "boss_tracker_phase.pf_obj_kill_boss._player_objective", 4, 71, 25, [3]float32{567.38007, 79.58597, 0.44812012}},
	}
	var commands []storySensorCommand
	found := false
	for _, objective := range objectives {
		state := initialPlayerObjectiveState()
		if id == objective.id {
			found = true
			state.Phase = 3
			position := objective.position
			if id == "bring_charge" {
				gate, err := echoChamberSouthernGate(mission)
				if err != nil || gate == 3 {
					return nil, fmt.Errorf("invalid Echo charge objective gate %d: %v", gate, err)
				}
				position = echoChamberCharges[gate].Socket
			}
			target := nullSensorReference()
			if objective.point >= 0 {
				target = SensorReference{echoMission, 44, objective.point}
			}
			state.Waypoints = objectiveWaypoints(ObjectiveWaypoint{Kind: 1, Source: nullSensorReference(),
				Target: target, MapBubble: objective.bubble, Position: position})
			commands = append(commands, echoChamberCommand(echoCommon, "lifetime", 16, echoChamberLifetime(objective.phase)))
		}
		commands = append(commands, echoChamberCommand(echoMission, objective.name, 32, state))
	}
	if !found {
		return nil, fmt.Errorf("unknown Echo Chamber objective %q", id)
	}
	return commands, nil
}

func echoChamberSouthernGate(state map[string]any) (int, error) {
	value, present := state["southernGate"]
	if !present {
		return 0, nil
	}
	gate, ok := value.(float64)
	if !ok || gate < 0 || gate > 3 || gate != float64(int(gate)) {
		return 0, fmt.Errorf("invalid Echo southern gate %v", value)
	}
	return int(gate), nil
}
