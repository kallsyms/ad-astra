package bap

import (
	"context"
	"fmt"
	"reflect"
	"strconv"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func roiRaidFoundryBeaconBoundRequested(demand ObjectInitialState) bool {
	requested := 0
	for _, argument := range demand.Arguments {
		if argument.ReportBoundEntity {
			requested++
		}
	}
	return requested == 1
}

// Actual beacon33 contact in roi-raid-native-foundry-beacon.json changes its
// F4 live bit to false without a bound value or C12. Retain that global object
// lifecycle; it does not identify a collector or grant personal voltage.
func (activity *activityInstance) roiRaidFoundryBeaconInput(ctx context.Context, session *Session, update StorySenseUpdate, state map[string]any, phase roiRaidPhaseContract) error {
	foundry, _ := state["foundry"].(map[string]any)
	if phase.Name != "foundry" || (foundry["stage"] != "voltage" && foundry["stage"] != "charges" && foundry["stage"] != "damage") {
		return nil
	}
	blocked := make(map[int]bool)
	offers, _ := foundry["beaconOffers"].(map[string]any)
	for _, command := range activity.game.Snapshot().Pending {
		if command.Type == "encounter.activate" && command.Objective == "foundry-opening" {
			return nil // An old allocation cannot witness an unpublished restart.
		}
		if pool, member, rearm, err := roiRaidFoundryBeaconRearmTarget(command); rearm && err == nil {
			blocked[roiRaidFoundryBeaconIndex(pool, member)] = true
		}
	}
	for _, record := range update.Records {
		key := record.Sensor
		if key.Key != roiRaidFoundryRegistry || key.Variant != 4 || key.Index < 3 || key.Index > 42 || record.Sequence == 0 {
			continue
		}
		if blocked[int(key.Index)] {
			continue
		}
		session.mu.Lock()
		core := session.selectedCore
		if core == nil {
			session.mu.Unlock()
			return nil
		}
		demand, published := activity.publishedStrikeCaptureAuthority(session, core, key).(ObjectInitialState)
		observation, present := record.ObjectState()
		current := published && demand.Enabled && demand.Generation > 0 && roiRaidFoundryBeaconBoundRequested(demand) && present &&
			observation.Generation == demand.Generation && record.LoadEpoch == core.Load.Epoch &&
			core.combatAdmissionIdentity != ([32]byte{}) && reflect.DeepEqual(core.Senses[key], record)
		if offer, _ := offers[strconv.Itoa(key.Index)].(map[string]any); offer != nil {
			if raw, rearmed := offer["originGeneration"]; rearmed {
				prior, valid := roiRaidFoundryBeaconNumber(raw, 1, 0x7fffffff)
				current = current && valid && int64(observation.Generation) > prior
			}
		}
		admission := fmt.Sprintf("%x", core.combatAdmissionIdentity)
		join := fmt.Sprintf("%016x", session.resourceJoinGeneration)
		session.mu.Unlock()
		if !current {
			continue
		}
		bound, hasBound := observation.BoundEntity()
		source := fmt.Sprintf("%08x:4:%d", key.Key, key.Index)
		data := map[string]any{"epoch": state["sceneEpoch"], "source": source, "beacon": key.Index,
			"generation": demand.Generation, "sequence": record.Sequence, "atUnixMilli": time.Now().UnixMilli(),
			"admission": admission, "join": join, "receiver": session.id, "nativeObservation": true,
			"loadEpoch": record.LoadEpoch, "coldUnbound": !observation.HasLiveEntity && len(observation.Values) == 0,
			"hasLiveEntity": observation.HasLiveEntity, "boundEntityPresent": hasBound, "hasParent": hasBound && bound.HasParent}
		id := fmt.Sprintf("roi/foundry/beacon/%v/%s/%s/%d/%d", state["sceneEpoch"], join, source, demand.Generation, record.Sequence)
		if err := activity.game.Dispatch(ctx, game.Event{ID: id, Type: "roi.foundry.beacon.observed", Data: data}); err != nil {
			return err
		}
	}
	return nil
}
