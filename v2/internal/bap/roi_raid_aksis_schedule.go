package bap

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type roiRaidAksisScheduleDrain struct{ running bool }

func roiRaidAksisScheduleInteger(raw any, minimum, maximum int64) (int64, bool) {
	value, ok := raw.(float64)
	if !ok || math.IsNaN(value) || math.IsInf(value, 0) || value < float64(minimum) ||
		value > float64(maximum) || value != math.Trunc(value) {
		return 0, false
	}
	return int64(value), true
}

func roiRaidAksisScheduleActive(state map[string]any) (int64, bool) {
	epoch, valid := roiRaidAksisScheduleInteger(state["sceneEpoch"], 1, 1<<53-1)
	return epoch, valid && state["started"] == true && state["interrupted"] != true &&
		state["completed"] != true && (state["phase"] == "guard" || state["phase"] == "guard-boss")
}

func roiRaidAksisScheduleLivingPlayer(state map[string]any) bool {
	players, _ := state["players"].(map[string]any)
	for _, raw := range players {
		person, _ := raw.(map[string]any)
		_, living := roiRaidAksisScheduleInteger(person["life"], 1, 1<<53-1)
		participant, participantOK := person["participant"].(string)
		nativeSource, nativeOK := person["nativeSource"].(string)
		if person["connected"] == true && person["alive"] == true && living &&
			participantOK && participant != "" && nativeOK && nativeSource != "" {
			return true
		}
	}
	return false
}

// Decisions belong to the server. A source manager only establishes that the
// authored scene and its actual simulator are ready to receive their effects.
// A dead simulator's Guardian does not stand in for the party's living players.
func (activity *activityInstance) roiRaidAksisScheduleAdmission(state map[string]any) (uint32, bool) {
	if activity.retired || !roiRaidAksisScheduleLivingPlayer(state) {
		return 0, false
	}
	definition, defined := activity.activityDefinition()
	if !defined || definition.Build != bapwire.ClientBuildOrbis56578 || definition.Catalog != roiRaidCatalog ||
		definition.Scenario != "raid_promise" || definition.Global.ActivityIndex != 380 || activity.selection != roiRaidNormalSelection {
		return 0, false
	}
	scene, err := destinationPackageScene(roiRaidCatalog, 9<<3)
	if err != nil {
		return 0, false
	}
	registry, name, family := roiRaidGuardRegistry, "exhaust_vent_controller.exhaust_vent[0].o_exhaust_vent", 4
	if state["phase"] == "guard-boss" {
		registry, name, family = roiRaidAksisRegistry, "boss.sq_boss__boss", 2
	}
	sensor, err := scene.sensorNamed(fmt.Sprintf("%08x", registry), name, family)
	if err != nil {
		return 0, false
	}
	eligible, bossGeneration, livingParty := 0, uint32(0), false
	for _, member := range activity.missionParticipants() {
		source := member.sockets[0]
		if source == nil || source.closed.Load() {
			continue
		}
		if _, _, current := member.roiRaidCurrentPlayer(source, state); current {
			livingParty = true
		}
		source.mu.Lock()
		core := source.selectedCore
		source.mu.Unlock()
		ownership := source.missionGroupSensorOwnershipSnapshot(core)
		source.mu.Lock()
		wire := source.restorationWire()
		valid := source.activity == member && source.selectedCore == core && source.selectedCoreOwned && source.restorationSocket == 1 &&
			core != nil && core.Selection == activity.selection && core.Catalog == roiRaidCatalog &&
			core.combatAdmissionIdentity != ([32]byte{}) && source.resourceJoinGeneration != 0 &&
			core.Load.Epoch == wire.sensorEpoch && missionAdmittedPlayerReady(core, wire) &&
			wire.current.Index == 9<<3 &&
			source.ownsMissionGroupSensorFeedbackSnapshot(core, ownership, 9<<3, sensor)
		var generation uint32
		if valid && state["phase"] == "guard-boss" {
			published, known := member.publishedStrikeCaptureAuthority(source, core,
				StorySensorKey{roiRaidAksisRegistry, 2, 93}).(ActorSensorState)
			actors, _ := state["actors"].(map[string]any)
			boss, _ := actors["id:3b251237:2:93"].(map[string]any)
			_, bound := roiRaidAksisScheduleInteger(boss["bodyCode"], 1, 14)
			valid = known && published.Enabled && published.Generation != nil && *published.Generation != 0 &&
				boss["kind"] == "aksis" && boss["generation"] == float64(*published.Generation) &&
				boss["retired"] == false && boss["terminal"] != true && bound
			if valid {
				generation = *published.Generation
			}
		}
		source.mu.Unlock()
		if valid {
			eligible++
			bossGeneration = generation
		}
	}
	return bossGeneration, eligible == 1 && livingParty
}

// Instance-seeded choices are reconstruction policy, not recovered retail
// randomness. Persisting the decision once preserves it on retry and restore.
func roiRaidAksisScheduleOrder(seed string, epoch, round int64, count int, excluded int) []int {
	type candidate struct {
		index int
		rank  [32]byte
	}
	var candidates []candidate
	for index := range count {
		if index != excluded {
			candidates = append(candidates, candidate{index,
				sha256.Sum256([]byte(fmt.Sprintf("%s/%d/%d/%d", seed, epoch, round, index)))})
		}
	}
	sort.Slice(candidates, func(i, j int) bool { return bytes.Compare(candidates[i].rank[:], candidates[j].rank[:]) < 0 })
	result := make([]int, len(candidates))
	for index, candidate := range candidates {
		result[index] = candidate.index
	}
	return result
}

func roiRaidAksisScheduleObserved(state map[string]any, domain string, value map[string]any) bool {
	source, sourceOK := value["source"].(string)
	_, generationOK := roiRaidAksisScheduleInteger(value["generation"], 1, 1<<53-1)
	_, sequenceOK := roiRaidAksisScheduleInteger(value["sequence"], 1, 1<<53-1)
	_, timeOK := roiRaidAksisScheduleInteger(value["at"], 1, 1<<53-1)
	observations, _ := state["observations"].(map[string]any)
	previous, _ := observations["id:"+domain+"/"+source].(map[string]any)
	return sourceOK && source != "" && generationOK && sequenceOK && timeOK && previous != nil &&
		previous["generation"] == value["generation"] &&
		previous["sequence"] == value["sequence"] && previous["at"] == value["at"]
}

func roiRaidAksisScheduleEmpowerment(state, value map[string]any, cycle, stun int64) bool {
	revision, valid := roiRaidAksisScheduleInteger(value["empowermentRevision"], 1, 15)
	stunned, _ := roiRaidAksisScheduleInteger(value["stunnedRevision"], 0, 15)
	expired, _ := roiRaidAksisScheduleInteger(value["expiredEmpowermentRevision"], 0, 15)
	assignments, _ := value["empowermentAssignments"].(map[string]any)
	assignment, _ := assignments[fmt.Sprint(revision)].(map[string]any)
	players, _ := assignment["players"].([]any)
	return valid && revision > max(stunned, expired) && assignment["status"] == "published" &&
		assignment["epoch"] == state["sceneEpoch"] && assignment["cycle"] == float64(cycle) &&
		assignment["stun"] == float64(stun) && len(players) >= 1 && len(players) <= 3
}

func roiRaidAksisDamageDeadline(state map[string]any, bossGeneration uint32) (int64, bool) {
	value, _ := state["aksis"].(map[string]any)
	window, _ := value["damageWindow"].(map[string]any)
	stun, valid := roiRaidAksisScheduleInteger(value["stun"], 1, 3)
	at, atValid := roiRaidAksisScheduleInteger(window["at"], 1, 1<<53-1-game.ROIRaidAksisLongDamageMillis)
	deadline, deadlineValid := roiRaidAksisScheduleInteger(value["damageDeadline"], 1, 1<<53-1)
	source, _ := window["source"].(string)
	duration := game.ROIRaidAksisShortDamageMillis
	if stun == 3 {
		duration = game.ROIRaidAksisLongDamageMillis
	}
	return deadline, valid && atValid && deadlineValid && value["stage"] == "damage" &&
		window["epoch"] == state["sceneEpoch"] && window["cycle"] == value["cycle"] &&
		window["stun"] == value["stun"] && window["generation"] == float64(bossGeneration) &&
		strings.HasPrefix(source, "aksis/back/") && deadline == at+duration &&
		roiRaidAksisScheduleObserved(state, "aksis-stun", window)
}

func roiRaidAksisScheduleDecision(snapshot game.Snapshot, now int64, bossGeneration uint32) *game.Event {
	state := snapshot.State
	epoch, active := roiRaidAksisScheduleActive(state)
	if !active || now < 1 || now > 1<<53-1-game.ROIRaidAksisDensityWindowMillis {
		return nil
	}
	data := map[string]any{"epoch": epoch, "source": "aksis-scheduler", "generation": epoch, "atUnixMilli": now}
	if state["phase"] == "guard" {
		value, _ := state["containment"].(map[string]any)
		round, valid := roiRaidAksisScheduleInteger(value["round"], 0, 2)
		if !valid || state["phaseCleared"] == true || value["targets"] != nil || value["stage"] == "cleared" {
			return nil
		}
		order := roiRaidAksisScheduleOrder(snapshot.ID+"/containment", epoch, round, 7, -1)
		nodes := order[:[]int{2, 3, 7}[round]]
		sort.Ints(nodes)
		data["round"], data["nodes"], data["sequence"] = round, nodes, round+1
		return &game.Event{ID: fmt.Sprintf("roi/aksis/schedule/%d/targets/%d", epoch, round), Type: "roi.containment.targets", Data: data}
	}
	value, _ := state["aksis"].(map[string]any)
	cycle, cycleOK := roiRaidAksisScheduleInteger(value["cycle"], 0, 4)
	stun, stunOK := roiRaidAksisScheduleInteger(value["stun"], 0, 3)
	if !cycleOK || !stunOK || bossGeneration == 0 {
		return nil
	}
	if value["stage"] == "charges" {
		charge, _ := value["shieldChargeObservation"].(map[string]any)
		impacts, valid := roiRaidAksisScheduleInteger(value["impacts"], 3, 1<<53-1)
		if !valid || stun != 0 || charge["epoch"] != state["sceneEpoch"] || charge["cycle"] != value["cycle"] ||
			charge["impacts"] != float64(impacts) || charge["actor"] != "3b251237:2:93" ||
			charge["actorGeneration"] != float64(bossGeneration) || !roiRaidAksisScheduleObserved(state, "charge-impact", charge) ||
			!roiRaidAksisScheduleEmpowerment(state, value, cycle, stun) {
			return nil
		}
	} else if value["stage"] == "damage" {
		deadline, valid := roiRaidAksisDamageDeadline(state, bossGeneration)
		if !valid || now < deadline {
			return nil
		}
		data["atUnixMilli"] = deadline
		if stun == 3 {
			data["deadline"], data["sequence"] = deadline+game.ROIRaidAksisDensityWindowMillis, cycle+1
			return &game.Event{ID: fmt.Sprintf("roi/aksis/schedule/%d/density/%d", epoch, cycle), Type: "roi.aksis.density", Data: data}
		}
		if !roiRaidAksisScheduleEmpowerment(state, value, cycle, stun) {
			return nil
		}
	} else {
		return nil
	}
	excluded := -1
	if position, valid := roiRaidAksisScheduleInteger(value["position"], 0, 3); valid && stun > 0 {
		excluded = int(position)
	}
	position := roiRaidAksisScheduleOrder(snapshot.ID+"/teleport", epoch, cycle*3+stun, 4, excluded)[0]
	at := now
	if deadline, ok := data["atUnixMilli"].(int64); ok {
		at = deadline
	}
	data["position"], data["sequence"], data["deadline"] = position, cycle*3+stun+1, at+game.ROIRaidAksisStunWindowMillis
	return &game.Event{ID: fmt.Sprintf("roi/aksis/schedule/%d/teleport/%d/%d", epoch, cycle, stun), Type: "roi.aksis.teleport", Data: data}
}

func (activity *activityInstance) roiRaidAksisSchedulePostDelivery(ctx context.Context) error {
	if activity.game == nil || activity.projectingCommands {
		return nil
	}
	drain := getActivityExtension[roiRaidAksisScheduleDrain](&activity.extensions)
	if drain != nil && drain.running {
		return nil
	}
	if drain == nil {
		drain = &roiRaidAksisScheduleDrain{}
		setActivityExtension(&activity.extensions, drain)
	}
	drain.running = true
	defer func() { drain.running = false }()
	snapshot := activity.game.Snapshot()
	if snapshot.ID != activity.id || snapshot.Owner != activity.owner || len(snapshot.Pending) != 0 || len(activity.storyPending) != 0 {
		return nil
	}
	if _, active := roiRaidAksisScheduleActive(snapshot.State); !active {
		return nil
	}
	generation, admitted := activity.roiRaidAksisScheduleAdmission(snapshot.State)
	if !admitted {
		return nil
	}
	event := roiRaidAksisScheduleDecision(snapshot, time.Now().UnixMilli(), generation)
	if event == nil {
		return nil
	}
	if err := activity.game.Dispatch(ctx, *event); err != nil {
		return err
	}
	return activity.drain(ctx)
}

func (activity *activityInstance) roiRaidAksisScheduleDeadline(state map[string]any) *missionDeadline {
	epoch, active := roiRaidAksisScheduleActive(state)
	if !active || state["phase"] != "guard-boss" {
		return nil
	}
	generation, admitted := activity.roiRaidAksisScheduleAdmission(state)
	deadline, valid := roiRaidAksisDamageDeadline(state, generation)
	if !admitted || !valid {
		return nil
	}
	value, _ := state["aksis"].(map[string]any)
	cycle, _ := roiRaidAksisScheduleInteger(value["cycle"], 0, 4)
	stun, _ := roiRaidAksisScheduleInteger(value["stun"], 1, 3)
	if stun < 3 && !roiRaidAksisScheduleEmpowerment(state, value, cycle, stun) {
		return nil // Native assignment feedback will reconsider this fixed deadline.
	}
	return &missionDeadline{At: deadline, RequiredStreams: []int{0}, Event: game.Event{
		ID: fmt.Sprintf("roi/aksis/schedule-clock/%d/%d", epoch, deadline), Type: "roi.elapsed",
		Data: map[string]any{"epoch": epoch, "source": "aksis-schedule-clock", "generation": epoch, "sequence": deadline},
	}}
}
