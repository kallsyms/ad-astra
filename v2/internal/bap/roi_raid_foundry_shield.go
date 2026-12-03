package bap

import (
	"context"
	"fmt"
	"maps"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Build 56578's installed Vosik actor samples the damage component's
// category 1 aggregate through 001bf591. Sensed field 9 can change without a
// body delta. The unbound path produces full or retired zero endpoints, so
// only an interior positive can witness a bound actor on its own.
func (activity *activityInstance) roiRaidBossShieldSenseInput(ctx context.Context, session *Session, phase roiRaidPhaseContract,
	batch *roiRaidActorInputBatch, record StorySenseRecord, actorData map[string]any,
) error {
	shield, hasShield := record.NativeFields[9]
	retired, hasRetirement := record.NativeFields[10]
	body, hasBody := record.NativeFields[8]
	if !hasRetirement || retired > 1 || (retired == 0 && (!hasShield || shield > 15 || (hasBody && body == 0))) ||
		batch.Admission == ([32]byte{}) || batch.JoinGeneration == 0 {
		return nil
	}
	session.mu.Lock()
	core := session.selectedCore
	wire := session.restorationWire()
	current := activity.sockets[0] == session && !session.closed.Load() && session.activity == activity &&
		session.selectedCoreOwned && core != nil && core == batch.Core && session.resourceJoinGeneration == batch.JoinGeneration &&
		core.combatAdmissionIdentity == batch.Admission && core.Load.Epoch == batch.LoadEpoch &&
		core.Load.Epoch == wire.sensorEpoch && missionAdmittedPlayerReady(core, wire) && wire.current.Index == phase.MapBubble<<3
	var selectiveOnly bool
	mechanic := "foundry"
	if phase.Name == "nest-boss" {
		mechanic = "vosik"
		selectiveOnly = current && activity.roiRaidVosikSelectiveShieldPublished(session, core)
	} else {
		selectiveOnly = current && activity.roiRaidFoundrySelectiveShieldPublished(session, core)
	}
	session.mu.Unlock()
	if !current {
		return nil
	}
	data := maps.Clone(actorData)
	data["sourceAdmission"] = fmt.Sprintf("%x", batch.Admission)
	data["sourceJoin"] = fmt.Sprintf("%016x", batch.JoinGeneration)
	data["loadEpoch"] = batch.LoadEpoch
	id := fmt.Sprintf("roi/%s/shield/%v/%x/%016x/%d/%d/%d", mechanic, data["epoch"], batch.Admission,
		batch.JoinGeneration, batch.LoadEpoch, record.NativeFields[0], record.Sequence)
	if retired == 1 {
		// An explicit retirement can invalidate the saved living witness even
		// if the sparse record omits shield. It is never a depletion sample.
		delete(data, "bodyCode")
		delete(data, "shieldCode")
		data["nativeRetirement"], data["retired"] = true, true
		return activity.game.Dispatch(ctx, game.Event{ID: id + "/retired", Type: "roi." + mechanic + ".shield.retired", Data: data})
	}
	data["nativeShield"], data["shieldCode"], data["depleted"], data["retired"] = true, shield, shield == 0, false
	data["selectiveOnlyPublished"] = selectiveOnly
	if !hasBody && shield > 0 && shield < 15 {
		if err := activity.game.Dispatch(ctx, game.Event{ID: id + "/live", Type: "roi.actor.spawned", Data: data}); err != nil {
			return err
		}
	}
	return activity.game.Dispatch(ctx, game.Event{ID: id, Type: "roi." + mechanic + ".shield", Data: data})
}

// The session lock is held. The exact installed filter and both holders must
// agree in successfully written authority. A null filter with explicit
// targets can still attach its holder and does not establish invulnerability
// withdrawal.
func (activity *activityInstance) roiRaidFoundrySelectiveShieldPublished(session *Session, core *selectedAccountCore) bool {
	filterKey := StorySensorKey{roiRaidFoundryRegistry, 33, 86}
	filter, published := activity.publishedStrikeCaptureAuthority(session, core, filterKey).(ObjectFilterState)
	if !published || len(filter.Predicates) != 1 {
		return false
	}
	predicate, exact := filter.Predicates[0].(ActorFilterPredicate)
	if !exact || predicate != (ActorFilterPredicate{Actor: SensorReference{roiRaidFoundryRegistry, 2, 50}}) {
		return false
	}
	selective, shieldPublished := activity.publishedStrikeCaptureAuthority(session, core,
		StorySensorKey{roiRaidFoundryRegistry, 24, 73}).(HolderSensorState)
	invulnerability, invulnerabilityPublished := activity.publishedStrikeCaptureAuthority(session, core,
		StorySensorKey{roiRaidFoundryRegistry, 24, 74}).(HolderSensorState)
	return shieldPublished && selective == (HolderSensorState{Filter: SensorReference{roiRaidFoundryRegistry, 33, 86}}) &&
		invulnerabilityPublished && invulnerability == (HolderSensorState{Filter: nullSensorReference()})
}
