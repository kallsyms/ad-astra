package bap

import (
	"context"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Conservative reconstruction, not a retail timer: an unidentifiable terminal
// cannot remain eligible for an arbitrarily later disappearance. Neutral dirty
// packets do not affect this bound or infer a particular native packetization.
const theDreadnaughtCoreTerminalFreshness = 5 * time.Second

// The real core terminal has no authored object token or placement identity.
// Keep its captured class separate from named-object destruction. Policy must
// additionally correlate a unique scanned, live allocation with newer removal;
// this predicate alone never identifies a core or grants destruction credit.
func theDreadnaughtBareObjectTerminal(in StoryIncident, report CombatIncident) bool {
	const empty uint32 = 0x811c9dc5
	attacker, victim := report.Attacker, report.Victim
	emptyHash := func(value *uint32) bool { return value != nil && *value == empty }
	zero := func(value *uint64) bool { return value != nil && *value == 0 }
	return len(in.Events) == 2 && incidentHasEvent(in, 606) && incidentHasEvent(in, 1465) && len(in.Arguments) == 0 &&
		report.Context.Header.Serial > 0 && report.Context.Unknown3C == 9 && attacker.ownedBy(report.Context.Header.Subject) &&
		!attacker.Identity.Unknown00 && !attacker.Identity.Unknown01 && !attacker.Identity.Unknown02 &&
		attacker.Identity.Unknown08 == 1 && attacker.Identity.Unknown09 == 0 && attacker.Identity.Unknown0A == 0 && attacker.Unknown0B == -1 &&
		emptyHash(attacker.Identity.CombatantNameHash) && emptyHash(attacker.Unknown0C) && emptyHash(attacker.Unknown10) &&
		len(report.CompatibleTails) == 1 && report.CompatibleTails[0].Schema == 0x80803021 &&
		!victim.Identity.Unknown00 && !victim.Identity.Unknown01 && !victim.Identity.Unknown02 &&
		victim.Identity.Unknown08 == 0 && victim.Identity.Unknown09 == 0 && victim.Identity.Unknown0A == -1 && victim.Unknown0B == -1 &&
		emptyHash(victim.Identity.CombatantNameHash) && emptyHash(victim.Unknown0C) && emptyHash(victim.Unknown10) &&
		zero(victim.CharacterKey) && zero(victim.Unknown20) && zero(victim.Unknown28)
}

func theDreadnaughtCoreTerminalInput(ordinary func(context.Context, *activityInstance, *Session, SelectedAccountRequest) error) func(context.Context, *activityInstance, *Session, SelectedAccountRequest) error {
	return func(ctx context.Context, activity *activityInstance, session *Session, request SelectedAccountRequest) error {
		if request.Kind == SAIncident {
			// Consume an authenticated producer occurrence before an ordinary
			// pending publication can fail. Replaying it after Ready or delivery
			// must not acquire a new eligibility decision.
			if err := activity.theDreadnaughtCoreTerminalInput(ctx, session, request); err != nil {
				return err
			}
			return ordinary(ctx, activity, session, request)
		}
		if err := ordinary(ctx, activity, session, request); err != nil {
			return err
		}
		if request.Kind != SAKind06 {
			return nil
		}
		return activity.theDreadnaughtCoreTerminalInput(ctx, session, request)
	}
}

func (activity *activityInstance) theDreadnaughtCoreTerminalInput(ctx context.Context, session *Session, request SelectedAccountRequest) error {
	if activity.game == nil || session == nil || session.closed.Load() {
		return nil
	}
	snapshot := activity.game.Snapshot()
	if activity.id == "" || activity.owner == "" || snapshot.ID != activity.id || snapshot.Owner != activity.owner ||
		snapshot.Activity != activity.kind || snapshot.ActivityHash != activity.selection.ActivityHash {
		return nil
	}
	state := snapshot.State
	session.mu.Lock()
	core, wire := session.selectedCore, session.restorationWire()
	admitted := core != nil && session.selectedCoreOwned && session.restorationSocket == 1 &&
		activity.sockets[0] == session && session.activity == activity &&
		core.Role == SelectedAccountPrimaryStream && core.Catalog == "the-dreadnaught" && core.Selection == theDreadnaughtSelection && core.Selection == activity.selection &&
		session.resourceJoin != nil && core.Join.Identity.AccountKey != 0 && core.Join.Identity.CharacterKey != 0 &&
		session.resourceJoin.Identity.AccountKey == core.Join.Identity.AccountKey && session.resourceJoin.Identity.CharacterKey == core.Join.Identity.CharacterKey &&
		core.PlayerCharacterKey == core.Join.Identity.CharacterKey
	if admitted {
		ownedPlayer, playerOwned := core.MissionAuthority[core.primaryPlayerSensorKey()].(missionPlayerState)
		definition, selected := activityDefinitions[core.Selection]
		admitted = selected && definition.Kind == activity.kind && definition.Catalog == core.Catalog &&
			playerOwned && ownedPlayer.CharacterKey == core.Join.Identity.CharacterKey
	}
	eligible := admitted && !activity.retired && len(activity.storyPending) == 0 &&
		state["scene"] == "cores" && state["phase"] == "cores" && state["completed"] != true && state["interrupted"] != true &&
		core.Published && core.ClientSceneInitialized && !core.PeerWithdrawn && !core.MissionPublishing &&
		core.PendingMissionSceneLoad == nil && core.Load.GoalPhase == 0 && !core.Publication.loadPending() &&
		wire.active && wire.current != nil && wire.current.Ordinal >= 0 && wire.current.Index == 72 &&
		wire.pendingScene == nil && (!wire.handoff || wire.purgeReceived) &&
		core.Story != nil && core.Story.Ready && core.Story.Started
	if eligible {
		player := core.Senses[core.primaryPlayerSensorKey()]
		lifetime, playing := core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState)
		eligible = playing && lifetime.Phase == ActivityLifetimePlaying &&
			player.Sequence > 0 && player.PlayerState != nil && player.PlayerState.Core.ContentOrdinal == 9 &&
			player.PlayerState.Core.Ready() && player.PlayerState.Core.Started()
	}
	var character uint64
	generations := map[string]int32{}
	if admitted {
		character = core.Join.Identity.CharacterKey
	}
	if eligible {
		for index, name := range theDreadnaughtCoreNames {
			key := StorySensorKey{theDreadnaughtMission, 4, 10 + index}
			demand, found := core.MissionAuthority[key].(ObjectInitialState)
			requests := 0
			for _, argument := range demand.Arguments {
				if argument.ReportBoundEntity {
					requests++
				}
			}
			if found && demand.Enabled && demand.Generation > 0 && requests == 1 {
				generations[name] = demand.Generation
			}
		}
	}
	join := fmt.Sprintf("%016x", session.resourceJoinGeneration)
	session.mu.Unlock()
	if !admitted {
		return nil
	}
	event := func(kind, id string, data map[string]any) error {
		data["scene"], data["epoch"], data["observationEpoch"] = "cores", state["sceneEpoch"], state["observationEpoch"]
		data["resourceJoin"] = join
		data["atUnixMilli"] = time.Now().UnixMilli()
		return activity.game.Dispatch(ctx, game.Event{ID: id, Type: kind, Data: data})
	}
	if request.Kind == SAIncident {
		incident, err := DecodeStoryIncident(request.Body)
		if err != nil {
			return nil
		}
		report, err := DecodeCombatIncident(incident)
		if err != nil || report.Context.Header.Subject.Key != character || report.Context.Header.Subject.Kind != 1 || report.Context.Header.Serial == 0 {
			return nil
		}
		qualified := theDreadnaughtBareObjectTerminal(incident, report)
		if !qualified && state["pendingCoreTerminal"] == nil {
			return nil
		}
		serial := fmt.Sprintf("%08x", report.Context.Header.Serial)
		// Stable occurrence identity prevents an old report from acquiring fresh
		// eligibility after reconnect. Unseen delayed identical reports have no
		// wire allocation identity; the bounded correlation below is reconstruction.
		if err := event("the-dreadnaught.core-terminal", fmt.Sprintf("dreadnaught/core-terminal/%016x/%s", character, serial), map[string]any{
			"serial": serial, "qualified": qualified && eligible, "generations": generations,
			"expiresAtUnixMilli": time.Now().Add(theDreadnaughtCoreTerminalFreshness).UnixMilli(),
		}); err != nil {
			return err
		}
		return nil // The ordinary handler owns draining this occurrence.
	} else {
		if !eligible {
			return nil
		}
		update, err := DecodeStorySense(request.Body)
		if err != nil {
			return nil
		}
		for _, record := range update.Records {
			if record.Sensor.Key != theDreadnaughtMission || record.Sensor.Variant != 4 || record.Sensor.Index < 10 || record.Sensor.Index > 12 || record.Sequence == 0 {
				continue
			}
			name := theDreadnaughtCoreNames[record.Sensor.Index-10]
			observed, present := record.ObjectState()
			if !present || generations[name] == 0 || observed.Generation != generations[name] {
				continue
			}
			id := fmt.Sprintf("dreadnaught/core-observation/%v/%v/%s/%s/%d/%d", state["sceneEpoch"], state["observationEpoch"], join, name, observed.Generation, record.Sequence)
			if err := event("the-dreadnaught.core-observation", id, map[string]any{
				"name": name, "generation": observed.Generation, "sequence": record.Sequence,
				"removed": !observed.HasLiveEntity && len(record.Values) == 0 && record.Counter == 0 && record.Words == [2]uint32{1, 0},
			}); err != nil {
				return err
			}
		}
	}
	return activity.drain(ctx)
}
