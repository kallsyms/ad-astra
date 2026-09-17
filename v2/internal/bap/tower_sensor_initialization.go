package bap

import "log/slog"

// Bootstrap admission still has captured control envelopes. Replace their
// full scene payloads too, so they cannot later reinstate the old NPC state.
// Single-sensor gameplay deltas are intentionally left alone.
func projectTowerInitialSensors(response SelectedAccountResponse) SelectedAccountResponse {
	if response.RowKind != SASensorAuthUpdate || len(response.Body) < 6 || response.Body[1]&0x80 != 0 {
		return response
	}
	records, err := readInitialSensorRecords(response.Body)
	if err != nil || len(records) < 36 {
		return response
	}
	if _, tower := records[StorySensorKey{0x40aebf90, 15, 0}]; !tower {
		return response
	}
	all, err := loadPackageScenes()
	if err != nil {
		slog.Error("load Tower package sensors", "error", err)
		return response
	}
	defaults, err := loadTowerSensorDefaults()
	if err != nil {
		slog.Error("load Tower sensor defaults", "error", err)
		return response
	}
	defs := map[StorySensorKey]SensorInitialDefinition{}
	for _, scene := range all["tower"] {
		for _, def := range scene.Sensors {
			k, _ := def.sensorKey()
			defs[k] = def
		}
	}
	r := newBubbleReader(response.Body)
	var w SchemaBitWriter
	writeOpaqueBits(&w, readOpaqueBits(r, 42), 42) // epoch, map absent, sequence, stream-start
	for r.bit() && r.err == nil {
		key := StorySensorKey{uint32(r.u(32)), int(r.u(7)) - 1, int(r.u(16)) - 32768}
		n := int(r.u(32))
		data := readOpaqueBits(r, n) // bounds were validated above
		if def, ok := defs[key]; ok && key.Key != 0x40aebf90 && key.Key != 0xf2d88bd0 && def.AuthSchema != nil && bitAt(data, 0) != 0 {
			data, n, err = encodeSensorInitial(def, defaults[def.Key+":"+def.Name])
			if err != nil {
				slog.Error("initialize Tower sensor", "error", err)
				return response
			}
		}
		w.WriteBit(true)
		w.WriteUint(uint64(key.Key), 32)
		w.WriteUint(uint64(key.Variant+1), 7)
		w.WriteUint(uint64(key.Index+32768), 16)
		w.WriteUint(uint64(n), 32)
		writeOpaqueBits(&w, data, n)
	}
	w.WriteBit(false)
	response.Body = w.Bytes()
	return response
}
