package bap

import (
	"fmt"
	"sync"
)

// A family number alone does not establish a wire schema. These complete
// mission catalogs bind each admitted sequence key to its authored schema;
// conflicting bindings across scene lifetimes are rejected.
var missionSequenceSchemas = sync.OnceValues(func() (map[string]map[StorySensorKey]string, error) {
	catalogs, err := loadPackageScenes()
	if err != nil {
		return nil, err
	}
	result := make(map[string]map[StorySensorKey]string)
	for _, activity := range []string{"restoration", "warmind", "devils-lair"} {
		schemas := make(map[StorySensorKey]string)
		for _, scene := range catalogs[activity] {
			for _, def := range scene.Sensors {
				if def.Variant != 5 {
					continue
				}
				key, err := def.sensorKey()
				if err != nil {
					return nil, err
				}
				schema := ""
				if def.AuthSchema != nil {
					schema = *def.AuthSchema
				}
				if previous, exists := schemas[key]; exists && previous != schema {
					return nil, fmt.Errorf("conflicting sequence schema for %s %+v", activity, key)
				}
				schemas[key] = schema
			}
		}
		result[activity] = schemas
	}
	return result, nil
})

// Called only for newly emitted mission effects after the outgoing S05 clock
// is assigned. Admission snapshots intentionally retain their sequence age.
func rebaseMissionSequenceEffects(activity string, body []byte, capturedClock uint32) ([]byte, error) {
	if activity != "restoration" && activity != "warmind" && activity != "devils-lair" {
		return body, nil
	}
	parsed, err := parseSensorInitializationRecords(body)
	if err != nil {
		return nil, err
	}
	if parsed.HeaderBits != 42 {
		return nil, fmt.Errorf("sequence effect has unsupported inline ownership")
	}
	schemas, err := missionSequenceSchemas()
	if err != nil {
		return nil, err
	}
	outgoingClock := uint32(readMSBUintBits(body, 9, 32))
	replacements := make(map[StorySensorKey]initialSensorRecord)
	for _, record := range parsed.Records {
		if record.Key.Variant != 5 {
			continue
		}
		if schemas[activity][record.Key] != "808029a1" {
			return nil, fmt.Errorf("unsupported %s sequence schema for %+v", activity, record.Key)
		}
		replacement, err := rebaseNewSequenceStart(record.initialSensorRecord, capturedClock, outgoingClock)
		if err != nil {
			return nil, err
		}
		replacements[record.Key] = replacement
	}
	if len(replacements) == 0 {
		return body, nil
	}
	return replaceInitialSensorRecords(body, parsed, replacements)
}
