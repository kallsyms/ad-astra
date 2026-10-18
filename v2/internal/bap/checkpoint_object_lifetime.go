package bap

import (
	"fmt"
	"maps"
	"math"
)

// An owned reset creates a new fixed-object lifetime. Native002151d0 and
// 00215b2c compare signed generations before retiring/creating the entity;
// resetting the schema with the acknowledged generation does not request it.
// Allocate once before any cohort member unloads, then reuse these values in
// every constructor, retry and retained Reset. Only numeric ceilings are shared
// between recipients; their authority, sensed state and admission stay local.
type checkpointObjectLifetime struct {
	generations map[StorySensorKey]int32
}

// The generated scene is already filtered to its owned, nonreserved resources.
// Include authority-absent objects: their first later enable must belong to the
// same new lifetime even if the reset constructor leaves their authority absent.
// The activity and recipient session locks protect the published baseline.
func prepareCheckpointObjectLifetime(a *activityInstance, s *Session, core *selectedAccountCore, body []byte) (*checkpointObjectLifetime, error) {
	parsed, err := parseSensorInitializationRecords(body)
	if err != nil {
		return nil, err
	}
	result := &checkpointObjectLifetime{generations: map[StorySensorKey]int32{}}
	for _, record := range parsed.Records {
		if record.Key.Variant != 4 {
			continue
		}
		floor := core.checkpointObjectGenerations[record.Key]
		if floor < 0 {
			return nil, fmt.Errorf("invalid checkpoint object generation for %+v", record.Key)
		}
		if delivered, present := a.publishedObjectState(s, core, record.Key); present {
			if delivered.Generation < 0 {
				return nil, fmt.Errorf("invalid published object generation for %+v", record.Key)
			}
			floor = max(floor, delivered.Generation)
			// Raw feedback can include a rejected/old allocation. Only its exact
			// delivered positive generation is a qualified native acknowledgement.
			if sense := core.Senses[record.Key]; sense.Sequence != 0 && sense.State == delivered.Generation && sense.State > 0 {
				floor = max(floor, sense.State)
			}
		}
		if floor < 0 || floor == math.MaxInt32 {
			return nil, fmt.Errorf("object generation exhausted or invalid for %+v", record.Key)
		}
		generation, present, err := checkpointObjectRecordGeneration(record.initialSensorRecord)
		if err != nil {
			return nil, fmt.Errorf("invalid checkpoint object %+v: %w", record.Key, err)
		}
		if present && generation < 0 {
			return nil, fmt.Errorf("invalid checkpoint object generation for %+v", record.Key)
		}
		result.generations[record.Key] = max(floor+1, generation)
	}
	return result, nil
}

// The F4 authority header is fixed; dynamic arguments and the optional sensed
// tail remain opaque and byte-for-byte intact. Complete record framing was
// checked by parseSensorInitializationRecords before this header is inspected.
func checkpointObjectRecordGeneration(record initialSensorRecord) (int32, bool, error) {
	reader := newBubbleReader(record.Data)
	reader.bit() // Reset requests schema initialization, independent of lifetime.
	present := reader.bit()
	if reader.err != nil || record.Bits < 2 {
		return 0, false, fmt.Errorf("incomplete object header")
	}
	if !present {
		return 0, false, nil
	}
	generation := int32(uint32(reader.u(32)) ^ 0x80000000)
	if reader.err != nil || record.Bits < 35 {
		return 0, false, fmt.Errorf("incomplete object authority")
	}
	return generation, true, nil
}

func (lifetime *checkpointObjectLifetime) scene(body []byte) ([]byte, error) {
	parsed, err := parseSensorInitializationRecords(body)
	if err != nil {
		return nil, err
	}
	for index, record := range parsed.Records {
		generation, managed := lifetime.generations[record.Key]
		if !managed {
			continue
		}
		_, present, err := checkpointObjectRecordGeneration(record.initialSensorRecord)
		if err != nil {
			return nil, err
		}
		if !present {
			continue // Never invent the source/arguments of a later-phase object.
		}
		var writer SchemaBitWriter
		copySchemaBits(&writer, record.Data, 0, 2)
		writer.WriteUint(uint64(uint32(generation)^0x80000000), 32)
		copySchemaBits(&writer, record.Data, 34, record.Bits)
		parsed.Records[index].initialSensorRecord = initialSensorRecord{writer.Bytes(), writer.BitLen()}
	}
	return marshalSensorStream(parsed.Header, parsed.Records)
}

func (prepared *checkpointArmPreparation) bindObjectLifetime(scene string) {
	lifetime, generate, reset := prepared.objects, prepared.generate, prepared.definition.Reset
	core, epoch := prepared.core, prepared.next.epoch
	prepared.generate = func(name string, requestedEpoch byte) ([]byte, error) {
		if name != scene || requestedEpoch != epoch {
			return nil, fmt.Errorf("checkpoint object lifetime outside prepared scene/epoch")
		}
		body, err := generate(name, requestedEpoch)
		if err != nil {
			return nil, err
		}
		return lifetime.scene(body)
	}
	prepared.definition.Reset = func(owner *selectedAccountCore, name string) error {
		if owner != core || name != scene {
			return fmt.Errorf("checkpoint object lifetime outside prepared admission/scene")
		}
		generations := maps.Clone(owner.checkpointObjectGenerations)
		if generations == nil {
			generations = map[StorySensorKey]int32{}
		}
		maps.Copy(generations, lifetime.generations)
		owner.checkpointObjectGenerations = generations
		if err := reset(owner, name); err != nil {
			return err
		}
		// Some older scene constructors install a typed disabled object directly
		// instead of using the command allocator. Their retained generation must
		// still equal the constructor already whole-written to this recipient.
		for key, generation := range lifetime.generations {
			if object, present := owner.MissionAuthority[key].(ObjectInitialState); present {
				object.Generation = generation
				owner.retainMissionSensorState(key, object)
			}
			if annotation, present := owner.SensorAuthority[key]; present && annotation.Object != nil {
				object := *annotation.Object
				object.Generation = generation
				annotation.Object = &object
				owner.SensorAuthority[key] = annotation
			}
		}
		return nil
	}
}

// Legacy private-object consumers must compare the actual published lifetime,
// not the original capture's generation1 or a future unacknowledged command.
// Existing public auxiliary and tutorial paths keep their historical contract.
func (a *activityInstance) publishedObjectGeneration(s *Session, key StorySensorKey) int32 {
	s.mu.Lock()
	defer s.mu.Unlock()
	core := s.selectedCore
	if core == nil || !s.selectedCoreOwned || !core.Published {
		return 0
	}
	object, _ := a.publishedObjectState(s, core, key)
	return object.Generation
}

// Older constructors can retain a typed annotation without installing a
// MissionAuthority entry. Its committed baseline is still authoritative. A
// pending effect retains the original annotations separately; do not borrow
// an introduced/prepared object when that effect has not whole-written.
func (a *activityInstance) publishedObjectState(s *Session, core *selectedAccountCore, key StorySensorKey) (ObjectInitialState, bool) {
	if object, present := a.publishedStrikeCaptureAuthority(s, core, key).(ObjectInitialState); present {
		return object, true
	}
	annotation := core.SensorAuthority[key]
	matched := false
	for _, plan := range a.storyPending {
		owner := plan.owners[1]
		if owner == nil || owner.target != s || owner.core != core || owner.generation != s.resourceJoinGeneration {
			continue
		}
		if matched {
			return ObjectInitialState{}, false
		}
		matched, annotation = true, owner.initial[key]
	}
	if !core.Published || annotation.Object == nil {
		return ObjectInitialState{}, false
	}
	return *annotation.Object, true
}

func ghostObjectInteractionSense(record StorySenseRecord, generation int32) bool {
	return generation > 0 && record.State == generation && record.Enabled && record.Sequence != 0 &&
		len(record.Values) == 2 && record.Values[0].Schema == 0x80802021 && record.Values[0].Bool && record.Values[1].Schema == 0x80802a74
}
