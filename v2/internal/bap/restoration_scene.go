package bap

// The Dock13 resource roster is selected by its authored scenario state. The
// entry trigger is an explicit mission annotation; all other local resources
// begin at their schema constructor defaults unless the activity already owns
// a current value. This is a candidate initialization path pending live A/B
// validation; capture-backed private admission remains the baseline.
func buildRestorationDockInitial(retained map[StorySensorKey]initialSensorRecord) ([]byte, error) {
	scene, err := packageScene("restoration", "d3ee6535")
	if err != nil {
		return nil, err
	}
	return buildNamedPackageSceneInitial(scene, []namedSensorInitialState{{
		Registry: "7556a7bb", Name: "pt_final_fallback", Family: 29,
		State: SensorInitialState{Trigger: &TriggerInitialState{Enabled: true}},
	}}, retained)
}
