package bap

import (
	"context"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type roiRaidAksisActor struct {
	Key               StorySensorKey
	Kind, Element     string
	Member, Combatant uint32
}

// Each element has three lane alternatives. Only a uniquely published,
// currently enabled member can bind a C12 with its shared member/combatant pair.
// These identities come from the independent normal candidate export.
func roiRaidAksisActors() []roiRaidAksisActor {
	var actors []roiRaidAksisActor
	for lane := range 3 {
		for index, element := range roiRaidAksisElements {
			actors = append(actors, roiRaidAksisActor{
				Key:  StorySensorKey{roiRaidAksisRegistry, 2, 57 + lane*6 + index*2},
				Kind: "cannon-captain", Element: element, Member: 0x4dc4aacb,
				Combatant: [...]uint32{0x235bab76, 0xf66c51c1, 0x490ea0f6}[index],
			})
		}
		// The source Servitor order is solar/arc/void, unlike the Captains.
		for index, element := range [...]string{"solar", "arc", "void"} {
			actors = append(actors, roiRaidAksisActor{
				Key:  StorySensorKey{roiRaidAksisRegistry, 2, 75 + lane*6 + index*2},
				Kind: "servitor", Element: element, Member: 0x02fa1e45,
				Combatant: [...]uint32{0x4a8480d5, 0x366831be, 0x0d0671e0}[index],
			})
		}
	}
	return actors
}

func roiRaidAksisActorEvent(state map[string]any, actor roiRaidAksisActor, generation, sequence uint32) (string, map[string]any) {
	source := fmt.Sprintf("%08x:2:%d", actor.Key.Key, actor.Key.Index)
	data := map[string]any{"epoch": state["sceneEpoch"], "source": source, "generation": generation,
		"sequence": sequence, "atUnixMilli": time.Now().UnixMilli(), "actor": source,
		"actorGeneration": generation, "kind": actor.Kind, "element": actor.Element}
	return fmt.Sprintf("roi/aksis/actor/%v/%s/%d/%d", state["sceneEpoch"], source, generation, sequence), data
}

// Only fixed-actor lifetime/terminal observation is supplied here. A dead
// Captain does not produce a synthetic cannon. A Servitor terminal without an
// independently qualified weapon/carry witness cannot authorize a SIVA charge.
func (activity *activityInstance) roiRaidAksisInput(ctx context.Context, session *Session, request SelectedAccountRequest, state map[string]any, phase roiRaidPhaseContract) error {
	if phase.Name != "guard" && phase.Name != "guard-boss" || activity.game == nil ||
		!activity.roiRaidReporterCurrent(session, request, phase) {
		return nil
	}
	actors := roiRaidAksisActors()
	if request.Kind == SAIncident {
		incident, err := DecodeStoryIncident(request.Body)
		if err != nil {
			return nil
		}
		if err := activity.roiRaidAksisBackInput(ctx, session, incident, state); err != nil {
			return err
		}
		report, err := DecodeCombatIncident(incident)
		if err != nil || !authoredStrikeOrdinaryActorKillReport(incident, report) || report.Context.Unknown3C != 9 {
			return nil
		}
		session.mu.Lock()
		core := session.selectedCore
		owned := core != nil && report.Context.Header.Subject.Key == core.Join.Identity.CharacterKey
		var selected roiRaidAksisActor
		var generation uint32
		matches := 0
		for _, actor := range actors {
			if !owned || actor.Combatant != *report.Victim.Identity.CombatantNameHash || actor.Member != *report.Victim.Unknown10 {
				continue
			}
			demand, published := activity.publishedStrikeCaptureAuthority(session, core, actor.Key).(ActorSensorState)
			if !published || !demand.Enabled || demand.Generation == nil || *demand.Generation == 0 {
				continue
			}
			selected, generation = actor, *demand.Generation
			matches++
		}
		session.mu.Unlock()
		if matches != 1 {
			return nil
		}
		id, data := roiRaidAksisActorEvent(state, selected, generation, report.Context.Header.Serial)
		if attack := activity.roiRaidAksisNativeAttack(session, report, state,
			data["source"].(string), generation, data["atUnixMilli"].(int64)); attack != nil {
			data["nativeAttack"] = attack
		}
		return activity.game.Dispatch(ctx, game.Event{ID: id + "/terminal-report", Type: "roi.actor.terminal.reported", Data: data})
	}
	if request.Kind != SAKind06 {
		return nil
	}
	if err := activity.roiRaidAksisChestInput(ctx, session, request, state); err != nil {
		return err
	}
	if activity.game.Snapshot().State["phase"] != state["phase"] {
		return nil
	}
	update, err := decodeSelectedSense(request)
	if err != nil {
		return nil
	}
	if err := activity.roiRaidAksisPillarInput(ctx, session, update, state); err != nil {
		return err
	}
	batch := activity.roiRaidActorSenses(session)
	if batch == nil {
		return nil
	}
	byKey := make(map[StorySensorKey]roiRaidAksisActor, len(actors))
	for _, actor := range actors {
		byKey[actor.Key] = actor
	}
	for index, original := range update.Records {
		actor, known := byKey[original.Sensor]
		record, fresh := batch.Committed[committedActorSenseKey{original.Sensor, original.Sequence, index}]
		demand, published := batch.Authority[original.Sensor]
		if !known || !fresh || !published || !demand.Enabled || demand.Generation == nil || *demand.Generation == 0 ||
			record.LoadEpoch != batch.LoadEpoch || record.NativeFields[0] != uint64(*demand.Generation) {
			continue
		}
		body, hasBody := record.NativeFields[8]
		retired, hasRetired := record.NativeFields[10]
		if !hasRetired || retired > 1 || hasBody && body > 15 {
			continue
		}
		id, data := roiRaidAksisActorEvent(state, actor, *demand.Generation, record.Sequence)
		if hasBody && body > 0 && retired == 0 {
			if err := activity.game.Dispatch(ctx, game.Event{ID: id + "/live", Type: "roi.actor.spawned", Data: data}); err != nil {
				return err
			}
		}
		shield, hasShield := record.NativeFields[9]
		if !hasBody || !hasShield || shield > 15 {
			continue
		}
		data["bodyCode"], data["shieldCode"], data["retired"] = body, shield, retired != 0
		if err := activity.game.Dispatch(ctx, game.Event{ID: id + "/vitality", Type: "roi.actor.vitality", Data: data}); err != nil {
			return err
		}
		if body == 0 && retired == 1 {
			data["nativeTerminal"], data["nativeCorroboration"] = true, true
			if err := activity.game.Dispatch(ctx, game.Event{ID: id + "/terminal", Type: "roi.actor.terminal", Data: data}); err != nil {
				return err
			}
		}
	}
	return activity.roiRaidAksisServitorInput(ctx, session, update)
}
