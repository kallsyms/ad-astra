package bap

import (
	"context"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const crotasEndFinaleRegistry uint32 = 0xcbf226c5

// FNV1("temper_shield_stun"). Interface8108e51c selects compiled AI graph96
// with this input. Its native shield-vitality predicates enter the stun state
// at zero and leave it after recovery; the default AI graph excludes it.
const crotasEndCrotaShieldStunTemper uint32 = 0x1702f77d

// Registered 8108e353..365 templates and 8108e2d2..d7 AI rows. Names are
// exact FNV1 preimages corroborated by their authored firing-area geometry.
// Counts are reconstructed encounter policy, not template alternative counts.
var crotasEndFinalePopulations = []indexedRaidPopulation{
	{9, missionPopulation{"sq_ultra_knight", 0, 2, 5, 4}},        // fixed actor10 routes through position_0
	{11, missionPopulation{"sq_knights_red_center", 1, 4, 2, 0}}, // red_knight_engaged
	{12, missionPopulation{"sq_knights_right_chamber", 2, 4, 3, 4}},
	{13, missionPopulation{"sq_knights_left_chamber", 2, 4, 6, 7}},
	{15, missionPopulation{"sq_acolytes_left_hall_initial", 3, 4, 12, 11}},
	{17, missionPopulation{"sq_acolytes_right_hall_initial", 3, 4, 9, 8}},
	{18, missionPopulation{"sq_acolytes_center", 3, 4, 15, 14}},
	{19, missionPopulation{"sq_knights_boomer_right", 2, 3, 2, 1}},
	{20, missionPopulation{"sq_knights_boomer_left", 2, 3, 1, 0}},
	{22, missionPopulation{"sq_thrall[0]", 3, 6, 2, 0}},
	{23, missionPopulation{"sq_thrall[1]", 3, 6, 3, 1}},
	{27, missionPopulation{"sq_ogre_left", 1, 7, 1, 0}},
	{29, missionPopulation{"sq_ogre_right", 1, 7, 1, 0}},
	// 8108e366/367 select Knight810964df or Wizard81096219. Route the
	// follow-up into its same-side engaged areas; counts/cadence are policy.
	{31, missionPopulation{"sq_knights_cleaver_left", 1, 4, 8, 5}},
	{32, missionPopulation{"sq_knights_cleaver_right", 1, 4, 5, 2}},
	{37, missionPopulation{"sq_knights_blue_pit", 1, 5, 2, 1}}, // exact FNV1("pit")
}

func crotasEndFinalePopulation(name string) ([]storySensorCommand, bool) {
	if name == "finale-spawn-9" {
		// Named actor allocation and squad quota are independent. Routing a
		// fixed actor with positive demand would create a second Crota.
		return []storySensorCommand{
			{Role: 1, Registry: crotasEndFinaleRegistry, Name: "sq_ultra_knight", Family: 1, Restart: true,
				State: fixedActorSquadState(SensorReference{crotasEndFinaleRegistry, 3, 2}, 5, 4)},
			crotasEndCrotaActorCommand(true, true),
		}, true
	}
	if name == "finale-clear-9" {
		return append(missionPopulationCommands(crotasEndFinaleRegistry, missionPopulation{Name: "sq_ultra_knight"}),
			crotasEndCrotaActorCommand(false, false)), true
	}
	for _, group := range crotasEndFinalePopulations {
		if name == fmt.Sprintf("finale-spawn-%d", group.Index) {
			return missionPopulationCommands(crotasEndFinaleRegistry, group.missionPopulation), true
		}
		if name == fmt.Sprintf("finale-clear-%d", group.Index) {
			return missionPopulationCommands(crotasEndFinaleRegistry, missionPopulation{Name: group.Name}), true
		}
	}
	// Retargeting a live Crota must neither restart his squad nor reset his
	// native damage components. Only explicit encounter creation spawns him.
	for position, route := range [][2]int32{{5, 4}, {4, 3}, {3, 2}, {1, 0}} {
		id := fmt.Sprintf("finale-position-%d", position)
		if position == 3 {
			id = "finale-enraged"
		}
		if name == id {
			return []storySensorCommand{{Role: 1, Registry: crotasEndFinaleRegistry, Name: "sq_ultra_knight", Family: 1,
				State: SquadSensorState{AIObjective: resourcePointer(SensorReference{crotasEndFinaleRegistry, 3, 2}),
					Unknown68: resourcePointer(route[0]), ObjectiveAttachment: resourcePointer(route[1])}}}, true
		}
	}
	return nil, false
}

func (a *activityInstance) crotasEndFinaleCommands(name string) ([]storySensorCommand, bool, error) {
	if commands, ok := crotasEndOversoulCommands(name); ok {
		return commands, true, nil
	}
	if commands, ok := crotasEndFinalePopulation(name); ok {
		// Difficulty does not implicitly select the candidate array: native
		// 0020de90 reads authority+40. These two follow-ups explicitly replace
		// the normal Knight with their authored Wizard alternative in Hard.
		if name == "finale-spawn-31" || name == "finale-spawn-32" {
			state := commands[0].State.(SquadSensorState)
			state.MemberSelection = &SquadMemberSelection{}
			if a.kind == "crotas-end-hard" {
				state.MemberSelection.CandidateSet = 1
			}
			commands[0].State = state
		}
		return commands, true, nil
	}
	var commands []storySensorCommand
	object := func(registry uint32, name string, enabled bool) {
		commands = append(commands, storySensorCommand{Role: 1, Registry: registry, Name: name, Family: 4,
			State: ObjectInitialState{Enabled: enabled}})
	}
	presence := func(active bool) {
		var targets HolderTargets
		if active {
			targets = AllPlayerHolderTargets{}
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: crotasEndFinaleRegistry,
			Name: "ho_no_regen", Family: 24, State: HolderSensorState{Filter: nullSensorReference(), Targets: targets}})
	}
	barriers := "council-barriers-open" // Shared native devices, shared projection.
	switch name {
	case "finale-prepare":
		commands = append(commands, crotasEndCrotaActorCommand(false, false))
		object(crotasEndScenarioRegistry, "crystal.o_crystal", true)
		object(crotasEndFinaleRegistry, "o_start_encounter_glyph", true)
		object(crotasEndFinaleRegistry, "o_health_chalice", false)
		presence(false)
		commands = append(commands, storySensorCommand{Role: 1, Registry: crotasEndFinaleRegistry,
			Name: "pm_start_encounter_glyph", Family: 28, State: PlayerMonitorState{Filter: nullSensorReference()}})
	case "finale-summon":
		barriers = "council-barriers-close"
		presence(true)
	case "finale-combat-normal", "finale-combat-hard":
		object(crotasEndFinaleRegistry, "o_health_chalice", name == "finale-combat-normal")
	case "finale-clear":
		commands = append(commands, crotasEndCrotaActorCommand(false, false))
		presence(false)
		object(crotasEndFinaleRegistry, "o_health_chalice", false)
		for _, group := range crotasEndFinalePopulations {
			commands = append(commands, missionPopulationCommands(crotasEndFinaleRegistry, missionPopulation{Name: group.Name})...)
		}
	default:
		return nil, false, nil
	}
	if name == "finale-prepare" || name == "finale-clear" {
		clear, _ := crotasEndOversoulCommands("finale-oversoul-clear")
		commands = append(commands, clear...)
	}
	devices, _, err := a.crotasEndCouncilDevices(barriers)
	return append(commands, devices...), true, err
}

func (a *activityInstance) crotasEndFinaleSense(ctx context.Context, update StorySenseUpdate) error {
	for _, record := range update.Records {
		if (record.Sensor.Key != crotasEndFinaleRegistry && record.Sensor != crotasEndOversoulKey) || record.Sequence == 0 {
			continue
		}
		kind := "squad"
		var data map[string]any
		switch record.Sensor.Variant {
		case 1:
			if record.Sensor.Index == 9 {
				// Zero-quota routing and actor retirement cannot finish a raid.
				continue
			}
			var ok bool
			data, ok = a.crotasEndSquadStateData(record)
			if !ok {
				continue
			}
			data["index"] = record.Sensor.Index
		case 2:
			var ok bool
			data, ok = a.crotasEndCrotaVitalityData(record)
			if !ok {
				continue
			}
			kind = "vitality"
		case 4:
			var ok bool
			data, ok = a.crotasEndOversoulSenseData(record)
			if !ok {
				continue
			}
			kind = "oversoul"
		case 28:
			if record.Sensor.Index != 55 {
				continue
			}
			sense, ok := playerMonitorSense(record)
			if !ok || sense.MatchedCount < 0 || sense.AnyMatched != (sense.MatchedCount > 0) {
				continue
			}
			kind = "gather"
			data = map[string]any{"sequence": record.Sequence, "count": sense.MatchedCount, "all": sense.AllMatched}
		default:
			continue
		}
		data["epoch"] = a.game.Snapshot().State["sceneEpoch"]
		data["atUnixMilli"] = time.Now().UnixMilli()
		identity := fmt.Sprintf("finale/%s/%d/%d", kind, record.Sensor.Index, record.Sequence)
		if kind == "oversoul" {
			// A recreated object's native revision may restart. Its authority
			// generation is part of durable deduplication as well as policy.
			identity = fmt.Sprintf("%s/%d", identity, record.State)
		}
		if kind == "vitality" {
			identity = fmt.Sprintf("%s/%v", identity, data["authorityGeneration"])
		}
		if err := a.game.Dispatch(ctx, game.Event{
			ID:   a.crotasEndObservationID(identity),
			Type: "raid.finale." + kind, Data: data,
		}); err != nil {
			return err
		}
	}
	return a.drain(ctx)
}

func crotasEndCrotaActorCommand(enabled, restart bool) storySensorCommand {
	return storySensorCommand{Role: 1, Registry: crotasEndFinaleRegistry,
		Name: "sq_ultra_knight__boss", Family: 2, Restart: restart,
		State: ActorSensorState{Enabled: enabled, Commands: &ActorCommandChanges{
			Entries: []*ActorCommand{{
				Key:   ActorToggleCommand{NameHash: crotasEndCrotaShieldStunTemper, Enabled: enabled},
				Value: ActorEmptyValue{Schema: 0x808007b3},
			}},
		}}}
}
