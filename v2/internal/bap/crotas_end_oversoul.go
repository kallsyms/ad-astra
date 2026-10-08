package bap

import "time"

var crotasEndOversoulKey = StorySensorKey{crotasEndScenarioRegistry, 4, 3}

// The original raid gives approximately ten seconds to destroy the Oversoul.
// Its authored timer receives simulation ticks, not Unix milliseconds.
const crotasEndOversoulDuration = 10 * time.Second

func crotasEndOversoulCommands(name string) ([]storySensorCommand, bool) {
	object := func(enabled bool) storySensorCommand {
		return storySensorCommand{Role: 1, Registry: crotasEndScenarioRegistry,
			Name: "dark_lens.o_lens_attack", Family: 4, State: ObjectInitialState{Enabled: enabled}}
	}
	impact := func(enabled bool) storySensorCommand {
		var targets HolderTargets
		if enabled {
			targets = AllPlayerHolderTargets{}
		}
		return storySensorCommand{Role: 1, Registry: crotasEndFinaleRegistry,
			Name: "ho_meteor_impact", Family: 24,
			State: HolderSensorState{Filter: nullSensorReference(), Targets: targets}}
	}
	switch name {
	case "finale-oversoul-start":
		attack := object(true)
		attack.SampleObjectTimer = true
		attack.State = ObjectInitialState{Enabled: true, Arguments: []ObjectInitialArgument{{Timer: &ObjectTimerArgument{
			Enabled: true, Timer: missionCountdownState(int32(crotasEndOversoulDuration/sensorClockTick), 0),
		}}}}
		// An explicit disabled stage ensures a fresh generation even if a
		// previous native attack object survived its scene or owner handoff.
		return []storySensorCommand{object(false), impact(false), attack}, true
	case "finale-oversoul-clear":
		return []storySensorCommand{object(false), impact(false)}, true
	case "finale-oversoul-impact":
		// 8108e430 action0 waits one authored second, then00451260 dispatches
		// damage impulse8108e4a1. This is the real attack holder, not a reused
		// Bridge wipe effect or a server-synthesized player death statistic.
		return []storySensorCommand{object(false), impact(true)}, true
	}
	return nil, false
}

func (a *activityInstance) crotasEndOversoulSenseData(record StorySenseRecord) (map[string]any, bool) {
	if record.Sensor != crotasEndOversoulKey || record.Sequence == 0 {
		return nil, false
	}
	observed, ok := record.ObjectState()
	if !ok {
		return nil, false
	}
	s := a.sockets[0]
	if s == nil || s.closed.Load() {
		return nil, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.selectedCore == nil {
		return nil, false
	}
	demand, ok := s.selectedCore.MissionAuthority[record.Sensor].(ObjectInitialState)
	if !ok || !demand.Enabled || demand.Generation <= 0 {
		return nil, false
	}
	return map[string]any{
		"sequence": record.Sequence, "generation": observed.Generation,
		"authorityGeneration": demand.Generation, "hasLiveEntity": observed.HasLiveEntity,
	}, true
}
