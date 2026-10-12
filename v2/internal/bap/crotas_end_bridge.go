package bap

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const crotasEndBridgeRegistry uint32 = 0x94b164df

// Relic component810963c4 embeds8080255d at +298. Its +54 identifier
// matches the live player only while carrying the sword; see the AF evidence.
// The outer80802698 identifier3c18fbce is shared with unrelated effects.
const crotasEndSwordEffectIdentifier uint32 = 0xcdd7ea91

func crotasEndSwordFilter() []storySensorCommand {
	return []storySensorCommand{{Registry: 0x446cbbee, Name: "of_sword", Family: 33,
		State: ObjectFilterState{Predicates: []ObjectFilterPredicate{
			PlayerEffectFilterPredicate{Operation: ObjectFilterInclude, Identifier: crotasEndSwordEffectIdentifier},
		}},
	}}
}

// The Lens bridge has two independent plates and four Annihilator Totems.
// Placing their native entities does not build the bridge or activate a wipe.
// Those transitions belong to encounter policy driven by the family28
// occupancy monitors, rather than an entrance-style one-shot trigger.
func crotasEndBridgeAnnotations() []namedSensorInitialState {
	registry := fmt.Sprintf("%08x", crotasEndBridgeRegistry)
	var annotations []namedSensorInitialState
	for _, name := range []string{"obj_nearside", "obj_farside"} {
		annotations = append(annotations, namedSensorInitialState{Registry: registry, Name: name, Family: 3,
			State: SensorInitialState{AIObjective: zeroAIObjectiveInitialState()}})
	}
	for _, name := range []string{"specops_lens_sigil.o_sigil_platform", "specops_lens_sigil_far.o_sigil_platform_far"} {
		annotations = append(annotations, namedSensorInitialState{Registry: registry, Name: name, Family: 4,
			State: SensorInitialState{Object: &ObjectInitialState{Enabled: true}}})
	}
	// Entity8108e3a2 owns the bridge contact volume. Its entry/repeat pattern
	// 8108e530 selects players without poison5f33bf0a, then attaches poison
	// only when sword effectcdd7ea91 is absent. Exit8108e531 removes poison.
	// Keep these native contact/effect predicates; of_sword is not an object
	// argument for this trigger. See notes/crotas-end.md for the consumers.
	annotations = append(annotations, namedSensorInitialState{Registry: registry, Name: "o_bridge_volume", Family: 4,
		State: SensorInitialState{Object: &ObjectInitialState{Enabled: true}}})
	for index := 1; index <= 4; index++ {
		annotations = append(annotations, namedSensorInitialState{Registry: registry,
			Name: fmt.Sprintf("specops_bridge_sentinel_%d.o_sentinel", index), Family: 4,
			State: SensorInitialState{Object: &ObjectInitialState{Enabled: true}}})
	}
	for _, binding := range []struct{ registry, name string }{
		{"d60047f1", "obj_hall_left"}, {"d60047f1", "obj_hall_right"},
		{"51d22aa9", "obj_intro"}, {"51d22aa9", "obj_top_cleavers"}, {"51d22aa9", "obj_left_side"},
		{"51d22aa9", "obj_right_side"}, {"51d22aa9", "obj_left_hall"}, {"51d22aa9", "obj_right_hall"}, {"51d22aa9", "obj_boss_room"},
		{"cbf226c5", "obj_ultra_knight"}, {"cbf226c5", "obj_knights_boomer"}, {"cbf226c5", "obj_initial_assault"},
		{"cbf226c5", "obj_blue_knights"}, {"cbf226c5", "obj_thrall_waves"}, {"cbf226c5", "obj_ogres_and_thrall"}, {"cbf226c5", "obj_enraged"},
	} {
		annotations = append(annotations, namedSensorInitialState{Registry: binding.registry, Name: binding.name, Family: 3,
			State: SensorInitialState{AIObjective: zeroAIObjectiveInitialState()}})
	}
	return annotations
}

// The Swordbearer uses the near objective's broad firing-area policy
// (config8108e292 row1, areas217–224). Its name hash0f4cd821 remains unresolved;
// the separately named sq_red_knight hash-table entry has no policy row.
// The other routes are named sg_near_lower_aco and sg_near_lower_thrall.
// Counts are bounded encounter policy, not lengths of candidate arrays.
func crotasEndBridgeOpening() []storySensorCommand {
	return missionPopulationCommands(crotasEndBridgeRegistry,
		missionPopulation{"sq_red_knight", 1, 7, 2, 1},
		missionPopulation{"sq_near_lower_aco[0]", 3, 7, 1, 0},
		missionPopulation{"sq_near_lower_aco[1]", 3, 7, 1, 0},
		missionPopulation{"sq_near_lower_thrall[0]", 4, 7, 10, 8},
		missionPopulation{"sq_near_lower_thrall[1]", 4, 7, 10, 8},
	)
}

// The first Swordbearer's defeat introduces a Gatekeeper on the far side.
// Config8108e291 binds sg_blue_knights to selector1/row0. The authored
// entity81096217 supplies its damage behavior: component81096225's default section
// defaults to damage scale0, with a scale1 exception for native category4.
// That category's name is unresolved; spawning the entity is not a dynamic
// sword-only damage pass. See the Gatekeeper findings in notes/crotas-end.md.
func crotasEndBridgeGatekeeper() []storySensorCommand {
	return []storySensorCommand{{Role: 1, Registry: crotasEndBridgeRegistry,
		Name: "sq_red_knight", Family: 1,
		// Native depletion does not change the retained spawn target. Clear
		// it with the accepted defeat so a replacement scene cannot recreate
		// this already defeated Swordbearer. A later cycle must request a spawn.
		State: SquadSensorState{DesiredMemberCounts: resourcePointer([]int16{0})},
	}, {Role: 1, Registry: crotasEndBridgeRegistry,
		Name: "sq_blue_knight[0]", Family: 1, Restart: true,
		State: SquadSensorState{
			AIObjective:         resourcePointer(SensorReference{crotasEndBridgeRegistry, 3, 6}),
			DesiredMemberCounts: resourcePointer([]int16{1}),
			Unknown68:           resourcePointer(int32(1)),
			ObjectiveAttachment: resourcePointer(int32(0)),
		}}}
}

// A native kill empties the squad but does not clear its retained spawn demand.
// Publish the cleared demand so reconnect cannot recreate a defeated Gatekeeper.
func crotasEndBridgeGatekeeperCleared() []storySensorCommand {
	return []storySensorCommand{{Role: 1, Registry: crotasEndBridgeRegistry,
		Name: "sq_blue_knight[0]", Family: 1,
		State: SquadSensorState{DesiredMemberCounts: resourcePointer([]int16{0})},
	}}
}

func (a *activityInstance) crotasEndBridgeSense(ctx context.Context, s *Session, update StorySenseUpdate) error {
	s.mu.Lock()
	core, wire := s.selectedCore, s.restorationWire()
	valid := core != nil && core.Role == SelectedAccountPrimaryStream && wire.current != nil &&
		wire.current.Index == 32 && wire.pendingScene == nil && core.ClientSceneInitialized
	s.mu.Unlock()
	if !valid {
		return nil
	}
	for _, record := range update.Records {
		key := record.Sensor
		if key.Key == crotasEndBridgeRegistry && key.Variant == 1 {
			data, ok := a.crotasEndSquadStateData(record)
			if !ok {
				continue
			}
			name := "squad"
			if key.Index == 8 {
				name = "swordbearer"
			}
			if key.Index >= 9 && key.Index <= 11 {
				name = "gatekeeper"
				data["group"] = key.Index - 9
			}
			data["index"] = key.Index
			data["epoch"] = a.game.Snapshot().State["sceneEpoch"]
			data["atUnixMilli"] = time.Now().UnixMilli()
			if err := a.game.Dispatch(ctx, game.Event{
				ID:   a.crotasEndObservationID(fmt.Sprintf("bridge/squad/%d/%d", key.Index, record.Sequence)),
				Type: "raid.bridge." + name, Data: data,
			}); err != nil {
				return err
			}
			continue
		}
		if key.Key != crotasEndBridgeRegistry || key.Variant != 28 || record.Sequence == 0 {
			continue
		}
		sense, ok := playerMonitorSense(record)
		if !ok || sense.MatchedCount < 0 || sense.AnyMatched != (sense.MatchedCount > 0) {
			continue
		}
		if key.Index == 85 {
			if err := a.game.Dispatch(ctx, game.Event{
				ID:   a.crotasEndObservationID(fmt.Sprintf("bridge/crossing/%d", record.Sequence)),
				Type: "raid.bridge.crossing", Data: map[string]any{
					"sequence": record.Sequence, "count": sense.MatchedCount,
					"all": sense.AllMatched, "epoch": a.game.Snapshot().State["sceneEpoch"],
					"atUnixMilli": time.Now().UnixMilli(),
				},
			}); err != nil {
				return err
			}
			continue
		}
		if key.Index >= 73 && key.Index <= 79 && key.Index%2 == 1 {
			if err := a.game.Dispatch(ctx, game.Event{
				ID:   a.crotasEndObservationID(fmt.Sprintf("bridge/totem/%d/%d", key.Index, record.Sequence)),
				Type: "raid.bridge.totem", Data: map[string]any{
					"index": (key.Index - 73) / 2, "occupied": sense.AnyMatched,
					"sequence": record.Sequence, "atUnixMilli": time.Now().UnixMilli(),
					"epoch": a.game.Snapshot().State["sceneEpoch"],
				},
			}); err != nil {
				return err
			}
			continue
		}
		if key.Index != 81 && key.Index != 82 {
			continue
		}
		side := "near"
		if key.Index == 82 {
			side = "far"
		}
		if err := a.game.Dispatch(ctx, game.Event{
			ID: a.crotasEndObservationID(fmt.Sprintf("bridge/plate/%s/%d", side, record.Sequence)), Type: "raid.bridge.plate",
			Data: map[string]any{
				"side": side, "occupied": sense.AnyMatched, "sequence": record.Sequence,
				"atUnixMilli": time.Now().UnixMilli(), "epoch": a.game.Snapshot().State["sceneEpoch"],
			},
		}); err != nil {
			return err
		}
	}
	return a.drain(ctx)
}

// Use retained device revisions so a second raise after retraction is accepted
// by the native consumer. Publication retries are frozen by projectStoryCommands.
func (a *activityInstance) crotasEndBridgeDevice(name string) ([]storySensorCommand, bool, error) {
	if name == "bridge-passage-open" {
		var commands []storySensorCommand
		for index := range 7 {
			parts, _, err := a.crotasEndBridgeDevice(fmt.Sprintf("bridge-raise-%d", index))
			if err != nil {
				return nil, true, err
			}
			commands = append(commands, parts...)
		}
		exit, err := a.raidDevice(crotasEndHallDevices["bridge-exit-open"])
		return append(commands, exit...), true, err
	}

	var target float32
	var suffix string
	var totem bool
	switch {
	case strings.HasPrefix(name, "bridge-totem-charge-"):
		totem, target, suffix = true, 1, strings.TrimPrefix(name, "bridge-totem-charge-")
	case strings.HasPrefix(name, "bridge-totem-idle-"):
		totem, suffix = true, strings.TrimPrefix(name, "bridge-totem-idle-")
	case strings.HasPrefix(name, "bridge-raise-"):
		target, suffix = 1, strings.TrimPrefix(name, "bridge-raise-")
	case strings.HasPrefix(name, "bridge-lower-"):
		suffix = strings.TrimPrefix(name, "bridge-lower-")
	default:
		return nil, false, nil
	}
	index, err := strconv.Atoi(suffix)
	limit := 7
	if totem {
		limit = 4
	}
	if err != nil || index < 0 || index >= limit {
		return nil, true, fmt.Errorf("invalid Lens bridge segment %q", name)
	}
	keyIndex := 72 - index
	controller := fmt.Sprintf("specops_lens_bridge.o_bridge%d", index)
	if totem {
		keyIndex = 56 + 2*index
		controller = fmt.Sprintf("specops_bridge_sentinel_%d.o_sentinel", index+1)
	}
	commands, err := a.raidDevice(raidDeviceCommand{crotasEndBridgeRegistry, keyIndex, controller, target})
	return commands, true, err
}
