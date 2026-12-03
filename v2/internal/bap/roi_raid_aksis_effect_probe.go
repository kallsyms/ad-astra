package bap

import (
	"fmt"
	"slices"
)

// This is the personal filter half of a native query, not a pickup witness.
// A caller still needs an installed monitor/volume, a fresh echoed challenge,
// its whole publication receipt and a current committed positive observation.
// In particular, a zero count in a fixed volume cannot establish a release.
type roiRaidAksisEffectProbe struct {
	Target     uint64
	Identifier uint32
	Epoch      float64
	Roster     []uint64
	Bindings   []roiRaidPlayerProbeBinding
	Filter     ObjectFilterState
}

func roiRaidAksisKnownEffect(identifier uint32) bool {
	switch identifier {
	case 0xb2cbc023, 0x472afb76: // Shared carried-cannon child817a9ba7.
		return true
	case 0x4d0ea064, 0x244e6500: // Carried-charge child817ec390.
		return true
	case 0xd22e9530: // guardian_boost child8179e54a.
		return true
	default:
		return false
	}
}

func (probe roiRaidAksisEffectProbe) publicationGuard() storyPublicationGuard {
	return roiRaidAksisEffectProbeGuard{probe: probe}
}

type roiRaidAksisEffectProbeGuard struct{ probe roiRaidAksisEffectProbe }

func (activity *activityInstance) roiRaidAksisEffectRosterComplete(roster []uint64) bool {
	for _, member := range activity.missionParticipants() {
		participant, admitted := member.checkpointParticipant()
		if admitted && !slices.Contains(roster, participant.identity.CharacterKey) {
			return false
		}
	}
	return true
}

func (guard roiRaidAksisEffectProbeGuard) validateStoryPublication(source *Session, core *selectedAccountCore) error {
	probe := guard.probe
	if source == nil || core == nil || core.Admission == nil || len(probe.Bindings) == 0 ||
		core.Admission.PlayerSlots != len(probe.Roster) || len(probe.Roster) > 20 {
		return fmt.Errorf("aksis effect probe complete source roster changed")
	}
	characters := core.missionPlayerCharacters()
	if !slices.Equal(characters[:core.Admission.PlayerSlots], probe.Roster) {
		return fmt.Errorf("aksis effect probe complete source roster changed")
	}
	for _, binding := range probe.Bindings {
		if err := binding.publicationGuard().validateStoryPublication(source, core); err != nil {
			return err
		}
	}
	return nil
}

// Native include/exclude operations build an ordered set. IncludeEffect then
// IncludePlayer would be a union. Instead, prove every occupied source F12 and
// exclude all other players. Six raid members require at most six predicates.
// Unknown, dead, duplicate or unadmitted occupied slots refuse the entire query;
// they are never omitted to fit the eight-predicate native capacity.
func (activity *activityInstance) prepareROIRaidAksisEffectProbe(source *Session, target uint64, identifier uint32, state map[string]any, publicationID string) (roiRaidAksisEffectProbe, []storySensorCommand, bool, error) {
	if state["phase"] != "guard" && state["phase"] != "guard-boss" {
		return roiRaidAksisEffectProbe{}, nil, false, nil
	}
	return activity.prepareROIRaidEffectProbe(source, target, identifier, state, publicationID)
}

func (activity *activityInstance) prepareROIRaidEffectProbe(source *Session, target uint64, identifier uint32, state map[string]any, publicationID string) (roiRaidAksisEffectProbe, []storySensorCommand, bool, error) {
	probe := roiRaidAksisEffectProbe{Target: target, Identifier: identifier}
	if target == 0 || !roiRaidAksisKnownEffect(identifier) {
		return probe, nil, false, fmt.Errorf("aksis effect probe lacks a qualified source identifier or target")
	}
	if source == nil {
		return probe, nil, false, nil
	}
	epoch, valid := state["sceneEpoch"].(float64)
	if !valid || epoch <= 0 || epoch > 0x7fffffff || epoch != float64(int32(epoch)) {
		return probe, nil, false, nil
	}
	probe.Epoch = epoch
	source.mu.Lock()
	core := source.selectedCore
	if core == nil || core.Admission == nil || core.Admission.PlayerSlots < 1 || core.Admission.PlayerSlots > 20 {
		source.mu.Unlock()
		return probe, nil, false, nil
	}
	characters := core.missionPlayerCharacters()
	probe.Roster = slices.Clone(characters[:core.Admission.PlayerSlots])
	source.mu.Unlock()
	if !activity.roiRaidAksisEffectRosterComplete(probe.Roster) {
		return probe, nil, false, nil
	}
	seen := make(map[uint64]bool)
	for _, character := range probe.Roster {
		if character == 0 {
			continue
		}
		if seen[character] || len(seen) == 6 {
			return probe, nil, false, nil
		}
		seen[character] = true
	}
	if !seen[target] {
		return probe, nil, false, nil
	}
	probe.Filter.Predicates = []ObjectFilterPredicate{PlayerEffectFilterPredicate{Identifier: identifier}}
	var commands []storySensorCommand
	for _, character := range probe.Roster {
		if character == 0 {
			continue
		}
		binding, command, current, err := activity.prepareROIRaidPlayerProbe(source, character, state, publicationID)
		if err != nil || !current {
			return probe, nil, false, err
		}
		probe.Bindings = append(probe.Bindings, binding)
		if character != target {
			probe.Filter.Predicates = append(probe.Filter.Predicates,
				PlayerSensorReferenceFilterPredicate{Operation: ObjectFilterExclude, Player: binding.Reference})
		}
		if command != nil {
			commands = append(commands, *command)
		}
	}
	source.mu.Lock()
	err := probe.publicationGuard().validateStoryPublication(source, source.selectedCore)
	source.mu.Unlock()
	if err != nil {
		return probe, nil, false, nil
	}
	return probe, commands, true, nil
}

func (activity *activityInstance) publishedROIRaidAksisEffectProbe(source *Session, probe roiRaidAksisEffectProbe, state map[string]any) bool {
	if source == nil || state["sceneEpoch"] != probe.Epoch ||
		state["phase"] != "guard" && state["phase"] != "guard-boss" ||
		!activity.roiRaidAksisEffectRosterComplete(probe.Roster) {
		return false
	}
	source.mu.Lock()
	err := probe.publicationGuard().validateStoryPublication(source, source.selectedCore)
	source.mu.Unlock()
	if err != nil {
		return false
	}
	for _, binding := range probe.Bindings {
		if !activity.publishedROIRaidPlayerProbe(source, binding, state) {
			return false
		}
	}
	return true
}
