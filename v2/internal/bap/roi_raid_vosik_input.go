package bap

import (
	"context"
	"fmt"
	"maps"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var roiRaidVosikFightMonitor = StorySensorKey{roiRaidVosikRegistry, 28, 148}

func (core *selectedAccountCore) roiRaidBoundObjectRestarts(key StorySensorKey) bool {
	if core.Selection != roiRaidNormalSelection || core.Catalog != roiRaidCatalog {
		return false
	}
	switch key.Key {
	case roiRaidFoundryRegistry:
		return key.Index >= roiRaidFoundryFirstBeacon && key.Index <= roiRaidFoundryLastBeacon
	case roiRaidVosikRegistry:
		return key.Index >= 72 && key.Index <= 128 && key.Index%4 == 0 ||
			key.Index >= 57 && key.Index <= 66 && (key.Index-57)%3 == 0
	case roiRaidSiegeRegistry:
		return key.Index == 0 || key.Index >= 34 && key.Index <= 36
	case roiRaidGuardRegistry:
		return key.Index >= 41 && key.Index <= 53 && key.Index%2 == 1
	default:
		return false
	}
}

func (activity *activityInstance) roiRaidVosikInput(ctx context.Context, session *Session, request SelectedAccountRequest, state map[string]any, phase roiRaidPhaseContract) error {
	if phase.Name != "nest-boss" || request.Kind != SAKind06 || activity.game == nil ||
		!activity.roiRaidReporterCurrent(session, request, phase) {
		return nil
	}
	update, err := decodeSelectedSense(request)
	if err != nil {
		return nil
	}
	if err := activity.roiRaidVosikFightInput(ctx, session, update, state); err != nil {
		return err
	}
	if err := activity.roiRaidVosikRoomInput(ctx, session, update, state); err != nil {
		return err
	}
	if err := activity.roiRaidVosikDispenserInput(ctx, session, update, state); err != nil {
		return err
	}
	vosik, _ := state["vosik"].(map[string]any)
	monitor, valid := vosik["monitor"].(float64)
	if !valid || monitor < 0 || monitor >= 15 || monitor != float64(int(monitor)) || vosik["stage"] != "charges" {
		return nil
	}
	// Reusing the same authored object requires its newly selected lifetime,
	// even while an older enabled generation remains published after a failure.
	// Unrelated pending commands do not invalidate an otherwise current getter.
	for _, command := range activity.game.Snapshot().Pending {
		selected, pending := roiRaidVosikMonitorEffect(command.Objective)
		if command.Type == "encounter.activate" && pending && selected == int(monitor) {
			return nil
		}
	}
	key := StorySensorKey{roiRaidVosikRegistry, 4, 72 + int(monitor)*4}
	for recordIndex, record := range update.Records {
		if record.Sensor != key || record.Sequence == 0 {
			continue
		}
		observation, present := record.ObjectState()
		_, bound := observation.BoundEntity()
		if !present || !bound {
			continue
		}
		session.mu.Lock()
		core := session.selectedCore
		if core == nil {
			session.mu.Unlock()
			return nil
		}
		demand, published := activity.publishedStrikeCaptureAuthority(session, core, key).(ObjectInitialState)
		received, committed := core.freshObjectSenses[committedObjectSenseKey{key, record.Sequence, recordIndex}]
		current := published && committed && record.LoadEpoch == core.Load.Epoch &&
			core.combatAdmissionIdentity != ([32]byte{}) && session.resourceJoinGeneration != 0
		requested := 0
		for _, argument := range demand.Arguments {
			if argument.ReportBoundEntity {
				requested++
			}
		}
		current = current && demand.Enabled && demand.Generation > 0 &&
			observation.Generation == demand.Generation && requested == 1
		admission, join := fmt.Sprintf("%x", core.combatAdmissionIdentity), fmt.Sprintf("%016x", session.resourceJoinGeneration)
		session.mu.Unlock()
		if !current {
			continue
		}
		source := fmt.Sprintf("9d51e118:4:%d", key.Index)
		data := map[string]any{"epoch": state["sceneEpoch"], "source": source, "monitor": monitor,
			"generation": demand.Generation, "sequence": record.Sequence, "atUnixMilli": received.UnixMilli(),
			"admission": admission, "join": join, "loadEpoch": record.LoadEpoch,
			"hasLiveEntity": observation.HasLiveEntity, "boundEntityPresent": true}
		id := fmt.Sprintf("roi/vosik/object/%v/%s/%s/%s/%d/%d/%d", state["sceneEpoch"], admission,
			join, source, record.LoadEpoch, demand.Generation, record.Sequence)
		if err := activity.game.Dispatch(ctx, game.Event{ID: id, Type: "roi.vosik.object.observed", Data: data}); err != nil {
			return err
		}
		currentState := activity.game.Snapshot().State
		currentVosik, _ := currentState["vosik"].(map[string]any)
		objects, _ := currentVosik["nativeObjects"].(map[string]any)
		witness, _ := objects[source].(map[string]any)
		if witness["boundDead"] != true || witness["sequence"] != float64(record.Sequence) ||
			witness["generation"] != float64(demand.Generation) || witness["admission"] != admission ||
			witness["join"] != join || witness["loadEpoch"] != float64(record.LoadEpoch) {
			continue
		}
		data["nativeTerminal"] = true
		if err := activity.game.Dispatch(ctx, game.Event{ID: id + "/terminal", Type: "roi.vosik.monitor.destroyed", Data: data}); err != nil {
			return err
		}
	}
	return nil // The shared ingress drains once after every native observer commits.
}

// Native F28:148 observes the arena's source F58:184. Nest F28:223 instead
// observes the upper approach, where a player still needs to descend.
func (activity *activityInstance) roiRaidVosikFightInput(ctx context.Context, session *Session, update StorySenseUpdate, state map[string]any) error {
	vosik, _ := state["vosik"].(map[string]any)
	epoch, valid := roiRaidAksisScheduleInteger(state["sceneEpoch"], 1, 0x7fffffff)
	if !valid || vosik["stage"] != "charges" || vosik["nativeFightStarted"] == true || state["phaseCleared"] == true {
		return nil
	}
	session.mu.Lock()
	core := session.selectedCore
	session.mu.Unlock()
	ownership := session.missionGroupSensorOwnershipSnapshot(core)
	for _, record := range update.Records {
		if record.Sensor != roiRaidVosikFightMonitor || record.Sequence == 0 {
			continue
		}
		observed, valid := playerMonitorSense(record)
		if !valid || observed.Unknown08 != int32(epoch) || !observed.AnyMatched || observed.MatchedCount < 1 {
			continue
		}
		session.mu.Lock()
		var current bool
		if core != nil && core == session.selectedCore && session.resourceJoinGeneration > 0 &&
			core.combatAdmissionIdentity != ([32]byte{}) && record.LoadEpoch == core.Load.Epoch &&
			session.ownsMissionGroupSensorFeedbackSnapshot(core, ownership, roiRaidVosikDispenserScene, SensorInitialDefinition{Variant: 28}) {
			demand, published := activity.publishedStrikeCaptureAuthority(session, core, roiRaidVosikFightMonitor).(PlayerMonitorState)
			committed, retained := core.Senses[roiRaidVosikFightMonitor]
			current = published && demand == (PlayerMonitorState{Filter: nullSensorReference(), Unknown08: int32(epoch)}) &&
				retained && committed.Sequence == record.Sequence && committed.LoadEpoch == record.LoadEpoch &&
				maps.Equal(committed.NativeFields, record.NativeFields)
		}
		session.mu.Unlock()
		if current {
			return activity.game.Dispatch(ctx, game.Event{ID: fmt.Sprintf("roi/vosik/fight/%d", epoch),
				Type: "roi.vosik.fight.started", Data: map[string]any{"epoch": epoch, "source": "9d51e118:28:148",
					"sequence": record.Sequence, "atUnixMilli": time.Now().UnixMilli()}})
		}
	}
	return nil
}
