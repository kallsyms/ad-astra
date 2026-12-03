package bap

import (
	"context"
	"fmt"
	"reflect"
	"strconv"
)

type roiRaidAksisPermissionPrune struct {
	ID         string
	Revision   int
	Bindings   []roiRaidPlayerProbeBinding
	Commands   []storySensorCommand
	Projecting bool
}

// Keep the original revision and all historical life tuples with a frozen
// cleanup, including the removed target. They are never rewritten as a newer
// life merely because a subsequent roster observation arrived before retry.
type roiRaidAksisPermissionPruneGuard struct {
	roiRaidAksisEmpowermentGuard
	Assignment   roiRaidAksisEmpowermentAssignment
	RetainedMask int
}

func roiRaidAksisPermissionKey(key StorySensorKey) bool {
	return key.Key == roiRaidAksisRegistry && (key.Variant == 33 && (key.Index == 200 || key.Index == 201) ||
		key.Variant == 24 && (key.Index == 54 || key.Index == 55))
}

func roiRaidAksisPermissionActive(state map[string]any) (int, bool) {
	aksis, _ := state["aksis"].(map[string]any)
	revision, _ := aksis["empowermentRevision"].(float64)
	stunned, _ := aksis["stunnedRevision"].(float64)
	return int(revision), state["phase"] == "guard-boss" && state["interrupted"] != true && state["completed"] != true &&
		revision > stunned && revision >= 1 && revision <= 15 && revision == float64(int(revision)) &&
		(aksis["stage"] == "charges" || aksis["stage"] == "teleport" || aksis["stage"] == "damage")
}

// No runtime Snapshot is taken here: the ordinary lost-player command invokes
// this while its durable outbox is locked. A returned plan freezes these exact
// surviving original lives before acknowledging that lifecycle marker.
func (activity *activityInstance) prepareROIRaidAksisPermissionPrune(state map[string]any, id string) ([]storySensorCommand, []roiRaidPlayerProbeBinding, int, error) {
	revision, active := roiRaidAksisPermissionActive(state)
	assignment, err := roiRaidAksisAssignment(state, revision)
	if !active || err != nil || assignment.Status != "published" {
		return roiRaidAksisEmpowermentWithdrawal(), nil, 0, nil
	}
	source := activity.sockets[0]
	if source == nil {
		return nil, nil, 0, errStoryStreamPending
	}
	source.mu.Lock()
	core := source.selectedCore
	if core == nil {
		source.mu.Unlock()
		return nil, nil, 0, errStoryStreamPending
	}
	primed, primedKnown := core.MissionAuthority[StorySensorKey{roiRaidAksisRegistry, 33, 200}].(ObjectFilterState)
	boost, boostKnown := core.MissionAuthority[StorySensorKey{roiRaidAksisRegistry, 33, 201}].(ObjectFilterState)
	source.mu.Unlock()
	if !primedKnown && !boostKnown || len(primed.Predicates) == 0 && len(boost.Predicates) == 0 {
		return nil, nil, 0, nil // A cold source never regains an old permission.
	}
	var desired ObjectFilterState
	var bindings []roiRaidPlayerProbeBinding
	mask := 0
	players, _ := state["players"].(map[string]any)
	for index, target := range assignment.Players {
		owner, _ := players["id:"+target.ID].(map[string]any)
		if owner["participant"] != target.Participant {
			continue
		}
		character, err := strconv.ParseUint(target.ID, 16, 64)
		if err != nil {
			continue
		}
		binding, cold, known, err := activity.prepareROIRaidPlayerProbe(source, character, state, id)
		if err != nil {
			return nil, nil, 0, err
		}
		if !known || cold != nil || binding.NeedsWrite || binding.Player != target.ID ||
			binding.Life != target.Life || binding.TargetAdmission != target.Admission {
			continue
		}
		predicate := PlayerSensorReferenceFilterPredicate{Player: binding.Reference}
		contains := func(filter ObjectFilterState) bool {
			for _, candidate := range filter.Predicates {
				value, typed := candidate.(PlayerSensorReferenceFilterPredicate)
				if typed && value == predicate {
					return true
				}
			}
			return false
		}
		if !contains(primed) || !contains(boost) {
			continue // Intersection only; never add or replace an owner.
		}
		desired.Predicates = append(desired.Predicates, predicate)
		bindings = append(bindings, binding)
		mask |= 1 << index
	}
	if reflect.DeepEqual(primed, desired) && reflect.DeepEqual(boost, desired) {
		return nil, nil, mask, nil
	}
	commands := roiRaidAksisEmpowermentNativeCommands(desired)
	guard := roiRaidAksisPermissionPruneGuard{
		roiRaidAksisEmpowermentGuard: roiRaidAksisEmpowermentGuard{bindings: bindings},
		Assignment:                   assignment, RetainedMask: mask,
	}
	for index := range commands {
		commands[index].PublicationGuard = guard
	}
	return commands, bindings, mask, nil
}

// This may only remove references from an already published assignment. A
// replacement/reconnected life never inherits the old source F12's permission.
// Surviving original owners keep their effects; no new player is selected.
func (activity *activityInstance) reconcileROIRaidAksisPermissions(ctx context.Context, state map[string]any, pendingCommands bool) error {
	revision, active := roiRaidAksisPermissionActive(state)
	for _, member := range activity.missionParticipants() {
		prune := getActivityExtension[roiRaidAksisPermissionPrune](&member.extensions)
		if prune != nil && prune.Projecting {
			continue
		}
		source := member.sockets[0]
		if prune != nil {
			valid := active && !pendingCommands && prune.Revision == revision
			for _, binding := range prune.Bindings {
				valid = valid && member.publishedROIRaidPlayerProbe(source, binding, state)
			}
			if !valid {
				member.retireMissionPublication(prune.ID, roiRaidAksisPermissionKey)
				clearActivityExtension[roiRaidAksisPermissionPrune](&member.extensions)
				prune = nil
			}
		}
		if !active || pendingCommands || source == nil {
			continue // Ordered stun/density/wipe commands withdraw both effects.
		}
		if prune != nil {
			prune.Projecting = true
			err := member.projectStoryCommands(ctx, prune.ID, prune.Commands)
			prune.Projecting = false
			if err != nil {
				return err
			}
			clearActivityExtension[roiRaidAksisPermissionPrune](&member.extensions)
			continue
		}
		assignment, err := roiRaidAksisAssignment(state, revision)
		if err != nil || assignment.Status != "published" {
			continue
		}
		source.mu.Lock()
		core := source.selectedCore
		if core == nil || core.combatAdmissionIdentity == ([32]byte{}) || source.resourceJoinGeneration == 0 {
			source.mu.Unlock()
			continue
		}
		idPrefix := fmt.Sprintf("roi/aksis/permission/%g/%d/%x/%x", assignment.Epoch, assignment.Revision,
			core.combatAdmissionIdentity, source.resourceJoinGeneration)
		source.mu.Unlock()
		commands, bindings, mask, err := member.prepareROIRaidAksisPermissionPrune(state, idPrefix)
		if err != nil {
			return err
		}
		if len(commands) == 0 {
			continue
		}
		prune = &roiRaidAksisPermissionPrune{ID: fmt.Sprintf("%s/%d", idPrefix, mask),
			Revision: assignment.Revision, Bindings: bindings, Commands: commands}
		setActivityExtension(&member.extensions, prune)
		prune.Projecting = true
		err = member.projectStoryCommands(ctx, prune.ID, prune.Commands)
		prune.Projecting = false
		if err != nil {
			return err
		}
		clearActivityExtension[roiRaidAksisPermissionPrune](&member.extensions)
	}
	return nil
}
