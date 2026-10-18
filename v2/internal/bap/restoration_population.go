package bap

import (
	"context"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// These are new lifetimes of the three already selected fixed Vandals, not
// dynamic squad quotas or additional variant controllers. Only an exhausted
// support round can earn this command. Riksis's allocation is never restarted.
func restorationArchonReinforcements() ([]storySensorCommand, error) {
	initial, err := storyEffectCommands("encounter.activate/restoration_archon_wave")
	if err != nil {
		return nil, err
	}
	var commands []storySensorCommand
	for _, command := range initial {
		if command.Family != 1 && command.Family != 2 {
			continue
		}
		command.Restart = true
		commands = append(commands, command)
	}
	return commands, nil
}

func restorationArchonRetireReinforcements() ([]storySensorCommand, error) {
	var retirement []storySensorCommand
	for _, support := range []string{"archon_4", "archon_6", "archon_8"} {
		retirement = append(retirement, restorationArchonRetireSupport(support)...)
	}
	return retirement, nil
}

func restorationArchonRetireSupport(support string) []storySensorCommand {
	name := map[string]string{
		"archon_4": "sq_amb_fallen_vandal_1__vandal",
		"archon_6": "sq_amb_fallen_vandal_2__vandal",
		"archon_8": "sq_amb_fallen_vandal_3__vandal",
	}[support]
	if name == "" {
		return nil
	}
	return []storySensorCommand{{Role: 1, Registry: 0xb41e2f1d, Name: name, Family: 2, State: ActorSensorState{Enabled: false}}}
}

// Restoration retains its legacy objective and completion adapter. Only the
// Archon's actor and four squads need the shared current-lifetime projection.
// The core has already committed C06 ownership, native generation and sequence
// before calling mission input; never recover identity from planned authority.
func (a *activityInstance) restorationArchonSenseEvents(ctx context.Context, session *Session, update StorySenseUpdate, bindings map[string]StorySensorKey) ([]game.Event, error) {
	if session == nil || session.closed.Load() || a.sockets[0] != session || session.restorationSocket != 1 {
		return nil, nil
	}
	attemptScope := legacyEarthEventScope(a.game.Snapshot().State)
	session.mu.Lock()
	core, wire := session.selectedCore, session.restorationWire()
	valid := core != nil && core.Catalog == "restoration" && core.Role == SelectedAccountPrimaryStream &&
		session.selectedCoreOwned && core.Published && !core.PeerWithdrawn && !core.MissionPublishing &&
		core.ClientSceneInitialized && core.PendingMissionSceneLoad == nil && core.Load.GoalPhase == 0 &&
		!core.Publication.loadPending() && wire.active && wire.current != nil && wire.current.Index == 13<<3 &&
		wire.current.Ordinal >= 0 && wire.pendingScene == nil && (!wire.handoff || wire.purgeReceived) &&
		core.Story != nil && core.Story.Started
	if valid {
		player := core.Senses[core.primaryPlayerSensorKey()]
		valid = player.Sequence > 0 && player.PlayerState != nil &&
			player.PlayerState.Core.ContentOrdinal == 13 && player.PlayerState.Core.Ready() && player.PlayerState.Core.Started()
	}
	if !valid {
		session.mu.Unlock()
		return nil, nil
	}
	authority := make(map[StorySensorKey]missionSensorState, 5)
	names := map[StorySensorKey]string{}
	for _, name := range []string{"riksis", "archon_2", "archon_4", "archon_6", "archon_8"} {
		key := bindings[name]
		authority[key] = core.MissionAuthority[key]
		names[key] = name
	}
	actors := core.committedStrikeActorSenses(update, authority)
	squads := core.committedStrikeSquadSenses(update, authority)
	// The activity generation is retained across transport replacement. Session
	// identity distinguishes that new observer even at the same scene/ordinal.
	scope := attemptScope + fmt.Sprintf("%s/%016x/%d/%d", session.id, session.resourceJoinGeneration, core.PhaseScenes.occurrence, wire.current.Ordinal)
	session.mu.Unlock()
	if len(actors) == 0 && len(squads) == 0 {
		return nil, nil
	}
	if err := a.game.Dispatch(ctx, game.Event{ID: "restoration/observation/" + scope, Type: "restoration.observation.entered", Data: map[string]any{"scope": scope}}); err != nil {
		return nil, err
	}
	state := a.game.Snapshot().State
	population, _ := state["archonSupports"].(map[string]any)
	observation, _ := population["observation"].(map[string]any)
	var bossEvents, supportEvents, actorEvents []game.Event
	for index, record := range update.Records {
		name := names[record.Sensor]
		if name == "" {
			continue
		}
		var data map[string]any
		kind := "encounter.state"
		if record.Sensor.Variant == 2 {
			accepted, fresh := actors[committedActorSenseKey{record.Sensor, record.Sequence, index}]
			demand, owned := authority[record.Sensor].(ActorSensorState)
			if !fresh || !owned {
				continue
			}
			var valid bool
			data, valid = actorVitalityData(accepted, demand)
			if !valid {
				continue
			}
			kind = "restoration.riksis"
			data["name"], data["scene"] = name, observation["scene"]
			data["epoch"], data["observationEpoch"] = observation["sceneEpoch"], observation["observationEpoch"]
		} else {
			accepted, fresh := squads[committedSquadSenseKey{record.Sensor, record.Sequence, index}]
			demand, owned := authority[record.Sensor].(SquadSensorState)
			observed, valid := accepted.SquadState()
			value, present := accepted.NativeFields[7]
			if !fresh || !owned || !valid || !present {
				continue
			}
			data = map[string]any{"group": name, "state": value, "sequence": record.Sequence}
			if demand.Generation == nil {
				initialSupport := name == "archon_4" || name == "archon_6" || name == "archon_8"
				initialRound := population["released"] == float64(0) || population["legacyUnobserved"] == true
				if !initialSupport || !initialRound || observed.Generation != nil && *observed.Generation != 0 {
					continue
				}
				// Retail's original fixed-parent constructor omits generation0,
				// including its C06 feedback. This is a scoped initial lifetime
				// classification, not a received seed or synthesized generation.
				// Any explicit Restart removes this path by retaining generation1+.
				data["initialConstructor"] = true
			} else {
				if observed.Generation == nil || *observed.Generation != *demand.Generation {
					continue
				}
				data["generation"], data["authorityGeneration"] = *observed.Generation, *demand.Generation
			}
		}
		lifetime := data["authorityGeneration"]
		if data["initialConstructor"] == true {
			lifetime = "initial-constructor"
		}
		event := game.Event{ID: fmt.Sprintf("restoration/%s/%s/%s/%v/%d", scope, kind, name, lifetime, record.Sequence), Type: kind, Data: data}
		switch name {
		case "archon_2":
			bossEvents = append(bossEvents, event)
		case "riksis":
			actorEvents = append(actorEvents, event)
		default:
			supportEvents = append(supportEvents, event)
		}
	}
	// A boss clear in this committed native batch cancels pending optional
	// refills before support clears or vitality samples can release them.
	return append(append(bossEvents, supportEvents...), actorEvents...), nil
}
