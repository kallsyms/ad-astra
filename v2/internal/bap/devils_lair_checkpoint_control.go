package bap

import (
	"fmt"
	"math"
)

func buildDevilsLairWipeIdle(ready bool) initialSensorRecord {
	var w SchemaBitWriter
	w.WriteBit(true)
	w.WriteBit(true)
	w.WriteBit(true)
	w.WriteBit(ready)
	w.WriteUint(1, 2)
	w.WriteBit(false)
	for _, v := range []int32{math.MinInt32, math.MaxInt32, 0, 0, 0} {
		w.WriteUint(uint64(uint32(v)^0x80000000), 32)
	}
	w.WriteUint(uint64(math.Float32bits(1)), 32)
	return initialSensorRecord{Data: w.Bytes(), Bits: 199}
}

// Native reset9799/9839 -> resume9866 changes only controller root0 raw1 ->4
// (decoded0 ->3). Keep the callback's own strike variables, root3=4 and opaque
// tail; do not import another activity's controller or captured player records.
func checkpointSceneLifecycle(body []byte, resume bool) ([]byte, error) {
	parsed, err := parseSensorInitializationRecords(body)
	if err != nil {
		return nil, err
	}
	changes := map[StorySensorKey]initialSensorRecord{}
	controller := StorySensorKey{0x4786c0e0, 16, 3}
	wipe := StorySensorKey{0x4786c0e0, 34, 1}
	for _, r := range parsed.Records {
		switch r.Key {
		case controller:
			b := r.Data
			if r.Bits != 341 || len(b) != 43 || b[42]&7 != 0 || bitAt(b, 1) == 0 || readMSBUintBits(b, 10, 32) != 0x80000004 || readMSBUintBits(b, 106, 6) != 0 || readMSBUintBits(b, 338, 3) != 0 {
				return nil, fmt.Errorf("unsupported Blast checkpoint controller")
			}
			b = append([]byte(nil), b...)
			raw := uint64(1)
			if resume {
				raw = 4
			}
			writeMSBUintBits(b, 2, 4, raw)
			changes[r.Key] = initialSensorRecord{b, 341}
		case wipe:
			if r.Bits != 199 {
				return nil, fmt.Errorf("unsupported checkpoint wipe authority")
			}
			changes[r.Key] = buildDevilsLairWipeIdle(resume)
		}
	}
	if len(changes) != 2 {
		return nil, fmt.Errorf("checkpoint lifecycle globals missing")
	}
	out, err := replaceInitialSensorRecords(body, parsed, changes)
	if err != nil {
		return nil, err
	}
	if resume {
		out, _, err = filterSensorRecords(out, func(k StorySensorKey) bool { return k == controller || k == wipe })
		if err != nil {
			return nil, err
		}
		writeMSBUintBits(out, 41, 1, 0)
	}
	return out, nil
}
