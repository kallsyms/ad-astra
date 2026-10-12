package bap

import (
	"context"
	"fmt"
	"slices"
	"strconv"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// An explicit finite group of source-fixed actors may repeat one wire identity.
// This proves only the group terminal; it never assigns an incident to a member.
type authoredStrikeActorCohort struct {
	ID, Scene string
	Actors    []string
}

type resolvedStrikeActorCohort struct {
	ID, Catalog string
	Actors      []resolvedStrikeBinding
}

// The activity lock protects this bounded transient proof. The runtime owns
// producer receipts across scope invalidation and process replacement.
// A new observation cannot reuse an earlier partial proof.
type authoredStrikeActorCohortState struct {
	scope     authoredStrikeActorCohortScope
	baselines map[string]uint32
	retired   map[string]uint32
	serials   []uint32
	emitted   bool
}

type authoredStrikeActorCohortScope struct {
	session                  *Session
	core                     *selectedAccountCore
	instance, owner, catalog string
	scene                    int32
	selection                DirectorSelection
	account, character, join uint64
	epoch, observation       uint32
	generation               uint32
	admitted, eligible       bool
}

func resolveAuthoredStrikeActorCohorts(spec authoredStrikeSpec, scenes map[int32]resolvedStrikeScene) error {
	ids, used := map[string]bool{}, map[StorySensorKey]bool{}
	for _, declaration := range spec.ActorCohorts {
		if declaration.ID == "" || ids[declaration.ID] || len(declaration.Actors) < 2 || len(declaration.Actors) > 8 {
			return fmt.Errorf("invalid finite actor cohort %q", declaration.ID)
		}
		ids[declaration.ID] = true
		found := false
		for index, scene := range scenes {
			if scene.ID != declaration.Scene {
				continue
			}
			found = true
			source, err := destinationPackageScene(spec.Catalog, index)
			if err != nil || source.Public == nil || *source.Public {
				return fmt.Errorf("actor cohort requires a declared private source scene: %s", declaration.ID)
			}
			cohort := resolvedStrikeActorCohort{ID: declaration.ID, Catalog: spec.Catalog}
			for _, id := range declaration.Actors {
				var actor resolvedStrikeBinding
				matches := 0
				for _, candidate := range scene.bindings {
					if candidate.ID == id {
						actor, matches = candidate, matches+1
					}
				}
				if matches != 1 || actor.Family != 2 || actor.sourceRole() != 1 ||
					actor.ReportRole != 0 || actor.Catalog != "" && actor.Catalog != spec.Catalog ||
					!actor.RequireDeathWitness || actor.CombatantHash == 0 || actor.MemberNameHash == 0 || used[actor.key] {
					return fmt.Errorf("actor cohort has an invalid or reused fixed binding: %s/%s", declaration.ID, id)
				}
				if len(cohort.Actors) > 0 && (actor.CombatantHash != cohort.Actors[0].CombatantHash ||
					actor.MemberNameHash != cohort.Actors[0].MemberNameHash) {
					return fmt.Errorf("actor cohort does not repeat one exact wire tuple: %s", declaration.ID)
				}
				used[actor.key] = true
				cohort.Actors = append(cohort.Actors, actor)
			}
			// Leaving another indistinguishable source actor outside the group
			// would make its terminals possible substitutes for the finite set.
			for _, actor := range scene.bindings {
				if actor.Family == 2 && actor.CombatantHash == cohort.Actors[0].CombatantHash &&
					actor.MemberNameHash == cohort.Actors[0].MemberNameHash &&
					!slices.ContainsFunc(cohort.Actors, func(member resolvedStrikeBinding) bool { return member.key == actor.key }) {
					return fmt.Errorf("actor cohort omits an indistinguishable source binding: %s", declaration.ID)
				}
			}
			scene.actorCohorts = append(scene.actorCohorts, cohort)
			scenes[index] = scene
		}
		if !found {
			return fmt.Errorf("actor cohort has no source scene: %s", declaration.ID)
		}
	}
	return nil
}

// Caller holds Session.mu. Authentication/source admission is deliberately
// separate from current readiness. Foreign producers cannot consume an owned
// serial; an admitted but unready/disabled occurrence is consumed once.
func (a *activityInstance) authoredStrikeActorCohortAdmission(session *Session, core *selectedAccountCore, scene resolvedStrikeScene, terminalReady, runtimeOwned bool, state map[string]any) authoredStrikeActorCohortScope {
	scope := authoredStrikeActorCohortScope{session: session, core: core, instance: a.id, owner: a.owner,
		scene: scene.Index, selection: a.selection, join: session.resourceJoinGeneration}
	if core == nil {
		return scope
	}
	scope.account, scope.character, scope.catalog = core.Join.Identity.AccountKey, core.Join.Identity.CharacterKey, core.Catalog
	definition, selected := activityDefinitions[core.Selection]
	player, playerOwned := core.MissionAuthority[core.primaryPlayerSensorKey()].(missionPlayerState)
	scope.admitted = runtimeOwned && session.resourceJoin != nil &&
		session.resourceJoin.Identity.AccountKey == scope.account && session.resourceJoin.Identity.CharacterKey == scope.character &&
		core.PlayerCharacterKey == scope.character && session.activity == a && a.sockets[0] == session && session.restorationSocket == 1 &&
		session.selectedCoreOwned && core.Role == SelectedAccountPrimaryStream && core.Published && !core.PeerWithdrawn &&
		core.Selection == a.selection && selected && definition.Kind == a.kind && definition.Catalog == core.Catalog &&
		scope.account != 0 && scope.character != 0 && playerOwned && player.CharacterKey == scope.character
	epoch, epochOK := authoredStrikeCohortUint(state["sceneEpoch"], true)
	observation, observationOK := authoredStrikeCohortUint(state["observationEpoch"], false)
	scope.epoch, scope.observation = epoch, observation
	lifetime, playing := core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState)
	scope.eligible = scope.admitted && terminalReady && !a.retired && playing &&
		lifetime.Phase == ActivityLifetimePlaying && epochOK && observationOK && state["scene"] == scene.ID &&
		state["interrupted"] != true && state["completed"] != true && runtimeOwned
	return scope
}

func authoredStrikeCohortUint(value any, positive bool) (uint32, bool) {
	number, ok := value.(float64)
	if !ok || number < 0 || number > 0xffffffff || number != float64(uint32(number)) || positive && number == 0 {
		return 0, false
	}
	return uint32(number), true
}

func (scope authoredStrikeActorCohortScope) forCohort(cohort resolvedStrikeActorCohort, authority map[StorySensorKey]missionSensorState) authoredStrikeActorCohortScope {
	if scope.catalog != cohort.Catalog {
		scope.admitted, scope.eligible = false, false
	}
	for _, binding := range cohort.Actors {
		actor, ok := authority[binding.key].(ActorSensorState)
		if !ok || !actor.Enabled || actor.Generation == nil || *actor.Generation == 0 || *actor.Generation > 0x7fffffff {
			scope.eligible = false
			continue
		}
		if scope.generation == 0 {
			scope.generation = *actor.Generation
		} else if scope.generation != *actor.Generation {
			scope.eligible = false
		}
	}
	return scope
}

func (a *activityInstance) actorCohortState(cohort resolvedStrikeActorCohort, scope authoredStrikeActorCohortScope) *authoredStrikeActorCohortState {
	if a.actorCohorts == nil {
		a.actorCohorts = map[string]*authoredStrikeActorCohortState{}
	}
	collected := a.actorCohorts[cohort.ID]
	if collected == nil {
		collected = &authoredStrikeActorCohortState{}
		a.actorCohorts[cohort.ID] = collected
	}
	if collected.scope != scope || !scope.eligible {
		*collected = authoredStrikeActorCohortState{scope: scope}
	}
	return collected
}

func (a *activityInstance) invalidateActorCohortProofs() {
	for _, collected := range a.actorCohorts {
		*collected = authoredStrikeActorCohortState{}
	}
}

func (a *activityInstance) reconcileActorCohortScopes(scene resolvedStrikeScene, scope authoredStrikeActorCohortScope, authority map[StorySensorKey]missionSensorState) {
	if len(scene.actorCohorts) == 0 {
		a.invalidateActorCohortProofs()
		return
	}
	for _, cohort := range scene.actorCohorts {
		a.actorCohortState(cohort, scope.forCohort(cohort, authority))
	}
}

func authoredStrikeCohortActor(state map[string]any, binding resolvedStrikeBinding, generation uint32) (map[string]any, uint32, bool) {
	actors, _ := state["actors"].(map[string]any)
	actor, _ := actors[binding.ID].(map[string]any)
	sequence, valid := authoredStrikeCohortUint(actor["sequence"], true)
	return actor, sequence, valid && actor["generation"] == float64(generation) &&
		actor["authorityGeneration"] == float64(generation)
}

func authoredStrikeCohortBaselines(scene resolvedStrikeScene, cohort resolvedStrikeActorCohort, scope authoredStrikeActorCohortScope, state map[string]any) (map[string]uint32, bool) {
	baselines := make(map[string]uint32, len(cohort.Actors))
	for _, binding := range cohort.Actors {
		// Reuse the ordinary current-lifetime terminal boundary. Native full
		// or sparse BODY before a legitimate one-shot need not contain an
		// intermediate damage witness. Every source actor must already have
		// a same-generation nonretired getter; later explicit retired zeros
		// corroborate the finite group without assigning terminals to actors.
		sequence, valid := authoredStrikeActorTerminalSequence(scene, binding, scope.generation, state)
		if !valid {
			return nil, false
		}
		baselines[binding.ID] = sequence
	}
	return baselines, true
}

// An unhandled receipt records source occurrence admission, not progression.
// Native C12 has no allocation ID. An unseen delayed same-tuple report remains
// indistinguishable; no per-actor allocation or ordering claim is invented.
func (a *activityInstance) authoredStrikeActorCohortTerminal(ctx context.Context, session *Session, scene resolvedStrikeScene, scope authoredStrikeActorCohortScope, authority map[StorySensorKey]missionSensorState, in StoryIncident, report CombatIncident) (bool, error) {
	if !authoredStrikeOrdinaryActorKillReport(in, report) {
		return false, nil
	}
	for _, cohort := range scene.actorCohorts {
		first := cohort.Actors[0]
		if report.Victim.Identity.CombatantNameHash == nil || report.Victim.Unknown10 == nil ||
			*report.Victim.Identity.CombatantNameHash != first.CombatantHash || *report.Victim.Unknown10 != first.MemberNameHash {
			continue
		}
		current := scope.forCohort(cohort, authority)
		collected := a.actorCohortState(cohort, current)
		if !current.admitted || !report.Attacker.ownedBy(report.Context.Header.Subject) || report.Context.Header.Subject.Key != current.character {
			return true, nil
		}
		serial := report.Context.Header.Serial
		id := fmt.Sprintf("strike/cohort-terminal/%016x/%016x/%08x/%08x/%08x", current.account, current.character, first.CombatantHash, first.MemberNameHash, serial)
		seen, err := a.game.EventSeen(ctx, id)
		if err != nil || seen {
			return true, err
		}
		state := a.game.Snapshot().State
		baselines := collected.baselines
		eligible := current.eligible && !collected.emitted && len(collected.serials) < len(cohort.Actors)
		if eligible && len(collected.serials) == 0 {
			baselines, eligible = authoredStrikeCohortBaselines(scene, cohort, current, state)
		}
		if eligible && len(collected.serials) > 0 {
			for _, binding := range cohort.Actors {
				if _, sequence, valid := authoredStrikeCohortActor(state, binding, current.generation); !valid || sequence < baselines[binding.ID] {
					eligible = false
					*collected = authoredStrikeActorCohortState{scope: current}
					break
				}
			}
		}
		if err := a.game.Dispatch(ctx, game.Event{ID: id, Type: "strike.actor.cohort.terminal-receipt", Data: map[string]any{
			"id": cohort.ID, "serial": serial, "eligible": eligible, "scene": scene.ID,
			"epoch": current.epoch, "observationEpoch": current.observation,
		}}); err != nil {
			return true, err
		}
		if eligible {
			collected.baselines = baselines
			if collected.retired == nil {
				collected.retired = map[string]uint32{}
			}
			collected.serials = append(collected.serials, serial)
		}
		return true, a.emitAuthoredStrikeActorCohort(ctx, cohort, collected, a.game.Snapshot().State)
	}
	return false, nil
}

// Called after each accepted actor getter has reached the ordinary policy.
// A zero is admitted only from a newer native record after the first terminal;
// it is not inferred from unloading, disabled authority, or missing fields.
func (a *activityInstance) authoredStrikeActorCohortSense(ctx context.Context, scene resolvedStrikeScene, scope authoredStrikeActorCohortScope, authority map[StorySensorKey]missionSensorState, binding resolvedStrikeBinding, record StorySenseRecord, data map[string]any) error {
	for _, cohort := range scene.actorCohorts {
		if !slices.ContainsFunc(cohort.Actors, func(actor resolvedStrikeBinding) bool { return actor.key == binding.key }) {
			continue
		}
		current := scope.forCohort(cohort, authority)
		collected := a.actorCohortState(cohort, current)
		if !current.eligible || len(collected.serials) == 0 || collected.emitted {
			continue
		}
		state := a.game.Snapshot().State
		for _, actor := range cohort.Actors {
			if _, _, valid := authoredStrikeCohortActor(state, actor, current.generation); !valid {
				*collected = authoredStrikeActorCohortState{scope: current}
				return nil
			}
		}
		body, explicitBody := data["bodyVitality"].(uint64)
		if explicitBody && body == 0 && data["retired"] == true && record.Sequence > collected.baselines[binding.ID] {
			collected.retired[binding.ID] = record.Sequence
		}
		if err := a.emitAuthoredStrikeActorCohort(ctx, cohort, collected, state); err != nil {
			return err
		}
	}
	return nil
}

func (a *activityInstance) emitAuthoredStrikeActorCohort(ctx context.Context, cohort resolvedStrikeActorCohort, collected *authoredStrikeActorCohortState, state map[string]any) error {
	if !collected.scope.eligible || collected.emitted || len(collected.serials) != len(cohort.Actors) {
		return nil
	}
	proof := make(map[string]any, len(cohort.Actors))
	for _, binding := range cohort.Actors {
		actor, sequence, valid := authoredStrikeCohortActor(state, binding, collected.scope.generation)
		zero := collected.retired[binding.ID]
		if !valid || zero <= collected.baselines[binding.ID] || sequence < zero ||
			actor["retired"] != true || actor["bodyVitality"] != float64(0) {
			return nil
		}
		proof[binding.ID] = map[string]any{"generation": collected.scope.generation,
			"liveSequence": collected.baselines[binding.ID], "retiredZeroSequence": zero}
	}
	scope := collected.scope
	id := fmt.Sprintf("strike/cohort-dead/%s/%d/%d/%d/%d", cohort.ID, scope.epoch, scope.observation, scope.join, scope.generation)
	if err := a.game.Dispatch(ctx, game.Event{ID: id, Type: "strike.actor.cohort.dead", Data: map[string]any{
		"id": cohort.ID, "trusted": true, "scene": state["scene"], "epoch": scope.epoch,
		"observationEpoch": scope.observation, "authorityGeneration": scope.generation,
		"terminalSerials": slices.Clone(collected.serials), "actors": proof,
		"character": strconv.FormatUint(scope.character, 16),
	}}); err != nil {
		return err
	}
	collected.emitted = true
	return nil
}
