package bap

// squadPopulationData pairs sparse native observations with the server's
// current demand. An old generation cannot consume a newly requested cohort.
// AI alertness is deliberately absent: an unalerted enemy can still be killed.
func squadPopulationData(record StorySenseRecord, demand SquadSensorState) (map[string]any, bool) {
	observed, ok := record.SquadState()
	if !ok || record.Sequence == 0 || demand.Generation == nil || demand.DesiredMemberCounts == nil {
		return nil, false
	}
	quota := *demand.DesiredMemberCounts
	if len(quota) == 0 {
		return nil, false
	}
	positive := false
	for _, count := range quota {
		if count < 0 {
			return nil, false
		}
		positive = positive || count > 0
	}
	if !positive {
		return nil, false
	}
	data := map[string]any{
		"sequence": record.Sequence, "authorityGeneration": *demand.Generation, "quota": quota,
	}
	if observed.Generation != nil {
		data["generation"] = *observed.Generation
	}
	if observed.ReferenceMatchedMemberCount != nil {
		data["referenceMatchedMemberCount"] = *observed.ReferenceMatchedMemberCount
	}
	if observed.ConsumedByTemplate != nil {
		data["consumedByTemplate"] = observed.ConsumedByTemplate
	}
	return data, true
}

func (a *activityInstance) crotasEndSquadStateData(record StorySenseRecord) (map[string]any, bool) {
	s := a.sockets[0]
	if s == nil || s.closed.Load() {
		return nil, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.selectedCore == nil {
		return nil, false
	}
	demand, ok := s.selectedCore.MissionAuthority[record.Sensor].(SquadSensorState)
	if !ok {
		return nil, false
	}
	return squadPopulationData(record, demand)
}
