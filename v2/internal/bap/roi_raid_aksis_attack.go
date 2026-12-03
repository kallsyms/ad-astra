package bap

import (
	"encoding/hex"
	"fmt"
	"math"
)

// Retain the actual C12 classification until the later actor getter retires.
// No source-qualified cannon allocation or charged-hit permission follows from
// this diagnostic object. In particular, the actual Golden Gun-associated
// native fixture shares two of the three source cannon labels.
func (activity *activityInstance) roiRaidAksisNativeAttack(session *Session, report CombatIncident, state map[string]any, source string, generation uint32, atUnixMilli int64) map[string]any {
	if session == nil || generation == 0 || generation > 0x7fffffff || atUnixMilli <= 0 ||
		report.Context.Header.Serial == 0 || report.Context.Unknown40 < -1 || report.Context.Unknown40 > 6 {
		return nil
	}
	session.mu.Lock()
	core := session.selectedCore
	if core == nil || core.combatAdmissionIdentity == ([32]byte{}) || session.resourceJoinGeneration == 0 ||
		report.Context.Header.Subject.Key != core.Join.Identity.CharacterKey {
		session.mu.Unlock()
		return nil
	}
	admission := fmt.Sprintf("%x", core.combatAdmissionIdentity)
	join := fmt.Sprintf("%016x", session.resourceJoinGeneration)
	session.mu.Unlock()
	_, compactError := DecodeOrbisCombatAttackTags(report.Context.AppliedHitTags)
	attack := map[string]any{
		"version": 1, "build": 56578, "dictionary": "80aacb82",
		"compactAppliedHitTags": hex.EncodeToString(report.Context.AppliedHitTags[:]),
		"compactValid":          compactError == nil,
		"context40":             report.Context.Unknown40,
		"source":                source, "serial": report.Context.Header.Serial,
		"actorGeneration": generation, "epoch": state["sceneEpoch"],
		"sourceAdmission": admission, "sourceJoin": join, "atUnixMilli": atUnixMilli,
	}
	if state["phase"] == "guard" {
		actors, _ := state["actors"].(map[string]any)
		actor, _ := actors["id:"+source].(map[string]any)
		round, present := actor["containmentRound"].(float64)
		if !present || round < 0 || round > 2 || math.Trunc(round) != round || actor["generation"] != float64(generation) {
			return nil
		}
		// Retain the producing actor's round, never a newer current round.
		attack["containmentRound"] = round
	}
	if report.Attacker.CharacterKey == nil {
		return attack
	}
	character := *report.Attacker.CharacterKey
	attack["attackerCharacter"] = fmt.Sprintf("%016x", character)
	player, life, current := activity.roiRaidPlayerForCharacter(session, character, state)
	if !current {
		return attack // An unresolved/NPC attacker never borrows the reporter.
	}
	players, _ := state["players"].(map[string]any)
	person, _ := players["id:"+player].(map[string]any)
	attack["attackerCurrent"] = map[string]any{
		"player": player, "life": life, "admission": person["admission"], "participant": person["participant"],
	}
	return attack
}
