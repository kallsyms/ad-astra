package bap

import (
	"slices"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestSummoningPitsAuthoredProjectionAndCheckpoint(t *testing.T) {
	t.Parallel()
	spec := summoningPitsSpec()
	if _, err := spec.resolve(); err != nil {
		t.Fatal(err)
	}
	for _, capability := range game.SummoningPitsDefinition().Commands {
		if capability.Type != "objective.activate" && capability.Type != "encounter.activate" {
			continue
		}
		for _, name := range capability.Names {
			if projectAuthoredStrikeCommonCapability(t, spec, capability.Type, name) {
				continue
			}
			commands, err := summoningPitsEffects(game.Command{Type: capability.Type, Objective: name}, nil)
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			for _, command := range commands {
				if _, err := command.sensorKey("summoning-pits"); err != nil {
					t.Fatalf("%s: %v", name, err)
				}
				if command.PlayerTokens != nil || command.DeviceTargets != nil {
					continue
				}
				if _, err := command.State.record(false); err != nil {
					t.Fatalf("%s/%s: %v", name, command.Name, err)
				}
			}
		}
	}
	definition := summoningPitsDefinition()
	for name := range definition.Checkpoints.Scenes {
		if _, err := definition.Checkpoints.Generate(name); err != nil {
			t.Fatalf("checkpoint %s: %v", name, err)
		}
	}
	commands, err := summoningPitsBoss()
	if err != nil {
		t.Fatal(err)
	}
	if len(commands) != 2 || (*commands[0].State.(SquadSensorState).DesiredMemberCounts)[0] != 0 || !commands[1].State.(ActorSensorState).Enabled {
		t.Fatal("Phogoth must have one fixed actor, with no dynamic duplicate")
	}
}

func TestSummoningPitsColdCampingMonitorsAndOrdinaryRoutes(t *testing.T) {
	t.Parallel()
	policy := summoningPitsDefinition()
	scene, err := destinationPackageScene(policy.Catalog, 112)
	if err != nil {
		t.Fatal(err)
	}
	layout, err := destinationAdmissionLayout(scene)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: policy.Catalog, Selection: installedStrikeActivities[304].Selection,
		Role: SelectedAccountPrimaryStream, Definition: policy.Global, Admission: &layout}
	if _, err := core.buildDestinationSensorSnapshot(112, true, true); err != nil {
		t.Fatal("cold arena construction", err)
	}
	for _, index := range []int{63, 64} {
		monitor, present := core.MissionAuthority[StorySensorKey{summoningPitsArena, 28, index}].(PlayerMonitorState)
		if !present || monitor.Filter != nullSensorReference() {
			t.Fatal("cold constructor omitted the authored participant monitor", index, monitor)
		}
	}
	// These independent source identities/categories belong to ordinary
	// scenario80d4c07f, not its unused bounty or alternate reinforcement squads.
	for _, test := range []struct {
		effect     string
		index      int
		categories int
		selector   int32
		row        int32
	}{
		{"phogoth-anti-camp", 36, 2, 20, 16},
		{"phogoth-anti-camp-2", 37, 1, 20, 16},
		{"phogoth-anti-camp-upper", 40, 3, 21, 17},
	} {
		key := StorySensorKey{summoningPitsArena, 1, test.index}
		initial, present := core.MissionAuthority[key].(SquadSensorState)
		if !present || initial.DesiredMemberCounts == nil || slices.ContainsFunc(*initial.DesiredMemberCounts, func(n int16) bool { return n != 0 }) {
			t.Fatal("cold constructor activated camping without occupancy", key, initial)
		}
		commands, err := summoningPitsEffects(game.Command{Type: "encounter.activate", Objective: test.effect}, nil)
		if err != nil || len(commands) != 1 {
			t.Fatal("ordinary optional population projection", test.effect, err)
		}
		command := commands[0]
		resolved, err := command.sensorKey("summoning-pits")
		demand := command.State.(SquadSensorState)
		if err != nil || resolved != key || !command.Restart || demand.MemberSelection.CandidateSet != 0 ||
			len(*demand.DesiredMemberCounts) != test.categories || *demand.Unknown68 != test.selector ||
			*demand.ObjectiveAttachment != test.row || *demand.AIObjective != (SensorReference{summoningPitsArena, 3, 3}) {
			t.Fatal("ordinary population lost exact categories or authored routing", test.effect, command)
		}
	}
	for _, count := range []int32{0, 1, 2} {
		kind, data, accepted := authoredStrikeSenseData(StorySenseRecord{
			Sensor: StorySensorKey{summoningPitsArena, 28, 63}, Sequence: 1,
			NativeFields: map[int]uint64{0: uint64(min(count, 1)), 1: 1, 2: uint64(uint32(count) ^ 0x80000000), 3: 0x80000000},
		}, PlayerMonitorState{Filter: nullSensorReference()})
		if !accepted || kind != "monitor" || data["count"] != count {
			t.Fatal("actual monitor adapter changed native popcount semantics", kind, data, accepted)
		}
	}
}

func TestSummoningPitsOptionalLowerHallClearsAndArenaRetirement(t *testing.T) {
	t.Parallel()
	commands, err := summoningPitsEffects(game.Command{Type: "encounter.activate", Objective: "gate-open"},
		map[string]any{"travelCleared": map[string]any{"sq_lowerhall_bouncer01": true}})
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range commands {
		if command.Family != 1 {
			continue
		}
		demand := *command.State.(SquadSensorState).DesiredMemberCounts
		wantCleared := command.Name == "sq_lowerhall_bouncer01"
		if slices.ContainsFunc(demand, func(n int16) bool { return (n == 0) != wantCleared }) {
			t.Fatal("earned optional lower-hall clear was not retained", command.Name, demand)
		}
	}
	for _, effect := range []string{"phogoth-anti-camp-retire", "phogoth-chained", "phogoth-cleanup"} {
		commands, err := summoningPitsEffects(game.Command{Type: "encounter.activate", Objective: effect}, nil)
		if err != nil {
			t.Fatal(err)
		}
		retired := 0
		for _, command := range commands {
			if command.Name != "sq_anti_camp" && command.Name != "sq_anti_camp_2" && command.Name != "sq_anti_camp_upper" {
				continue
			}
			retired++
			state := command.State.(SquadSensorState)
			if !command.Restart || slices.ContainsFunc(*state.DesiredMemberCounts, func(n int16) bool { return n != 0 }) {
				t.Fatal("unload/new attempt/completion left old camping population", effect, command.Name)
			}
		}
		if retired != 3 {
			t.Fatal("retirement omitted authored camping group", effect, retired)
		}
	}
}

func TestSummoningPitsGateReentryDoesNotResurrectEarnedClears(t *testing.T) {
	t.Parallel()
	commands, err := summoningPitsRestoreGate(1, map[string]any{
		"clearedGroups": map[string]any{"sq_wave_right01": true},
	})
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, command := range commands {
		if command.Family != 1 {
			continue
		}
		seen[command.Name] = true
		demand := command.State.(SquadSensorState)
		active := command.Name == "sq_wave_right_sustain01"
		for _, count := range *demand.DesiredMemberCounts {
			if (count > 0) != active {
				t.Fatalf("reentry demand %s=%v, active=%v", command.Name, *demand.DesiredMemberCounts, active)
			}
		}
		if command.Restart != active {
			t.Fatalf("earned/other wave cohort generation changed: %s restart=%v", command.Name, command.Restart)
		}
	}
	if len(seen) != 8 || !seen["sq_wave_right_sustain01"] {
		t.Fatal("restoration omitted authored wave controllers", seen)
	}
}

func TestSummoningPitsEarnedGateMovesPhysicalChannelAndRetainsActivation(t *testing.T) {
	t.Parallel()
	scene, err := destinationPackageScene("summoning-pits", 96)
	if err != nil {
		t.Fatal(err)
	}
	_, initial, err := summoningPitsInitial(scene)
	if err != nil {
		t.Fatal(err)
	}
	key := StorySensorKey{summoningPitsGate, 4, 4}
	core := &selectedAccountCore{Catalog: "summoning-pits", MissionAuthority: map[StorySensorKey]missionSensorState{}}
	for _, command := range initial {
		if command.Name == "o_door_dummy" {
			core.MissionAuthority[key] = command.State
		}
	}
	commands, err := summoningPitsEffects(game.Command{Type: "encounter.activate", Objective: "gate-open"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range commands {
		if command.Name != "o_door_dummy" {
			continue
		}
		state, err := core.deviceTargetState(key, command.DeviceTargets)
		if err != nil {
			t.Fatal(err)
		}
		object := state.(ObjectInitialState)
		fields := object.Arguments[0].Fields
		// Native 005ba408 routes channel2 to physical005e4840; channel0
		// controls activation. Changing only activation left the real gate shut.
		if !object.Enabled || fields.Channel0Target != 1 || fields.Channel0Revision != 1 ||
			fields.Channel2Target != 1 || fields.Channel2Revision != 2 {
			t.Fatal("earned gate failed to move its retained physical device", fields)
		}
		return
	}
	t.Fatal("earned gate omitted its named map device")
}
