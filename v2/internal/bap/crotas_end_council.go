package bap

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const crotasEndCouncilRegistry uint32 = 0x51d22aa9

// FNV1("r1_s2_raid_moon0_major0"), the combatant identity in authored
// squad template8108e33e, whose actor is Ir Yut8109621a. The fixed actor's
// native kill report carries this identity; the side Wizards have a different
// identity. A retired actor or exhausted routing squad is not a kill report.
const crotasEndIrYutCombatant uint32 = 0x7e1ba541

// FNV1("temper_dark_procession"): IrYut8109624f's named input1, mapped to
// compiled AI node26. Spell81096235 includes enrage_cast presentation and a
// dark_procession branch that selects players and applies damage impulse
// 81096440 through event81096422. A native trial displayed Liturgy of Ruin
// and killed the unassisted player at expiry; do not add a second server hit.
// Successful boss defeat must still be checked for cast cancellation.
const crotasEndCouncilSongTemper uint32 = 0x06434647

// Names, indices, selectors and policy rows come from registered scenario
// 8108e004/configs8108e2b2..b8. Counts and finite cleanup cohorts are reconstructed
// policy, not lengths of the squad template's candidate arrays.
var crotasEndCouncilOpeningGuards = []indexedRaidPopulation{
	{11, missionPopulation{"sq_intro_acolytes[0]", 2, 0, 8, 7}},
	{12, missionPopulation{"sq_intro_acolytes[1]", 2, 0, 9, 8}},
	{13, missionPopulation{"sq_intro_acolytes[2]", 2, 0, 10, 9}},
	{14, missionPopulation{"sq_intro_acolytes[3]", 2, 0, 11, 10}},
	{15, missionPopulation{"sq_intro_knight_1", 1, 0, 6, 5}},
	{16, missionPopulation{"sq_intro_knight_2", 1, 0, 7, 6}},
	{17, missionPopulation{"sq_top_cleaver_left", 1, 1, 1, 0}},
	{18, missionPopulation{"sq_top_cleaver_right", 1, 1, 2, 1}},
	{21, missionPopulation{"sq_left_acolytes_1", 2, 2, 4, 3}},
	{22, missionPopulation{"sq_left_acolytes_2", 2, 2, 5, 4}},
	{23, missionPopulation{"sq_left_cleaver_1", 1, 2, 2, 1}},
	{24, missionPopulation{"sq_left_cleaver_2", 1, 2, 2, 1}},
	{25, missionPopulation{"sq_right_acolytes_1", 2, 3, 2, 1}},
	{26, missionPopulation{"sq_right_acolytes_2", 2, 3, 4, 3}},
	{29, missionPopulation{"sq_right_cleaver_1", 1, 3, 3, 2}},
	{30, missionPopulation{"sq_right_cleaver_2", 1, 3, 3, 2}},
	{49, missionPopulation{"sq_intro_boomer_1", 1, 0, 5, 4}},
	{50, missionPopulation{"sq_intro_boomer_2", 1, 0, 4, 3}},
	{51, missionPopulation{"sq_boss_knight_1", 1, 6, 2, 1}},
	{52, missionPopulation{"sq_boss_knight_2", 1, 6, 2, 1}},
}

var crotasEndCouncilHallGuards = [2][]indexedRaidPopulation{
	{
		{31, missionPopulation{"sq_left_hall_acolytes_1", 2, 4, 1, 0}},
		{32, missionPopulation{"sq_left_hall_acolytes_2", 2, 4, 4, 3}},
		{33, missionPopulation{"sq_left_hall_knight", 1, 4, 2, 1}},
		{34, missionPopulation{"sq_left_hall_cleaver_1", 1, 4, 3, 2}},
		{35, missionPopulation{"sq_left_hall_cleaver_2", 1, 4, 3, 2}},
	},
	{
		{38, missionPopulation{"sq_right_hall_acolytes_1", 2, 5, 1, 0}},
		{39, missionPopulation{"sq_right_hall_acolytes_2", 2, 5, 4, 3}},
		{40, missionPopulation{"sq_right_hall_knight", 1, 5, 2, 1}},
		{41, missionPopulation{"sq_right_hall_cleaver_1", 1, 5, 3, 2}},
		{42, missionPopulation{"sq_right_hall_cleaver_2", 1, 5, 3, 2}},
	},
}

func councilGuards(groups []indexedRaidPopulation, clear bool) []storySensorCommand {
	populations := make([]missionPopulation, 0, len(groups))
	for _, group := range groups {
		population := group.missionPopulation
		if clear {
			population.Count = 0
		}
		populations = append(populations, population)
	}
	return missionPopulationCommands(crotasEndCouncilRegistry, populations...)
}

func crotasEndCouncilPrepare() []storySensorCommand {
	commands := []storySensorCommand{
		{Role: 1, Registry: crotasEndCouncilRegistry, Name: "of_invulnerable", Family: 33,
			State: ObjectFilterState{Predicates: []ObjectFilterPredicate{
				ActorFilterPredicate{Actor: SensorReference{crotasEndCouncilRegistry, 2, 37}},
			}}},
		{Role: 1, Registry: crotasEndCouncilRegistry, Name: "ho_invulnerable", Family: 24,
			State: HolderSensorState{Filter: SensorReference{crotasEndCouncilRegistry, 33, 61}}},
	}
	for _, name := range []string{"pt_start_encounter", "pt_left_hall", "pt_right_hall"} {
		commands = append(commands, storySensorCommand{Role: 1, Registry: crotasEndCouncilRegistry,
			Name: name, Family: 29, State: TriggerInitialState{Enabled: true}})
	}
	return commands
}

func crotasEndCouncilPopulation(name string) ([]storySensorCommand, bool) {
	switch name {
	case "council-song-start", "council-boss-retire":
		// Enabled is an allocation demand, not just command execution permission:
		// native00256e30 calls00256d04 when no actor is bound. Preparation and
		// defeated-boss cleanup must retire this cell rather than create a boss
		// independently of sq_boss's encounter population.
		return []storySensorCommand{{Role: 1, Registry: crotasEndCouncilRegistry,
			Name: "sq_boss__cell_1", Family: 2,
			State: ActorSensorState{Enabled: name == "council-song-start", Commands: &ActorCommandChanges{
				Entries: []*ActorCommand{{Key: ActorToggleCommand{
					NameHash: crotasEndCouncilSongTemper, Enabled: name == "council-song-start"},
					Value: ActorEmptyValue{Schema: 0x808007b3}}},
			}}}}, true
	case "council-prepare":
		return crotasEndCouncilPrepare(), true
	case "council-opening":
		commands := councilGuards(crotasEndCouncilOpeningGuards, false)
		commands = append(commands, missionPopulationCommands(crotasEndCouncilRegistry,
			missionPopulation{"sq_left_wizard", 1, 2, 3, 2},
			missionPopulation{"sq_right_wizard", 1, 3, 5, 4})...)
		// The actor config8108e2bd binds sq_boss, but dynamic quota does
		// not adopt that named actor. Requesting both creates two Ir Yuts.
		commands = append(commands,
			storySensorCommand{Role: 1, Registry: crotasEndCouncilRegistry,
				Name: "sq_boss", Family: 1, Restart: true,
				State: fixedActorSquadState(SensorReference{crotasEndCouncilRegistry, 3, 6}, 1, 0)},
			storySensorCommand{Role: 1, Registry: crotasEndCouncilRegistry,
				Name: "sq_boss__cell_1", Family: 2, Restart: true,
				State: ActorSensorState{Enabled: true}})
		return commands, true
	case "council-vulnerable":
		return []storySensorCommand{{Role: 1, Registry: crotasEndCouncilRegistry, Name: "ho_invulnerable", Family: 24,
			State: HolderSensorState{Filter: nullSensorReference()}}}, true
	case "council-boss-cleared":
		return missionPopulationCommands(crotasEndCouncilRegistry, missionPopulation{Name: "sq_boss"}), true
	case "council-cleared":
		commands := councilGuards(crotasEndCouncilOpeningGuards, true)
		for _, groups := range crotasEndCouncilHallGuards {
			commands = append(commands, councilGuards(groups, true)...)
		}
		commands = append(commands, missionPopulationCommands(crotasEndCouncilRegistry,
			missionPopulation{Name: "sq_left_wizard"}, missionPopulation{Name: "sq_right_wizard"},
			missionPopulation{Name: "sq_turret_left"}, missionPopulation{Name: "sq_turret_right"}, missionPopulation{Name: "sq_boss"})...)
		return commands, true
	}
	for side, label := range []string{"left", "right"} {
		if name == fmt.Sprintf("council-hall-%d", side) {
			return councilGuards(crotasEndCouncilHallGuards[side], false), true
		}
		if name == fmt.Sprintf("council-wizard-cleared-%d", side) {
			return missionPopulationCommands(crotasEndCouncilRegistry, missionPopulation{Name: "sq_" + label + "_wizard"}), true
		}
		if name == fmt.Sprintf("council-shrieker-%d", side) || name == fmt.Sprintf("council-shrieker-cleared-%d", side) {
			count := int16(1)
			if strings.Contains(name, "-cleared-") {
				count = 0
			}
			// These stationary authored turrets have no matching AI route row.
			// Spawn their own template; do not assign Ir Yût's movement policy.
			return []storySensorCommand{{Role: 1, Registry: crotasEndCouncilRegistry,
				Name: "sq_turret_" + label, Family: 1, Restart: count > 0,
				State: SquadSensorState{DesiredMemberCounts: resourcePointer([]int16{count})}}}, true
		}
	}
	groups := append([]indexedRaidPopulation(nil), crotasEndCouncilOpeningGuards...)
	for _, hall := range crotasEndCouncilHallGuards {
		groups = append(groups, hall...)
	}
	for _, group := range groups {
		if name == fmt.Sprintf("council-guard-cleared-%d", group.Index) {
			return missionPopulationCommands(crotasEndCouncilRegistry, missionPopulation{Name: group.Name}), true
		}
	}
	return nil, false
}

func (a *activityInstance) crotasEndCouncilDevices(name string) ([]storySensorCommand, bool, error) {
	var target float32
	switch name {
	case "council-barriers-close":
		target = raidShieldVisible
	case "council-barriers-open":
		target = raidShieldHidden
	default:
		return nil, false, nil
	}
	// Both global barriers embed the same shield-visibility device810b107d
	// as the Hall barriers; position_on enables their authored collision.
	var commands []storySensorCommand
	for index, controller := range []string{"barriers.o_side_barrier", "barriers.o_window_barrier"} {
		rows, err := a.raidDevice(raidDeviceCommand{crotasEndScenarioRegistry, 8 + index, controller, target})
		if err != nil {
			return nil, true, err
		}
		commands = append(commands, rows...)
	}
	return commands, true, nil
}

func (a *activityInstance) crotasEndCouncilSense(ctx context.Context, update StorySenseUpdate) error {
	for _, record := range update.Records {
		if record.Sensor.Key != crotasEndCouncilRegistry || record.Sensor.Variant != 1 {
			continue
		}
		data, ok := a.crotasEndSquadStateData(record)
		if !ok {
			continue
		}
		kind := "guard"
		switch record.Sensor.Index {
		case 19, 27:
			kind = "wizard"
			data["side"] = (record.Sensor.Index - 19) / 8
		case 53, 55:
			kind = "shrieker"
			data["side"] = (record.Sensor.Index - 53) / 2
		case 36:
			// This squad routes the fixed actor and has no dynamic quota.
			// Exhaustion/retirement is not proof that Ir Yut was killed.
			continue
		}
		data["index"] = record.Sensor.Index
		data["epoch"] = a.game.Snapshot().State["sceneEpoch"]
		data["atUnixMilli"] = time.Now().UnixMilli()
		if err := a.game.Dispatch(ctx, game.Event{
			ID:   a.crotasEndObservationID(fmt.Sprintf("council/%d/%d", record.Sensor.Index, record.Sequence)),
			Type: "raid.council." + kind, Data: data,
		}); err != nil {
			return err
		}
	}
	return a.drain(ctx)
}
