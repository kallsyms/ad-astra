package bap

import (
	"context"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The three actual unmanaged station interactables share accepted-use event107.
// Native854 identifies the player, not a station. Retain the exact accepted
// action/life for a separate personal volume query; never guess from the F4
// spark anchors, an aggregate station count or the reporting simulator's body.
func (activity *activityInstance) roiRaidFoundryStationUseInput(ctx context.Context, session *Session, incident StoryIncident, state map[string]any, phase roiRaidPhaseContract) error {
	foundry, _ := state["foundry"].(map[string]any)
	if phase.Name != "foundry" || foundry["stage"] != "voltage" {
		return nil
	}
	report, err := DecodeROIRaidNamedPlayerIncident(incident, ROIRaidNativeStationUsed)
	if err != nil || !report.ownedBy(report.Player.CharacterKey) {
		return nil
	}
	player, life, ready := activity.roiRaidPlayerForCharacter(session, report.Player.CharacterKey, state)
	if !ready {
		return nil
	}
	players, _ := state["players"].(map[string]any)
	person, _ := players["id:"+player].(map[string]any)
	session.mu.Lock()
	core := session.selectedCore
	if core == nil || core.combatAdmissionIdentity == ([32]byte{}) || session.resourceJoinGeneration == 0 {
		session.mu.Unlock()
		return nil
	}
	admission, join := fmt.Sprintf("%x", core.combatAdmissionIdentity), fmt.Sprintf("%016x", session.resourceJoinGeneration)
	session.mu.Unlock()
	use := fmt.Sprintf("%s/%s/%08x", admission, join, report.Header.Serial)
	source := "f-use/" + admission + "/" + join
	// The native serial is retained unchanged. The internal observation key
	// uses serial+1 because zero is a valid u32 but not a positive policy clock.
	return activity.game.Dispatch(ctx, game.Event{
		ID: "roi/foundry/use/" + use, Type: "roi.foundry.use.reported",
		Data: map[string]any{
			"epoch": state["sceneEpoch"], "source": source, "generation": state["sceneEpoch"],
			"sequence": uint64(report.Header.Serial) + 1, "serial": report.Header.Serial, "atUnixMilli": time.Now().UnixMilli(),
			"use": use, "player": player, "playerLife": life, "admission": person["admission"],
			"participant": person["participant"], "nativeSource": person["nativeSource"],
			"sourceAdmission": admission, "sourceJoin": join, "nativeAcceptedUse": true,
			// The owner-qualified Guardian25c8 flags0 selector executes this
			// station's positive233a charge_buff criterion before ordinary use.
			// Source-v7 and the actual timed107/query capture are independent
			// of server-side synthetic per-beacon voltage counters.
			"nativeChargeCriterion": "22ea417b",
		},
	})
}
