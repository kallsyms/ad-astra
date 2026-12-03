package bap

import (
	"context"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var (
	roiRaidSiegePartsCaptainKey = StorySensorKey{roiRaidSiegeRegistry, 1, 54}
	roiRaidSiegeMeksisKey       = StorySensorKey{roiRaidSiegeRegistry, 2, 68}
)

const (
	roiRaidSiegePartsCaptainMember    uint32 = 0xeb8cd32d
	roiRaidSiegePartsCaptainCombatant uint32 = 0x387b8c7d
	roiRaidSiegeMeksisMember          uint32 = 0x4dc4aacb
	roiRaidSiegeMeksisCombatant       uint32 = 0xc148d2fb
)

// The installed fixed Captain routes to the stopped rig roof; the large
// dynamic Captain routes to the distant parts area. Those source identities
// and locations support these reconstructed roles. The original drop-skiff
// schedule is not recovered. One Captain of each kind is a finite normal
// population policy, not a count inferred from candidate alternatives.
func roiRaidSiegeRepairPopulation(retire bool) ([]storySensorCommand, error) {
	scene, err := destinationPackageScene(roiRaidCatalog, 23<<3)
	if err != nil {
		return nil, err
	}
	var commands []storySensorCommand
	for _, role := range []struct {
		name, actor          string
		selector, attachment int32
	}{
		{"sq_p2_captain_lg", "", 5, 3},
		{"sq_p2_drop_squad_war_rig_cpt", "sq_p2_drop_squad_war_rig_cpt__captain", 2, 0},
	} {
		members, err := missionSquadMembers(roiRaidCatalog, scene, roiRaidSiegeRegistry, role.name)
		if err != nil {
			return nil, err
		}
		definition := missionSquadDefinition{Registry: roiRaidSiegeRegistry, Name: role.name,
			Objective: "obj_p2", Selector: role.selector, Attachment: role.attachment, Members: members}
		counts := make([]int16, len(members))
		if role.actor != "" {
			definition.FixedActors = []missionFixedActorDefinition{{Name: role.actor, SquadIndex: 67,
				MemberNameHash: roiRaidSiegeMeksisMember, State: ActorSensorState{Enabled: !retire}}}
		} else if !retire {
			for index := range counts {
				counts[index] = 1
			}
		}
		batch, err := missionSquadCommands(scene, definition, counts, true)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}

func roiRaidSiegeRepairStage(state map[string]any) bool {
	siege, _ := state["siege"].(map[string]any)
	return state["phase"] == "horizon" && state["interrupted"] != true &&
		state["completed"] != true && siege["stage"] == "repair"
}

func roiRaidSiegeMeksisScope(admission [32]byte, join uint64, epoch byte) string {
	if admission == ([32]byte{}) || join == 0 {
		return ""
	}
	return fmt.Sprintf("%x/%016x/%d", admission, join, epoch)
}

func roiRaidSiegeMeksisEvent(state map[string]any, scope string, generation, sequence uint32) (string, map[string]any) {
	source := fmt.Sprintf("%08x:2:68", roiRaidSiegeRegistry)
	data := map[string]any{"epoch": state["sceneEpoch"], "source": source, "generation": generation,
		"sequence": sequence, "atUnixMilli": time.Now().UnixMilli(), "actor": source,
		"actorGeneration": generation, "kind": "meksis", "meksisScope": scope}
	return fmt.Sprintf("roi/siege/meksis/%v/%s/%d/%d", state["sceneEpoch"], scope, generation, sequence), data
}

// The dynamic Captain has one installed member with a unique typed combatant
// identity. A native F1 generation seed acknowledges the published allocation;
// the exact owned C12 proves the kill. F1 consumption can include a failed
// spawn, so it supplies neither a death nor an additional kill requirement.
func (activity *activityInstance) roiRaidSiegePartsCaptainTerminal(ctx context.Context, session *Session, request SelectedAccountRequest, state map[string]any, report CombatIncident) error {
	key := roiRaidSiegePartsCaptainKey
	session.mu.Lock()
	core := session.selectedCore
	demand, published := activity.publishedStrikeCaptureAuthority(session, core, key).(SquadSensorState)
	proof, received := core.squadIdentityProof(key, demand)
	owned := report.Context.Header.Subject.Key == core.Join.Identity.CharacterKey
	session.mu.Unlock()
	if !owned || !published || !received || demand.Generation == nil || *demand.Generation == 0 ||
		demand.DesiredMemberCounts == nil || len(*demand.DesiredMemberCounts) != 1 || (*demand.DesiredMemberCounts)[0] != 1 ||
		proof.Generation != *demand.Generation || proof.AuthorityGeneration != *demand.Generation {
		return nil
	}
	serial := report.Context.Header.Serial
	id, current := activity.missionCombatEventIdentity(session, request, "siege-parts-captain", fmt.Sprint(serial))
	if !current {
		return nil
	}
	source := fmt.Sprintf("%08x:1:%d", key.Key, key.Index)
	return activity.game.Dispatch(ctx, game.Event{ID: id, Type: "roi.siege.parts-captain.terminal", Data: map[string]any{
		"epoch": state["sceneEpoch"], "source": source, "generation": *demand.Generation,
		"sequence": serial, "atUnixMilli": time.Now().UnixMilli(), "nativeTerminal": true,
	}})
}

// Both Captains' ordinary C12s name the typed AI initializer's exact member
// and combatant. The fixed Captain also requires positive and later retired
// F2 evidence from the same generation. Neither outcome supplies ramp motion.
func (activity *activityInstance) roiRaidSiegeCaptainsInput(ctx context.Context, session *Session, request SelectedAccountRequest, state map[string]any, phase roiRaidPhaseContract) error {
	if phase.Name != "horizon" || !roiRaidSiegeRepairStage(state) ||
		!activity.roiRaidReporterCurrent(session, request, phase) {
		return nil
	}
	siege, _ := state["siege"].(map[string]any)
	deadline, valid := siege["deadline"].(float64)
	if !valid || deadline <= float64(time.Now().UnixMilli()) {
		return nil
	}
	if request.Kind == SAIncident {
		incident, err := DecodeStoryIncident(request.Body)
		if err != nil {
			return nil
		}
		report, err := DecodeCombatIncident(incident)
		if err != nil || !authoredStrikeOrdinaryActorKillReport(incident, report) || report.Context.Unknown3C != phase.MapBubble {
			return nil
		}
		combatant, member := *report.Victim.Identity.CombatantNameHash, *report.Victim.Unknown10
		if combatant == roiRaidSiegePartsCaptainCombatant && member == roiRaidSiegePartsCaptainMember {
			return activity.roiRaidSiegePartsCaptainTerminal(ctx, session, request, state, report)
		}
		if combatant != roiRaidSiegeMeksisCombatant || member != roiRaidSiegeMeksisMember {
			return nil
		}
		session.mu.Lock()
		core := session.selectedCore
		owned := core != nil && report.Context.Header.Subject.Key == core.Join.Identity.CharacterKey
		var demand ActorSensorState
		var published bool
		var scope string
		if owned {
			demand, published = activity.publishedStrikeCaptureAuthority(session, core, roiRaidSiegeMeksisKey).(ActorSensorState)
			scope = roiRaidSiegeMeksisScope(core.combatAdmissionIdentity, session.resourceJoinGeneration, core.Load.Epoch)
		}
		session.mu.Unlock()
		if !owned || !published || !demand.Enabled || demand.Generation == nil || *demand.Generation == 0 || scope == "" {
			return nil
		}
		serial := report.Context.Header.Serial
		id, current := activity.missionCombatEventIdentity(session, request, "siege-meksis", fmt.Sprint(serial))
		if !current {
			return nil
		}
		_, data := roiRaidSiegeMeksisEvent(state, scope, *demand.Generation, serial)
		return activity.game.Dispatch(ctx, game.Event{ID: id, Type: "roi.actor.terminal.reported", Data: data})
	}
	if request.Kind != SAKind06 {
		return nil
	}
	update, err := decodeSelectedSense(request)
	if err != nil {
		return nil
	}
	batch := activity.roiRaidActorSenses(session)
	if batch == nil {
		return nil
	}
	demand, published := batch.Authority[roiRaidSiegeMeksisKey]
	scope := roiRaidSiegeMeksisScope(batch.Admission, batch.JoinGeneration, batch.LoadEpoch)
	if !published || !demand.Enabled || demand.Generation == nil || *demand.Generation == 0 || scope == "" {
		return nil
	}
	for index, original := range update.Records {
		record, fresh := batch.Committed[committedActorSenseKey{original.Sensor, original.Sequence, index}]
		if original.Sensor != roiRaidSiegeMeksisKey || !fresh || record.LoadEpoch != batch.LoadEpoch ||
			record.NativeFields[0] != uint64(*demand.Generation) {
			continue
		}
		body, hasBody := record.NativeFields[8]
		shield, hasShield := record.NativeFields[9]
		retired, hasRetired := record.NativeFields[10]
		if !hasBody || body > 15 || hasShield && shield > 15 || hasRetired && retired > 1 {
			continue
		}
		id, data := roiRaidSiegeMeksisEvent(state, scope, *demand.Generation, record.Sequence)
		if body > 0 && hasRetired && retired == 0 {
			if err := activity.game.Dispatch(ctx, game.Event{ID: id + "/live", Type: "roi.actor.spawned", Data: data}); err != nil {
				return err
			}
		}
		data["nativeSiegeMeksisVitals"], data["bodyCode"] = true, body
		if hasShield {
			data["shieldCode"] = shield
		}
		if hasRetired {
			data["retired"] = retired != 0
		}
		if err := activity.game.Dispatch(ctx, game.Event{ID: id + "/vitality", Type: "roi.actor.vitality", Data: data}); err != nil {
			return err
		}
		if body == 0 && hasRetired && retired == 1 {
			data["nativeTerminal"], data["nativeCorroboration"] = true, true
			if err := activity.game.Dispatch(ctx, game.Event{ID: id + "/terminal", Type: "roi.actor.terminal", Data: data}); err != nil {
				return err
			}
		}
	}
	return nil
}
