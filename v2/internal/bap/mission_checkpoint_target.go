package bap

import "github.com/kallsyms/ad-astra/v2/internal/game"

// A recovery target is selected from an authenticated participant's actual
// Current and the existing checkpoint phase contract. It is independent of the
// last party traversal observation, and never grants a new native admission.
// The activity event lock owns the target and its immutable native scope.
type missionCheckpointTarget struct {
	participant missionCheckpointParticipant
	scene       string
	phase       string
}

func (a *activityInstance) localCheckpointTarget(participant missionCheckpointParticipant, state map[string]any) (*missionCheckpointTarget, bool) {
	policy := a.checkpointPolicy()
	phase, _ := state["phase"].(string)
	epoch, _ := state["sceneEpoch"].(float64)
	if policy == nil || epoch != float64(participant.sceneEpoch) {
		return nil, false
	}
	var target *missionCheckpointTarget
	for scene, encounter := range policy.Scenes {
		if encounter.Scene.Index != participant.current.Index || !policy.supports(scene, phase) {
			continue
		}
		if target != nil {
			return nil, false // Ambiguity never chooses an arbitrary map alias.
		}
		target = &missionCheckpointTarget{participant: participant, scene: scene, phase: phase}
	}
	return target, target != nil
}

func (target *missionCheckpointTarget) journal() map[string]any {
	return map[string]any{"scene": target.scene, "phase": target.phase,
		"index": target.participant.current.Index, "epoch": target.participant.sceneEpoch}
}

func (target *missionCheckpointTarget) matchesJournal(state map[string]any) bool {
	if target == nil {
		return false
	}
	value, ok := state["checkpointTarget"].(map[string]any)
	return ok && value["scene"] == target.scene && value["phase"] == target.phase &&
		value["index"] == float64(target.participant.current.Index) &&
		value["epoch"] == float64(target.participant.sceneEpoch) &&
		state["sceneEpoch"] == float64(target.participant.sceneEpoch) && target.matchesPhase(state)
}

// An independently journaled terminal failure can supersede an interrupted
// combat phase, as Shadow Call's real deadline does. It may reuse this target
// only through that activity's already registered forced-recovery phase.
func (target *missionCheckpointTarget) matchesPhase(state map[string]any) bool {
	if state["phase"] == target.phase {
		return true
	}
	phase, _ := state["phase"].(string)
	return state["checkpointRequired"] == true && target.participant.activity != nil &&
		target.participant.activity.checkpointPolicy().supports(target.scene, phase)
}

// Only server-qualified deaths receive this field. It accompanies the existing
// durable combat event, so replay cannot reinterpret its target from a peer's
// later scene label. Historical journals keep their original no-target path.
func (a *activityInstance) addCheckpointTarget(event *game.Event) {
	if event.Data["checkpointWipe"] == true && a.checkpointLife.target != nil {
		event.Data["checkpointTarget"] = a.checkpointLife.target.journal()
	}
}

func (a *activityInstance) checkpointRecoveryScene(state map[string]any, s *Session) (string, float64, *missionCheckpointTarget, bool) {
	if _, modern := state["checkpointTarget"]; modern {
		target := a.checkpointLife.target
		if a.group != nil && a.group.checkpointAttempt != nil {
			for _, candidate := range a.group.checkpointAttempt.targets {
				if candidate.participant.activity == a {
					target = candidate
					break
				}
			}
		}
		participant, valid := a.checkpointParticipant()
		if !valid || target == nil || participant != target.participant || !target.matchesJournal(state) ||
			s != participant.session {
			return "", 0, nil, false
		}
		return target.scene, float64(target.participant.sceneEpoch), target, true
	}
	scene, _ := state["scene"].(string)
	epoch, _ := state["sceneEpoch"].(float64)
	return scene, epoch, nil, true
}

func (a *activityInstance) checkpointRespawnTarget(s *Session, event game.Event) game.Event {
	target := a.checkpoint.target
	if target == nil {
		target = a.checkpointLife.target
	}
	if target == nil || s != a.sockets[0] || !target.matchesJournal(a.game.Snapshot().State) {
		return event
	}
	participant, valid := a.checkpointParticipant()
	if !valid || participant != target.participant {
		return event
	}
	data := make(map[string]any, len(event.Data)+2)
	for key, value := range event.Data {
		data[key] = value
	}
	data["scene"], data["epoch"] = target.scene, float64(target.participant.sceneEpoch)
	if a.checkpoint.state == nil && a.game.Snapshot().State["interrupted"] == true {
		// The real resurrection can beat an arm/generator failure. No reset
		// controller exists to clear; continue this same live encounter.
		data["checkpointCancelled"] = true
	}
	event.Data = data
	return event
}

// The qualifier may record only its calling life before Dispatch. A failed
// durable final-death write must never suppress another participant's zone.
func (a *activityInstance) commitCheckpointDeathFallback() {
	definition, _ := a.activityDefinition()
	if definition.RespawnRestriction == nil {
		return
	}
	if members, valid := a.checkpointPartyRoster(); valid {
		a.beginSplitCheckpointFallback(members)
	}
}
