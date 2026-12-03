package bap

import (
	"context"
	"fmt"
	"reflect"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type roiRaidDispenserSample struct {
	channel                   DeviceControllerChannel
	position, acknowledgement bool
}

type roiRaidDispenserSamples struct {
	source     *Session
	core       *selectedAccountCore
	join       uint64
	admission  [32]byte
	epoch      byte
	occurrence uint64
	values     map[StorySensorKey]roiRaidDispenserSample
}

func (samples *roiRaidDispenserSamples) current(source *Session, core *selectedAccountCore) bool {
	return samples != nil && samples.source == source && samples.core == core && samples.epoch == core.Load.Epoch &&
		samples.join == source.resourceJoinGeneration && samples.admission == core.combatAdmissionIdentity &&
		samples.occurrence == core.PhaseScenes.occurrence
}

// The caller holds source.mu. Both native fields can arrive in separate sparse
// records. The pair is valid only for the exact current F22 authority revision.
func (activity *activityInstance) roiRaidDispenserSettled(source *Session, core *selectedAccountCore,
	samples *roiRaidDispenserSamples, key StorySensorKey, target float32,
) bool {
	if !samples.current(source, core) {
		return false
	}
	sample := samples.values[key]
	demand, known := activity.publishedStrikeCaptureAuthority(source, core, key).(DeviceControllerState)
	return known && sample.position && sample.acknowledgement && demand.Channels[0] == sample.channel && sample.channel.Target == target
}

func (activity *activityInstance) roiRaidVosikDispenserSettled(source *Session, core *selectedAccountCore, layout int, target float32) bool {
	samples := getActivityExtension[roiRaidDispenserSamples](&activity.extensions)
	for lane := range 3 {
		key := StorySensorKey{roiRaidVosikRegistry, 22, 37 + 3*lane + layout}
		if !activity.roiRaidDispenserSettled(source, core, samples, key, target) {
			return false
		}
	}
	return true
}

func (activity *activityInstance) roiRaidVosikDispenserInput(ctx context.Context, session *Session, update StorySenseUpdate, state map[string]any) error {
	vosik, _ := state["vosik"].(map[string]any)
	if vosik["stage"] != "charges" || state["phaseCleared"] == true {
		return nil
	}
	session.mu.Lock()
	core := session.selectedCore
	session.mu.Unlock()
	ownership := session.missionGroupSensorOwnershipSnapshot(core)
	session.mu.Lock()
	if core == nil || core != session.selectedCore || core.combatAdmissionIdentity == ([32]byte{}) ||
		session.resourceJoinGeneration == 0 || !session.ownsMissionGroupSensorFeedbackSnapshot(core, ownership, roiRaidVosikDispenserScene,
		SensorInitialDefinition{Variant: 22}) {
		session.mu.Unlock()
		return nil
	}
	activity.roiRaidReadDispenserMotion(session, core, update, isROIRaidVosikDispenser)
	plan, _ := vosik["chargePlan"].(map[string]any)
	epoch, epochOK := roiRaidAksisScheduleInteger(state["sceneEpoch"], 1, 0x7fffffff)
	round, roundOK := roiRaidAksisScheduleInteger(vosik["round"], 0, 0x7fffffff)
	batch, batchOK := roiRaidAksisScheduleInteger(vosik["batch"], 1, 0x7fffffff)
	layout, layoutOK := roiRaidAksisScheduleInteger(plan["layout"], 0, 2)
	complete := epochOK && roundOK && batchOK && layoutOK && plan["epoch"] == state["sceneEpoch"] &&
		plan["round"] == vosik["round"] && plan["batch"] == vosik["batch"] && plan["activatedAt"] == nil &&
		activity.storyApplied[roiRaidVosikDispenserDeliveryID(epoch, round, batch)] &&
		activity.roiRaidVosikDispenserSettled(session, core, int(layout), 1)
	session.mu.Unlock()
	if !complete {
		return nil
	}
	return activity.game.Dispatch(ctx, game.Event{ID: fmt.Sprintf("roi/vosik/dispenser/active/%d/%d/%d", epoch, round, batch),
		Type: "roi.vosik.dispenser.active", Data: map[string]any{"epoch": epoch, "round": round, "batch": batch,
			"layout": layout, "source": "vosik-dispenser", "generation": epoch, "sequence": batch,
			"atUnixMilli": time.Now().UnixMilli()}})
}

// The caller holds the current simulator's lock. This consumes only admitted
// records from the same packet, including distinct sparse values for one F22.
func (activity *activityInstance) roiRaidReadDispenserMotion(session *Session, core *selectedAccountCore,
	update StorySenseUpdate, accept func(StorySensorKey) bool,
) *roiRaidDispenserSamples {
	samples := getActivityExtension[roiRaidDispenserSamples](&activity.extensions)
	if !samples.current(session, core) {
		samples = &roiRaidDispenserSamples{source: session, core: core, join: session.resourceJoinGeneration,
			admission: core.combatAdmissionIdentity, epoch: core.Load.Epoch, occurrence: core.PhaseScenes.occurrence,
			values: map[StorySensorKey]roiRaidDispenserSample{}}
		setActivityExtension(&activity.extensions, samples)
	}
	for index, record := range update.Records {
		if !accept(record.Sensor) || record.Sequence == 0 || record.LoadEpoch != core.Load.Epoch ||
			!reflect.DeepEqual(core.freshRaidDispenserSenses[index], record) {
			continue
		}
		delete(core.freshRaidDispenserSenses, index)
		demand, known := activity.publishedStrikeCaptureAuthority(session, core, record.Sensor).(DeviceControllerState)
		if !known || demand.Channels[0].Revision <= 0 {
			continue
		}
		data, valid := deviceControllerMotionSenseData(record, demand)
		if !valid {
			continue
		}
		sample := samples.values[record.Sensor]
		channel := demand.Channels[0]
		if sample.channel != channel {
			sample = roiRaidDispenserSample{channel: channel}
		}
		if revision, present := data["appliedRevision"].(int32); present {
			sample.acknowledgement = revision == int32(channel.Revision)
		}
		if position, present := data["motionCurrent"].(float32); present {
			sample.position = position == channel.Target
		}
		samples.values[record.Sensor] = sample
	}
	return samples
}
