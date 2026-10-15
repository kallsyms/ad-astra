package bap

import "maps"

// Native00256e30 publishes the actor generation before testing Enabled. The
// client may acknowledge that identity while disabled and omit it from every
// later vitality delta. Retain identity only, never a vitality or death witness.
type nativeActorGeneration struct {
	Generation          uint32
	AuthorityGeneration uint32
}

type committedActorSenseKey struct {
	Sensor      StorySensorKey
	Sequence    uint32
	RecordIndex int
}

type committedActorGeneration struct {
	Proof    nativeActorGeneration
	HasProof bool
}

// A received matching seed, rather than planned authority, establishes a new
// actor sequence domain. Unseeded deltas cannot advance its raw highwater and
// prevent the later cold seed from being accepted.
func (core *selectedAccountCore) admitActorSenseSequence(record StorySenseRecord, demand ActorSensorState) bool {
	if record.Sequence == 0 {
		return false
	}
	proof, known := core.actorGenerationProofs[record.Sensor]
	current := known && proof.AuthorityGeneration == *demand.Generation && proof.Generation == *demand.Generation
	if generation, present := record.NativeFields[0]; present {
		if generation > 0x7fffffff || generation != uint64(*demand.Generation) {
			return false
		}
		if !current {
			return true
		}
	} else if !current {
		return false
	}
	previous, exists := core.Senses[record.Sensor]
	return !exists || record.Sequence > previous.Sequence
}

// Called only after whole-batch resource ownership and sequence admission.
// Disabled authority is intentional: it can receive the native cold identity,
// but actorVitalityData still refuses gameplay observations until enabled.
func (core *selectedAccountCore) noteCommittedActorSense(record StorySenseRecord, recordIndex int) {
	if record.Sensor.Variant != 2 || record.Sequence == 0 || !core.Published {
		return
	}
	demand, owned := core.MissionAuthority[record.Sensor].(ActorSensorState)
	core.invalidateActorSenseGeneration(record.Sensor, demand)
	if !owned || demand.Generation == nil {
		return
	}
	if generation, present := record.NativeFields[0]; present {
		if generation > 0x7fffffff || generation != uint64(*demand.Generation) {
			return
		}
		if core.actorGenerationProofs == nil {
			core.actorGenerationProofs = map[StorySensorKey]nativeActorGeneration{}
		}
		core.actorGenerationProofs[record.Sensor] = nativeActorGeneration{
			Generation: uint32(generation), AuthorityGeneration: *demand.Generation,
		}
	}
	if core.freshActorSenseGenerations == nil {
		core.freshActorSenseGenerations = map[committedActorSenseKey]committedActorGeneration{}
	}
	proof, known := core.actorGenerationProofs[record.Sensor]
	core.freshActorSenseGenerations[committedActorSenseKey{record.Sensor, record.Sequence, recordIndex}] = committedActorGeneration{Proof: proof, HasProof: known}
}

func (core *selectedAccountCore) invalidateActorSenseGeneration(key StorySensorKey, authority missionSensorState) {
	proof, exists := core.actorGenerationProofs[key]
	if !exists {
		return
	}
	demand, actor := authority.(ActorSensorState)
	if actor && demand.Generation != nil && *demand.Generation == proof.AuthorityGeneration {
		return
	}
	// Preserve raw received data. A changed/restarted authority invalidates
	// identity; only a matching native seed can acknowledge the new lifetime.
	delete(core.actorGenerationProofs, key)
	for committed := range core.freshActorSenseGenerations {
		if committed.Sensor == key {
			delete(core.freshActorSenseGenerations, committed)
		}
	}
}

func (core *selectedAccountCore) committedStrikeActorSenses(update StorySenseUpdate, authority map[StorySensorKey]missionSensorState) map[committedActorSenseKey]StorySenseRecord {
	result := map[committedActorSenseKey]StorySenseRecord{}
	for recordIndex, record := range update.Records {
		// A rejected pre-seed delta can share the later seed's sequence.
		// Its position must not consume that accepted record's identity.
		key := committedActorSenseKey{record.Sensor, record.Sequence, recordIndex}
		committed, fresh := core.freshActorSenseGenerations[key]
		if record.Sensor.Variant != 2 || record.Sequence == 0 || !fresh {
			continue
		}
		delete(core.freshActorSenseGenerations, key)
		demand, owned := authority[record.Sensor].(ActorSensorState)
		proof := committed.Proof
		if !core.Published || !owned || demand.Generation == nil || !committed.HasProof ||
			*demand.Generation != proof.AuthorityGeneration || proof.Generation != proof.AuthorityGeneration {
			continue
		}
		if _, present := record.NativeFields[0]; !present {
			// Project only received identity onto this fresh delta. Omitted
			// body/shield/retirement fields stay omitted, including defaults.
			record.NativeFields = maps.Clone(record.NativeFields)
			if record.NativeFields == nil {
				record.NativeFields = map[int]uint64{}
			}
			record.NativeFields[0] = uint64(proof.Generation)
		}
		result[key] = record
	}
	return result
}
