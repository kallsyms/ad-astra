package bap

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type roiPlagueDestructibleStage struct {
	phase, scene string
	current      int32
	registry     uint32
}

var roiPlagueDestructibleStages = map[string]roiPlagueDestructibleStage{
	"destroy-shield-generators": {
		phase: "destroy-shield-generators", scene: "slice-32", current: 32, registry: roiPlagueBunker,
	},
	"disable-guns": {
		phase: "disable-guns", scene: "slice-160", current: 160, registry: roiPlagueTrenches,
	},
}

// The two generators and three artillery attachments share the installed
// 817c2440 zero-vitality death response and report native F4 withdrawal.
var roiPlagueRetiringDestructibles = map[StorySensorKey]string{
	{roiPlagueBunker, 4, 39}:   "generator-one",
	{roiPlagueBunker, 4, 40}:   "generator-two",
	{roiPlagueTrenches, 4, 82}: "gun-one",
	{roiPlagueTrenches, 4, 83}: "gun-two",
	{roiPlagueTrenches, 4, 84}: "gun-three",
}

type roiPlagueDestructibleObservation struct {
	source, stageScope string
	stage              roiPlagueDestructibleStage
	samples            []roiF4RetirementSample
}

func roiPlagueDestructibleInput(ordinary func(context.Context, *activityInstance, *Session, SelectedAccountRequest) error) func(context.Context, *activityInstance, *Session, SelectedAccountRequest) error {
	return func(ctx context.Context, activity *activityInstance, session *Session, request SelectedAccountRequest) error {
		observation := activity.captureROIPlagueDestructibles(session, request)
		err := ordinary(ctx, activity, session, request)
		if observation == nil {
			return err
		}
		if observeErr := activity.observeROIPlagueDestructibles(ctx, session, observation); observeErr != nil {
			return observeErr
		}
		if err != nil {
			return err
		}
		return activity.drain(ctx)
	}
}

func (activity *activityInstance) captureROIPlagueDestructibles(session *Session, request SelectedAccountRequest) *roiPlagueDestructibleObservation {
	if request.Kind != SAKind06 || activity.game == nil || session == nil || session.closed.Load() ||
		activity.kind != "the-plaguelands" || activity.sockets[0] != session ||
		session.restorationSocket != 1 || session.activityBuild() != bapwire.ClientBuildOrbis56578 {
		return nil
	}
	definition, defined := activity.activityDefinition()
	if !defined || definition.Build != bapwire.ClientBuildOrbis56578 ||
		definition.Catalog != roiPlagueCatalog || definition.Scenario != "mission_hound" ||
		definition.Global.ActivityIndex != 391 {
		return nil
	}
	// The outer Orbis handler already normalized the C06 to the mission
	// dialect. Capture the admitted rows before ordinary handling consumes
	// freshObjectSenses.
	update, err := decodeSelectedSense(request)
	if err != nil {
		return nil
	}
	snapshot := activity.game.Snapshot()
	phase, _ := snapshot.State["phase"].(string)
	stage, supported := roiPlagueDestructibleStages[phase]
	if !supported {
		return nil
	}
	observation := &roiPlagueDestructibleObservation{
		stage: stage, stageScope: activity.roiPlagueDestructibleStageScope(snapshot, stage),
	}
	if observation.stageScope == "" {
		return observation
	}
	session.mu.Lock()
	defer session.mu.Unlock()
	core, wire := session.selectedCore, session.restorationWire()
	if core == nil || binary.BigEndian.Uint64(request.ServiceToken[:]) != core.Join.ServiceToken {
		return observation
	}
	observation.source = activity.roiPlagueDestructibleSource(session, core, wire, stage.current)
	if observation.source == "" {
		return observation
	}
	for index, record := range update.Records {
		name, target := roiPlagueRetiringDestructibles[record.Sensor]
		if !target || record.Sensor.Key != stage.registry || record.Sequence == 0 || record.LoadEpoch != wire.sensorEpoch {
			continue
		}
		if sample, accepted := activity.roiF4PublishedRetirementSample(session, core, record, index); accepted &&
			(sample.live || sample.bound || len(record.Values) == 0) {
			sample.name = name
			observation.samples = append(observation.samples, sample)
		}
	}
	return observation
}

// Called with Session.mu while the activity input owns its native observation.
func (activity *activityInstance) roiPlagueDestructibleSource(session *Session, core *selectedAccountCore, wire *towerBubbleState, current int32) string {
	if session.closed.Load() || activity.sockets[0] != session || session.activity != activity ||
		session.restorationSocket != 1 || !session.selectedCoreOwned || core == nil ||
		core.Selection != activity.selection || core.Catalog != roiPlagueCatalog || core.combatAdmissionIdentity == ([32]byte{}) ||
		core.Load.Epoch != wire.sensorEpoch || !missionInteractionPlayerReady(core, wire) ||
		activity.checkpointLife.dead || wire.current.Index != current {
		return ""
	}
	return activity.roiF4RetirementSource(session, core, wire.sensorEpoch)
}

func (activity *activityInstance) roiPlagueDestructibleStageScope(snapshot game.Snapshot, stage roiPlagueDestructibleStage) string {
	state := snapshot.State
	if snapshot.ID != activity.id || snapshot.Owner != activity.owner || state["scene"] != stage.scene ||
		state["phase"] != stage.phase || state["completed"] == true || state["interrupted"] == true ||
		state["needsRestore"] == true {
		return ""
	}
	return fmt.Sprintf("%v/%v/%v", state["sceneEpoch"], state["observationEpoch"], state["interactionRevision"])
}

func (activity *activityInstance) observeROIPlagueDestructibles(ctx context.Context, session *Session, observation *roiPlagueDestructibleObservation) error {
	if activity.game == nil {
		return nil
	}
	snapshot := activity.game.Snapshot()
	state := snapshot.State
	valid := observation.source != "" && observation.stageScope == activity.roiPlagueDestructibleStageScope(snapshot, observation.stage)
	if valid {
		session.mu.Lock()
		valid = observation.source == activity.roiPlagueDestructibleSource(session, session.selectedCore, session.restorationWire(), observation.stage.current)
		session.mu.Unlock()
	}
	scope := ""
	if valid {
		scope = observation.source + "/" + observation.stageScope
	}
	digest := sha256.Sum256([]byte(scope))
	if previous, _ := state["plagueDestructibleScope"].(string); previous != scope {
		err := activity.game.Dispatch(ctx, game.Event{
			ID:   fmt.Sprintf("roi/plague/destructible/scope/%v/%x", state["plagueDestructibleScopeRevision"], digest),
			Type: "roi.plague.destructible.scope", Data: map[string]any{"scope": scope},
		})
		if err != nil {
			return err
		}
	}
	if !valid {
		return nil
	}
	revision := activity.game.Snapshot().State["plagueDestructibleScopeRevision"]
	for _, observed := range observation.samples {
		err := activity.game.Dispatch(ctx, game.Event{
			ID:   fmt.Sprintf("roi/plague/destructible/sample/%x/%v/%s/%d/%d", digest, revision, observed.name, observed.generation, observed.sequence),
			Type: "roi.plague.destructible.sample",
			Data: map[string]any{
				"scope": scope, "scopeRevision": revision, "name": observed.name,
				"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
				"live": observed.live, "bound": observed.bound, "sequence": observed.sequence, "generation": observed.generation,
			},
		})
		if err != nil {
			return err
		}
	}
	return nil
}
