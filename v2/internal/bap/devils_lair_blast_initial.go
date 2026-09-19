package bap

import "fmt"

// Blast has 25 map-local descriptors: 23 under its encounter registry and two
// under the shared scenario registry. Registry equality alone drops the latter
// even though both are first initialized by native July27 frame8770. These are
// admission records, not later effects or earlier encounter replay.
func devilsBlastInitial(body []byte) ([]byte, error) {
	scene, err := packageScene("devils-lair", "e54193d4")
	if err != nil {
		return nil, err
	}
	wanted := map[StorySensorKey]bool{}
	for _, binding := range []struct {
		name   string
		family int
		schema string
	}{
		{"phase04.o_cosmo_strike01_door01", 4, "808007d9"},
		{"phase04.pt_play_s01_x100_s01_x110", 29, "80800463"},
	} {
		def, err := scene.sensorNamed("3c3ec728", binding.name, binding.family)
		if err != nil {
			return nil, err
		}
		if def.Global || def.AuthSchema == nil || *def.AuthSchema != binding.schema {
			return nil, fmt.Errorf("unsupported Blast local dependency %q", binding.name)
		}
		key, err := def.sensorKey()
		if err != nil {
			return nil, err
		}
		wanted[key] = true
	}
	original, err := parseSensorInitializationRecords(body)
	if err != nil {
		return nil, err
	}
	var extra []orderedInitialSensorRecord
	for _, r := range original.Records {
		present, ok := wanted[r.Key]
		if !ok {
			continue
		}
		if !present {
			return nil, fmt.Errorf("duplicate Blast local dependency %+v", r.Key)
		}
		wanted[r.Key] = false
		extra = append(extra, r)
	}
	for key, missing := range wanted {
		if missing {
			return nil, fmt.Errorf("missing Blast local dependency %+v", key)
		}
	}
	filtered, err := guardianBubbleSnapshot(body, 0x634863c2)
	if err != nil {
		return nil, err
	}
	parsed, err := parseSensorInitializationRecords(filtered)
	if err != nil {
		return nil, err
	}
	var w SchemaBitWriter
	copySchemaBits(&w, filtered, 0, parsed.HeaderBits)
	for _, r := range append(parsed.Records, extra...) {
		w.WriteBit(true)
		w.WriteUint(uint64(r.Key.Key), 32)
		w.WriteUint(uint64(r.Key.Variant+1), 7)
		w.WriteUint(uint64(r.Key.Index+32768), 16)
		w.WriteUint(uint64(r.Bits), 32)
		writeOpaqueBits(&w, r.Data, r.Bits)
	}
	w.WriteBit(false)
	return w.Bytes(), nil
}
