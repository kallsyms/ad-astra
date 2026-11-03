package bap

import (
	"encoding/binary"
	"fmt"
	"hash/fnv"
	"math"
	"slices"
)

// A candidate-scoring seed belongs to this admitted stream, sensor and spawn
// generation. It is deterministic for retries, independent of wall-clock time
// and historical captures, and changes for a new mission, while a replacement connection retains it.
func (core *selectedAccountCore) missionSpawnSeed(key StorySensorKey, generation uint32) uint32 {
	var data [24]byte
	binary.BigEndian.PutUint64(data[:8], core.MissionSeed)
	binary.BigEndian.PutUint32(data[8:12], key.Key)
	binary.BigEndian.PutUint32(data[12:16], uint32(key.Variant))
	binary.BigEndian.PutUint32(data[16:20], uint32(key.Index))
	binary.BigEndian.PutUint32(data[20:], generation)
	h := fnv.New32a()
	_, _ = h.Write(data[:])
	return h.Sum32()
}
func (core *selectedAccountCore) applyGuardianCommand(command storySensorCommand, clock uint32) (StorySensorKey, missionSensorApplication, error) {
	key, err := command.sensorKey("guardian")
	if err != nil {
		return key, missionSensorApplication{}, err
	}
	return core.applyMissionSensorCommand(key, command.State, command.Restart, clock, command.Cinematic)
}

func (core *selectedAccountCore) applyMissionSensorCommand(key StorySensorKey, nextState missionSensorState, restart bool, clock uint32, cinematic ...cinematicCommandIntent) (StorySensorKey, missionSensorApplication, error) {
	if nextState == nil {
		return key, missionSensorApplication{}, fmt.Errorf("mission command has no state")
	}
	intent := cinematicUnchanged
	if len(cinematic) == 1 {
		intent = cinematic[0]
	} else if len(cinematic) > 1 {
		return key, missionSensorApplication{}, fmt.Errorf("multiple cinematic intents")
	}
	if intent > cinematicClear {
		return key, missionSensorApplication{}, fmt.Errorf("unsupported cinematic intent")
	}
	if _, cinematicState := nextState.(CinematicSensorState); intent != cinematicUnchanged && !cinematicState {
		return key, missionSensorApplication{}, fmt.Errorf("cinematic intent requires cinematic authority")
	}
	previous := core.MissionAuthority[key]
	var state missionSensorState
	var cinematicPhase *cinematicLifecycle
	publication := nextState
	switch next := nextState.(type) {
	case ActivityLifetimeState:
		old, exists := previous.(ActivityLifetimeState)
		// Commands advance the retained lifetime. Across 200 full records in
		// five captures, +4c4 changes only when a new Initial lifetime replaces
		// the preceding one; startup and later phase publications retain it.
		// Its application meaning remains unknown. This inheritance is separate
		// from restoring a full authoritative snapshot or creating a lifetime.
		if exists && next.Phase != ActivityLifetimeInitial {
			next.Unknown4C4 = old.Unknown4C4
		}
		state, publication = next, next
	case SequenceSensorState:
		old, exists := previous.(SequenceSensorState)
		if next.Marker == SequenceStoppedMarker {
			next.StartTick = -1
			if next.Arguments == nil {
				next.Arguments = old.Arguments
			}
		} else if exists && old.Marker == next.Marker {
			next.StartTick = old.StartTick
		} else {
			next.StartTick = int32(clock)
		}
		state = next
		publication = next
	case TriggerInitialState:
		if next.Enabled {
			next.ActivationTick = int32(clock)
		}
		state = next
		publication = next
	case ObjectInitialState:
		old, exists := previous.(ObjectInitialState)
		next.Generation = old.Generation
		// Managed objects (definition+68) retain an existing entity when merely
		// disabled. Native002151d0 retires it through00215104 only when this
		// generation advances. Explicit Restart also supports a disabled final
		// state, so an earned carry deposit can consume the old attachment.
		if generation, reset := core.checkpointObjectGenerations[key]; !exists && reset {
			// This first state, including a disabled constructor or a later-phase
			// enable, consumes the allocation already frozen for this reset.
			if generation <= 0 {
				return key, missionSensorApplication{}, fmt.Errorf("invalid checkpoint object generation")
			}
			next.Generation = generation
		} else if restart || ((!exists || !old.Enabled) && next.Enabled) {
			if old.Generation < 0 || old.Generation == math.MaxInt32 {
				return key, missionSensorApplication{}, fmt.Errorf("object generation exhausted or invalid")
			}
			next.Generation++
		}
		state = next
		publication = next
	case PerformanceSensorState:
		old, _ := previous.(PerformanceSensorState)
		if next.Command != nil {
			generation := int32(1)
			if old.Command != nil {
				generation = old.Command.Generation + 1
			}
			next.Command = &PerformanceCommand{Task: next.Command.Task, State: next.Command.State, Generation: generation}
		}
		publication = next
		if next.Command == nil {
			next.Command = old.Command
		}
		if next.Arguments == nil {
			next.Arguments = old.Arguments
		}
		state = next
	case PlayerObjectiveState:
		old, exists := previous.(PlayerObjectiveState)
		if next.OmitPhase && exists {
			next.Phase = old.Phase
			next.OmitPhase = old.OmitPhase
		}
		if next.Completed == nil {
			next.Completed = old.Completed
		}
		if next.Required == nil {
			next.Required = old.Required
		}
		if next.ProgressSource == nil {
			next.ProgressSource = old.ProgressSource
		}
		if next.Unknown04 == nil {
			next.Unknown04 = old.Unknown04
		}
		if next.Waypoints == nil {
			next.Waypoints = old.Waypoints
		}
		if next.Unknown0C == nil {
			next.Unknown0C = old.Unknown0C
		}
		if next.Timer == nil {
			next.Timer = old.Timer
		}
		if next.ShowTimer == nil {
			next.ShowTimer = old.ShowTimer
		}
		if next.PlayerMask == nil {
			next.PlayerMask = old.PlayerMask
		}
		if next.ObjectiveCount == nil {
			next.ObjectiveCount = old.ObjectiveCount
		}
		if next.Unknown2C8 == nil {
			next.Unknown2C8 = old.Unknown2C8
		}
		if next.Unknown2CC == nil {
			next.Unknown2CC = old.Unknown2CC
		}
		if next.Unknown2D4 == nil {
			next.Unknown2D4 = old.Unknown2D4
		}
		if next.Unknown2DC == nil {
			next.Unknown2DC = old.Unknown2DC
		}
		if next.Unknown2E0 == nil {
			next.Unknown2E0 = old.Unknown2E0
		}
		state = next
	case NewUserExperienceState:
		old, _ := previous.(NewUserExperienceState)
		delta := next
		next.Entries, next.inactiveEntries = retainOptionalEntries(old.Entries, old.inactiveEntries, next.Entries, 32)
		next.Unknown284, next.inactiveUnknown284 = retainOptionalEntries(old.Unknown284, old.inactiveUnknown284, next.Unknown284, 16)
		delta.Entries = publishActivatedEntries(old.Entries, delta.Entries, next.Entries)
		delta.Unknown284 = publishActivatedEntries(old.Unknown284, delta.Unknown284, next.Unknown284)
		publication, state = delta, next
	case CinematicSensorState:
		old, _ := previous.(CinematicSensorState)
		switch intent {
		case cinematicStart:
			phase := core.cinematicLifecycle[key]
			if phase == cinematicPlaying || phase == cinematicStopping || old.Unknown08 || !next.Unknown08 {
				return key, missionSensorApplication{}, fmt.Errorf("cinematic start requires stop/drain before another command")
			}
			if clock > math.MaxInt32 {
				return key, missionSensorApplication{}, fmt.Errorf("cinematic clock exceeds signed range")
			}
			next.Unknown00 = int32(clock)
			next.Revision = cinematicCommandRevision(old.Revision, next.Revision)
			cinematicPhase = resourcePointer(cinematicPlaying)
		case cinematicStop:
			if next.Unknown08 {
				return key, missionSensorApplication{}, fmt.Errorf("cinematic stop requires playback false")
			}
			next.Revision = cinematicCommandRevision(old.Revision, next.Revision)
			next.Unknown00 = old.Unknown00
			next.Unknown18 = []uint64{core.Join.Identity.CharacterKey}
			cinematicPhase = resourcePointer(cinematicStopping)
		case cinematicClear:
			if next.Unknown08 {
				return key, missionSensorApplication{}, fmt.Errorf("cinematic clear requires playback false")
			}
			next.Revision = cinematicCommandRevision(old.Revision, next.Revision)
			next.Unknown00 = 0
			cinematicPhase = resourcePointer(cinematicRetired)
		case cinematicUnchanged:
		default:
			return key, missionSensorApplication{}, fmt.Errorf("unsupported cinematic intent")
		}
		state = next
		publication = next
	case PassengerSensorState:
		old, exists := previous.(PassengerSensorState)
		if !exists {
			// Creation starts detached, as in the earlier full Blast snapshot
			// and the checkpoint constructor. Map absence is not an attachment;
			// Go's zero SensorReference is not the native null reference.
			old = core.preservePassengerSenseLifetime(key, initialPassengerSensorState()).(PassengerSensorState)
		}
		next.initialSense = old.initialSense
		next.Unknown00 = old.Unknown00
		if old.Actor != next.Actor || restart {
			next.Unknown00++
		}
		state = next
		publication = next
	case SquadSensorState:
		old, _ := previous.(SquadSensorState)
		if restart {
			generation := uint32(1)
			if old.Generation != nil {
				generation = *old.Generation + 1
			}
			next.Generation = &generation
			next.SpawnSeed = resourcePointer(core.missionSpawnSeed(key, generation))
		}
		publication = next
		state = mergeSquadSensorState(old, next)
	case ActorSensorState:
		old, _ := previous.(ActorSensorState)
		// Generation belongs to actor activation, not an unrelated route or
		// cohort command. Publish it only when this command restarts the actor.
		next.Generation = nil
		if restart {
			generation := uint32(1)
			if old.Generation != nil {
				generation = *old.Generation + 1
			}
			next.Generation = &generation
		}
		if next.Route == nil && restart && old.Route != nil &&
			old.Route.Unknown00 == 0 && actorRouteHasInputs(*old.Route) {
			// A legacy retained configuration with marker0 would match the
			// generation-reset native cache. Publish its initialized marker.
			next.Route = old.Route
		}
		if next.Route != nil {
			route, err := normalizeActorRoute(old.Route, *next.Route)
			if err != nil {
				return key, missionSensorApplication{}, err
			}
			next.Route = &route
		}
		if next.Commands != nil {
			commands := *next.Commands
			commands.Revision = 1
			if old.Commands != nil {
				commands.Revision = old.Commands.Revision + 1
			}
			next.Commands = &commands
		}
		if next.Passengers != nil {
			passengers := *next.Passengers
			if old.Passengers != nil {
				passengers.Generation = old.Passengers.Generation
			}
			if len(passengers.Squads) != 0 {
				passengers.Generation++
			}
			next.Passengers = &passengers
		}
		publication = next
		if next.Generation == nil {
			next.Generation = old.Generation
		}
		if next.Route == nil {
			next.Route = old.Route
		}
		if next.Commands == nil {
			next.Commands = old.Commands
		} else if old.Commands != nil {
			commands := retainActorCommandEntries(*old.Commands, *next.Commands)
			// A reset client has no inactive tail. When count grows, publish
			// newly active retained slots explicitly; ordinary active-slot
			// omissions still remain sparse on the wire.
			delta := publication.(ActorSensorState)
			changes := *delta.Commands
			changes.Entries = publishActivatedEntries(old.Commands.Entries, changes.Entries, commands.Entries)
			delta.Commands = &changes
			publication = delta
			next.Commands = &commands
		}
		if next.Passengers == nil {
			next.Passengers = old.Passengers
		}
		state = next
	default:
		state = next
	}
	if previous == nil {
		// No retained authority is available yet. Publish every resolved field
		// used for the initial state; omitted unknowns remain native defaults.
		publication = state
	}
	if _, err := publication.record(false); err != nil {
		return key, missionSensorApplication{}, err
	}
	if _, err := state.record(false); err != nil {
		return key, missionSensorApplication{}, err
	}
	core.retainMissionSensorState(key, state)
	if cinematicPhase != nil {
		core.setCinematicLifecycle(key, *cinematicPhase)
	}
	return key, missionSensorApplication{Retained: state, Publication: publication}, nil
}

// Native schema traversal (00e30738) skips absent slots without clearing their
// storage, including the inactive tail of a counted array. A new revision only
// changes how the consumer starts executing that retained vector. Explicit
// type38 commands, including ActorEmptyCommand, replace a slot instead.
func retainActorCommandEntries(old, next ActorCommandChanges) ActorCommandChanges {
	next.Entries, next.inactiveEntries = retainOptionalEntries(old.Entries, old.inactiveEntries, next.Entries, 32)
	return next
}

// Count is independent of native backing storage: absence preserves a slot,
// while a present value (including an explicit empty selection) replaces it.
// Invalid counts are left to the typed record validator without indexing them.
func retainOptionalEntries[T any](old, inactive, next []*T, capacity int) ([]*T, []*T) {
	if len(next) > capacity || len(old) > capacity {
		return next, nil
	}
	entries := make([]*T, capacity)
	copy(entries, old)
	copy(entries[len(old):], inactive)
	for index, entry := range next {
		if entry != nil {
			entries[index] = entry
		}
	}
	count := len(next)
	return entries[:count:count], entries[count:capacity:capacity]
}

// A client reset reconstructs active slots only. Republish retained slots when
// growth activates them so continuous and reset clients converge, while still
// omitting unchanged slots within the previous active count.
func publishActivatedEntries[T any](old, delta, retained []*T) []*T {
	result := slices.Clone(delta)
	for index := len(old); index < len(result); index++ {
		result[index] = retained[index]
	}
	return result
}

func mergeSquadSensorState(old, next SquadSensorState) SquadSensorState {
	if next.AIObjective == nil {
		next.AIObjective = old.AIObjective
	}
	if next.Unknown08 == nil {
		next.Unknown08 = old.Unknown08
	}
	if next.Unknown10 == nil {
		next.Unknown10 = old.Unknown10
	}
	if next.DesiredMemberCounts == nil {
		next.DesiredMemberCounts = old.DesiredMemberCounts
	}
	if next.MemberSelection == nil {
		next.MemberSelection = old.MemberSelection
	}
	if next.Generation == nil {
		next.Generation = old.Generation
	}
	if next.SpawnSeed == nil {
		next.SpawnSeed = old.SpawnSeed
	}
	if next.Unknown4C == nil {
		next.Unknown4C = old.Unknown4C
	}
	if next.PlacementSource == nil {
		next.PlacementSource = old.PlacementSource
	}
	if next.Unknown58 == nil {
		next.Unknown58 = old.Unknown58
	}
	if next.Unknown60 == nil {
		next.Unknown60 = old.Unknown60
	}
	if next.Unknown64 == nil {
		next.Unknown64 = old.Unknown64
	}
	if next.Unknown68 == nil {
		next.Unknown68 = old.Unknown68
	}
	if next.ObjectiveAttachment == nil {
		next.ObjectiveAttachment = old.ObjectiveAttachment
	}
	if next.Unknown70 == nil {
		next.Unknown70 = old.Unknown70
	}
	if next.Unknown78 == nil {
		next.Unknown78 = old.Unknown78
	}
	return next
}
