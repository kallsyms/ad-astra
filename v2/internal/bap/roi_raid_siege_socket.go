package bap

import (
	"context"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The rig's three real interaction children each invoke a distinct2761 named
// incident before the common socket event. Only the distinct event can select
// a socket. The common event alone and a nonplayer F4 parent never install.
// Source: roi-raid-siege-source.json.gz and roi-raid-named-incident-source.json.gz.
func (activity *activityInstance) roiRaidSiegeSocketInput(ctx context.Context, session *Session, incident StoryIncident, state map[string]any, phase roiRaidPhaseContract) error {
	if phase.Name != "horizon" || state["interrupted"] == true || state["completed"] == true {
		return nil
	}
	siege, _ := state["siege"].(map[string]any)
	if siege["stage"] != "repair" || siege["meksisDead"] != true {
		return nil
	}
	var report ROIRaidNamedPlayerIncident
	socket := -1
	for index, native := range [...]uint16{ROIRaidNativeSocketA, ROIRaidNativeSocketB, ROIRaidNativeSocketC} {
		decoded, err := DecodeROIRaidNamedPlayerIncident(incident, native)
		if err != nil {
			continue
		}
		if socket >= 0 {
			return nil // A compound cannot choose two distinct repair sockets.
		}
		socket, report = index, decoded
	}
	if socket < 0 || report.Header.Serial == 0 || !report.ownedBy(report.Player.CharacterKey) {
		return nil
	}
	player, life, current := activity.roiRaidPlayerForCharacter(session, report.Player.CharacterKey, state)
	if !current {
		return nil
	}
	part := roiRaidSiegeParts[socket]
	identity := roiRaidSiegePartIdentity(part)
	players, _ := state["players"].(map[string]any)
	owner, _ := players["id:"+player].(map[string]any)
	pickups, _ := state["pickups"].(map[string]any)
	item, _ := pickups["id:"+identity].(map[string]any)
	if item == nil || item["kind"] != "part" || item["part"] != float64(socket) ||
		item["consumed"] == true || item["awaitingRelease"] == true || item["owner"] != player || owner["held"] != identity {
		return nil
	}
	// Preserve the actual published rig/part cohort. A retained pickup from an
	// earlier allocation cannot authorize an accepted action in a newer one.
	session.mu.Lock()
	core := session.selectedCore
	if core == nil {
		session.mu.Unlock()
		return nil
	}
	rig, rigPublished := activity.publishedStrikeCaptureAuthority(session, core,
		StorySensorKey{roiRaidSiegeRegistry, 4, 0}).(ObjectInitialState)
	demand, partPublished := activity.publishedStrikeCaptureAuthority(session, core,
		StorySensorKey{roiRaidSiegeRegistry, 4, part.Index}).(ObjectInitialState)
	admission, join := fmt.Sprintf("%x", core.combatAdmissionIdentity), session.resourceJoinGeneration
	session.mu.Unlock()
	requests := 0
	for _, argument := range demand.Arguments {
		if argument.ReportBoundEntity {
			requests++
		}
	}
	if !rigPublished || !rig.Enabled || rig.Generation <= 0 || !partPublished || !demand.Enabled ||
		demand.Generation <= 0 || item["generation"] != float64(demand.Generation) || requests != 1 || join == 0 {
		return nil
	}
	source := fmt.Sprintf("siege/socket/%d/%s/%016x", socket, admission, join)
	return activity.game.Dispatch(ctx, game.Event{
		ID:   fmt.Sprintf("roi/%v/%s/%d", state["sceneEpoch"], source, report.Header.Serial),
		Type: "roi.siege.install", Data: map[string]any{
			"epoch": state["sceneEpoch"], "source": source, "generation": demand.Generation,
			"sequence": report.Header.Serial, "atUnixMilli": time.Now().UnixMilli(),
			"player": player, "playerLife": life, "pickup": identity, "pickupGeneration": demand.Generation,
			"socket": socket, "nativeInstalled": true,
		},
	})
}
