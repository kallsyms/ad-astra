package bap

// Late objectives use the native completed presentation shape: state3 plus
// field8 waypoints (8420), or state0 plus neutral waypoints on retirement
// (8735). The bindings and locations are authored; their late activation
// policy remains reconstructed without a captured Walker victory/Sepiks end.
func devilsLairLateObjective(command string) ([]byte, bool, error) {
	commands, handled, err := devilsLairLateCommands(command)
	if err != nil || !handled {
		return nil, handled, err
	}
	var records []orderedInitialSensorRecord
	for _, c := range commands {
		if _, ok := c.State.(PlayerObjectiveState); !ok {
			continue
		}
		key, err := c.sensorKey("devils-lair")
		if err != nil {
			return nil, true, err
		}
		record, err := c.State.record(false)
		if err != nil {
			return nil, true, err
		}
		records = append(records, orderedInitialSensorRecord{Key: key, initialSensorRecord: record})
	}
	if len(records) == 0 {
		return nil, false, nil
	}
	body, err := marshalOrderedSensorRecords(records, false)
	return body, true, err
}
