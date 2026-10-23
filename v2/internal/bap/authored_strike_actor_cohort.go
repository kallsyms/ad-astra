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
	ID, Scene     string
	Actors        []string
	TerminalClass authoredStrikeActorCohortTerminalClass
	// Opt-in for successive finite groups sharing a wire tuple. Every other
	// same-tuple source binding must have an explicit published disabled actor
	// state with a positive generation before this group can collect terminals.
	RequireDisabledPeers bool
	// Preserve a classified pending wipe's proof and request an explicit
	// whole-cohort refight if owned feedback proves a member became unavailable.
	RecoverCancelledCheckpoint bool
}

type resolvedStrikeActorCohort struct {
	ID, Catalog                string
	Actors                     []resolvedStrikeBinding
	TerminalClass              authoredStrikeActorCohortTerminalClass
	DisabledPeers              []resolvedStrikeBinding
	RecoverCancelledCheckpoint bool
}

type authoredStrikeActorCohortTerminalClass uint8

const (
	authoredStrikeActorCohortOrdinaryKill authoredStrikeActorCohortTerminalClass = iota
	authoredStrikeActorCohortGateObject
)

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
	ready                    bool // Transient transport readiness, not a new actor lifetime.
	pendingCheckpoint        bool
}

func resolveAuthoredStrikeActorCohorts(spec authoredStrikeSpec, scenes map[int32]resolvedStrikeScene) error {
	ids, used := map[string]bool{}, map[StorySensorKey]bool{}
	for _, declaration := range spec.ActorCohorts {
		if declaration.ID == "" || ids[declaration.ID] || len(declaration.Actors) < 2 || len(declaration.Actors) > 8 {
			return fmt.Errorf("invalid finite actor cohort %q", declaration.ID)
		}
		ids[declaration.ID] = true
		if declaration.TerminalClass != authoredStrikeActorCohortOrdinaryKill &&
			(declaration.TerminalClass != authoredStrikeActorCohortGateObject ||
				!authoredStrikeGateObjectDeclarationSupported(spec.Catalog, declaration)) {
			return fmt.Errorf("actor cohort has an unsupported terminal class: %s", declaration.ID)
		}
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
			cohort := resolvedStrikeActorCohort{ID: declaration.ID, Catalog: spec.Catalog, TerminalClass: declaration.TerminalClass,
				RecoverCancelledCheckpoint: declaration.RecoverCancelledCheckpoint}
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
				if declaration.TerminalClass == authoredStrikeActorCohortGateObject &&
					!authoredStrikeGateObjectSourceMatches(spec.Catalog, scene.Index, actor) {
					return fmt.Errorf("gate-object cohort does not match its source tuple: %s", declaration.ID)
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
					if !declaration.RequireDisabledPeers {
						return fmt.Errorf("actor cohort omits an indistinguishable source binding: %s", declaration.ID)
					}
					cohort.DisabledPeers = append(cohort.DisabledPeers, actor)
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

// These two installed finite gate groups share one native object class.
// The class remains opt-in to the exact ordered source declarations; it does
// not change ordinary combat classification or assign a terminal to an actor.
func authoredStrikeGateObjectDeclarationSupported(catalog string, declaration authoredStrikeActorCohort) bool {
	if declaration.ID != "transfer-gates" {
		return false
	}
	switch catalog {
	case "eye-of-a-gate-lord":
		return declaration.Scene == "campus" &&
			slices.Equal(declaration.Actors, []string{"gate-pocket", "gate-01", "gate-02", "gate-03", "gate-05", "gate-06"})
	case "rising-tide":
		return declaration.Scene == "subway" &&
			slices.Equal(declaration.Actors, []string{"gate-1", "gate-2", "gate-3", "gate-4", "gate-5"})
	default:
		return false
	}
}

func authoredStrikeGateObjectSourceMatches(catalog string, sceneIndex int32, actor resolvedStrikeBinding) bool {
	if actor.CombatantHash != 0x3dd6a2d6 || actor.MemberNameHash != 0x42df2f68 {
		return false
	}
	switch catalog {
	case "eye-of-a-gate-lord":
		return sceneIndex == 168 && actor.Registry == gateLordCampus
	case "rising-tide":
		const risingTideSubwayRegistry uint32 = 0xc38f3243
		return sceneIndex == 176 && actor.Registry == risingTideSubwayRegistry
	default:
		return false
	}
}

// Caller holds Session.mu. Authentication/source admission is deliberately
// separate from current readiness. Foreign producers cannot consume an owned
// serial; an admitted but unready/disabled occurrence is consumed once.
func (a *activityInstance) authoredStrikeActorCohortAdmission(session *Session, core *selectedAccountCore, scene resolvedStrikeScene, terminalReady, runtimeOwned bool, state map[string]any) authoredStrikeActorCohortScope {
	scope := authoredStrikeActorCohortScope{session: session, core: core, instance: a.id, owner: a.owner,
		scene: scene.Index, selection: a.selection, join: session.resourceJoinGeneration, ready: terminalReady}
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
	scope.pendingCheckpoint = authoredStrikePendingCohortCheckpoint(state, scene)
	scope.ready = terminalReady && !scope.pendingCheckpoint
	scope.eligible = scope.admitted && !a.retired && playing &&
		lifetime.Phase == ActivityLifetimePlaying && epochOK && observationOK && state["scene"] == scene.ID &&
		(state["interrupted"] != true || scope.pendingCheckpoint) && state["completed"] != true && runtimeOwned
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
	if scope.pendingCheckpoint && !cohort.RecoverCancelledCheckpoint {
		scope.eligible = false
	}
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
	for _, binding := range cohort.DisabledPeers {
		actor, ok := authority[binding.key].(ActorSensorState)
		if !ok || actor.Enabled || actor.Generation == nil || *actor.Generation == 0 || *actor.Generation > 0x7fffffff {
			scope.eligible = false
		}
	}
	return scope
}

// Select exactly one eligible finite group for an otherwise indistinguishable
// terminal. A rejected source occurrence still uses the ordinary durable
// receipt, preventing a duplicate from acquiring eligibility after activation.
func authoredStrikeTerminalCohort(scene resolvedStrikeScene, scope authoredStrikeActorCohortScope, authority map[StorySensorKey]missionSensorState, in StoryIncident, report CombatIncident) (resolvedStrikeActorCohort, authoredStrikeActorCohortScope, bool) {
	var first, selected resolvedStrikeActorCohort
	var selectedScope authoredStrikeActorCohortScope
	matches, eligible := 0, 0
	for _, cohort := range scene.actorCohorts {
		if !authoredStrikeActorCohortTerminalReport(cohort, scene, in, report) ||
			report.Victim.Identity.CombatantNameHash == nil || report.Victim.Unknown10 == nil ||
			*report.Victim.Identity.CombatantNameHash != cohort.Actors[0].CombatantHash ||
			*report.Victim.Unknown10 != cohort.Actors[0].MemberNameHash {
			continue
		}
		if matches == 0 {
			first = cohort
		}
		matches++
		current := scope.forCohort(cohort, authority)
		if current.eligible {
			selected, selectedScope = cohort, current
			eligible++
		}
	}
	if matches == 0 {
		return resolvedStrikeActorCohort{}, scope, false
	}
	if eligible == 1 {
		return selected, selectedScope, true
	}
	current := scope.forCohort(first, authority)
	current.eligible = false
	return first, current, true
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
	previous := collected.scope
	previous.ready = scope.ready
	previous.pendingCheckpoint = scope.pendingCheckpoint
	if previous != scope || !scope.eligible {
		*collected = authoredStrikeActorCohortState{scope: scope}
	}
	// A publication pause cannot undo already admitted kills. Ownership,
	// scene/observation epochs, actor generations and peer eligibility still
	// invalidate the proof. New unready terminals remain ineligible receipts.
	collected.scope.ready = scope.ready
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
	cohort, current, matched := authoredStrikeTerminalCohort(scene, scope, authority, in, report)
	if !matched {
		return false, nil
	}
	first := cohort.Actors[0]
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
	eligible := current.eligible && current.ready && !collected.emitted && len(collected.serials) < len(cohort.Actors)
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
	if current.pendingCheckpoint && current.eligible && cohort.RecoverCancelledCheckpoint && !collected.emitted {
		if err := a.recordActorCohortCheckpointRecovery(ctx, cohort, current); err != nil {
			return true, err
		}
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

// The two independently captured transfer-gate reports contain exactly606/601
// and the native kind12/13 victim flag. The lethal body-pool publisher is shared
// with combat reports, but this class is not an ordinary kill or player stat.
// Its opt-in is closed above to the declared source-owned finite gate groups. Serial admission,
// preterminal same-generation getters and every newer retired zero remain
// separate requirements. Numeric601 has no generic destruction meaning here.
func authoredStrikeActorCohortTerminalReport(cohort resolvedStrikeActorCohort, scene resolvedStrikeScene, in StoryIncident, report CombatIncident) bool {
	switch cohort.TerminalClass {
	case authoredStrikeActorCohortOrdinaryKill:
		return authoredStrikeOrdinaryActorKillReport(in, report)
	case authoredStrikeActorCohortGateObject:
		victim := report.Victim
		return len(in.Arguments) == 0 && len(in.Events) == 2 && incidentHasEvent(in, 606) && incidentHasEvent(in, 601) &&
			report.Context.Header.Serial != 0 && report.Attacker.ownedBy(report.Context.Header.Subject) &&
			victim.Identity.Unknown00 && victim.Identity.Unknown01 && !victim.Identity.Unknown02 &&
			victim.CharacterKey != nil && *victim.CharacterKey == 0 &&
			report.Context.Unknown18 != nil && *report.Context.Unknown18 == 6 && report.Context.Unknown3C == scene.Index>>3 &&
			len(report.CompatibleTails) == 1 && report.CompatibleTails[0].Schema == 0x80803021
	default:
		return false
	}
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
		if current.pendingCheckpoint && current.eligible && cohort.RecoverCancelledCheckpoint && !collected.emitted {
			body, explicit := data["bodyVitality"].(uint64)
			knownRetired := collected.retired[binding.ID] > collected.baselines[binding.ID] && collected.baselines[binding.ID] > 0
			if explicit && body == 0 && data["retired"] == true && record.Sequence > 0 && !knownRetired {
				if err := a.recordActorCohortCheckpointRecovery(ctx, cohort, current); err != nil {
					return err
				}
			}
			continue
		}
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
	if !collected.scope.eligible || !collected.scope.ready || collected.emitted || len(collected.serials) != len(cohort.Actors) {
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
