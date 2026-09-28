package bap

import (
	"fmt"
)

func devilsBlastScene() ([]byte, error) { return generatedDevilsLairScene("e54193d4") }

// Local constructors and named global dependencies come from the authored
// roster. Global sequences are initialized without starting them.
func devilsSepiksScene() ([]byte, error) {
	local, err := generatedDevilsLairSepiksInitial(nil)
	if err != nil {
		return nil, err
	}
	global, err := devilsLairSepiksGlobalInitial()
	if err != nil {
		return nil, err
	}
	var w SchemaBitWriter
	w.WriteUint(0, 8)
	w.WriteBit(false)
	w.WriteUint(0, 32)
	// New scene streams must open the native manager gate (+0x614).
	// With false, 0x1df690 returns before reading any constructor record.
	w.WriteBit(true)
	seen := map[StorySensorKey]bool{}
	for _, body := range [][]byte{global, local} {
		parsed, err := parseSensorInitializationRecords(body)
		if err != nil {
			return nil, err
		}
		for _, r := range parsed.Records {
			if seen[r.Key] {
				return nil, fmt.Errorf("duplicate Sepiks constructor %+v", r.Key)
			}
			seen[r.Key] = true
			w.WriteBit(true)
			w.WriteUint(uint64(r.Key.Key), 32)
			w.WriteUint(uint64(r.Key.Variant+1), 7)
			w.WriteUint(uint64(r.Key.Index+32768), 16)
			w.WriteUint(uint64(r.Bits), 32)
			writeOpaqueBits(&w, r.Data, r.Bits)
		}
	}
	w.WriteBit(false)
	return w.Bytes(), nil
}
