package bap

import "maps"

// nativeSquadGeneration retains identity evidence, never population/quota data.
// A sparse C06 may omit generation after the client has acknowledged a cohort.
type nativeSquadGeneration struct {
	Generation          uint32
	AuthorityGeneration uint32
	// Empty means an explicit native F1 generation. Passenger identity keeps
	// its different, independently audited source in a separate receipt map.
	Source string
}

type committedSquadSenseKey struct {
	Sensor      StorySensorKey
	Sequence    uint32
	RecordIndex int
}

type committedSquadGeneration struct {
	Proof    nativeSquadGeneration
	HasProof bool
}

// Family1 sequence numbers restart with a native cohort. Retained authority can
// advance before its frozen write succeeds, so it cannot reset a received
// sequence by itself. An explicit, matching native generation acknowledges the
// new cohort; sparse reports require that acknowledgement first.
func (core *selectedAccountCore) admitSenseSequence(record StorySenseRecord) bool {
	if record.Sensor == core.primaryPlayerSensorKey() && core.missionPlayerSequence != nil {
		return core.admitMissionPlayerSequence(record)
	}
	if demand, owned := core.MissionAuthority[record.Sensor].(ActorSensorState); record.Sensor.Variant == 2 && owned && demand.Generation != nil {
		return core.admitActorSenseSequence(record, demand)
	}
	if demand, owned := core.MissionAuthority[record.Sensor].(ObjectInitialState); record.Sensor.Variant == 4 && owned {
		tombAxe := core.Catalog == roiTombCatalog && record.Sensor == roiTombIronAxeKey
		_, plagueDestructible := roiPlagueRetiringDestructibles[record.Sensor]
		boundRestarts := tombAxe || (core.Catalog == roiPlagueCatalog && plagueDestructible) || core.roiRaidBoundObjectRestarts(record.Sensor)
		for _, argument := range demand.Arguments {
			if argument.Capture != nil || argument.ReportBoundEntity && boundRestarts {
				// F4 always supplies its generation. A current receiver seed can
				// establish a new sequence domain; stale generations cannot poison
				// that domain with a larger sequence from an earlier allocation.
				// Consumers still require whole-written authority before using it.
				if record.Sequence == 0 || demand.Generation <= 0 || record.State != demand.Generation {
					return false
				}
				previous, exists := core.Senses[record.Sensor]
				return !exists || previous.State != demand.Generation || record.Sequence > previous.Sequence
			}
		}
	}
	if demand, owned := core.MissionAuthority[record.Sensor].(SquadSensorState); record.Sensor.Variant == 1 && owned && demand.Generation != nil {
		observed, valid := record.SquadState()
		if !valid || record.Sequence == 0 {
			return false
		}
		proof, known := core.squadIdentityProof(record.Sensor, demand)
		current := known && proof.AuthorityGeneration == *demand.Generation && proof.Generation == *demand.Generation
		if observed.Generation != nil {
			if *observed.Generation != *demand.Generation {
				return false
			}
			if !current {
				// The first received seed establishes this cohort's sequence
				// domain, independently of an older raw sense's highwater.
				return true
			}
		} else if !current {
			// Queued pre-seed deltas must not prevent a later sequence-1
			// seed from being admitted, nor borrow generation from demand.
			return false
		}
	}
	previous, exists := core.Senses[record.Sensor]
	return !exists || record.Sequence > previous.Sequence
}

// Called only after whole-batch ownership validation and sequence admission.
func (core *selectedAccountCore) noteCommittedSquadSense(record StorySenseRecord, recordIndex int) {
	if record.Sensor.Variant != 1 || record.Sequence == 0 {
		return
	}
	demand, owned := core.MissionAuthority[record.Sensor].(SquadSensorState)
	core.invalidateSquadSenseGeneration(record.Sensor, demand)
	observed, valid := record.SquadState()
	if !valid {
		return
	}
	if owned && demand.Generation != nil && observed.Generation != nil {
		if *observed.Generation != *demand.Generation {
			return
		}
		if core.squadGenerationProofs == nil {
			core.squadGenerationProofs = map[StorySensorKey]nativeSquadGeneration{}
		}
		core.squadGenerationProofs[record.Sensor] = nativeSquadGeneration{
			Generation: *observed.Generation, AuthorityGeneration: *demand.Generation,
		}
	}
	if core.freshSquadSenseGenerations == nil {
		core.freshSquadSenseGenerations = map[committedSquadSenseKey]committedSquadGeneration{}
	}
	proof, known := core.squadIdentityProof(record.Sensor, demand)
	core.freshSquadSenseGenerations[committedSquadSenseKey{record.Sensor, record.Sequence, recordIndex}] = committedSquadGeneration{Proof: proof, HasProof: known}
}

func (core *selectedAccountCore) invalidateSquadSenseGeneration(key StorySensorKey, authority missionSensorState) {
	proof, exists := core.squadGenerationProofs[key]
	if !exists {
		return
	}
	demand, squad := authority.(SquadSensorState)
	if !squad || demand.Generation == nil || *demand.Generation != proof.AuthorityGeneration {
		// Preserve the last received raw sense. Planned authority and failed
		// writes do not establish a native lifetime; only its explicit seed
		// can replace this old cohort's sequence domain in admitSenseSequence.
		delete(core.squadGenerationProofs, key)
		for committed := range core.freshSquadSenseGenerations {
			if committed.Sensor == key {
				delete(core.freshSquadSenseGenerations, committed)
			}
		}
	}
}

// The caller has admitted the current scene/observation epoch. Consume only
// records newly committed from this C06 batch. The next batch replaces the
// freshness set, so a duplicate/old request cannot revive pre-respawn quota.
func (core *selectedAccountCore) committedStrikeSquadSenses(update StorySenseUpdate, authority map[StorySensorKey]missionSensorState) map[committedSquadSenseKey]StorySenseRecord {
	result := map[committedSquadSenseKey]StorySenseRecord{}
	for recordIndex, record := range update.Records {
		// A rejected old/preseed row can have the same sensor and sequence
		// as a later admitted seed. Keep its exact C06 position in the key so
		// it cannot consume the accepted row's proof or quota projection.
		key := committedSquadSenseKey{record.Sensor, record.Sequence, recordIndex}
		committed, fresh := core.freshSquadSenseGenerations[key]
		if record.Sensor.Variant != 1 || record.Sequence == 0 || !fresh {
			continue
		}
		delete(core.freshSquadSenseGenerations, key)
		demand, owned := authority[record.Sensor].(SquadSensorState)
		if !owned {
			continue
		}
		if _, present := record.NativeFields[0]; !present {
			proof := committed.Proof
			if committed.HasProof && demand.Generation != nil && *demand.Generation == proof.AuthorityGeneration {
				// Clone only the fresh delta's scalar map. Never reuse retained
				// consumed counters or change the originally received record.
				record.NativeFields = maps.Clone(record.NativeFields)
				if record.NativeFields == nil {
					record.NativeFields = map[int]uint64{}
				}
				record.NativeFields[0] = uint64(proof.Generation)
			}
		}
		result[key] = record
	}
	return result
}
