package bap

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Retail footage shows 0:51 approximately nine seconds after the final scan.
// See progress_logs/ps4-port/roi-tomb-chamber-source.md for the timing bound.
const roiTombEscapeDuration = time.Minute
const roiTombChamberRespawn uint32 = 0x3e774ad3
const roiTombEscapeObjective = "mission_mutt_tomb_escape_phase.mutt_tomb_escape_objective._player_objective"

func roiCampaignEscapeDeadline(state map[string]any) int64 {
	deadline, ok := state["escapeDeadline"].(float64)
	if !ok || math.IsNaN(deadline) || deadline <= 0 || deadline > 1<<53-1 || math.Trunc(deadline) != deadline {
		return 0
	}
	return int64(deadline)
}

func roiTombEscapeKillVolume(enabled bool) storySensorCommand {
	// F30:147 and F58:280 are the installed Site 6 blast toggle and volume.
	mode := int8(0)
	if enabled {
		mode = 1
	}
	return storySensorCommand{Role: 1, Registry: roiTombSiteSix, Name: "replicator_explosion_killvolume_toggle", Family: 30,
		State: TriggerGroupState{Source: SensorReference{roiTombSiteSix, 58, 280}, Unknown08: mode}}
}

func roiTombEscapeFinishCommands(state map[string]any) []storySensorCommand {
	earned, _ := state["earnedStages"].(map[string]any)
	if state["phase"] != "replicator-destroyed" || state["scene"] != "slice-152" || earned["escape-explosion"] != true {
		return nil
	}
	// The qualified exit lies on the safe side of the outer vault. Closing
	// that leaf and hiding the countdown precede the existing ending fade.
	return []storySensorCommand{
		{Role: 1, Registry: roiTombMission, Name: roiTombEscapeObjective, Family: 32, State: initialPlayerObjectiveState()},
		objectDeviceMotion(roiTombSiteSix, "seraph_giant_door1_object", false),
	}
}

func scheduleROITombEscape(ctx context.Context, activity *activityInstance) {
	activity.scheduleROITombEscape(ctx)
}

func (activity *activityInstance) scheduleROITombEscape(ctx context.Context) {
	if activity.game == nil {
		return
	}
	state := activity.game.Snapshot().State
	schedule := func(next *missionDeadline) {
		activity.scheduleMissionDeadline(ctx, next, activity.scheduleROITombEscape)
	}
	if state["phase"] != "escape-explosion" || state["scene"] != "slice-152" || state["completed"] == true {
		schedule(nil)
		return
	}
	deadline := roiCampaignEscapeDeadline(state)
	identity := fmt.Sprintf("roi/tomb/detonation/%d", deadline)
	if state["escapeExpired"] == true {
		primary := activity.sockets[0]
		if !activity.checkpointSolo(primary) || activity.checkpoint.retainsArmedCheckpoint(ctx, activity, primary) {
			schedule(nil)
			return
		}
		// The installed blast zone also kills any occupant through the normal
		// native damage path. Use the existing forced-checkpoint controller for
		// the solo timeout, including an expired attempt restored on reconnect.
		if err := activity.armMissionCheckpoint(ctx, primary, identity); err != nil {
			slog.Warn("Iron Tomb timeout recovery", "instance_id", activity.id, "error", err)
		}
		if activity.checkpoint.retainsArmedCheckpoint(ctx, activity, primary) {
			schedule(nil)
			return
		}
		schedule(&missionDeadline{At: time.Now().Add(time.Second).UnixMilli(), RequiredStreams: []int{0},
			Event: game.Event{ID: identity + "/recovery", Type: "roi.escape.elapsed",
				Data: map[string]any{"deadline": deadline}}})
		return
	}
	if deadline == 0 {
		// Existing durable snapshots can already be at the escape objective
		// from before its clock was recorded. Arm once on admitted restoration.
		schedule(&missionDeadline{At: time.Now().UnixMilli(), RequiredStreams: []int{0},
			Event: game.Event{ID: fmt.Sprintf("roi/tomb/arm/%v/%v", state["sceneEpoch"], state["observationEpoch"]),
				Type: "roi.escape.started", Data: map[string]any{"scene": state["scene"],
					"epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"]}}})
		return
	}
	schedule(&missionDeadline{At: deadline, RequiredStreams: []int{0},
		Event: game.Event{ID: identity, Type: "roi.escape.elapsed", Data: map[string]any{"deadline": deadline}}})
}
