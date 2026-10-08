package bap

// PlayerMonitorState is authority schema 808006eb (native 0119bac0).
// Native00c132b8 stores authority at runtime+108.00c13308 resolves Filter
// through0021621c; a null reference selects the native participant mask.
// Unknown08 is echoed in the report, but its server-side meaning is unresolved.
type PlayerMonitorState struct {
	Filter    SensorReference
	Unknown08 int32
}

// PlayerMonitorSense is schema 808005c3 (native 011f99bc), independent of
// authority and of the reset/sequence metadata in an S05 observation.
// Native00c13308 intersects the volume's player mask with the selected filter,
// tests nonempty/equality and popcounts the intersection. AllMatched can be
// true for an empty filter; it does not by itself establish player presence.
type PlayerMonitorSense struct {
	AnyMatched, AllMatched bool
	MatchedCount           int32
	Unknown08              int32 // Echo of authority.Unknown08.
}

func playerMonitorSense(record StorySenseRecord) (PlayerMonitorSense, bool) {
	if record.Sensor.Variant != 28 {
		return PlayerMonitorSense{}, false
	}
	for field := range 4 {
		value, present := record.NativeFields[field]
		if !present || value > 0xffffffff || field < 2 && value > 1 {
			return PlayerMonitorSense{}, false
		}
	}
	return PlayerMonitorSense{
		AnyMatched: record.NativeFields[0] != 0, AllMatched: record.NativeFields[1] != 0,
		MatchedCount: int32(uint32(record.NativeFields[2]) ^ 0x80000000),
		Unknown08:    int32(uint32(record.NativeFields[3]) ^ 0x80000000),
	}, true
}

func (s PlayerMonitorState) record(reset bool) (initialSensorRecord, error) {
	return s.recordWithInitialSense(reset, nil)
}

func (s PlayerMonitorState) recordWithInitialSense(reset bool, sense *PlayerMonitorSense) (initialSensorRecord, error) {
	var w SchemaBitWriter
	w.WriteBit(reset)
	w.WriteBit(true)
	if err := s.Filter.write(&w); err != nil {
		return initialSensorRecord{}, err
	}
	w.WriteUint(uint64(uint32(s.Unknown08)^0x80000000), 32)
	w.WriteBit(sense != nil)
	if sense != nil {
		w.WriteBit(false) // Fresh S05 metadata, not inferred from C06.
		w.WriteBit(true)
		w.WriteBit(true)
		w.WriteBit(sense.AnyMatched)
		w.WriteBit(sense.AllMatched)
		w.WriteUint(uint64(uint32(sense.MatchedCount)^0x80000000), 32)
		w.WriteUint(uint64(uint32(sense.Unknown08)^0x80000000), 32)
		w.WriteUint(0, 32)
	}
	return initialSensorRecord{w.Bytes(), w.BitLen()}, nil
}

// New registration is not a new world. Only a buffer installed by this
// world's creation policy is eligible for fresh initialization. A live C06
// invalidates it across replacement cores. Deriving live S05 sensed metadata
// from C06 remains a separate, unresolved boundary.
func (core *selectedAccountCore) initialPublicMonitorSense(index int32, key StorySensorKey) *PlayerMonitorSense {
	if core.PublicWorld == nil {
		return nil
	}
	if _, observed := core.Senses[key]; observed {
		return nil
	}
	world := core.PublicWorld
	world.mu.Lock()
	defer world.mu.Unlock()
	if scene := world.Scenes[index]; scene != nil {
		if sense, known := scene.InitialMonitorSenses[key]; known {
			return &sense
		}
	}
	return nil
}

func (core *selectedAccountCore) observePublicMonitor(owner *Session, index int32, record StorySenseRecord) {
	if core.PublicWorld == nil || record.Sensor.Variant != 28 {
		return
	}
	world := core.PublicWorld
	world.mu.Lock()
	defer world.mu.Unlock()
	if !world.Owners[index].matches(owner, core) || owner.closed.Load() {
		return
	}
	if scene := world.Scenes[index]; scene != nil {
		delete(scene.InitialMonitorSenses, record.Sensor)
	}
}
