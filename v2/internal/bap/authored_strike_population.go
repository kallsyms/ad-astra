package bap

import "sort"

// Quota consumption finishes a native cohort but leaves its original demand in
// server authority. Clear only the observed generation's demand, retaining AI
// routing and the generation so reconnect cannot recreate an earned clear.
func (activity *activityInstance) authoredStrikeRetireCommands(snapshot map[string]any, scenes map[int32]resolvedStrikeScene) ([]storySensorCommand, error) {
	session := activity.sockets[0]
	if session == nil || session.closed.Load() {
		return nil, errStoryStreamPending
	}
	session.mu.Lock()
	defer session.mu.Unlock()
	core := session.selectedCore
	if core == nil {
		return nil, errStoryStreamPending
	}
	squads, _ := snapshot["squads"].(map[string]any)
	var commands []storySensorCommand
	for _, scene := range scenes {
		if scene.ID != snapshot["scene"] {
			continue
		}
		for key, binding := range scene.bindings {
			if binding.sourceRole() != 1 {
				continue
			}
			witness, _ := squads[binding.ID].(map[string]any)
			demand, ok := core.MissionAuthority[key].(SquadSensorState)
			if binding.Family != 1 || witness["cleared"] != true || !ok || demand.Generation == nil || demand.DesiredMemberCounts == nil ||
				witness["authorityGeneration"] != float64(*demand.Generation) {
				continue
			}
			positive := false
			for _, count := range *demand.DesiredMemberCounts {
				positive = positive || count > 0
			}
			if !positive {
				continue
			}
			zero := make([]int16, len(*demand.DesiredMemberCounts))
			commands = append(commands, storySensorCommand{Role: 1, Registry: key.Key, Name: binding.Name,
				Family: 1, State: SquadSensorState{DesiredMemberCounts: &zero}})
		}
	}
	sort.Slice(commands, func(i, j int) bool {
		if commands[i].Registry != commands[j].Registry {
			return commands[i].Registry < commands[j].Registry
		}
		return commands[i].Name < commands[j].Name
	})
	return commands, nil
}
