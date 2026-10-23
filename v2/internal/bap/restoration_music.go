package bap

// Original5141 stops the retained mask15 music after Riksis5133, before the
// final supporting clear5315. The native secondary event owns its Switch,
// delayed Stop and State release; this adds no server fade or ending track.
func restorationArchonMusicStopCommands() []storySensorCommand {
	return []storySensorCommand{{Role: 1, Registry: 0x0de80b0d, Name: "seq_m_cue1", Family: 5,
		State: SequenceSensorState{Marker: SequenceStoppedMarker, Arguments: []uint32{15}, Source: nullSensorReference()}}}
}
