package bap

// Original May hardware C12:987 pt_fallen_above precedes F5:10 at992;
// C12:1720 pt_mine precedes F5:24 at1725. Their source volumes belong to
// the Breach. Waveform/subtitle identity corroborates these separate cues.
// No elapsed-time or enemy-clear prerequisite is inferred from these brackets.
var guardianVolumePresentationEffects = map[StorySensorKey]string{
	{0x3c2f5ed5, 29, 47}: "fallen-above-warning",
	{0x3c2f5ed5, 29, 49}: "tripmine-warning",
}

func (core *selectedAccountCore) initializeGuardianVolumePresentation(scene packageSceneDefinition) error {
	commands, err := stoppedSequenceInitialCommands(scene, 0x3c2f5ed5, "seq_d_o2_20", "seq_d_o3_10", "seq_d_o3_40")
	if err != nil {
		return err
	}
	for _, command := range commands {
		key, err := command.sensorKey("guardian")
		if err != nil {
			return err
		}
		if _, retained := core.MissionAuthority[key]; !retained {
			if _, _, err := core.applyGuardianCommand(command, core.MissionClock); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Session) guardianVolumePresentationReady(sensor StorySensorKey) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	core, wire := s.selectedCore, s.restorationWire()
	if core == nil || core.Guardian == nil || !core.Published || !core.ClientSceneInitialized ||
		!s.restorationSent["guardian-wall-current"] || wire.current == nil || wire.current.Index != 24 ||
		core.Publication.loadPending() {
		return false
	}
	trigger, ok := core.MissionAuthority[sensor].(TriggerInitialState)
	return ok && trigger.Enabled
}
