package bap

import (
	"context"
	"fmt"
	"reflect"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The actual back component's accepted-use pattern emits1932 before rebinding
// its later owner marker. Installed selector3 carries the actual player. The
// adjacent2290 action has selector0 and cannot identify a Guardian.
// Source: roi-raid-named-incident-source-v2.json.gz.
func (activity *activityInstance) roiRaidAksisBackInput(ctx context.Context, session *Session, incident StoryIncident, state map[string]any) error {
	aksis, _ := state["aksis"].(map[string]any)
	if state["phase"] != "guard-boss" || aksis["stage"] != "teleport" ||
		state["interrupted"] == true || state["completed"] == true {
		return nil
	}
	report, err := DecodeROIRaidNamedPlayerIncident(incident, ROIRaidNativeAksisBackUsed)
	if err != nil || report.Header.Serial == 0 || !report.ownedBy(report.Player.CharacterKey) {
		return nil
	}
	player, life, current := activity.roiRaidPlayerForCharacter(session, report.Player.CharacterKey, state)
	if !current {
		return nil
	}
	players, _ := state["players"].(map[string]any)
	owner, _ := players["id:"+player].(map[string]any)
	revision, hasRevision := aksis["empowermentRevision"].(float64)
	if !hasRevision || revision <= 0 || owner["held"] != nil || owner["empoweredRevision"] != revision {
		return nil
	}
	// In particular a prepared teleport cannot authorize a still-unwritten
	// back attachment. A failed whole write must settle before this endpoint.
	if len(activity.game.Snapshot().Pending) != 0 || len(activity.storyPending) != 0 {
		return nil
	}
	session.mu.Lock()
	core := session.selectedCore
	generation, published := activity.roiRaidAksisPublishedBack(session, core, report.Player.CharacterKey)
	var admission, join string
	if core != nil {
		admission, join = fmt.Sprintf("%x", core.combatAdmissionIdentity), fmt.Sprintf("%016x", session.resourceJoinGeneration)
	}
	session.mu.Unlock()
	actors, _ := state["actors"].(map[string]any)
	boss, _ := actors["id:3b251237:2:93"].(map[string]any)
	if !published || boss["kind"] != "aksis" || boss["generation"] != float64(generation) ||
		boss["terminal"] == true || boss["retired"] == true || boss["bodyCode"] == float64(0) {
		return nil
	}
	source := "aksis/back/" + admission + "/" + join
	return activity.game.Dispatch(ctx, game.Event{
		ID:   fmt.Sprintf("roi/%v/%s/%d", state["sceneEpoch"], source, report.Header.Serial),
		Type: "roi.aksis.stun", Data: map[string]any{
			"epoch": state["sceneEpoch"], "source": source, "generation": generation,
			"sequence": report.Header.Serial, "atUnixMilli": time.Now().UnixMilli(),
			"player": player, "playerLife": life, "position": aksis["position"], "nativeInteraction": true,
		},
	})
}

// Caller holds session.mu. An actual published boss, its precise back holder,
// and the already delivered personal boost must agree. The caller additionally
// requires an empty pending queue and the durable whole-party boost receipt.
func (activity *activityInstance) roiRaidAksisPublishedBack(session *Session, core *selectedAccountCore, character uint64) (uint32, bool) {
	if core == nil || core.combatAdmissionIdentity == ([32]byte{}) || session.resourceJoinGeneration == 0 {
		return 0, false
	}
	authority := func(family, index int) missionSensorState {
		return activity.publishedStrikeCaptureAuthority(session, core, StorySensorKey{roiRaidAksisRegistry, family, index})
	}
	boss, known := authority(2, 93).(ActorSensorState)
	if !known || !boss.Enabled || boss.Generation == nil || *boss.Generation == 0 {
		return 0, false
	}
	filter, filterKnown := authority(33, 151).(ObjectFilterState)
	holder, holderKnown := authority(24, 101).(HolderSensorState)
	expected := []ObjectFilterPredicate{ActorFilterPredicate{Actor: SensorReference{roiRaidAksisRegistry, 2, 93}}}
	if !filterKnown || !holderKnown || !reflect.DeepEqual(filter.Predicates, expected) ||
		holder.Filter != (SensorReference{roiRaidAksisRegistry, 33, 151}) {
		return 0, false
	}
	boost, boostKnown := authority(33, 201).(ObjectFilterState)
	applier, applierKnown := authority(24, 55).(HolderSensorState)
	if !boostKnown || !applierKnown || len(boost.Predicates) < 1 || len(boost.Predicates) > 3 ||
		applier.Filter != (SensorReference{roiRaidAksisRegistry, 33, 201}) {
		return 0, false
	}
	primed, primedKnown := authority(33, 200).(ObjectFilterState)
	permission, permissionKnown := authority(24, 54).(HolderSensorState)
	if !primedKnown || !permissionKnown || !reflect.DeepEqual(primed, boost) ||
		permission.Filter != (SensorReference{roiRaidAksisRegistry, 33, 200}) {
		return 0, false
	}
	matches := 0
	seen := make(map[SensorReference]bool)
	for _, raw := range boost.Predicates {
		predicate, ok := raw.(PlayerSensorReferenceFilterPredicate)
		if !ok || predicate.Operation != ObjectFilterInclude || predicate.Player.Family != 12 || seen[predicate.Player] {
			return 0, false
		}
		seen[predicate.Player] = true
		key := StorySensorKey{predicate.Player.Registry, int(predicate.Player.Family), int(predicate.Player.Index)}
		// Explicit retained authority is required: roster/default construction
		// alone cannot prove that a cold F12 was sent successfully.
		player, written := core.MissionAuthority[key].(missionPlayerState)
		if !written {
			return 0, false
		}
		if player.CharacterKey == character {
			matches++
		}
	}
	return *boss.Generation, matches == 1
}
