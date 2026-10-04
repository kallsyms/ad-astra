package bap

import (
	"fmt"
)

func devilsBlastScene() ([]byte, error) {
	return generatedDevilsLairScene(devilsSceneIdentities["blast"].state)
}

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
	var records []orderedInitialSensorRecord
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
			records = append(records, r)
		}
	}
	return marshalOrderedSensorRecords(records, true)
}
