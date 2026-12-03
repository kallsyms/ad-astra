package bap

import (
	"fmt"
	"slices"
)

// A personal probe binds an authenticated living target to the simulator's own
// common F12 assignment. The guest's private sensor index is not that proof.
// This value is local to one native admission; durable mechanics retain its
// scalar identities, never its core pointer or a claim that a write succeeded.
type roiRaidPlayerProbeBinding struct {
	Character       uint64
	Player          string
	Life            float64
	TargetAdmission string
	Reference       SensorReference
	SourceAdmission [32]byte
	SourceJoin      uint64
	SourceToken     [8]byte
	SourceEpoch     byte
	SourceIndex     int32
	PublicationID   string
	NeedsWrite      bool
	sourceCore      *selectedAccountCore
}

func (binding roiRaidPlayerProbeBinding) publicationGuard() storyPublicationGuard {
	return roiRaidPlayerProbeGuard{binding: binding}
}

type roiRaidPlayerProbeGuard struct{ binding roiRaidPlayerProbeBinding }

// The ordinary writer invokes this under source Session.mu. Target lifetime
// qualification belongs to the later observer; no other session is locked here.
func (guard roiRaidPlayerProbeGuard) validateStoryPublication(source *Session, core *selectedAccountCore) error {
	binding := guard.binding
	if source == nil || core == nil || core != binding.sourceCore || source.closed.Load() ||
		!source.selectedCoreOwned || source.selectedCore != core || source.serviceToken != binding.SourceToken ||
		len(source.towerBubble.pendingScene) != 0 || binding.SourceJoin == 0 ||
		source.resourceJoinGeneration != binding.SourceJoin || core.combatAdmissionIdentity != binding.SourceAdmission ||
		core.Load.Epoch != binding.SourceEpoch || source.restorationWire().sensorEpoch != binding.SourceEpoch ||
		core.Selection != roiRaidNormalSelection || core.Catalog != roiRaidCatalog ||
		core.Role != SelectedAccountPrimaryStream || source.towerBubble.current == nil ||
		source.towerBubble.current.Index != binding.SourceIndex || core.Admission == nil ||
		core.Admission.PlayerSlots < 1 || core.Admission.PlayerSlots > 20 ||
		binding.Reference.Registry != core.Admission.Registry || binding.Reference.Family != 12 {
		return fmt.Errorf("raid personal probe source admission changed")
	}
	slot := int(binding.Reference.Index) - core.Admission.FirstPlayer
	characters := core.missionPlayerCharacters()
	if slot < 0 || slot >= core.Admission.PlayerSlots || slot >= len(characters) || characters[slot] != binding.Character {
		return fmt.Errorf("raid personal probe source roster binding changed")
	}
	count := 0
	for _, character := range characters[:core.Admission.PlayerSlots] {
		if character == binding.Character {
			count++
		}
	}
	if count != 1 {
		return fmt.Errorf("raid personal probe source roster is ambiguous")
	}
	return nil
}

// The optional command is an ordinary current F12 publication, not evidence of
// an earlier write. It preserves the complete existing baseline/retained merge.
// Callers include it before their filter/monitor commands in one frozen plan,
// attach binding.publicationGuard() to those commands, then require the separate
// publishedROIRaidPlayerProbe check before accepting any personal observation.
func (activity *activityInstance) prepareROIRaidPlayerProbe(source *Session, character uint64, state map[string]any, publicationID string) (roiRaidPlayerProbeBinding, *storySensorCommand, bool, error) {
	var binding roiRaidPlayerProbeBinding
	if publicationID == "" || len(publicationID) > 1024 {
		return binding, nil, false, fmt.Errorf("raid personal probe requires its stable publication identity")
	}
	player, life, current := activity.roiRaidPlayerForCharacter(source, character, state)
	if !current {
		return binding, nil, false, nil
	}
	players, _ := state["players"].(map[string]any)
	target, _ := players["id:"+player].(map[string]any)
	admission, valid := target["admission"].(string)
	if !valid || admission == "" {
		return binding, nil, false, nil
	}
	phaseName, _ := state["phase"].(string)
	_, phase, supported := roiRaidPhase(phaseName)
	if !supported {
		return binding, nil, false, nil
	}
	scene, err := destinationPackageScene(roiRaidCatalog, phase.MapBubble<<3)
	if err != nil {
		return binding, nil, false, err
	}
	source.mu.Lock()
	defer source.mu.Unlock()
	core := source.selectedCore
	if core == nil || core.Admission == nil || core.Admission.Registry != roiRaidCommonRegistry ||
		core.Admission.PlayerSlots < 1 || core.Admission.PlayerSlots > 20 {
		return binding, nil, false, nil
	}
	characters := core.missionPlayerCharacters()
	slot := -1
	for index, candidate := range characters[:core.Admission.PlayerSlots] {
		if candidate == character {
			if slot >= 0 {
				return binding, nil, false, nil
			}
			slot = index
		}
	}
	if slot < 0 {
		return binding, nil, false, nil
	}
	key := StorySensorKey{core.Admission.Registry, 12, core.Admission.FirstPlayer + slot}
	var definition SensorInitialDefinition
	matches := 0
	for _, candidate := range scene.Sensors {
		candidateKey, err := candidate.sensorKey()
		if err == nil && candidateKey == key && candidate.Global && sensorResourceScopeAllows(candidate, SelectedAccountPrimaryStream) {
			definition = candidate
			matches++
		}
	}
	if matches != 1 || definition.Name == "" {
		return binding, nil, false, fmt.Errorf("raid personal probe lacks a unique source F12 controller")
	}
	baseline, err := core.storyBaselineAuthorities()
	if err != nil {
		return binding, nil, false, err
	}
	authority, known := baseline[key].(missionPlayerState)
	if !known || authority.CharacterKey != character {
		return binding, nil, false, nil
	}
	binding = roiRaidPlayerProbeBinding{
		Character: character, Player: player, Life: life, TargetAdmission: admission,
		Reference: SensorReference{key.Key, 12, int16(key.Index)}, SourceAdmission: core.combatAdmissionIdentity,
		SourceJoin: source.resourceJoinGeneration, SourceToken: source.serviceToken, SourceEpoch: core.Load.Epoch,
		SourceIndex: phase.MapBubble << 3, PublicationID: publicationID, sourceCore: core,
	}
	guard := binding.publicationGuard()
	if err := guard.validateStoryPublication(source, core); err != nil {
		return roiRaidPlayerProbeBinding{}, nil, false, nil
	}
	_, retained := core.MissionAuthority[key].(missionPlayerState)
	plan, _, role, valid := activity.matchingStoryPublicationOwner(source, core)
	if !valid {
		return roiRaidPlayerProbeBinding{}, nil, false, nil
	}
	unwritten := false
	if plan != nil {
		for _, batch := range plan.batches {
			if _, affected := batch.after[key]; affected && batch.role == role &&
				(batch.receipt == nil || !batch.receipt.written.Load()) {
				unwritten = true
			}
		}
	}
	binding.NeedsWrite = !retained || unwritten
	if published, exists := activity.publishedStrikeCaptureAuthority(source, core, key).(missionPlayerState); exists && !binding.NeedsWrite {
		if published.CharacterKey != character {
			return roiRaidPlayerProbeBinding{}, nil, false, nil
		}
		return binding, nil, true, nil
	}
	authority.Adjustments = slices.Clone(authority.Adjustments)
	authority.ObjectTokens = slices.Clone(authority.ObjectTokens)
	command := &storySensorCommand{Role: 1, Registry: key.Key, Name: definition.Name, Family: 12,
		State: authority, PublicationGuard: guard, PreservePlayerReference: true}
	return binding, command, true, nil
}

func (activity *activityInstance) publishedROIRaidPlayerProbe(source *Session, binding roiRaidPlayerProbeBinding, state map[string]any) bool {
	if binding.NeedsWrite && !activity.storyApplied[binding.PublicationID] {
		return false
	}
	current, pending, qualified, err := activity.prepareROIRaidPlayerProbe(source, binding.Character, state, binding.PublicationID)
	current.NeedsWrite = binding.NeedsWrite
	return err == nil && qualified && pending == nil && current == binding
}
