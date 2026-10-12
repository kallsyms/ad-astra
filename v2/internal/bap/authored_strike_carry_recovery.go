package bap

import (
	"fmt"
	"math"
)

// Recovery can replace a destroyed required pickup, but cannot credit delivery
// or reset a live dropped object. The script selects after a whole native batch;
// the adapter then rechecks its latest getter and exact current authority.
func (activity *activityInstance) authoredStrikeCarryRecoveryCommands(snapshot map[string]any, carries []authoredStrikeCarryBinding, scenes map[int32]resolvedStrikeScene) ([]storySensorCommand, error) {
	if len(carries) == 0 || snapshot["completed"] == true || snapshot["interrupted"] == true {
		return nil, nil
	}
	requests, _ := snapshot["carryRecoveryRequests"].(map[string]any)
	if len(requests) == 0 {
		return nil, nil
	}
	session := activity.sockets[0]
	if session == nil || session.closed.Load() {
		return nil, errStoryStreamPending
	}
	session.mu.Lock()
	defer session.mu.Unlock()
	core, wire := session.selectedCore, session.restorationWire()
	if core == nil || core.Role != SelectedAccountPrimaryStream || !core.ClientSceneInitialized ||
		wire.current == nil || wire.current.Ordinal < 0 || wire.pendingScene != nil || wire.handoff && !wire.purgeReceived {
		return nil, nil
	}
	scene, found := scenes[wire.current.Index]
	if !found || snapshot["scene"] != scene.ID {
		return nil, nil
	}
	objects, _ := snapshot["objects"].(map[string]any)
	var commands []storySensorCommand
	for _, carry := range carries {
		if carry.Scene != scene.ID || carry.Active != nil && !carry.Active(snapshot) {
			continue
		}
		request, _ := requests[carry.ID].(map[string]any)
		witness, _ := objects[carry.ID].(map[string]any)
		if !authoredCarryRecoveryEpochMatches(snapshot, request, session.resourceJoinGeneration) ||
			witness["hadLiveEntity"] != true || witness["hasLiveEntity"] != false || witness["boundDead"] != true {
			continue
		}
		var pickup StorySensorKey
		matches := 0
		for key, binding := range scene.bindings {
			if binding.ID == carry.ID && binding.sourceRole() == 1 && binding.Family == 4 &&
				binding.Registry == carry.Registry && binding.Name == carry.Object {
				pickup = key
				matches++
			}
		}
		if matches != 1 {
			return nil, fmt.Errorf("carry %s has no unique recovery pickup", carry.ID)
		}
		demand, enabled := core.MissionAuthority[pickup].(ObjectInitialState)
		if !enabled || !demand.Enabled || demand.Generation <= 0 ||
			request["authorityGeneration"] != float64(demand.Generation) ||
			witness["authorityGeneration"] != float64(demand.Generation) || witness["generation"] != float64(demand.Generation) {
			continue
		}
		getterRequests := 0
		for _, argument := range demand.Arguments {
			if argument.ReportBoundEntity {
				getterRequests++
			}
		}
		if getterRequests != 1 {
			continue
		}
		record := core.Senses[pickup]
		sequence, validSequence := request["sequence"].(float64)
		if !validSequence || sequence <= 0 || sequence > math.MaxUint32 || math.Trunc(sequence) != sequence ||
			sequence != float64(record.Sequence) || witness["sequence"] != sequence {
			continue
		}
		kind, data, accepted := authoredStrikeSenseData(record, demand)
		if !accepted || kind != "object" || data["boundDead"] != true || data["hasLiveEntity"] != false {
			continue
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: carry.Registry,
			Name: carry.Object, Family: 4, State: demand, Restart: true})
	}
	return commands, nil
}

func authoredCarryRecoveryEpochMatches(snapshot, request map[string]any, join uint64) bool {
	if request["scene"] != snapshot["scene"] || request["resourceJoin"] != fmt.Sprintf("%016x", join) {
		return false
	}
	for _, field := range []struct{ request, state string }{{"epoch", "sceneEpoch"}, {"observationEpoch", "observationEpoch"}} {
		value, valid := request[field.request].(float64)
		current, present := snapshot[field.state].(float64)
		if !valid || !present || value < 0 || value > 9007199254740991 || math.Trunc(value) != value || value != current {
			return false
		}
	}
	return true
}
