package bap

import (
	"context"
	"crypto/sha256"
	"fmt"
	"reflect"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Only the six installed817c2435 placements use this mission-local retirement
// observer. Their zero-vitality response requests death; native123db0 clears
// every requested getter when the entity has already been removed. Generic F4
// disappearance remains distinct from boundDead. See roi-wretched-node-source.
type roiStrikeNodeObservation struct {
	source  string
	scene   string
	valid   bool
	samples []roiF4RetirementSample
}

func (activity *activityInstance) captureROIStrikeNodes(session *Session, request SelectedAccountRequest) *roiStrikeNodeObservation {
	if request.Kind != SAKind06 || activity.game == nil || session == nil || session.closed.Load() ||
		activity.selection != roiWretchedEyeSelection || activity.kind != "wretched-eye" ||
		activity.sockets[0] != session || session.restorationSocket != 1 || session.activityBuild() != bapwire.ClientBuildOrbis56578 {
		return nil
	}
	definition, defined := activity.activityDefinition()
	if !defined || definition.Build != bapwire.ClientBuildOrbis56578 || definition.Catalog != roiStrikeCatalog ||
		definition.Scenario != "strike_oath" || definition.Global.ActivityIndex != 426 {
		return nil
	}
	result := &roiStrikeNodeObservation{}
	// The outer Orbis handler has already normalized this batch into the shared
	// mission dialect. Decoding it as native again shifts F12 and can erase a
	// live node witness on an otherwise ordinary player update between hits.
	update, err := DecodeStorySense(request.Body)
	if err != nil {
		return nil
	}
	session.mu.Lock()
	defer session.mu.Unlock()
	core, wire := session.selectedCore, session.restorationWire()
	if !session.selectedCoreOwned || core == nil || core.Selection != activity.selection || core.Catalog != roiStrikeCatalog ||
		core.combatAdmissionIdentity == ([32]byte{}) || core.Load.Epoch != wire.sensorEpoch ||
		!missionInteractionPlayerReady(core, wire) || activity.checkpointLife.dead {
		return result
	}
	switch wire.current.Index {
	case 32:
		result.scene = "bunker"
	case 128:
		result.scene = "silos"
	default:
		return result
	}
	result.source = activity.roiF4RetirementSource(session, core, wire.sensorEpoch)
	result.valid = true
	for index, record := range update.Records {
		for _, node := range roiStrikeNodes {
			key := StorySensorKey{node.Registry, 4, int(node.Index)}
			if record.Sensor != key || node.Scene != result.scene || record.Sequence == 0 || record.LoadEpoch != wire.sensorEpoch ||
				!reflect.DeepEqual(core.Senses[key], record) {
				continue
			}
			if sample, ok := activity.roiF4PublishedRetirementSample(session, core, record, index); ok {
				sample.name = "node-" + node.Letter
				result.samples = append(result.samples, sample)
			}
		}
	}
	return result
}

func (activity *activityInstance) observeROIStrikeNodes(ctx context.Context, observation *roiStrikeNodeObservation) error {
	if observation == nil || activity.game == nil {
		return nil
	}
	state := activity.game.Snapshot().State
	valid := observation.valid && state["scene"] == observation.scene && state["completed"] != true &&
		state["interrupted"] != true && (observation.scene == "bunker" && state["phase"] == "bunker-nodes" ||
		observation.scene == "silos" && state["phase"] == "silo-nodes")
	scope := ""
	if valid {
		scope = fmt.Sprintf("%s/%v/%v", observation.source, state["sceneEpoch"], state["observationEpoch"])
	}
	if previous, _ := state["nativeNodeScope"].(string); previous != scope {
		digest := sha256.Sum256([]byte(scope))
		if err := activity.game.Dispatch(ctx, game.Event{ID: fmt.Sprintf("roi/node/scope/%v/%v/%v/%x", state["sceneEpoch"], state["observationEpoch"], state["nativeNodeScopeRevision"], digest),
			Type: "roi.node.scope", Data: map[string]any{"scope": scope}}); err != nil {
			return err
		}
	}
	if !valid {
		return nil
	}
	revision := activity.game.Snapshot().State["nativeNodeScopeRevision"]
	for _, sample := range observation.samples {
		if err := activity.game.Dispatch(ctx, game.Event{
			ID:   fmt.Sprintf("roi/node/sample/%s/%v/%s/%d/%d", scope, revision, sample.name, sample.generation, sample.sequence),
			Type: "roi.node.sample", Data: map[string]any{"scene": observation.scene, "epoch": state["sceneEpoch"],
				"observationEpoch": state["observationEpoch"], "scope": scope, "scopeRevision": revision, "name": sample.name,
				"generation": sample.generation, "sequence": sample.sequence, "hasLiveEntity": sample.live, "boundEntityPresent": sample.bound},
		}); err != nil {
			return err
		}
	}
	return nil
}
