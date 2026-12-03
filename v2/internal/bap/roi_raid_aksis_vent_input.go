package bap

import (
	"context"
	"fmt"
	"math/bits"
	"slices"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The installed containment registry binds seven distinct F4 vent objects,
// each with one placement. Record only committed feedback from the current
// published allocation of a selected target. F4 carries no projectile identity.
func (activity *activityInstance) roiRaidContainmentVentInput(ctx context.Context, session *Session, update StorySenseUpdate) error {
	snapshot := activity.game.Snapshot()
	if snapshot.State["phase"] != "guard" || snapshot.State["phaseCleared"] == true || snapshot.State["interrupted"] == true {
		return nil
	}
	containment, _ := snapshot.State["containment"].(map[string]any)
	round, ok := containment["round"].(float64)
	targets, _ := containment["targets"].([]any)
	if !ok || (round != 0 && round != 1 && round != 2) || len(targets) != [...]int{2, 3, 7}[int(round)] {
		return nil
	}
	// The round and target selection can commit before the corresponding native
	// write. Do not bind an old vent life to a new round in that interval.
	for _, command := range snapshot.Pending {
		if command.Type != "encounter.activate" {
			continue
		}
		if command.Objective == "aksis-containment" || command.Objective == fmt.Sprintf("aksis-containment-round-%d", int(round)) {
			return nil
		}
		targetRound, mask, targetCommand := roiRaidAksisTargetCommand(command.Objective)
		if targetCommand && targetRound == int(round) && bits.OnesCount8(mask) == len(targets) {
			return nil
		}
	}

	nodes, _ := containment["nodes"].(map[string]any)
	for recordIndex, record := range update.Records {
		if record.Sensor.Key != roiRaidGuardRegistry || record.Sensor.Variant != 4 || record.Sensor.Index < 41 ||
			record.Sensor.Index > 53 || record.Sensor.Index%2 == 0 || record.Sequence == 0 {
			continue
		}
		vent := (record.Sensor.Index - 41) / 2
		if !slices.Contains(targets, any(float64(vent))) || nodes[fmt.Sprintf("id:%d", vent)] == true {
			continue
		}
		event := activity.roiRaidContainmentVentObservation(session, record, recordIndex, vent, int(round), snapshot.State["sceneEpoch"])
		if event != nil {
			if err := activity.game.Dispatch(ctx, *event); err != nil {
				return err
			}
		}
	}
	return nil
}

func (activity *activityInstance) roiRaidContainmentVentObservation(session *Session, record StorySenseRecord, recordIndex, vent, round int, epoch any) *game.Event {
	observation, present := record.ObjectState()
	_, bound := observation.BoundEntity()
	if !present || !bound || observation.SelectedPlacement != 0 || observation.Generation <= 0 {
		return nil
	}
	// Destination admission already checks the map simulator and each record's
	// sequence. Use its per-record receipt so a second F4 in the same packet
	// cannot hide the positive baseline or substitute an older committed value.
	session.mu.Lock()
	defer session.mu.Unlock()
	core := session.selectedCore
	if core == nil || !core.Published || core.Load.Epoch != record.LoadEpoch ||
		core.combatAdmissionIdentity == ([32]byte{}) || session.resourceJoinGeneration == 0 {
		return nil
	}
	at, fresh := core.freshObjectSenses[committedObjectSenseKey{record.Sensor, record.Sequence, recordIndex}]
	demand, published := activity.publishedStrikeCaptureAuthority(session, core, record.Sensor).(ObjectInitialState)
	if !fresh || !published || !demand.Enabled || demand.Generation != observation.Generation {
		return nil
	}
	requested := 0
	for _, argument := range demand.Arguments {
		if argument.ReportBoundEntity {
			requested++
		}
	}
	if requested != 1 {
		return nil
	}
	source := fmt.Sprintf("%08x:4:%d", record.Sensor.Key, record.Sensor.Index)
	admission := fmt.Sprintf("%x", core.combatAdmissionIdentity)
	join := fmt.Sprintf("%016x", session.resourceJoinGeneration)
	return &game.Event{
		ID:   fmt.Sprintf("roi/aksis/vent/%v/%d/%s/%s/%s/%d/%d/%d", epoch, round, source, admission, join, record.LoadEpoch, demand.Generation, record.Sequence),
		Type: "roi.containment.vent.observed",
		Data: map[string]any{
			"epoch": epoch, "round": round, "node": vent, "source": source,
			"generation": demand.Generation, "sequence": record.Sequence, "atUnixMilli": at.UnixMilli(),
			"sourceAdmission": admission, "sourceJoin": join, "loadEpoch": record.LoadEpoch,
			"hasLiveEntity": observation.HasLiveEntity,
		},
	}
}
