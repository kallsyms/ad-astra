package bap

// AI objectives retain policy-row reset revisions independently from squad
// attachment. This typed authority can also be changed by a live controller;
// its values do not enable policies or select squad routing rows.
func (s AIObjectiveInitialState) record(reset bool) (initialSensorRecord, error) {
	schema, sense := "808004fa", "80800830"
	data, bits, err := encodeSensorState(SensorInitialDefinition{AuthSchema: &schema, SenseSchema: &sense}, SensorInitialState{AIObjective: &s}, reset)
	return initialSensorRecord{data, bits}, err
}
