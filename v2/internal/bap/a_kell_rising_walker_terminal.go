package bap

import (
	"context"
	"fmt"
	"sync"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var aKellRisingWalkerKey = StorySensorKey{aKellRisingCoves, 2, 4}

// C12 identifies the source actor, not its allocation. The proof is transient
// until a newer bound retirement arrives in this exact admitted producer.
type aKellRisingWalkerTerminalProof struct {
	scope     authoredStrikeActorCohortScope
	current   bubbleReference
	admission [32]byte
	serial    uint32
	sequence  uint32
}

func aKellRisingWalkerTerminalInput(ordinary func(context.Context, *activityInstance, *Session, SelectedAccountRequest) error) func(context.Context, *activityInstance, *Session, SelectedAccountRequest) error {
	resolve := sync.OnceValues(aKellRisingSpec().resolve)
	return func(ctx context.Context, activity *activityInstance, session *Session, request SelectedAccountRequest) error {
		if request.Kind == SAIncident || request.Kind == SAKind06 {
			scenes, err := resolve()
			if err != nil {
				return err
			}
			// Consume the report before an ordinary pending write can fail;
			// corroborate retirement before the ordinary actor observation.
			if err := activity.aKellRisingWalkerTerminalInput(ctx, session, request, scenes[8]); err != nil {
				return err
			}
		}
		return ordinary(ctx, activity, session, request)
	}
}

// These are the observed publication numbers of the complete 207-byte native
// Walker report. This opt-in does not widen the shared vehicle/kill predicate.
func aKellRisingWalkerDestructionReport(incident StoryIncident, report CombatIncident) bool {
	return len(incident.Events) == 3 && incidentHasEvent(incident, 606) && incidentHasEvent(incident, 2279) && incidentHasEvent(incident, 2684) &&
		report.Context.Header.Subject.Kind == 1 && report.Context.Header.Subject.Key != 0 && report.Context.Header.Serial != 0 &&
		report.Attacker.ownedBy(report.Context.Header.Subject) &&
		report.Victim.Identity.Unknown00 && report.Victim.Identity.Unknown01 && !report.Victim.Identity.Unknown02 &&
		report.Victim.CharacterKey != nil && *report.Victim.CharacterKey == 0 &&
		report.Victim.Identity.CombatantNameHash != nil && *report.Victim.Identity.CombatantNameHash == 0xd7b4adea &&
		report.Victim.Unknown10 != nil && *report.Victim.Unknown10 == 0x500bb361 &&
		len(report.CompatibleTails) == 1 && report.CompatibleTails[0].Schema == 0x80803021
}

func (activity *activityInstance) aKellRisingWalkerTerminalInput(ctx context.Context, session *Session, request SelectedAccountRequest, scene resolvedStrikeScene) error {
	if activity.game == nil || session == nil || session.closed.Load() || activity.selection != aKellRisingSelection {
		return nil
	}
	snapshot := activity.game.Snapshot()
	state := snapshot.State
	runtimeOwned := snapshot.ID == activity.id && snapshot.Owner == activity.owner && snapshot.Activity == activity.kind &&
		snapshot.ActivityHash == activity.selection.ActivityHash && activity.id != "" && activity.owner != ""
	session.mu.Lock()
	core, wire := session.selectedCore, session.restorationWire()
	ready := core != nil && core.Story != nil && core.Story.Ready && core.Story.Started
	scope := activity.authoredStrikeActorCohortAdmission(session, core, scene, ready, runtimeOwned, state)
	admitted := scope.admitted && core.Catalog == "a-kell-rising"
	eligible := admitted && scope.eligible && scope.ready && state["phase"] == "walker" && state["poolReached"] == true &&
		core.ClientSceneInitialized && !core.MissionPublishing && core.PendingMissionSceneLoad == nil &&
		core.Load.GoalPhase == 0 && !core.Publication.loadPending() && len(activity.storyPending) == 0 && wire.active &&
		wire.current != nil && wire.current.Ordinal >= 0 && wire.current.Index == 8 && wire.pendingScene == nil &&
		(!wire.handoff || wire.purgeReceived)
	binding, bound := scene.bindings[aKellRisingWalkerKey]
	var demand ActorSensorState
	if eligible {
		var declared bool
		demand, declared = core.MissionAuthority[aKellRisingWalkerKey].(ActorSensorState)
		player := core.Senses[core.primaryPlayerSensorKey()]
		eligible = bound && binding.ID == "walker" && binding.key == aKellRisingWalkerKey && binding.sourceRole() == 1 &&
			binding.CombatantHash == 0xd7b4adea && binding.MemberNameHash == 0x500bb361 && binding.RequireDeathWitness &&
			declared && demand.Enabled && demand.Generation != nil && *demand.Generation > 0 && *demand.Generation <= 0x7fffffff &&
			player.Sequence > 0 && player.PlayerState != nil && player.PlayerState.Core.ContentOrdinal == 1 &&
			player.PlayerState.Core.Ready() && player.PlayerState.Core.Started()
		if eligible {
			scope.generation = *demand.Generation
		}
	}
	scope.eligible = eligible
	var current bubbleReference
	var admission [32]byte
	var proof *aKellRisingWalkerTerminalProof
	if core != nil {
		admission = core.combatAdmissionIdentity
		if wire.current != nil {
			current = *wire.current
		}
		proof = getActivityExtension[aKellRisingWalkerTerminalProof](&core.extensions)
		if proof != nil && (!eligible || proof.scope != scope || proof.current != current || proof.admission != admission) {
			clearActivityExtension[aKellRisingWalkerTerminalProof](&core.extensions)
			proof = nil
		}
	}
	session.mu.Unlock()
	if !admitted {
		return nil
	}
	dispatch := func(serial uint32, suffix string, destroyed bool, sequence uint32) error {
		return activity.game.Dispatch(ctx, game.Event{
			ID:   fmt.Sprintf("a-kell-rising/walker-terminal/%016x/%08x%s", scope.character, serial, suffix),
			Type: "strike.actor.destroyed", Data: map[string]any{
				"name": "walker", "destroyed": destroyed, "authorityGeneration": scope.generation,
				"currentLifetimeSequence": sequence, "terminalSerial": serial,
				"registry": aKellRisingWalkerKey.Key, "family": aKellRisingWalkerKey.Variant, "index": aKellRisingWalkerKey.Index,
				"scene": scene.ID, "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
				"resourceJoin": fmt.Sprintf("%016x", scope.join),
			},
		})
	}
	if request.Kind == SAIncident {
		incident, err := DecodeStoryIncident(request.Body)
		if err != nil {
			return nil
		}
		report, err := DecodeCombatIncident(incident)
		if err != nil || !aKellRisingWalkerDestructionReport(incident, report) || report.Context.Header.Subject.Key != scope.character {
			return nil
		}
		sequence, witnessed := authoredStrikeActorTerminalSequence(scene, binding, scope.generation, state)
		qualified := eligible && witnessed && authoredStrikeFixedActorDestructionWitness(scene, binding, scope.generation, state)
		serial := report.Context.Header.Serial
		// A stable rejected serial cannot become eligible after Ready, a new
		// getter, Resume, replacement, or retry of an ordinary failed drain.
		if err := dispatch(serial, "", false, 0); err != nil {
			return err
		}
		after := activity.game.Snapshot()
		session.mu.Lock()
		if qualified && after.Revision > snapshot.Revision && session.selectedCore == core &&
			getActivityExtension[aKellRisingWalkerTerminalProof](&core.extensions) == nil {
			setActivityExtension(&core.extensions, &aKellRisingWalkerTerminalProof{
				scope: scope, current: current, admission: admission, serial: serial, sequence: sequence,
			})
		}
		session.mu.Unlock()
		return nil
	}
	if !eligible || proof == nil {
		return nil
	}
	batch, err := DecodeStorySense(request.Body)
	if err != nil {
		return nil
	}
	var record StorySenseRecord
	count := 0
	for _, candidate := range batch.Records {
		if candidate.Sensor == aKellRisingWalkerKey {
			record, count = candidate, count+1
		}
	}
	if count == 0 {
		return nil
	}
	_, data, valid := authoredStrikeSenseData(record, demand)
	generation, present := record.NativeFields[0]
	if count != 1 || !valid || present && generation != uint64(scope.generation) {
		session.mu.Lock()
		if session.selectedCore == core {
			clearActivityExtension[aKellRisingWalkerTerminalProof](&core.extensions)
		}
		session.mu.Unlock()
		return nil
	}
	sequence, witnessed := authoredStrikeActorTerminalSequence(scene, binding, scope.generation, state)
	if !witnessed || record.Sequence <= proof.sequence || record.Sequence <= sequence ||
		data["retired"] != true || data["bodyVitality"] != uint64(0) {
		return nil
	}
	// No persistent destruction proof exists before this qualified retirement.
	// The ordinary handler must still admit the newer actor observation.
	return dispatch(proof.serial, "/retirement", true, sequence)
}
