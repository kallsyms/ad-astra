package bap

// PlayerMonitorState is authority schema 808006eb (native 0119bac0).
// Both fields are mandatory; their gameplay meanings remain unresolved.
type PlayerMonitorState struct {
	Unknown00 SensorReference
	Unknown08 int32
}

// PlayerMonitorSense is schema 808005c3 (native 011f99bc), independent of
// authority and of the reset/sequence metadata in an S05 observation.
type PlayerMonitorSense struct {
	Unknown00, Unknown01 bool
	Unknown04, Unknown08 int32
}

func (s PlayerMonitorState) record(reset bool) (initialSensorRecord, error) {
	return s.recordWithInitialSense(reset, nil)
}

func (s PlayerMonitorState) recordWithInitialSense(reset bool, sense *PlayerMonitorSense) (initialSensorRecord, error) {
	var w SchemaBitWriter
	w.WriteBit(reset)
	w.WriteBit(true)
	if err := s.Unknown00.write(&w); err != nil {
		return initialSensorRecord{}, err
	}
	w.WriteUint(uint64(uint32(s.Unknown08)^0x80000000), 32)
	w.WriteBit(sense != nil)
	if sense != nil {
		w.WriteBit(false) // Fresh S05 metadata, not inferred from C06.
		w.WriteBit(true)
		w.WriteBit(true)
		w.WriteBit(sense.Unknown00)
		w.WriteBit(sense.Unknown01)
		w.WriteUint(uint64(uint32(sense.Unknown04)^0x80000000), 32)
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
