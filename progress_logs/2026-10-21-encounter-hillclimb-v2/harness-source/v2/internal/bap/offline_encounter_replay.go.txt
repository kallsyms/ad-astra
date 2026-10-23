package bap

import (
	"context"
	"encoding/hex"
	"fmt"
	"reflect"
	"strconv"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/missionexplore"
)

// OfflineEncounterRequest intentionally describes one admitted scene lifetime.
// It cannot validate session admission, actor deaths, client physics, or wipes.
type OfflineEncounterRequest struct {
	ActivityHash   uint32                  `json:"activity_hash"`
	ActivityType   uint32                  `json:"activity_type"`
	SceneIndex     int32                   `json:"scene_index"`
	OriginUS       int64                   `json:"origin_us"`
	Cutoff         map[string]any          `json:"cutoff"`
	CutoffEvidence string                  `json:"cutoff_evidence"`
	Inputs         []OfflineEncounterInput `json:"inputs"`
	// CharacterKeyHex is an explicit capture-derived ownership premise. Never
	// infer ownership from whichever incident the candidate happens to receive.
	CharacterKeyHex string `json:"character_key_hex,omitempty"`
	// ReopenEveryInput probes durable mission state only. The admitted scene,
	// authority and native sequence proofs remain in the same offline core.
	ReopenEveryInput bool `json:"reopen_every_input,omitempty"`
}

type OfflineEncounterInput struct {
	ID        string `json:"id"`
	TimeUS    int64  `json:"time_us"`
	Frame     int    `json:"frame"`
	SchemaHex string `json:"schema_hex"`
	Kind      uint32 `json:"kind,omitempty"` // Omitted means historical C06.
}

type OfflineEncounterObservation struct {
	TimeUS  int64  `json:"time_us"`
	Input   string `json:"input"`
	Command string `json:"command"`
	Key     string `json:"key"`
	Name    string `json:"name"`
	Family  int    `json:"family"`
	State   any    `json:"state"`
}

type OfflineEncounterResult struct {
	Scope          string                        `json:"scope"`
	ScriptHash     string                        `json:"script_hash"`
	DefinitionHash string                        `json:"definition_hash"`
	CutoffEvidence string                        `json:"cutoff_evidence"`
	Observations   []OfflineEncounterObservation `json:"observations"`
	Commands       []map[string]any              `json:"commands"`
	Inputs         []map[string]any              `json:"inputs"`
	Coverage       map[string]int                `json:"coverage"`
	FinalState     map[string]any                `json:"final_state"`
	Incidents      []map[string]any              `json:"incidents,omitempty"`
	Evidence       []map[string]any              `json:"evidence,omitempty"`
}

// ReplayOfflineEncounter reuses production JS, effects, sparse authority merge,
// generation admission and squad event mapping. Projection is instantaneous;
// native publication ticks, transport leases and audible onset are not scored.
// candidateSource, when nonempty, is a bare offline script; capabilities remain
// those of the registered activity. No live-server configuration exposes it.
func ReplayOfflineEncounter(ctx context.Context, request OfflineEncounterRequest, candidateSource string) (OfflineEncounterResult, error) {
	result := OfflineEncounterResult{Scope: "one admitted scene; F1 feedback, owned C12 interaction admission, F1/F5 projection; no client/transport simulation",
		CutoffEvidence: request.CutoffEvidence, Coverage: map[string]int{}}
	var character uint64
	if request.CharacterKeyHex != "" {
		var err error
		character, err = strconv.ParseUint(request.CharacterKeyHex, 16, 64)
		if err != nil || character == 0 {
			return result, fmt.Errorf("invalid capture character ownership premise")
		}
	}
	definition, ok := activityDefinitions[DirectorSelection{ActivityHash: request.ActivityHash, ActivityType: request.ActivityType}]
	if !ok || definition.Mission == nil || definition.Mission.inventorySpec == nil {
		return result, fmt.Errorf("activity has no authored offline projection")
	}
	spec := definition.Mission.inventorySpec
	scenes, err := spec.resolve()
	if err != nil {
		return result, err
	}
	scene, ok := scenes[request.SceneIndex]
	if !ok || spec.Effects == nil {
		return result, fmt.Errorf("scene or effects unavailable")
	}
	mission, _ := definition.gameDefinition()
	if candidateSource != "" {
		mission.Source = game.AuthoredStrikeScript(candidateSource)
	}
	replay, err := missionexplore.NewReplay(ctx, mission, request.OriginUS/1000, request.Cutoff, request.CutoffEvidence)
	if err != nil {
		return result, err
	}
	core := &selectedAccountCore{Senses: map[StorySensorKey]StorySenseRecord{}}
	activity := &activityInstance{}
	activity.sockets[0] = &Session{selectedCore: core}
	project := func(at int64, input string) error {
		state := replay.Instance.Snapshot().State
		return replay.Instance.Drain(ctx, func(command game.Command) error {
			result.Commands = append(result.Commands, map[string]any{"time_us": at, "input": input, "command": command, "phase": state["phase"]})
			var commands []storySensorCommand
			var err error
			if command.Type == "encounter.activate" && command.Objective == "strike.retire-cleared" {
				commands, err = activity.authoredStrikeRetireCommands(state, scenes)
			} else {
				commands, err = spec.Effects(command, state)
			}
			if err != nil {
				return err
			}
			for _, projected := range commands {
				// Retain typed object/trigger admission state even though physical
				// device motion is outside this domain replay. Otherwise an actual
				// captured interaction could be injected through a disabled gate.
				if projected.Role <= 1 && projected.State != nil && (projected.Family == 4 || projected.Family == 29) {
					key, err := projected.sensorKey(spec.Catalog)
					if err != nil {
						return err
					}
					if _, _, err := core.applyMissionSensorCommand(key, projected.State, projected.Restart, uint32((at-request.OriginUS)/1000)); err != nil {
						return err
					}
					result.Coverage["admission_authority_commands"]++
				}
				if projected.Role > 1 || (projected.Family != 1 && projected.Family != 5) {
					result.Coverage["out_of_scope_projected_commands"]++
					continue
				}
				key, err := projected.sensorKey(spec.Catalog)
				if err != nil {
					return err
				}
				_, application, err := core.applyMissionSensorCommand(key, projected.State, projected.Restart, uint32((at-request.OriginUS)/1000))
				if err != nil {
					return err
				}
				result.Observations = append(result.Observations, OfflineEncounterObservation{
					TimeUS: at, Input: input, Command: command.Type + "/" + command.Objective,
					Key: fmt.Sprintf("%08x:%d:%d", key.Key, key.Variant, key.Index), Name: projected.Name,
					Family: key.Variant, State: application.Retained})
			}
			return nil
		})
	}
	state := replay.Instance.Snapshot().State
	if err := replay.Dispatch(ctx, request.OriginUS/1000, game.Event{ID: "cutoff-restore", Type: "strike.scene.ready",
		Data: map[string]any{"id": scene.ID, "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"]}}); err != nil {
		return result, err
	}
	if err := project(request.OriginUS, "cutoff-restore"); err != nil {
		return result, err
	}
	previousUS := request.OriginUS
	seenInputs := map[string]bool{}
	for _, input := range request.Inputs {
		if input.ID == "" || seenInputs[input.ID] || input.TimeUS < previousUS {
			return result, fmt.Errorf("invalid input identity/order at frame %d", input.Frame)
		}
		seenInputs[input.ID], previousUS = true, input.TimeUS
		result.Coverage["decoded_input_packets"]++
		body, err := hex.DecodeString(input.SchemaHex)
		if err != nil {
			return result, err
		}
		if input.Kind == uint32(SAIncident) {
			event, diagnostic, err := offlineEncounterIncident(body, scene, core.MissionAuthority, character)
			if err != nil {
				return result, fmt.Errorf("frame %d: %w", input.Frame, err)
			}
			diagnostic["time_us"], diagnostic["frame"], diagnostic["input"] = input.TimeUS, input.Frame, input.ID
			diagnostic["phase"] = replay.Instance.Snapshot().State["phase"]
			result.Incidents = append(result.Incidents, diagnostic)
			result.Coverage["incident_"+diagnostic["status"].(string)]++
			if event != nil {
				state := replay.Instance.Snapshot().State
				commandCount := len(result.Commands)
				event.Data["scene"], event.Data["epoch"], event.Data["observationEpoch"] = scene.ID, state["sceneEpoch"], state["observationEpoch"]
				if err := replay.Dispatch(ctx, input.TimeUS/1000, *event); err != nil {
					return result, err
				}
				result.Inputs = append(result.Inputs, map[string]any{"time_us": input.TimeUS, "frame": input.Frame, "event": event})
				if err := project(input.TimeUS, event.ID); err != nil {
					return result, err
				}
				diagnostic["mission_state_changed"] = !reflect.DeepEqual(state, replay.Instance.Snapshot().State)
				diagnostic["emitted_commands"] = len(result.Commands) - commandCount
			}
			if request.ReopenEveryInput {
				if err := replay.Reopen(ctx); err != nil {
					return result, err
				}
				result.Coverage["vm_reopens"]++
			}
			continue
		}
		if input.Kind != 0 && input.Kind != uint32(SAKind06) {
			return result, fmt.Errorf("unsupported offline input kind %d", input.Kind)
		}
		update, err := DecodeStorySense(body)
		if err != nil {
			return result, fmt.Errorf("frame %d: %w", input.Frame, err)
		}
		core.freshSquadSenseGenerations = nil
		for index, record := range update.Records {
			binding, bound := scene.bindings[record.Sensor]
			// Decode native observations independently of candidate admission.
			// This evidence is never dispatched as a guessed death or trigger.
			var observation any
			if state, ok := record.SquadState(); ok {
				observation = state
			} else if state, ok := record.ObjectState(); ok {
				observation = state
			}
			if observation != nil {
				result.Evidence = append(result.Evidence, map[string]any{
					"time_us": input.TimeUS, "input": input.ID, "frame": input.Frame, "record_index": index,
					"key":    fmt.Sprintf("%08x:%d:%d", record.Sensor.Key, record.Sensor.Variant, record.Sensor.Index),
					"family": record.Sensor.Variant, "name": binding.ID, "sequence": record.Sequence, "state": observation,
				})
			}
			if record.Sensor.Variant != 1 || !bound || binding.sourceRole() != 1 {
				result.Coverage["out_of_scope_input_records"]++
				continue
			}
			result.Coverage["squad_records"]++
			if !core.admitSenseSequence(record) {
				result.Coverage["generation_or_sequence_rejected"]++
				continue
			}
			core.Senses[record.Sensor] = record
			core.noteCommittedSquadSense(record, index)
		}
		committed := core.committedStrikeSquadSenses(update, core.MissionAuthority)
		for index, original := range update.Records {
			record, ok := committed[committedSquadSenseKey{original.Sensor, original.Sequence, index}]
			if !ok {
				continue
			}
			kind, data, valid := authoredStrikeSenseData(record, core.MissionAuthority[record.Sensor])
			if !valid {
				result.Coverage["no_positive_candidate_demand"]++
				continue
			}
			state := replay.Instance.Snapshot().State
			data["name"], data["scene"] = scene.bindings[record.Sensor].ID, scene.ID
			data["epoch"], data["observationEpoch"] = state["sceneEpoch"], state["observationEpoch"]
			data["atUnixMilli"] = input.TimeUS / 1000
			event := game.Event{ID: fmt.Sprintf("%s/%d", input.ID, index), Type: "strike." + kind, Data: data}
			if err := replay.Dispatch(ctx, input.TimeUS/1000, event); err != nil {
				return result, err
			}
			result.Coverage["dispatched_squad_events"]++
			result.Inputs = append(result.Inputs, map[string]any{"time_us": input.TimeUS, "frame": input.Frame, "event": event})
			if err := project(input.TimeUS, event.ID); err != nil {
				return result, err
			}
		}
		if request.ReopenEveryInput {
			if err := replay.Reopen(ctx); err != nil {
				return result, err
			}
			result.Coverage["vm_reopens"]++
		}
	}
	snapshot := replay.Instance.Snapshot()
	result.ScriptHash, result.DefinitionHash, result.FinalState = snapshot.ScriptHash, snapshot.DefinitionHash, snapshot.State
	return result, nil
}
