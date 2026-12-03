package bap

// These permanent fixed actors are placed by social_observatory map1/state0.
// Each native80800904 joins its own F2 controller to the adjacent F1 squad.
// The F2 generation/enabled constructor is independently qualified by ordinary
// Reef residents. No dynamic quota, AI objective, performance state or dialog
// credit follows merely from an NPC being allocated.
// Source: progress_logs/ps4-port/roi-iron-temple-npc-source.json.
func roiTempleNPCInitialAnnotations() []namedSensorInitialState {
	var annotations []namedSensorInitialState
	for _, name := range []string{
		"sq_vendor_saladin__saladin",
		"sq_vendor_iron_1__vendor_iron_1",
		"sq_vendor_iron_2__vendor_iron_2",
		"sq_vendor_fotc_mailbox__fotc_mailbox",
	} {
		annotations = append(annotations, namedSensorInitialState{
			Registry: "2d745a7a", Name: name, Family: 2,
			State: SensorInitialState{Actor: &ActorInitialState{Generation: 1, Enabled: true}},
		})
	}
	return annotations
}
