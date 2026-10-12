package bap

import (
	"context"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const crotasEndHallRegistry uint32 = 0xd60047f1

// The three placed devices share entity8108e385, with distinct authored
// destination bindings hall_barrier_01, hall_barrier_02, and hall_door.
// The two barriers forward their position to shield_visibility on device
// 810b107d; unlike the ordinary chest door, position_on enables collision.
func crotasEndHallPrepare() []storySensorCommand {
	commands := []storySensorCommand{}

	for _, name := range []string{"pt_enc_start", "pt_enc_end", "pt_door"} {
		commands = append(commands, storySensorCommand{Role: 1, Registry: crotasEndHallRegistry,
			Name: name, Family: 29, State: TriggerInitialState{Enabled: true}})
	}
	commands = append(commands, storySensorCommand{Role: 1, Registry: crotasEndHallRegistry,
		Name: "no_chest", Family: 4, State: ObjectInitialState{Enabled: true}})
	return commands
}

func crotasEndHallPopulation(name string) ([]storySensorCommand, bool) {
	if name == "hall-prepare" {
		return crotasEndHallPrepare(), true
	}
	if name == "hall-opening" {
		return missionPopulationCommands(crotasEndHallRegistry,
			missionPopulation{"sq_turret[0]", 1, 4, 1, 0}, missionPopulation{"sq_turret[1]", 1, 5, 1, 0},
			missionPopulation{"sq_thrall[0]", 4, 4, 1, 0}, missionPopulation{"sq_thrall[1]", 4, 5, 1, 0},
			missionPopulation{"sq_exploder[0]", 1, 4, 1, 0}, missionPopulation{"sq_exploder[1]", 1, 5, 1, 0}), true
	}
	for index := range 2 {
		if name == fmt.Sprintf("hall-shrieker-cleared-%d", index) {
			return missionPopulationCommands(crotasEndHallRegistry, missionPopulation{Name: fmt.Sprintf("sq_turret[%d]", index)}), true
		}
	}
	return nil, false
}

func (a *activityInstance) crotasEndHallSense(ctx context.Context, update StorySenseUpdate) error {
	for _, record := range update.Records {
		if record.Sensor.Key != crotasEndHallRegistry || record.Sensor.Variant != 1 || record.Sensor.Index < 6 || record.Sensor.Index > 7 {
			continue
		}
		data, ok := a.crotasEndSquadStateData(record)
		if !ok {
			continue
		}
		data["side"] = record.Sensor.Index - 6
		data["epoch"] = a.game.Snapshot().State["sceneEpoch"]
		data["atUnixMilli"] = time.Now().UnixMilli()
		if err := a.game.Dispatch(ctx, game.Event{
			ID:   a.crotasEndObservationID(fmt.Sprintf("hall/%d/%d", record.Sensor.Index, record.Sequence)),
			Type: "raid.hall.shrieker", Data: data,
		}); err != nil {
			return err
		}
	}
	return a.drain(ctx)
}

type raidDeviceCommand struct {
	Registry uint32
	Index    int
	Name     string
	Target   float32
}

// Device810b107d selects vis/position_on above 0.45 (native005bade8).
// Hall collision810b0869 and Council collision8108e481/485 are bound to
// that state. These are visibility targets, not generic door-open amounts.
const (
	raidShieldHidden  float32 = 0
	raidShieldVisible float32 = 1
)

var crotasEndHallDevices = map[string]raidDeviceCommand{
	"bridge-exit-open":     {crotasEndScenarioRegistry, 26, "raid1_lens_bridge_phase.no_exit_door", 1},
	"hall-barrier-close-0": {crotasEndHallRegistry, 0, "no_wall_device_1", raidShieldVisible},
	"hall-barrier-close-1": {crotasEndHallRegistry, 1, "no_wall_device_2", raidShieldVisible},
	"hall-barrier-open-0":  {crotasEndHallRegistry, 0, "no_wall_device_1", raidShieldHidden},
	"hall-barrier-open-1":  {crotasEndHallRegistry, 1, "no_wall_device_2", raidShieldHidden},
	"hall-chest-open":      {crotasEndHallRegistry, 2, "no_door_device", 1},
	"hall-chest-close":     {crotasEndHallRegistry, 2, "no_door_device", 0},
}

func (a *activityInstance) raidDevice(command raidDeviceCommand) ([]storySensorCommand, error) {
	s := a.sockets[0]
	if s == nil || s.closed.Load() {
		return nil, errStoryStreamPending
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.selectedCore == nil {
		return nil, errStoryStreamPending
	}
	key := StorySensorKey{command.Registry, 4, command.Index}
	state, _ := s.selectedCore.MissionAuthority[key].(ObjectInitialState)
	state.Enabled = true
	state, err := state.withDeviceTargets([3]*float32{resourcePointer(float32(1)), nil, &command.Target})
	if err != nil {
		return nil, err
	}
	return []storySensorCommand{{Role: 1, Registry: command.Registry, Family: 4, Name: command.Name, State: state}}, nil
}
