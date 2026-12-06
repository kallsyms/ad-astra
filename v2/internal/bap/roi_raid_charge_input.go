package bap

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The installed charge carry emits native717 when the current Guardian gains
// the held SIVA attachment and native1920 when ordinary R2 releases it. Neither
// report names a target. Vosik attribution therefore remains pending until the
// separately requested native boss shield getter reports a real decrease.
func (activity *activityInstance) roiRaidChargeInput(ctx context.Context, session *Session, incident StoryIncident, state map[string]any, phase roiRaidPhaseContract) error {
	if phase.Name != "nest-boss" || state["interrupted"] == true || state["completed"] == true {
		return nil
	}
	vosik, _ := state["vosik"].(map[string]any)
	if vosik["stage"] != "charges" || vosik["chargePlan"] == nil {
		return nil
	}
	held, heldErr := DecodeROIRaidNamedPlayerIncident(incident, ROIRaidNativeChargeHeldCallback)
	thrown, thrownErr := DecodeROIRaidNamedPlayerIncident(incident, ROIRaidNativeChargeThrown)
	if (heldErr == nil) == (thrownErr == nil) {
		return nil
	}
	report := held
	if thrownErr == nil {
		report = thrown
	}
	if report.Header.Serial == 0 || !report.ownedBy(report.Player.CharacterKey) {
		return nil
	}
	player, life, ready := activity.roiRaidPlayerForCharacter(session, report.Player.CharacterKey, state)
	if !ready {
		return nil
	}
	epoch, epochOK := roiRaidJSONInteger(state["sceneEpoch"])
	batch, batchOK := roiRaidJSONInteger(vosik["batch"])
	if !epochOK || epoch <= 0 || !batchOK || batch <= 0 {
		return nil
	}
	session.mu.Lock()
	core := session.selectedCore
	if core == nil || core.combatAdmissionIdentity == ([32]byte{}) || session.resourceJoinGeneration == 0 {
		session.mu.Unlock()
		return nil
	}
	admission := fmt.Sprintf("%x", core.combatAdmissionIdentity)
	join := session.resourceJoinGeneration
	session.mu.Unlock()
	source := fmt.Sprintf("vosik-charge/%016x/%016x", report.Player.CharacterKey, join)
	now := time.Now().UnixMilli()
	base := map[string]any{
		"epoch": epoch, "source": source, "generation": epoch,
		"sequence": report.Header.Serial, "atUnixMilli": now,
		"player": player, "playerLife": life, "batch": batch,
		"nativeCarry": true, "sourceAdmission": admission,
		"sourceJoin": fmt.Sprintf("%016x", join),
	}
	if thrownErr == nil {
		players, _ := state["players"].(map[string]any)
		person, _ := players["id:"+player].(map[string]any)
		identity, _ := person["held"].(string)
		pickups, _ := state["pickups"].(map[string]any)
		item, _ := pickups["id:"+identity].(map[string]any)
		lane, laneOK := roiRaidJSONInteger(item["lane"])
		itemBatch, itemBatchOK := roiRaidJSONInteger(item["batch"])
		generation, generationOK := roiRaidJSONInteger(item["generation"])
		if identity == "" || item["kind"] != "charge" || item["owner"] != player || item["consumed"] == true ||
			!laneOK || lane < 0 || lane >= 3 || !itemBatchOK || itemBatch != batch || !generationOK || generation <= 0 {
			return nil
		}
		base["pickup"], base["pickupGeneration"], base["lane"] = identity, generation, lane
		base["nativeThrow"] = true
		return activity.game.Dispatch(ctx, game.Event{
			ID:   fmt.Sprintf("roi/vosik/charge/%d/%s/%d/thrown", epoch, identity, report.Header.Serial),
			Type: "roi.charge.thrown", Data: base,
		})
	}

	players, _ := state["players"].(map[string]any)
	person, _ := players["id:"+player].(map[string]any)
	if person["held"] != nil {
		return nil
	}
	used := [3]bool{}
	if impacts, ok := vosik["batchImpacts"].(map[string]any); ok {
		for lane := range 3 {
			_, used[lane] = impacts["id:"+strconv.Itoa(lane)]
		}
	}
	if pickups, ok := state["pickups"].(map[string]any); ok {
		for _, raw := range pickups {
			item, _ := raw.(map[string]any)
			itemBatch, batchValid := roiRaidJSONInteger(item["batch"])
			lane, laneValid := roiRaidJSONInteger(item["lane"])
			if item["kind"] == "charge" && item["consumed"] != true && batchValid && itemBatch == batch && laneValid && lane >= 0 && lane < 3 {
				used[lane] = true
			}
		}
	}
	lane := -1
	for index, occupied := range used {
		if !occupied {
			lane = index
			break
		}
	}
	if lane < 0 {
		return nil
	}
	identity := fmt.Sprintf("vosik/%d/%d/%d/%08x", epoch, batch, lane, report.Header.Serial)
	generation := int(report.Header.Serial)
	base["pickup"], base["pickupGeneration"], base["kind"], base["lane"] = identity, generation, "charge", lane
	created := game.Event{ID: "roi/vosik/charge/" + identity + "/created", Type: "roi.pickup.created", Data: base}
	if err := activity.game.Dispatch(ctx, created); err != nil {
		return err
	}
	return activity.game.Dispatch(ctx, game.Event{ID: "roi/vosik/charge/" + identity + "/taken", Type: "roi.pickup.taken", Data: base})
}

func roiRaidJSONInteger(value any) (int, bool) {
	number, ok := value.(float64)
	integer := int(number)
	return integer, ok && float64(integer) == number
}
