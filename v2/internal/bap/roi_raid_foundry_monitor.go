package bap

import (
	"context"
	"fmt"
	"reflect"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// These are the native80800671 fields, joined to808007cc's actual updater
// and getter in roi-raid-monitor-consumer.json. The identifier is echoed by
// 8080077e; it is a revision challenge, never a count or player identity.
type roiRaidObjectMonitorState struct {
	Filter     SensorReference
	Identifier int32
}

func (state roiRaidObjectMonitorState) record(reset bool) (initialSensorRecord, error) {
	var writer SchemaBitWriter
	writer.WriteBit(reset)
	writer.WriteBit(true)
	if err := state.Filter.write(&writer); err != nil {
		return initialSensorRecord{}, err
	}
	writer.WriteUint(uint64(uint32(state.Identifier)^0x80000000), 32)
	writer.WriteBit(false)
	return initialSensorRecord{writer.Bytes(), writer.BitLen()}, nil
}

var roiRaidFoundryStations = [...]string{"zero", "one", "two"}

func roiRaidFoundryEaterFilter(retire bool) ObjectFilterState {
	var predicates []ObjectFilterPredicate
	if !retire {
		// Every authored Voltage Eater, independent of its spawning lane, may
		// reach a spinner. These three fixed actors are the complete opening
		// cohort; ordinary shanks and players never enter this filter.
		for _, index := range []int16{56, 58, 66} {
			predicates = append(predicates, ActorFilterPredicate{Actor: SensorReference{roiRaidFoundryRegistry, 2, index}})
		}
	}
	return ObjectFilterState{Predicates: predicates}
}

func roiRaidFoundryMonitorCommands(epoch int32, retire bool) []storySensorCommand {
	var commands []storySensorCommand
	for station, name := range roiRaidFoundryStations {
		filter := SensorReference{roiRaidFoundryRegistry, 33, int16(92 + station)}
		commands = append(commands,
			primarySensorCommand(roiRaidFoundryRegistry, "of_station_"+name, 33, roiRaidFoundryEaterFilter(retire)),
			primarySensorCommand(roiRaidFoundryRegistry, "om_station_"+name, 27,
				roiRaidObjectMonitorState{Filter: filter, Identifier: epoch}))
	}
	return commands
}

func (activity *activityInstance) roiRaidFoundryMonitorInput(ctx context.Context, session *Session, update StorySenseUpdate, state map[string]any, phase roiRaidPhaseContract) error {
	if phase.Name != "foundry" {
		return nil
	}
	foundry, _ := state["foundry"].(map[string]any)
	epoch, valid := state["sceneEpoch"].(float64)
	if foundry["stage"] != "voltage" || !valid || epoch <= 0 || epoch > 0x7fffffff || epoch != float64(int32(epoch)) {
		return nil
	}
	for _, record := range update.Records {
		station := record.Sensor.Index - 89
		if record.Sensor.Key != roiRaidFoundryRegistry || record.Sensor.Variant != 27 || station < 0 || station >= 3 || record.Sequence == 0 {
			continue
		}
		session.mu.Lock()
		core := session.selectedCore
		authority, published := activity.publishedStrikeCaptureAuthority(session, core, record.Sensor).(roiRaidObjectMonitorState)
		filter, filterPublished := activity.publishedStrikeCaptureAuthority(session, core,
			StorySensorKey{roiRaidFoundryRegistry, 33, 92 + station}).(ObjectFilterState)
		retained, committed := core.Senses[record.Sensor]
		count, hasCount := record.NativeFields[0]
		identifier, hasIdentifier := record.NativeFields[1]
		current := published && committed && filterPublished && reflect.DeepEqual(filter, roiRaidFoundryEaterFilter(false)) &&
			reflect.DeepEqual(retained, record) && record.LoadEpoch == core.Load.Epoch &&
			authority.Filter == (SensorReference{roiRaidFoundryRegistry, 33, int16(92 + station)}) && authority.Identifier == int32(epoch) &&
			hasCount && hasIdentifier && count >= 0x80000000 && count <= 0x80000003 && identifier == uint64(uint32(authority.Identifier)^0x80000000)
		admission := fmt.Sprintf("%x", core.combatAdmissionIdentity)
		session.mu.Unlock()
		if !current || admission == fmt.Sprintf("%064x", 0) {
			continue
		}
		source := fmt.Sprintf("%08x:27:%d/%s", roiRaidFoundryRegistry, record.Sensor.Index, admission)
		if err := activity.game.Dispatch(ctx, game.Event{
			ID:   fmt.Sprintf("roi/foundry/eaters/%v/%s/%d/%d", epoch, source, record.LoadEpoch, record.Sequence),
			Type: "roi.foundry.eaters.observed", Data: map[string]any{
				"epoch": epoch, "source": source, "generation": epoch, "sequence": record.Sequence,
				"atUnixMilli": time.Now().UnixMilli(), "station": station, "count": count - 0x80000000,
			},
		}); err != nil {
			return err
		}
	}
	return nil
}
