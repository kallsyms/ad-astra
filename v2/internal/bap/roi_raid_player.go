package bap

import (
	"context"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The common lifecycle owns death and resurrection qualification. A fresh F12
// can introduce an admitted player, but cannot resurrect a life that still has
// a qualified death. The reducer allocates life numbers durably; native sequence
// numbers and a client-provided life number never choose that lifetime.
func (activity *activityInstance) roiRaidPlayerInput(ctx context.Context, session *Session, request SelectedAccountRequest, state map[string]any, phase roiRaidPhaseContract) error {
	if !activity.roiRaidReporterCurrent(session, request, phase) {
		return nil
	}
	participant, admitted := activity.checkpointParticipant()
	if !admitted || participant.session != session || !activity.observeCheckpointLife() || activity.checkpointLife.dead ||
		activity.group != nil && !activity.missionInteractionParticipantCurrent(participant) {
		return nil
	}
	session.mu.Lock()
	core := session.selectedCore
	if !missionInteractionPlayerReady(core, session.restorationWire()) {
		session.mu.Unlock()
		return nil
	}
	player := core.Senses[core.primaryPlayerSensorKey()]
	admission := fmt.Sprintf("%x", core.combatAdmissionIdentity)
	source := fmt.Sprintf("player/%s/%x/%02x", admission, core.PhaseScenes.occurrence, player.LoadEpoch)
	session.mu.Unlock()
	id := fmt.Sprintf("%016x", participant.identity.CharacterKey)
	return activity.game.Dispatch(ctx, game.Event{
		ID:   fmt.Sprintf("roi/player/%v/%s/%d", state["sceneEpoch"], source, player.Sequence),
		Type: "roi.player.observed", Data: map[string]any{
			"epoch": state["sceneEpoch"], "source": source, "generation": state["sceneEpoch"],
			"sequence": player.Sequence, "atUnixMilli": time.Now().UnixMilli(),
			"player": id, "participant": activity.owner, "admission": admission,
		},
	})
}

// A source-qualified nonplayer report may describe another admitted member.
// Resolve that native parent through the authenticated roster and the target's
// own ready/living admission. The reporting simulator never chooses a new
// player identity or borrows its own life number for a guest.
func (activity *activityInstance) roiRaidPlayerForCharacter(reporter *Session, character uint64, state map[string]any) (string, float64, bool) {
	phaseName, _ := state["phase"].(string)
	_, phase, supported := roiRaidPhase(phaseName)
	if !supported || character == 0 || reporter == nil {
		return "", 0, false
	}
	reporter.mu.Lock()
	token := reporter.serviceToken
	reporter.mu.Unlock()
	if !activity.roiRaidReporterCurrent(reporter, SelectedAccountRequest{ServiceToken: token}, phase) {
		return "", 0, false
	}
	var target *activityInstance
	for _, member := range activity.missionParticipants() {
		participant, admitted := member.checkpointParticipant()
		if !admitted || participant.identity.CharacterKey != character {
			continue
		}
		if target != nil {
			return "", 0, false
		}
		target = member
	}
	if target == nil {
		return "", 0, false
	}
	return target.roiRaidCurrentPlayer(target.sockets[0], state)
}

// Action translators obtain a current personal life only after observing this
// exact native admission. This also fences replacement C03s before their first
// ready F12 and avoids trusting a character key supplied by an incident.
func (activity *activityInstance) roiRaidCurrentPlayer(session *Session, state map[string]any) (string, float64, bool) {
	phaseName, _ := state["phase"].(string)
	_, phase, supported := roiRaidPhase(phaseName)
	if !supported || session == nil || session.closed.Load() || activity.sockets[0] != session ||
		session.activity != activity || activity.retired || activity.checkpointLife.dead {
		return "", 0, false
	}
	session.mu.Lock()
	core := session.selectedCore
	wire := session.restorationWire()
	if core == nil || !session.selectedCoreOwned || core.Selection != roiRaidNormalSelection ||
		core.Catalog != roiRaidCatalog || core.combatAdmissionIdentity == ([32]byte{}) ||
		core.Load.Epoch != wire.sensorEpoch || !missionInteractionPlayerReady(core, wire) ||
		wire.current.Index != phase.MapBubble<<3 {
		session.mu.Unlock()
		return "", 0, false
	}
	id := fmt.Sprintf("%016x", core.Join.Identity.CharacterKey)
	admission := fmt.Sprintf("%x", core.combatAdmissionIdentity)
	session.mu.Unlock()
	if activity.group != nil {
		participant, admitted := activity.checkpointParticipant()
		if !admitted || !activity.missionInteractionParticipantCurrent(participant) {
			return "", 0, false
		}
	}
	players, _ := state["players"].(map[string]any)
	value, _ := players["id:"+id].(map[string]any)
	life, _ := value["life"].(float64)
	return id, life, life > 0 && value["connected"] == true && value["alive"] == true &&
		value["admission"] == admission && value["participant"] == activity.owner
}

// The authenticated group roster owns departure. Missing readiness, a loading
// peer and a missing monitor report do not remove an admitted player.
func (activity *activityInstance) roiRaidDepartedPlayers(ctx context.Context, state map[string]any) error {
	if activity.group == nil {
		return nil
	}
	present := make(map[string]bool)
	for _, member := range activity.missionParticipants() {
		present[member.owner] = true
	}
	players, _ := state["players"].(map[string]any)
	for id, raw := range players {
		value, _ := raw.(map[string]any)
		owner, _ := value["participant"].(string)
		if owner == "" || present[owner] || value["connected"] != true {
			continue
		}
		if err := activity.game.Dispatch(ctx, game.Event{
			ID:   fmt.Sprintf("roi/departed/%s/%v/%v", id, value["admission"], value["life"]),
			Type: "roi.player.departed", Data: map[string]any{
				"player": id[3:], "participant": owner, "admission": value["admission"], "playerLife": value["life"],
			},
		}); err != nil {
			return err
		}
	}
	return nil
}
