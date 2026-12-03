package bap

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const roiRaidFoundryDispenserScene = 21 << 3

func isROIRaidFoundryChargeSpinner(key StorySensorKey) bool {
	return key.Key == roiRaidFoundryRegistry && key.Variant == 22 && key.Index >= 69 && key.Index <= 71
}

func roiRaidFoundryStationsFull(foundry map[string]any) bool {
	stations, _ := foundry["stations"].([]any)
	return len(stations) == 3 && stations[0] == float64(4) && stations[1] == float64(4) && stations[2] == float64(4)
}

func roiRaidFoundryRefillDefinitions() ([]SensorInitialDefinition, error) {
	scene, err := destinationPackageScene(roiRaidCatalog, roiRaidFoundryDispenserScene)
	if err != nil {
		return nil, err
	}
	var definitions []SensorInitialDefinition
	for index, name := range roiRaidFoundryStationDevices {
		definition, err := scene.sensorNamed("9248431d", name, 22)
		if err != nil || definition.Index != 69+index || definition.Global {
			return nil, fmt.Errorf("foundry spinner %s has no exact local F22 binding", name)
		}
		definitions = append(definitions, definition)
	}
	return definitions, nil
}

func (activity *activityInstance) roiRaidFoundryChargeMotion(ctx context.Context, source *Session, update StorySenseUpdate) error {
	snapshot := activity.game.Snapshot()
	state := snapshot.State
	foundry, _ := state["foundry"].(map[string]any)
	if state["phase"] != "foundry" || state["started"] != true || state["interrupted"] == true ||
		state["completed"] == true || state["phaseCleared"] == true {
		return nil
	}
	source.mu.Lock()
	core := source.selectedCore
	source.mu.Unlock()
	ownership := source.missionGroupSensorOwnershipSnapshot(core)
	source.mu.Lock()
	if core == nil || source.selectedCore != core || core.combatAdmissionIdentity == ([32]byte{}) ||
		source.resourceJoinGeneration == 0 || !source.ownsMissionGroupSensorFeedbackSnapshot(core, ownership,
		roiRaidFoundryDispenserScene, SensorInitialDefinition{Variant: 22}) {
		source.mu.Unlock()
		return nil
	}
	samples := activity.roiRaidReadDispenserMotion(source, core, update, isROIRaidFoundryChargeSpinner)
	leg, _ := foundry["refillLeg"].(string)
	if leg == "" {
		leg = "full"
	}
	target := float32(1)
	if leg == "lower" {
		target = 0.75
	}
	allSettled := foundry["stage"] == "charges" && roiRaidFoundryStationsFull(foundry) &&
		foundry["refillAt"] == nil && activity.roiRaidFoundrySelectiveShieldPublished(source, core)
	for index := 69; index <= 71 && allSettled; index++ {
		key := StorySensorKey{roiRaidFoundryRegistry, 22, index}
		allSettled = activity.roiRaidDispenserSettled(source, core, samples, key, target)
	}
	source.mu.Unlock()
	if !allSettled {
		return nil
	}
	for _, command := range snapshot.Pending {
		if command.Type == "encounter.activate" && (command.Objective == "foundry-charges" ||
			command.Objective == "foundry-charge-gate" || command.Objective == "foundry-refill-"+leg) {
			return nil
		}
	}
	at := time.Now().UnixMilli()
	serial, _ := foundry["refillCycle"].(float64)
	sequence := int64(serial)*3 + 1
	if leg == "lower" {
		sequence++
	} else if leg == "raise" {
		sequence += 2
	}
	return activity.game.Dispatch(ctx, game.Event{ID: fmt.Sprintf("roi/foundry/refill/%v/%v/%s", state["sceneEpoch"], serial, leg),
		Type: "roi.foundry.refill.feedback", Data: map[string]any{"epoch": state["sceneEpoch"], "source": "foundry-spinner-motion",
			"generation": state["sceneEpoch"], "sequence": sequence,
			"atUnixMilli": at, "round": serial, "leg": leg},
	})
}

func (activity *activityInstance) projectROIRaidFoundryChargeRefill(ctx context.Context, command game.Command,
	state map[string]any, id string,
) (bool, error) {
	if command.Type != "encounter.activate" ||
		(command.Objective != "foundry-refill-lower" && command.Objective != "foundry-refill-raise") {
		return false, nil
	}
	group, participants := activity.missionGroup(), activity.missionProjectionParticipants()
	ledger := roiRaidDispenserLedger(group, participants)
	foundry, _ := state["foundry"].(map[string]any)
	leg, _ := foundry["refillLeg"].(string)
	if state["phase"] != "foundry" || state["phaseCleared"] == true || state["interrupted"] == true ||
		foundry["stage"] != "charges" || !roiRaidFoundryStationsFull(foundry) || command.Objective != "foundry-refill-"+leg {
		if publisher := ledger.publishers[id]; publisher != nil && publisher.storyPending[id] != nil {
			publisher.retireMissionPublication(id, isROIRaidFoundryChargeSpinner)
		}
		return true, nil
	}
	if publisher := ledger.publishers[id]; publisher != nil {
		if publisher.storyPending[id] == nil {
			return true, nil
		}
		err := publisher.projectStoryCommands(ctx, id, nil)
		if errors.Is(err, errStoryPublicationScope) {
			publisher.retireMissionPublication(id, isROIRaidFoundryChargeSpinner)
			delete(ledger.publishers, id)
			return true, errStoryStreamPending
		}
		return true, err
	}
	definitions, err := roiRaidFoundryRefillDefinitions()
	if err != nil {
		return true, err
	}
	var publisher *activityInstance
	var guard roiRaidDispenserGuard
	for _, candidate := range participants {
		current, valid := candidate.roiRaidDispenserSource(group, definitions, roiRaidFoundryDispenserScene)
		if !valid {
			continue
		}
		current.source.mu.Lock()
		shield := current.source.selectedCore == current.core &&
			candidate.roiRaidFoundrySelectiveShieldPublished(current.source, current.core)
		current.source.mu.Unlock()
		if !shield {
			continue
		}
		if publisher != nil {
			return true, errStoryStreamPending
		}
		publisher, guard = candidate, current
	}
	if publisher == nil {
		return true, errStoryStreamPending
	}
	quarter := 4
	if leg == "lower" {
		quarter = 3
	}
	commands := make([]storySensorCommand, 0, len(definitions))
	for station := range definitions {
		commands = append(commands, roiRaidFoundryStationPosition(station, quarter))
	}
	commands[0].PublicationGuard = guard
	err = publisher.projectStoryCommands(ctx, id, commands)
	if publisher.storyApplied[id] || publisher.storyPending[id] != nil {
		ledger.publishers[id] = publisher
	}
	return true, err
}
