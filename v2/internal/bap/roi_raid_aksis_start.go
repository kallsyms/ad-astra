package bap

import (
	"context"
	"fmt"
	"reflect"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The installed containment object places damageable8179e3e9 at the powered
// down boss's chest. Its source damage component8179e448 has base vitality1000.
// Its empty object token cannot authorize a named C12 destruction report.
// Request actual bound feedback only after all containment targets are earned.
func roiRaidAksisChestCommand(enabled bool) storySensorCommand {
	state := ObjectInitialState{Enabled: enabled}
	if enabled {
		state.Arguments = []ObjectInitialArgument{{ReportBoundEntity: true}}
	}
	command := primarySensorCommand(roiRaidGuardRegistry, "o_boss_raycast", 4, state)
	command.Restart = true
	return command
}

func (activity *activityInstance) roiRaidAksisChestInput(ctx context.Context, session *Session, request SelectedAccountRequest, state map[string]any) error {
	if request.Kind != SAKind06 || state["phase"] != "guard" || state["phaseCleared"] != true {
		return nil
	}
	containment, _ := state["containment"].(map[string]any)
	if containment["stage"] != "cleared" {
		return nil
	}
	for _, command := range activity.game.Snapshot().Pending {
		if command.Type == "encounter.activate" && command.Objective == "aksis-containment-clear" {
			return nil // The new enabled lifetime has not finished publication.
		}
	}
	update, err := decodeSelectedSense(request)
	if err != nil {
		return nil
	}
	key := StorySensorKey{roiRaidGuardRegistry, 4, 1}
	for _, record := range update.Records {
		if record.Sensor != key || record.Sequence == 0 {
			continue
		}
		session.mu.Lock()
		core := session.selectedCore
		if core == nil {
			session.mu.Unlock()
			continue
		}
		demand, published := activity.publishedStrikeCaptureAuthority(session, core, key).(ObjectInitialState)
		observation, present := record.ObjectState()
		requested := 0
		for _, argument := range demand.Arguments {
			if argument.ReportBoundEntity {
				requested++
			}
		}
		current := core.combatAdmissionIdentity != ([32]byte{}) && published && present &&
			reflect.DeepEqual(core.Senses[key], record) && record.LoadEpoch == core.Load.Epoch &&
			demand.Enabled && demand.Generation > 0 && observation.Generation == demand.Generation && requested == 1
		admission := fmt.Sprintf("%x", core.combatAdmissionIdentity)
		join := fmt.Sprintf("%016x", session.resourceJoinGeneration)
		session.mu.Unlock()
		if !current {
			continue
		}
		_, bound := observation.BoundEntity()
		source := "c51f1499:4:1"
		data := map[string]any{"epoch": state["sceneEpoch"], "source": source,
			"generation": demand.Generation, "sequence": record.Sequence, "atUnixMilli": time.Now().UnixMilli(),
			"admission": admission, "join": join, "hasLiveEntity": observation.HasLiveEntity, "boundEntityPresent": bound}
		id := fmt.Sprintf("roi/aksis/chest/%v/%s/%d/%d", state["sceneEpoch"], join, demand.Generation, record.Sequence)
		if err := activity.game.Dispatch(ctx, game.Event{ID: id, Type: "roi.containment.object.observed", Data: data}); err != nil {
			return err
		}
		currentState := activity.game.Snapshot().State
		value, _ := currentState["containment"].(map[string]any)
		witness, _ := value["nativeBossObject"].(map[string]any)
		if witness["boundDead"] != true || witness["sequence"] != float64(record.Sequence) ||
			witness["generation"] != float64(demand.Generation) || witness["admission"] != admission || witness["join"] != join {
			continue
		}
		data["nativeBoundDeath"] = true
		if err := activity.game.Dispatch(ctx, game.Event{ID: id + "/shot", Type: "roi.containment.boss-shot", Data: data}); err != nil {
			return err
		}
	}
	return nil
}
