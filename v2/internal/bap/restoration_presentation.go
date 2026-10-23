package bap

// This boundary belongs to the admitted auxiliary Steppes simulator. The
// primary player's live Current is independent of the world's object source.
// Consume the core's already committed C06 receipt, never a decoded duplicate.
func (a *activityInstance) restorationCommittedNetworkAcknowledgment(s *Session, update StorySenseUpdate) bool {
	if s == nil || s.closed.Load() || a.sockets[1] != s || s.restorationSocket != 2 {
		return false
	}
	primary := a.sockets[0]
	if primary == nil || primary.closed.Load() {
		return false
	}
	primary.mu.Lock()
	primaryWire := primary.restorationWire()
	ready := primary.selectedCoreOwned && primaryWire.current != nil && primaryWire.current.Index == 56 &&
		missionAdmittedPlayerReady(primary.selectedCore, primaryWire)
	primary.mu.Unlock()
	if !ready {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	core, wire := s.selectedCore, s.restorationWire()
	if core == nil || !s.selectedCoreOwned || !core.Published || !core.ClientSceneInitialized ||
		core.Role != SelectedAccountCurrentWorldStream || core.PeerWithdrawn ||
		core.PendingMissionSceneLoad != nil || core.Publication.loadPending() || core.Load.GoalPhase != 0 ||
		!wire.active || wire.current == nil || wire.current.Index != 56 || wire.pendingScene != nil ||
		wire.handoff && !wire.purgeReceived {
		return false
	}
	key := StorySensorKey{0xd7f68da0, 4, 53}
	demand, published := a.publishedObjectState(s, core, key)
	if !published {
		return false
	}
	committed := core.committedStrikeObjectSenses(update)
	for index, record := range update.Records {
		if _, fresh := committed[committedObjectSenseKey{record.Sensor, record.Sequence, index}]; !fresh ||
			record.LoadEpoch != wire.sensorEpoch || record.Sensor != key {
			continue
		}
		if restorationNetworkTargetAcknowledged(record, demand) {
			return true
		}
	}
	return false
}

func restorationNetworkTargetAcknowledged(record StorySenseRecord, demand ObjectInitialState) bool {
	if !ghostObjectInteractionSense(record, demand.Generation) || !demand.Enabled ||
		record.Counter != 0 || record.Words != [2]uint32{1, 0} {
		return false
	}
	observed, _ := record.ObjectState()
	interaction, present := observed.Interaction()
	if !present || !interaction.Active || interaction.Revision != 0 {
		return false
	}
	var target *ObjectArgumentFields
	for _, argument := range demand.Arguments {
		if argument.Fields != nil {
			if target != nil {
				return false
			}
			target = argument.Fields
		}
	}
	if target == nil || target.Channel2Revision != 2 || target.Channel2Target != 1 {
		return false
	}
	// StorySense's shared decoder retains the native three revision pairs and
	// target values. Compare those fields to the actually published authority.
	value := record.Values[1]
	return len(value.Integers) == 6 && len(value.Reals) == 3 &&
		value.Integers[0] == target.Channel0Revision && value.Integers[1] == target.Channel0ImmediateRevision &&
		value.Integers[2] == target.Channel1Revision && value.Integers[3] == target.Channel1ImmediateRevision &&
		value.Integers[4] == target.Channel2Revision && value.Integers[5] == target.Channel2ImmediateRevision &&
		value.Reals[0] == target.Channel0Target && value.Reals[1] == target.Channel1Target && value.Reals[2] == target.Channel2Target
}

// Original3313 acknowledges network target revision2;3317 starts the three
// retained presentation controllers, then the world reset follows. No speech
// completion, device interpolation completion or fitted delay is inferred.
func restorationNetworkAcknowledgedCommands() []storySensorCommand {
	return []storySensorCommand{
		{Role: 1,
			Registry: 0x0de80b0d,
			Name:     "seq_d_o4_s01",
			Family:   5,
			State: SequenceSensorState{Marker: 0,
				Arguments: []uint32{},
				Source:    nullSensorReference()}},
		{Role: 1,
			Registry: 0x0de80b0d,
			Name:     "seq_d_o4_s02",
			Family:   5,
			State: SequenceSensorState{Marker: 0,
				Arguments: []uint32{},
				Source:    nullSensorReference()}},
		{Role: 1,
			Registry: 0x0de80b0d,
			Name:     "seq_m_cue1",
			Family:   5,
			State: SequenceSensorState{Marker: 0,
				Arguments: []uint32{0x00000003},
				Source:    nullSensorReference()}},
		{Role: 2,
			Registry: 0xd7f68da0,
			Name:     "obj_placement_m0_5_o2._object",
			Family:   4,
			State: ObjectInitialState{Enabled: true,
				Source: nil,
				Arguments: []ObjectInitialArgument{{Filter: &ObjectFilterArgument{Field0: 1,
					Reference: resourcePointer(StorySensorKey{Key: 0xd7f68da0,
						Variant: 33,
						Index:   72}),
					Field2: 0,
					Field3: false}},
					{Fields: &ObjectArgumentFields{Channel0Revision: 0,
						Channel0ImmediateRevision: 0,
						Channel0Target:            1.0,
						Channel1Revision:          0,
						Channel1ImmediateRevision: 0,
						Channel1Target:            0.0,
						Channel2Revision:          3,
						Channel2ImmediateRevision: 0,
						Channel2Target:            0.0}}}}},
	}
}
