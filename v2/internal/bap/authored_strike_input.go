package bap

import (
	"context"
	"crypto/sha256"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The activity mutex serializes input. The session mutex protects the selected
// scene and authoritative controller state; never hold it while dispatching JS.
func (a *activityInstance) authoredStrikeInput(ctx context.Context, session *Session, request SelectedAccountRequest, scenes map[int32]resolvedStrikeScene) error {
	if err := a.reconcileAuthoredStrikeScene(ctx, session, scenes); err != nil {
		return err
	}
	if a.game == nil || session == nil || session.closed.Load() {
		return nil
	}
	role := session.restorationSocket
	if role < 1 || role > 2 || a.sockets[role-1] != session {
		return nil
	}
	var primaryCharacter uint64
	var primaryScene resolvedStrikeScene
	if role == 2 {
		var accepted bool
		primaryScene, primaryCharacter, accepted = a.authoredStrikeWorldObservationScene(session, scenes)
		if !accepted {
			return nil
		}
	}
	var senseUpdate StorySenseUpdate
	if request.Kind == SAKind06 {
		var err error
		senseUpdate, err = DecodeStorySense(request.Body)
		if err != nil {
			return nil
		}
	}
	snapshot := a.game.Snapshot()
	state := snapshot.State
	session.mu.Lock()
	core, wire := session.selectedCore, session.restorationWire()
	expectedRole := SelectedAccountPrimaryStream
	if role == 2 {
		expectedRole = SelectedAccountCurrentWorldStream
	}
	valid := core != nil && core.Role == expectedRole && core.ClientSceneInitialized &&
		wire.current != nil && wire.current.Ordinal >= 0 && wire.pendingScene == nil && (!wire.handoff || wire.purgeReceived)
	var scene resolvedStrikeScene
	if valid {
		var found bool
		scene, found = scenes[wire.current.Index]
		valid = found && authoredStrikeSceneMatches(core, wire.current, scene)
		if role == 2 {
			valid = valid && scene.Index == primaryScene.Index && core.Join.Identity.CharacterKey == primaryCharacter &&
				state["scene"] == scene.ID
		}
	}
	if !valid {
		session.mu.Unlock()
		if role == 1 {
			a.invalidateActorCohortProofs()
		}
		return nil
	}
	// The ordinary terminal-sequence path additionally requires an admission
	// whose scene and authority publication have settled. Keep the established
	// vehicle/vitality proof separate from this current-lifecycle evidence.
	terminalReady := session.selectedCoreOwned && core.Published && !core.PeerWithdrawn && !core.MissionPublishing &&
		core.PendingMissionSceneLoad == nil && core.Load.GoalPhase == 0 &&
		!core.Publication.loadPending() && wire.active
	if role == 1 {
		player := core.Senses[core.primaryPlayerSensorKey()]
		terminalReady = terminalReady && core.Story != nil && core.Story.Started &&
			player.Sequence > 0 && player.PlayerState != nil &&
			player.PlayerState.Core.ContentOrdinal == scene.Index>>3 &&
			player.PlayerState.Core.Ready() && player.PlayerState.Core.Started()
	}
	character := core.Join.Identity.CharacterKey
	players := authoredStrikePlayerReferences(core)
	captureTeam, captureRoster := a.publishedStrikeCaptureTeam(session, core)
	// Stable objective output can freeze while valid receiver feedback arrives.
	// Retain the input's receipt time against committed authority in that case.
	captureReady := role == 1 && session.selectedCoreOwned && core.Published && !core.PeerWithdrawn &&
		core.PendingMissionSceneLoad == nil && !core.Publication.loadPending() && core.Load.GoalPhase == 0 && wire.active &&
		core.Story != nil && core.Story.Started && captureRoster
	if captureReady {
		player := core.Senses[core.primaryPlayerSensorKey()]
		captureReady = player.Sequence > 0 && player.PlayerState != nil &&
			player.PlayerState.Core.ContentOrdinal == scene.Index>>3 &&
			player.PlayerState.Core.Ready() && player.PlayerState.Core.Started()
	}
	// A new primary trigger needs the current admitted player, independently
	// of the looser constructor evidence used by scene reconciliation. A
	// pending unrelated publication must not discard an otherwise valid entry.
	primaryTriggerReady := role == 1 && session.selectedCoreOwned && core.Selection == a.selection &&
		core.Load.Epoch == wire.sensorEpoch && missionAdmittedPlayerReady(core, wire)
	// Copy the small set of relevant authorities. No callback retains a pointer
	// into mutable selected-account state.
	authority := make(map[StorySensorKey]missionSensorState, len(scene.bindings))
	for key, binding := range scene.bindings {
		if binding.sourceRole() == role && (binding.Catalog == "" || binding.Catalog == core.Catalog) {
			authority[key] = core.MissionAuthority[key]
			if binding.QuestTerminalAfterQuota && (!core.Published || core.PeerWithdrawn) {
				authority[key] = nil
				continue
			}
			if binding.CaptureFilter != nil || binding.Family == 29 || binding.Family == 63 || binding.QuestTerminalAfterQuota || authoredStrikeCohortRecoveryBinding(scene, key) {
				authority[key] = a.publishedStrikeCaptureAuthority(session, core, key)
			}
		}
	}
	squadSenses := core.committedStrikeSquadSenses(senseUpdate, authority)
	actorSenses := core.committedStrikeActorSenses(senseUpdate, authority)
	var availability map[committedActorSenseKey]publishedActorAvailability
	if snapshot.ID == a.id && snapshot.Owner == a.owner {
		availability = a.publishedStrikeActorAvailability(session, scene, actorSenses)
	}
	objectSenses := core.committedStrikeObjectSenses(senseUpdate)
	var travelSequences []uint64
	var travelRejected []bool
	if core.currentAuthoredTravelOccurrence() != 0 {
		travelSequences = make([]uint64, len(senseUpdate.Records))
		travelRejected = make([]bool, len(senseUpdate.Records))
		for i, record := range senseUpdate.Records {
			sequence, current := core.authoredTravelSenseSequence(record)
			travelSequences[i], travelRejected[i] = sequence, !current
		}
	}
	join := session.resourceJoinGeneration
	var cohortScope authoredStrikeActorCohortScope
	if role == 1 && len(scene.actorCohorts) != 0 {
		cohortScope = a.authoredStrikeActorCohortAdmission(session, core, scene, terminalReady, snapshot.ID == a.id && snapshot.Owner == a.owner, state)
	}
	session.mu.Unlock()
	if role == 1 {
		a.reconcileActorCohortScopes(scene, cohortScope, authority)
	}

	event := func(kind, identity string, data map[string]any) error {
		if data == nil {
			data = map[string]any{}
		}
		data["scene"], data["epoch"] = scene.ID, state["sceneEpoch"]
		data["observationEpoch"] = state["observationEpoch"]
		if _, received := data["atUnixMilli"]; !received {
			data["atUnixMilli"] = time.Now().UnixMilli()
		}
		id := authoredStrikeObservationEventID(state["sceneEpoch"], state["observationEpoch"], join, scene.Index, kind, identity)
		if data["ordinaryTerminal"] == true {
			// This producer occurrence must not acquire a fresh eligibility
			// decision after observation restart, scene reentry or publication
			// retry. The captured serial is not an allocation identifier.
			id = fmt.Sprintf("strike/ordinary-terminal/%016x/%08x/%d/%d/%s/%08x", character,
				data["registry"], data["family"], data["index"], kind, data["terminalSerial"])
		} else if role == 2 {
			id += "/world"
		}
		return a.game.Dispatch(ctx, game.Event{ID: id, Type: "strike." + kind, Data: data})
	}
	if request.Kind == SAKind06 {
		var boundDeaths []map[string]any
		for recordIndex, record := range senseUpdate.Records {
			if travelRejected != nil && travelRejected[recordIndex] {
				continue
			}
			binding, bound := scene.bindings[record.Sensor]
			_, owned := authority[record.Sensor]
			if !bound || !owned {
				continue
			}
			// A Ghost-link acknowledgement belongs to the admitted primary
			// player and the authority actually written to that stream. An
			// unrelated frozen publication does not revoke that committed scan.
			if binding.Family == 63 && !primaryTriggerReady {
				continue
			}
			if record.Sensor.Variant == 1 {
				var fresh bool
				record, fresh = squadSenses[committedSquadSenseKey{record.Sensor, record.Sequence, recordIndex}]
				if !fresh {
					continue
				}
			}
			if record.Sensor.Variant == 2 {
				var fresh bool
				record, fresh = actorSenses[committedActorSenseKey{record.Sensor, record.Sequence, recordIndex}]
				if !fresh {
					continue
				}
			}
			if binding.ObjectSourceIdentity {
				if _, committed := objectSenses[committedObjectSenseKey{record.Sensor, record.Sequence, recordIndex}]; !committed {
					continue
				}
			}
			kind, data, accepted := authoredStrikeSenseData(record, authority[record.Sensor])
			if !accepted {
				continue
			}
			sequence := uint64(record.Sequence)
			if travelSequences != nil && travelSequences[recordIndex] != 0 {
				sequence = travelSequences[recordIndex]
				data["sequence"], data["nativeSequence"] = sequence, record.Sequence
			}
			if binding.CaptureFilter != nil {
				receivedAt, fresh := objectSenses[committedObjectSenseKey{record.Sensor, record.Sequence, recordIndex}]
				if !fresh {
					continue
				}
				data["atUnixMilli"] = receivedAt.UnixMilli()
				data["resourceJoin"] = fmt.Sprintf("%016x", join)
				if captureReady {
					if capture, qualified := authoredStrikeCaptureData(record, authority[record.Sensor], binding, captureTeam); qualified {
						data["capture"] = capture
					}
				}
			}
			if passive, qualified := availability[committedActorSenseKey{record.Sensor, record.Sequence, recordIndex}]; qualified {
				if err := event("actor.availability", fmt.Sprintf("%s/%d/%d", binding.ID, passive.Generation, passive.Sequence), passive.eventData(binding.ID)); err != nil {
					return err
				}
			}
			if parent, present := authoredStrikeAttachmentParent(record, authority[record.Sensor]); present {
				data["parentIsSelectedCharacter"] = parent.HasParent && parent.ParentCharacterKey == character
				if player, admitted := players[parent.ParentCharacterKey]; parent.HasParent && admitted {
					data["parentPlayerSensor"] = map[string]any{"registry": player.Registry, "family": player.Family, "index": player.Index}
				}
			}
			data["name"] = binding.ID
			if binding.ObjectSourceIdentity && role == 1 && kind == "object" {
				// A fireteam shares the outbox but not receiver readiness or
				// allocation authority. Join generations alone are per-main
				// counters, so retain the authenticated producer character too.
				data["producerCharacter"] = fmt.Sprintf("%016x", character)
				data["resourceJoin"] = fmt.Sprintf("%016x", join)
			}
			identity := fmt.Sprintf("%s/%v/%d", binding.ID, data["authorityGeneration"], sequence)
			if binding.ObjectSourceIdentity {
				identity = authoredStrikeObjectSourceEventIdentity(binding.ID, data["authorityGeneration"], record.Sequence, character)
				if sequence != uint64(record.Sequence) {
					identity += fmt.Sprintf("/readmission/%d", sequence)
				}
			}
			if err := event(kind, identity, data); err != nil {
				return err
			}
			if role == 1 && kind == "actor" {
				if err := a.authoredStrikeActorCohortSense(ctx, scene, cohortScope, authority, binding, record, data); err != nil {
					return err
				}
			}
			if role == 1 && kind == "object" && data["boundDead"] == true {
				boundDeaths = append(boundDeaths, map[string]any{
					"name": binding.ID, "authorityGeneration": data["authorityGeneration"], "sequence": sequence,
				})
			}
		}
		if len(boundDeaths) != 0 {
			// Deposit acknowledgments later in the same native packet must win
			// over pickup death. Recovery is selected only after every accepted
			// record, before its effects are published. The event identity also
			// includes scene, observation and resource-join epochs above.
			digest := sha256.Sum256(request.Body)
			if err := event("carry.batch-complete", fmt.Sprintf("%x", digest), map[string]any{
				"boundDeaths": boundDeaths, "resourceJoin": fmt.Sprintf("%016x", join),
			}); err != nil {
				return err
			}
		}
		return a.drain(ctx)
	}
	if request.Kind != SAIncident {
		return nil
	}
	incident, err := DecodeStoryIncident(request.Body)
	if err != nil {
		return nil
	}
	if pickup, err := DecodeLootPickupIncident(incident); err == nil {
		if role == 1 {
			return a.authoredStrikePrimaryPickupInput(ctx, session, scene, pickup, state)
		}
		return a.authoredStrikeWorldPickupInput(ctx, session, scene, pickup, state)
	}
	if collectible, err := DecodeCollectibleIncident(incident); err == nil {
		if role != 1 || !terminalReady {
			return nil
		}
		binding, generation, matched := authoredStrikeCollectedObject(scene, authority, collectible, character)
		if !matched {
			return nil
		}
		if err := event("collectible", fmt.Sprintf("%s/%d/%08x", binding.ID, generation, collectible.Header.Serial), map[string]any{
			"name": binding.ID, "serial": collectible.Header.Serial, "token": collectible.Target, "authorityGeneration": generation,
		}); err != nil {
			return err
		}
		return a.drain(ctx)
	}
	if trigger, err := DecodeTriggerIncident(incident); err == nil && trigger.ownedBy(character) {
		key := StorySensorKey{trigger.Sensor.Registry, int(trigger.Sensor.Family), int(trigger.Sensor.Index)}
		binding, bound := scene.bindings[key]
		if bound && binding.ReportRole == 2 && role == 2 {
			return a.authoredStrikeWorldTriggerInput(ctx, session, scene, binding, trigger, state)
		}
		if role == 1 && !primaryTriggerReady {
			return nil
		}
		controller, enabled := authority[key].(TriggerInitialState)
		if bound && enabled && controller.Enabled && (binding.ReportRole == 0 || binding.ReportRole == role) {
			return a.dispatchAuthoredStrikeTriggerOccurrence(ctx, session, scene, binding, trigger, character, state)
		}
	} else if interaction, err := DecodeInteractionIncident(incident); err == nil && interaction.ownedBy(character) {
		for key, binding := range scene.bindings {
			controller, enabled := authority[key].(ObjectInitialState)
			if binding.InteractionToken == 0 || binding.InteractionToken != interaction.Target || !enabled || !controller.Enabled {
				continue
			}
			if err := event("interaction", fmt.Sprintf("%s/%d/%d", binding.ID, controller.Generation, interaction.Header.Serial), map[string]any{
				"name": binding.ID, "serial": interaction.Header.Serial, "token": interaction.Target, "authorityGeneration": controller.Generation,
			}); err != nil {
				return err
			}
		}
	} else {
		report, err := DecodeCombatIncident(incident)
		if err != nil || report.Context.Header.Subject.Key != character || report.Victim.Identity.CombatantNameHash == nil {
			return nil
		}
		combatant := *report.Victim.Identity.CombatantNameHash
		if authoredStrikeObjectDestructionReport(incident, report) {
			binding, generation, found := authoredStrikeReportedObject(scene, authority, report.Victim)
			if found {
				if err := event("object.destroyed", fmt.Sprintf("%s/%d/%08x", binding.ID, generation, report.Context.Header.Serial), map[string]any{
					"name": binding.ID, "authorityGeneration": generation, "objectToken": binding.ObjectToken,
					"terminalSerial": report.Context.Header.Serial, "destroyed": true,
				}); err != nil {
					return err
				}
			}
			return a.drain(ctx)
		}
		if kind, serial, _ := classifyMissionCombat(incident); kind == "kill" {
			if binding, generation, found := authoredStrikeQuestCombatant(scene, authority, state, combatant); found {
				if err := event("quest.kill", fmt.Sprintf("%s/%d/%s", binding.ID, generation, serial), map[string]any{
					"name": binding.ID, "authorityGeneration": generation, "combatantHash": combatant, "serial": serial,
					"requiresDeathWitness": binding.RequireDeathWitness,
					"shotgun":              missionShotgunWeaponKill(incident),
				}); err != nil {
					return err
				}
			}
		}
		if role == 1 {
			handled, err := a.authoredStrikeActorCohortTerminal(ctx, session, scene, cohortScope, authority, incident, report)
			if err != nil {
				return err
			}
			if handled {
				return a.drain(ctx)
			}
		}
		binding, generation, found := authoredStrikeReportedActor(scene, authority, report.Victim)
		ordinaryDestruction := authoredStrikeOrdinaryActorDestructionReport(incident, report)
		ordinaryKill := authoredStrikeOrdinaryActorKillReport(incident, report)
		if !found && (ordinaryDestruction || ordinaryKill) {
			// Consume a source-qualified occurrence even when its authority is
			// disabled or absent. A duplicate cannot later borrow an enabled
			// allocation. Unrelated or ambiguous identities remain unbound.
			key, candidate, unique := authoredStrikeActorReportBinding(scene, authority, report.Victim)
			if unique {
				kind := "actor.killed"
				if ordinaryDestruction {
					kind = "actor.destroyed"
				}
				if err := event(kind, "", map[string]any{
					"name": candidate.ID, "authorityGeneration": uint32(0), "killed": false, "destroyed": false,
					"ordinaryTerminal": true, "terminalSerial": report.Context.Header.Serial,
					"registry": key.Key, "family": key.Variant, "index": key.Index,
				}); err != nil {
					return err
				}
			}
			return a.drain(ctx)
		}
		if found && authoredStrikeFixedActorDestructionReport(incident, report) {
			serial := fmt.Sprintf("%08x", report.Context.Header.Serial)
			sequence := uint32(0)
			destroyed := authoredStrikeFixedActorDestructionWitness(scene, binding, generation, state)
			if ordinaryDestruction {
				destroyed = false
				if terminalReady {
					sequence, destroyed = authoredStrikeActorTerminalSequence(scene, binding, generation, state)
				}
			}
			// Preserve first-publication eligibility even when no live witness
			// was admitted yet. Event deduplication prevents a later getter and
			// duplicate report from upgrading that original rejection.
			if err := event("actor.destroyed", fmt.Sprintf("%s/%d/%s", binding.ID, generation, serial), map[string]any{
				"name": binding.ID, "authorityGeneration": generation,
				"destroyed": destroyed, "currentLifetimeSequence": sequence, "terminalSerial": report.Context.Header.Serial,
				"ordinaryTerminal": ordinaryDestruction, "registry": binding.key.Key, "family": binding.key.Variant, "index": binding.key.Index,
			}); err != nil {
				return err
			}
		} else if found && authoredStrikeFixedActorTerminal(incident, report) {
			serial := fmt.Sprintf("%08x", report.Context.Header.Serial)
			sequence := uint32(0)
			if terminalReady && ordinaryKill {
				sequence, _ = authoredStrikeActorTerminalSequence(scene, binding, generation, state)
			}
			if err := event("actor.killed", fmt.Sprintf("%s/%d/%s", binding.ID, generation, serial), map[string]any{
				"name": binding.ID, "killed": true, "authorityGeneration": generation, "requiresDeathWitness": binding.RequireDeathWitness,
				"allowsRetiredDeathWitness": authoredStrikeFixedActorRetiredDeathWitness(incident, report, scene, binding, generation, state),
				"currentLifetimeSequence":   sequence, "terminalSerial": report.Context.Header.Serial,
				"ordinaryTerminal": ordinaryKill, "registry": binding.key.Key, "family": binding.key.Variant, "index": binding.key.Index,
			}); err != nil {
				return err
			}
		}
	}
	return a.drain(ctx)
}

// Receiver observations and commands emitted by them share this stable source
// identity. Recovery projectors must bind to that original producer occurrence,
// rather than adopting whichever request happens to be in the latest snapshot.
func authoredStrikeObservationEventID(epoch, observation any, join uint64, index int32, kind, identity string) string {
	return fmt.Sprintf("strike/%v/%v/%d/%d/%s/%s", epoch, observation, join, index, kind, identity)
}

func authoredStrikeObjectSourceEventIdentity(name string, generation any, sequence uint32, character uint64) string {
	return fmt.Sprintf("%s/%v/%d/%016x", name, generation, sequence, character)
}

// A reporting socket is not an authority owner. This opt-in path accepts only
// the named primary trigger from the current admitted world, after both streams
// have committed the same scene. A world stream has no primary-player getter:
// its readiness is its published, initialized, active Current allocation; the
// primary independently supplies the current Ready/Started player observation.
// The activity lock held by the input caller serializes admission and policy.
func (a *activityInstance) authoredStrikeWorldTriggerInput(ctx context.Context, world *Session, scene resolvedStrikeScene, binding resolvedStrikeBinding, trigger TriggerIncident, state map[string]any) error {
	if binding.ReportRole != 2 || binding.sourceRole() != 1 || binding.Family != 29 ||
		binding.key != (StorySensorKey{trigger.Sensor.Registry, int(trigger.Sensor.Family), int(trigger.Sensor.Index)}) ||
		state["scene"] != scene.ID || a.retired {
		return nil
	}
	primary := a.sockets[0]
	if primary == nil || primary == world || primary.activity != a || world.activity != a ||
		a.sockets[1] != world || primary.closed.Load() || world.closed.Load() {
		return nil
	}
	world.mu.Lock()
	worldCore, worldWire := world.selectedCore, world.restorationWire()
	worldReady := world.selectedCoreOwned && worldCore != nil && worldCore.Role == SelectedAccountCurrentWorldStream &&
		worldCore.Published && worldCore.ClientSceneInitialized && !worldCore.PeerWithdrawn &&
		!worldCore.MissionPublishing && worldCore.PendingMissionSceneLoad == nil &&
		worldCore.Load.GoalPhase == 0 && !worldCore.Publication.loadPending() &&
		worldWire.active && worldWire.current != nil && worldWire.current.Ordinal >= 0 &&
		worldWire.current.Index == scene.Index && worldWire.pendingScene == nil &&
		(!worldWire.handoff || worldWire.purgeReceived)
	var worldSelection DirectorSelection
	var worldCatalog string
	var worldAccount, worldCharacter uint64
	if worldReady {
		worldSelection, worldCatalog = worldCore.Selection, worldCore.Catalog
		worldAccount, worldCharacter = worldCore.Join.Identity.AccountKey, worldCore.Join.Identity.CharacterKey
	}
	world.mu.Unlock()
	if !worldReady {
		return nil
	}
	primary.mu.Lock()
	core, wire := primary.selectedCore, primary.restorationWire()
	valid := primary.selectedCoreOwned && core != nil && core.Role == SelectedAccountPrimaryStream &&
		core.Selection == worldSelection && core.Published && core.ClientSceneInitialized && !core.PeerWithdrawn &&
		core.Story != nil && core.Story.Started && !core.MissionPublishing && core.PendingMissionSceneLoad == nil &&
		core.Load.GoalPhase == 0 && !core.Publication.loadPending() &&
		wire.current != nil && wire.current.Ordinal >= 0 && authoredStrikeSceneMatches(core, wire.current, scene) &&
		wire.pendingScene == nil && (!wire.handoff || wire.purgeReceived) &&
		core.Join.Identity.AccountKey == worldAccount && core.Join.Identity.CharacterKey == worldCharacter &&
		trigger.ownedBy(worldCharacter)
	if valid {
		definition, found := activityDefinitions[core.Selection]
		valid = found && definition.Catalog == core.Catalog && definition.WorldCatalog != "" && definition.WorldCatalog == worldCatalog
	}
	if valid {
		player := core.Senses[core.primaryPlayerSensorKey()]
		controller, enabled := core.MissionAuthority[binding.key].(TriggerInitialState)
		lifetime, playing := core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState)
		valid = enabled && controller.Enabled && playing && lifetime.Phase == ActivityLifetimePlaying &&
			player.Sequence > 0 && player.PlayerState != nil &&
			player.PlayerState.Core.ContentOrdinal == scene.Index>>3 &&
			player.PlayerState.Core.Ready() && player.PlayerState.Core.Started()
	}
	primary.mu.Unlock()
	if !valid {
		return nil
	}
	// Native2665 has no generation or scene epoch. Keep its serial identity
	// stable across reconnect/reentry, so an already consumed report cannot
	// acquire a new credit merely by moving into another observation epoch.
	// An unseen delayed report in an otherwise identical admitted allocation
	// cannot be distinguished from this payload; no extra wire field is invented.
	return a.dispatchAuthoredStrikeTriggerOccurrence(ctx, world, scene, binding, trigger, worldCharacter, state)
}

// The captured named-object terminal class is separate from AI kills and F4
// sensed death. C12 supplies an authored token and producer serial, not an
// allocation generation or a sensor sequence. Current settled-stream admission
// and an enabled, explicitly opted-in controller remain mandatory.
func authoredStrikeObjectDestructionReport(in StoryIncident, report CombatIncident) bool {
	attacker, victim := report.Attacker, report.Victim
	return len(in.Events) == 2 && incidentHasEvent(in, 606) && incidentHasEvent(in, 1465) && len(in.Arguments) == 0 &&
		report.Context.Header.Serial > 0 && attacker.ownedBy(report.Context.Header.Subject) &&
		!attacker.Identity.Unknown00 && !attacker.Identity.Unknown01 && !attacker.Identity.Unknown02 &&
		attacker.Identity.Unknown08 == 1 && attacker.Identity.Unknown09 == 0 && attacker.Identity.Unknown0A == 0 && attacker.Unknown0B == -1 &&
		attacker.Identity.CombatantNameHash != nil && *attacker.Identity.CombatantNameHash == EmptyDefinitionHash &&
		attacker.Unknown0C != nil && *attacker.Unknown0C == EmptyDefinitionHash &&
		attacker.Unknown10 != nil && *attacker.Unknown10 == EmptyDefinitionHash &&
		len(report.CompatibleTails) == 1 && report.CompatibleTails[0].Schema == 0x80803021 &&
		!victim.Identity.Unknown00 && !victim.Identity.Unknown01 && !victim.Identity.Unknown02 &&
		victim.Identity.Unknown08 == 0 && victim.Identity.Unknown09 == 0 && victim.Identity.Unknown0A == 6 && victim.Unknown0B == -1 &&
		victim.CharacterKey != nil && *victim.CharacterKey == 0 &&
		victim.Unknown20 != nil && *victim.Unknown20 == 0 && victim.Unknown28 != nil && *victim.Unknown28 == 0 &&
		victim.Identity.CombatantNameHash != nil && *victim.Identity.CombatantNameHash == EmptyDefinitionHash &&
		victim.Unknown0C != nil && *victim.Unknown0C == EmptyDefinitionHash &&
		victim.Unknown10 != nil && *victim.Unknown10 != 0 && *victim.Unknown10 != EmptyDefinitionHash
}

func authoredStrikeReportedObject(scene resolvedStrikeScene, authority map[StorySensorKey]missionSensorState, victim CombatActor) (resolvedStrikeBinding, int32, bool) {
	if victim.Unknown10 == nil {
		return resolvedStrikeBinding{}, 0, false
	}
	var result resolvedStrikeBinding
	var generation int32
	matches := 0
	for key, binding := range scene.bindings {
		if binding.Family != 4 || !binding.ObjectDestructionReport || binding.ObjectToken == 0 || binding.ObjectToken == EmptyDefinitionHash || binding.ObjectToken != *victim.Unknown10 {
			continue
		}
		controller, ok := authority[key].(ObjectInitialState)
		if !ok || !controller.Enabled || controller.Generation <= 0 {
			continue
		}
		result, generation = binding, controller.Generation
		matches++
	}
	return result, generation, matches == 1
}

// These are captured encounter terminal classes, not universal death enums.
// Ordinary NPC606/1167 is checked separately from the vehicle identities below.
// Shield tank606/1385 has nonplayer unit-kind12/13 attacker and victim identities.
// Goliath606/2279 and Walker606/2279/950 have an owned attacker and that victim kind.
// The numeric companion meanings remain unrecovered. Exact fixed AI/member
// binding and current-lifetime corroboration remain separate; these classes
// do not change player kill or quest credit.
func authoredStrikeFixedActorDestructionReport(in StoryIncident, report CombatIncident) bool {
	if authoredStrikeOrdinaryActorDestructionReport(in, report) {
		return true
	}
	const observedVehicleDestructionEvent uint16 = 1385
	nonplayerUnit := func(actor CombatActor) bool {
		return actor.Identity.Unknown00 && actor.Identity.Unknown01 && !actor.Identity.Unknown02 &&
			actor.CharacterKey != nil && *actor.CharacterKey == 0
	}
	if !nonplayerUnit(report.Victim) || len(report.CompatibleTails) != 1 || report.CompatibleTails[0].Schema != 0x80803021 {
		return false
	}
	if len(in.Events) == 2 && incidentHasEvent(in, 606) && incidentHasEvent(in, observedVehicleDestructionEvent) {
		return nonplayerUnit(report.Attacker)
	}
	if !incidentHasEvent(in, 606) || !incidentHasEvent(in, 2279) || !report.Attacker.ownedBy(report.Context.Header.Subject) {
		return false
	}
	const observedWalkerCompanionEvent uint16 = 950
	return len(in.Events) == 2 || len(in.Events) == 3 && incidentHasEvent(in, observedWalkerCompanionEvent)
}

// The Temple capture publishes exactly606/1167 for an ordinary AI victim
// destroyed by another AI. This is an encounter terminal, not a personal kill
// statistic. Numeric1167 is retained as an observed publication class; it is
// not generalized to damage, vehicle destruction, or missing actor identities.
func authoredStrikeOrdinaryActorDestructionReport(in StoryIncident, report CombatIncident) bool {
	return len(in.Events) == 2 && incidentHasEvent(in, 606) && incidentHasEvent(in, 1167) &&
		report.Context.Header.Subject.Kind == 1 && report.Context.Header.Subject.Key != 0 && report.Context.Header.Serial != 0 &&
		authoredStrikeOrdinaryNonplayerActor(report.Attacker) && authoredStrikeOrdinaryNonplayerActor(report.Victim) &&
		len(report.CompatibleTails) == 1 && report.CompatibleTails[0].Schema == 0x80803021
}

func authoredStrikeOrdinaryNonplayerActor(actor CombatActor) bool {
	return actor.Identity.Unknown00 && !actor.Identity.Unknown01 && !actor.Identity.Unknown02 &&
		actor.CharacterKey != nil && *actor.CharacterKey == 0 &&
		actor.Identity.CombatantNameHash != nil && *actor.Identity.CombatantNameHash != 0 && *actor.Identity.CombatantNameHash != EmptyDefinitionHash &&
		actor.Unknown10 != nil && *actor.Unknown10 != 0 && *actor.Unknown10 != EmptyDefinitionHash
}

func authoredStrikeOrdinaryActorKillReport(in StoryIncident, report CombatIncident) bool {
	kind, _, _ := classifyMissionCombat(in)
	return kind == "kill" && report.Context.Header.Serial != 0 && report.Attacker.ownedBy(report.Context.Header.Subject) &&
		authoredStrikeOrdinaryNonplayerActor(report.Victim) &&
		len(report.CompatibleTails) == 1 && report.CompatibleTails[0].Schema == 0x80803021
}

// A terminal report has no allocation handle. Bind its exact actor/member to
// the enabled published authority and an already admitted nonretired getter
// from this generation and observation epoch. Intermediate vitality is not
// necessary for a legitimate one-shot, and is never synthesized here. A first
// zero without a bound observation remains ineligible. The script requires a
// newer matching-generation retiredzero after this immutable sequence boundary.
func authoredStrikeActorTerminalSequence(scene resolvedStrikeScene, binding resolvedStrikeBinding, generation uint32, state map[string]any) (uint32, bool) {
	if generation == 0 || generation > 0x7fffffff || binding.Family != 2 || !binding.RequireDeathWitness || binding.CombatantHash == 0 || binding.MemberNameHash == 0 ||
		state["scene"] != scene.ID || state["completed"] == true || state["interrupted"] == true {
		return 0, false
	}
	actors, _ := state["actors"].(map[string]any)
	actor, _ := actors[binding.ID].(map[string]any)
	sequence, present := actor["sequence"].(float64)
	if !present || sequence <= 0 || sequence > 0xffffffff || sequence != float64(uint32(sequence)) ||
		actor["generation"] != float64(generation) || actor["authorityGeneration"] != float64(generation) ||
		actor["retired"] != false {
		return 0, false
	}
	if body, present := actor["bodyVitality"].(float64); present {
		if body < 0 || body > 15 || body != float64(uint32(body)) || body == 0 && actor["boundWitness"] != true {
			return 0, false
		}
	}
	return uint32(sequence), true
}

// C12 contains no native generation or allocation handle. Corroborate only
// against already admitted current-epoch getter state: a genuinely observed
// generation, earlier intermediate bound vitality and latest nonretired body.
// Positive assistance can quantize that latest body to zero; it does not
// establish death. The separate script proof waits for a fresh retiredzero.
func authoredStrikeFixedActorDestructionWitness(scene resolvedStrikeScene, binding resolvedStrikeBinding, generation uint32, state map[string]any) bool {
	if binding.Family != 2 || !binding.RequireDeathWitness || binding.CombatantHash == 0 || binding.MemberNameHash == 0 ||
		state["scene"] != scene.ID || state["completed"] == true || state["interrupted"] == true {
		return false
	}
	actors, _ := state["actors"].(map[string]any)
	actor, _ := actors[binding.ID].(map[string]any)
	sequence, sequencePresent := actor["sequence"].(float64)
	body, bodyPresent := actor["bodyVitality"].(float64)
	return sequencePresent && sequence > 0 && sequence <= 0xffffffff && sequence == float64(uint32(sequence)) &&
		bodyPresent && body >= 0 && body < 15 && body == float64(uint32(body)) &&
		actor["generation"] == float64(generation) && actor["authorityGeneration"] == float64(generation) &&
		actor["boundWitness"] == true && actor["retired"] == false
}

// The special Cyclops report is not an ordinary player kill statistic. Its
// typed unit-kind12/13 flag selects a separate native applied-hit class. The
// publisher00464164 is reached from00447678 only after body pools sum to zero
// or through its explicit force-kill branch. Admit only the captured class,
// with an owned attacker and a separately resolved exact fixed actor; shared
// script policy must still corroborate its current native lifetime.
func authoredStrikeFixedActorTerminal(in StoryIncident, report CombatIncident) bool {
	if kind, _, _ := classifyMissionCombat(in); kind == "kill" {
		return true
	}
	return authoredStrikeFixedActorCoalescedTerminal(in, report)
}

// This special publication class supplies its own contextual proof. Ordinary
// reports require the separate preterminal live-witness fence below.
func authoredStrikeFixedActorCoalescedTerminal(in StoryIncident, report CombatIncident) bool {
	return len(in.Events) == 3 && incidentHasEvent(in, 606) && incidentHasEvent(in, 2279) && incidentHasEvent(in, 180) &&
		report.Attacker.ownedBy(report.Context.Header.Subject) && report.Victim.Identity.Unknown01 &&
		report.Victim.CharacterKey != nil && *report.Victim.CharacterKey == 0
}

// Ordinary AI deaths use the same lethal00447678 ->00464164 publisher as the
// special unit class. Darkblade's independent native window publishes its
// ordinary owned kill16ms before the first zero/retired getter. Numeric event
// hashes are not directly recovered; retain the established typed kill policy,
// exact fixed-member binding and a live vitality witness already admitted in
// this generation/observation epoch. A later sample cannot upgrade this event.
// Generic JS kill events and full/unbound getter defaults never acquire proof.
func authoredStrikeFixedActorRetiredDeathWitness(in StoryIncident, report CombatIncident, scene resolvedStrikeScene, binding resolvedStrikeBinding, generation uint32, state map[string]any) bool {
	if authoredStrikeFixedActorCoalescedTerminal(in, report) {
		return true
	}
	kind, _, _ := classifyMissionCombat(in)
	victim := report.Victim
	if kind != "kill" || !report.Attacker.ownedBy(report.Context.Header.Subject) ||
		!victim.Identity.Unknown00 || victim.Identity.Unknown01 ||
		victim.CharacterKey == nil || *victim.CharacterKey != 0 ||
		victim.Identity.CombatantNameHash == nil || victim.Unknown10 == nil || binding.Family != 2 ||
		binding.CombatantHash == 0 || binding.MemberNameHash == 0 ||
		binding.CombatantHash != *victim.Identity.CombatantNameHash || binding.MemberNameHash != *victim.Unknown10 ||
		state["scene"] != scene.ID || state["completed"] == true || state["interrupted"] == true {
		return false
	}
	actors, _ := state["actors"].(map[string]any)
	actor, _ := actors[binding.ID].(map[string]any)
	sequence, _ := actor["sequence"].(float64)
	if actor["generation"] != float64(generation) || actor["authorityGeneration"] != float64(generation) ||
		actor["boundWitness"] != true || actor["retired"] != false || sequence <= 0 {
		return false
	}
	// Scene/retry replacement discards actors, and restartObservations clears
	// generation, vitality and boundWitness. Thus this retained witness belongs
	// to the exact epochs carried by the adapter's event above.
	body, _ := actor["bodyVitality"].(float64)
	shield, _ := actor["shieldVitality"].(float64)
	return body > 0 && body < 15 || shield > 0 && shield < 15
}

// Native actor+04 is the runtime AI combatant name; actor+10 is the direct
// controller definition+34. For a Family2 fixed actor that second identity is
// its member, independently resolved from the raw candidate roster. Neither
// identity alone can attach a terminal report to this allocation.
func authoredStrikeReportedActor(scene resolvedStrikeScene, authority map[StorySensorKey]missionSensorState, victim CombatActor) (resolvedStrikeBinding, uint32, bool) {
	if victim.Identity.CombatantNameHash == nil || victim.Unknown10 == nil {
		return resolvedStrikeBinding{}, 0, false
	}
	var result resolvedStrikeBinding
	var generation uint32
	matches := 0
	for key, binding := range scene.bindings {
		actor, ok := authority[key].(ActorSensorState)
		if binding.Family != 2 || binding.CombatantHash == 0 || binding.MemberNameHash == 0 ||
			binding.CombatantHash != *victim.Identity.CombatantNameHash || binding.MemberNameHash != *victim.Unknown10 ||
			!ok || !actor.Enabled || actor.Generation == nil {
			continue
		}
		result, generation = binding, *actor.Generation
		matches++
	}
	return result, generation, matches == 1
}

// Resolve only the exact source identity in the reporting service. This lookup
// consumes an ineligible ordinary occurrence; it grants no enabled authority,
// native generation, vitality witness or encounter completion.
func authoredStrikeActorReportBinding(scene resolvedStrikeScene, authority map[StorySensorKey]missionSensorState, victim CombatActor) (StorySensorKey, resolvedStrikeBinding, bool) {
	if victim.Identity.CombatantNameHash == nil || victim.Unknown10 == nil {
		return StorySensorKey{}, resolvedStrikeBinding{}, false
	}
	var result resolvedStrikeBinding
	var resultKey StorySensorKey
	matches := 0
	for key, binding := range scene.bindings {
		if _, owned := authority[key]; !owned || binding.Family != 2 || binding.CombatantHash == 0 || binding.MemberNameHash == 0 ||
			binding.CombatantHash != *victim.Identity.CombatantNameHash || binding.MemberNameHash != *victim.Unknown10 {
			continue
		}
		resultKey, result = key, binding
		matches++
	}
	return resultKey, result, matches == 1
}

// Public interactions belong to the current world's allocation. They may feed
// the mission only after its primary stream has admitted the same settled map
// for the same character. World feedback never advances the mission scene.
func (a *activityInstance) authoredStrikeWorldObservationScene(session *Session, scenes map[int32]resolvedStrikeScene) (resolvedStrikeScene, uint64, bool) {
	primary := a.sockets[0]
	if session.activity != a || primary == nil || primary.closed.Load() {
		return resolvedStrikeScene{}, 0, false
	}
	primary.mu.Lock()
	defer primary.mu.Unlock()
	core, wire := primary.selectedCore, primary.restorationWire()
	if core == nil || core.Role != SelectedAccountPrimaryStream || !core.ClientSceneInitialized ||
		core.Story == nil || !core.Story.Started || wire.current == nil || wire.current.Ordinal < 0 ||
		wire.pendingScene != nil || wire.handoff && !wire.purgeReceived {
		return resolvedStrikeScene{}, 0, false
	}
	scene, found := scenes[wire.current.Index]
	player := core.Senses[core.primaryPlayerSensorKey()]
	if !found || !authoredStrikeSceneMatches(core, wire.current, scene) || player.Sequence == 0 || player.PlayerState == nil ||
		player.PlayerState.Core.ContentOrdinal != scene.Index>>3 || !player.PlayerState.Core.Ready() || !player.PlayerState.Core.Started() {
		return resolvedStrikeScene{}, 0, false
	}
	return scene, core.Join.Identity.CharacterKey, true
}

// Current.Hash is a player spawn-group reference, not the scenario state hash.
// Native Pits travel16→96 uses767553f6; Nexus initial120 uses811c9dc5.
// Authored scene identity is the committed slice index (map*8+state), already
// resolved against this mission's catalog. Player readiness below independently
// confirms the map. Do not restrict travel to one captured spawn-group hash.
func authoredStrikeSceneMatches(core *selectedAccountCore, current *bubbleReference, scene resolvedStrikeScene) bool {
	return current.Index == scene.Index && (!core.ResumedMission || core.Load.GoalPhase == 0)
}

// A client can report Ready/Started before an entity-purge acknowledgement.
// Reconcile the retained player observation against the committed scene instead
// of waiting for an unrelated local controller to change again. Initial entry
// has no source release and therefore does not require a purge at all.
func (a *activityInstance) reconcileAuthoredStrikeScene(ctx context.Context, session *Session, scenes map[int32]resolvedStrikeScene) error {
	if a.game == nil || session == nil || session.closed.Load() || a.sockets[0] != session || session.restorationSocket != 1 {
		return nil
	}
	session.mu.Lock()
	core, wire := session.selectedCore, session.restorationWire()
	valid := core != nil && core.Role == SelectedAccountPrimaryStream && core.ClientSceneInitialized &&
		core.Story != nil && core.Story.Started && wire.current != nil && wire.current.Ordinal >= 0 &&
		wire.pendingScene == nil && (!wire.handoff || wire.purgeReceived)
	var scene resolvedStrikeScene
	if valid {
		var found bool
		scene, found = scenes[wire.current.Index]
		player := core.Senses[core.primaryPlayerSensorKey()]
		valid = found && authoredStrikeSceneMatches(core, wire.current, scene) && player.Sequence > 0 && player.PlayerState != nil &&
			player.PlayerState.Core.ContentOrdinal == scene.Index>>3 &&
			player.PlayerState.Core.Ready() && player.PlayerState.Core.Started()
		if valid && core.managedRespawnRestriction() {
			// Scene reconstruction follows its admitted Current/Started proof.
			// Restriction publication has a separate constructor floor; applying
			// that floor here can suppress a fresh manager's earned projection.
			valid = !core.PeerWithdrawn && player.LoadEpoch == wire.sensorEpoch
		}
	}
	join := session.resourceJoinGeneration
	var observation missionSceneObservation
	restore := false
	if valid {
		observation = core.currentMissionSceneObservation(session, wire)
		if demand := core.missionSceneRestore; demand != nil {
			restore = demand.core == core && demand.observation == observation &&
				core.Senses[core.primaryPlayerSensorKey()].Sequence > demand.after
		}
		valid = core.missionScenePlayerFresh(observation, core.Senses[core.primaryPlayerSensorKey()]) &&
			(restore || core.missionSceneObservation == nil || *core.missionSceneObservation != observation)
	}
	session.mu.Unlock()
	if !valid {
		return nil
	}
	state := a.game.Snapshot().State
	if state["interrupted"] == true {
		// Several scripts defer scene arrivals during their checkpoint hold.
		// Keep this native occurrence pending until cancellation or reset has
		// made its ordinary scene handler eligible again.
		return nil
	}
	if state["scene"] == scene.ID && !restore {
		// A peer may leave this scene later. This manager's unchanged Current
		// must not then replay an arrival which it already observed here.
		session.commitMissionSceneObservation(core, observation)
		return nil
	}
	id := fmt.Sprintf("strike/%v/%v/%d/%d/scene.ready/%s", state["sceneEpoch"], state["observationEpoch"], join, scene.Index, scene.ID)
	if err := a.game.Dispatch(ctx, game.Event{ID: id, Type: "strike.scene.ready", Data: map[string]any{
		"id": scene.ID, "index": scene.Index, "scene": scene.ID, "epoch": state["sceneEpoch"],
		"observationEpoch": state["observationEpoch"], "atUnixMilli": time.Now().UnixMilli(),
	}}); err != nil {
		return err
	}
	// Dispatch is durable independently of the effect outbox. A failed wire
	// publication retries those effects, not another shared scene transition.
	session.commitMissionSceneObservation(core, observation)
	return a.drain(ctx)
}

// Quest candidates can be ordinary squad members rather than fixed actors.
// A semantic name requires exactly one current enabled controller, or an opted-in
// same-generation completed-quota witness after its demand was retired. The
// incident carries no generation; scripts receive the published generation.
func authoredStrikeQuestCombatant(scene resolvedStrikeScene, authority map[StorySensorKey]missionSensorState, snapshot map[string]any, combatant uint32) (resolvedStrikeBinding, uint32, bool) {
	var result resolvedStrikeBinding
	var generation uint32
	matches := 0
	for key, binding := range scene.bindings {
		var current uint32
		switch state := authority[key].(type) {
		case ActorSensorState:
			if binding.CombatantHash == 0 || binding.CombatantHash != combatant || !state.Enabled || state.Generation == nil {
				continue
			}
			current = *state.Generation
		case SquadSensorState:
			if binding.QuestCombatantHash == 0 || binding.QuestCombatantHash != combatant || state.Generation == nil || state.DesiredMemberCounts == nil {
				continue
			}
			positive := false
			for _, demand := range *state.DesiredMemberCounts {
				positive = positive || demand > 0
			}
			if !positive && !authoredStrikeCompletedQuestQuota(scene, binding, state, snapshot) {
				continue
			}
			current = *state.Generation
		default:
			continue
		}
		result, generation = binding, current
		matches++
	}
	return result, generation, matches == 1
}

// The common quota consumer sets completedGeneration only after positive quota
// and received consumption coverage. Observation restart removes generation and
// resets sequence; checkpoint retry removes the witness. Reuse that durable
// proof instead of retaining live demand or interpreting a second quota parser.
func authoredStrikeCompletedQuestQuota(scene resolvedStrikeScene, binding resolvedStrikeBinding, demand SquadSensorState, snapshot map[string]any) bool {
	if !binding.QuestTerminalAfterQuota || binding.Family != 1 || binding.sourceRole() != 1 ||
		snapshot["scene"] != scene.ID || snapshot["completed"] == true || snapshot["interrupted"] == true ||
		demand.Generation == nil || *demand.Generation == 0 || *demand.Generation > 0x7fffffff ||
		demand.DesiredMemberCounts == nil || len(*demand.DesiredMemberCounts) == 0 {
		return false
	}
	for _, count := range *demand.DesiredMemberCounts {
		if count != 0 {
			return false
		}
	}
	squads, _ := snapshot["squads"].(map[string]any)
	witness, _ := squads[binding.ID].(map[string]any)
	if witness["cleared"] != true {
		return false
	}
	for _, field := range []string{"authorityGeneration", "generation", "completedGeneration"} {
		value, ok := witness[field].(float64)
		if !ok || value != float64(*demand.Generation) {
			return false
		}
	}
	sequence, ok := witness["sequence"].(float64)
	return ok && sequence > 0 && sequence <= 0xffffffff && sequence == float64(uint32(sequence))
}

func authoredStrikeSenseData(record StorySenseRecord, authority missionSensorState) (string, map[string]any, bool) {
	if record.Sequence == 0 {
		return "", nil, false
	}
	switch demand := authority.(type) {
	case SquadSensorState:
		data, ok := squadPopulationData(record, demand)
		return "squad", data, ok
	case ActorSensorState:
		data, ok := actorVitalityData(record, demand)
		return "actor", data, ok
	case DeviceControllerState:
		data, ok := deviceControllerMotionSenseData(record, demand)
		return "device", data, ok
	case ObjectInitialState:
		observed, ok := record.ObjectState()
		if !ok || !demand.Enabled || demand.Generation <= 0 || observed.Generation != demand.Generation {
			return "", nil, false
		}
		data := map[string]any{"sequence": record.Sequence, "generation": observed.Generation,
			"authorityGeneration": demand.Generation, "hasLiveEntity": observed.HasLiveEntity,
			"counter": record.Counter, "words": record.Words}
		if parent, present := authoredStrikeAttachmentParent(record, demand); present {
			data["hasParent"] = parent.HasParent
			// Character keys exceed JavaScript's exact integer range. Compare
			// uint64 values at admission and preserve their full hex identity.
			data["parentCharacterKey"] = fmt.Sprintf("%016x", parent.ParentCharacterKey)
		}
		if interaction, present := observed.Interaction(); present {
			data["interactionActive"] = interaction.Active
			data["interactionRevision"] = interaction.Revision
		}
		var interactionAuthority *ObjectFilterArgument
		interactionAuthorityCount := 0
		for _, argument := range demand.Arguments {
			if argument.Filter != nil {
				interactionAuthority = argument.Filter
				interactionAuthorityCount++
			}
			if argument.ReportBoundEntity {
				_, present := observed.BoundEntity()
				data["boundDead"] = present && !observed.HasLiveEntity
			}
		}
		if interactionAuthorityCount == 1 {
			data["authorityInteractionRevision"] = interactionAuthority.Field2
			data["authorityInteractionActive"] = interactionAuthority.Field3
		}
		return "object", data, true
	case PlayerMonitorState:
		observed, ok := playerMonitorSense(record)
		if !ok || observed.MatchedCount < 0 || observed.AnyMatched != (observed.MatchedCount > 0) {
			return "", nil, false
		}
		return "monitor", map[string]any{"sequence": record.Sequence, "count": observed.MatchedCount, "all": observed.AllMatched}, true
	case GhostLinkState:
		observed, ok := ghostLinkSense(record)
		if !ok || !demand.Enabled || demand.RestartRevision <= 0 || observed.RestartRevision != demand.RestartRevision {
			return "", nil, false
		}
		return "ghost-link", map[string]any{
			"sequence": record.Sequence, "scanning": observed.Scanning,
			"normalizedProgress": observed.NormalizedProgress,
			"restartRevision":    observed.RestartRevision, "authorityRevision": demand.RestartRevision,
		}, true
	}
	return "", nil, false
}

func authoredStrikeAttachmentParent(record StorySenseRecord, authority missionSensorState) (ObjectBoundEntitySenseState, bool) {
	demand, ok := authority.(ObjectInitialState)
	observed, object := record.ObjectState()
	if !ok || !object || record.Sequence == 0 || !demand.Enabled || demand.Generation <= 0 || observed.Generation != demand.Generation {
		return ObjectBoundEntitySenseState{}, false
	}
	requests := 0
	for _, argument := range demand.Arguments {
		if argument.ReportBoundEntity {
			requests++
		}
	}
	if requests != 1 {
		return ObjectBoundEntitySenseState{}, false
	}
	return observed.BoundEntity()
}

// Published family12 authority is the roster for this stream. Resolve the full
// reported character key, including another fireteam participant, to one slot.
// Duplicate keys and controllers outside the admission layout are not targets.
func authoredStrikePlayerReferences(core *selectedAccountCore) map[uint64]SensorReference {
	players := map[uint64]SensorReference{}
	if core.Admission == nil || core.Admission.Registry == EmptyDefinitionHash || core.Admission.PlayerSlots <= 0 {
		return players
	}
	layout := *core.Admission
	ambiguous := map[uint64]bool{}
	for key, authority := range core.MissionAuthority {
		player, ok := authority.(missionPlayerState)
		if !ok || key.Key != layout.Registry || key.Variant != 12 || key.Index < layout.FirstPlayer ||
			key.Index >= layout.FirstPlayer+layout.PlayerSlots || key.Index > 32767 || player.CharacterKey == 0 {
			continue
		}
		if _, duplicate := players[player.CharacterKey]; duplicate || ambiguous[player.CharacterKey] {
			delete(players, player.CharacterKey)
			ambiguous[player.CharacterKey] = true
			continue
		}
		players[player.CharacterKey] = SensorReference{key.Key, 12, int16(key.Index)}
	}
	return players
}
