package bap

import (
	"context"
	"fmt"
	"maps"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type roiRaidSiegePart struct {
	Name  string
	Index int
}

// These are the only three installed Siege carry definitions. Their map names
// contain "hard"; using the physical assets for the ordinary reconstruction is
// an explicit policy choice. No hard-mode tank, squads or modifiers accompany
// them. The independent source export retains their templates and component
// bindings. A/B/C are source identities, not inferred retail item display names.
var roiRaidSiegeParts = [...]roiRaidSiegePart{
	{"o_carry_object_a_hard", 36},
	{"o_carry_object_b_hard", 35},
	{"o_carry_object_c_hard", 34},
}

// Carried child8179f74c/750/753 contains countdown8179f8f1. Its complete
// 80802c02 typed-order join locates duration10.0 at native+64 and initial rate5
// at+68. The expiry pattern names force_drop. Release modifier8179f8f4 has a
// separate ten-second808027b5 lifetime expression, joined through the complete
// modifier metadata to the independently recovered lifetime consumer. Neither
// original activation timestamp is transmitted by F4. An actual new attachment
// remains necessary; elapsed policy alone cannot grant a pickup.
const roiRaidSiegeCarryDuration = 10 * time.Second
const roiRaidSiegeExhaustionDuration = 10 * time.Second

func roiRaidSiegePartIdentity(part roiRaidSiegePart) string {
	return fmt.Sprintf("%08x:4:%d", roiRaidSiegeRegistry, part.Index)
}

func roiRaidSiegePartsCaptain(state map[string]any) (string, float64, bool) {
	actors, _ := state["actors"].(map[string]any)
	var identity string
	var generation float64
	for key, raw := range actors {
		actor, _ := raw.(map[string]any)
		value, valid := actor["generation"].(float64)
		if actor["kind"] != "parts-captain" || actor["terminal"] != true || !valid || value <= 0 {
			continue
		}
		if identity != "" || len(key) < 4 || key[:3] != "id:" {
			return "", 0, false
		}
		identity, generation = key[3:], value
	}
	return identity, generation, identity != ""
}

func roiRaidSiegeCommands(command game.Command, state map[string]any) ([]storySensorCommand, bool, error) {
	if commands, handled, err := roiRaidSiegeOperationalCommands(command, state); handled {
		return commands, true, err
	}
	if command.Type != "encounter.activate" || state["phase"] != "horizon" {
		return nil, false, nil
	}
	switch command.Objective {
	case "siege-opening":
		commands, err := roiRaidSiegeOpeningCommands(state)
		return commands, true, err
	case "siege-repair":
		if !roiRaidSiegeRepairStage(state) {
			return nil, true, fmt.Errorf("siege repair population requires the current repair stage")
		}
		commands, err := roiRaidSiegeRepairPopulation(false)
		return commands, true, err
	case "siege-parts":
		siege, _ := state["siege"].(map[string]any)
		if siege["stage"] != "repair" {
			return nil, true, fmt.Errorf("siege parts requested outside the repair stage")
		}
		if _, _, qualified := roiRaidSiegePartsCaptain(state); !qualified {
			return nil, true, fmt.Errorf("siege parts lack their qualified captain terminal")
		}
		var commands []storySensorCommand
		for _, part := range roiRaidSiegeParts {
			commands = append(commands, primarySensorCommand(roiRaidSiegeRegistry, part.Name, 4,
				ObjectInitialState{Enabled: true, Arguments: []ObjectInitialArgument{{ReportBoundEntity: true}}}))
		}
		return commands, true, nil
	case "raid-native-release":
		// The pickup remains the same native allocation after a drop. A release
		// acknowledgement must not teleport or duplicate it at its original spot.
		return nil, true, nil
	case "raid-wipe":
		commands, err := roiRaidSiegeRepairPopulation(true)
		if err != nil {
			return nil, true, err
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: roiRaidSiegeRegistry,
			Name: "o_war_rig", Family: 4, State: ObjectInitialState{}, Restart: true})
		for _, part := range roiRaidSiegeParts {
			commands = append(commands, storySensorCommand{Role: 1, Registry: roiRaidSiegeRegistry,
				Name: part.Name, Family: 4, State: ObjectInitialState{}, Restart: true})
		}
		return commands, true, nil
	}
	return nil, false, nil
}

// This bridge supplies only positively observed, requested native F4 lifetimes
// and their direct player attachment. It does not turn a missing object, an
// aggregate F27 count, a foreign/nonplayer parent or a timer into an install.
func (activity *activityInstance) roiRaidSiegeInput(ctx context.Context, session *Session, request SelectedAccountRequest, state map[string]any, phase roiRaidPhaseContract) error {
	if phase.Name != "horizon" || request.Kind != SAKind06 || !activity.roiRaidReporterCurrent(session, request, phase) {
		return nil
	}
	siege, _ := state["siege"].(map[string]any)
	if siege["stage"] != "repair" {
		return nil
	}
	update, err := decodeSelectedSense(request)
	if err != nil {
		return nil
	}
	session.mu.Lock()
	core, wire := session.selectedCore, session.restorationWire()
	committed := core.committedStrikeObjectSenses(update)
	loadEpoch := wire.sensorEpoch
	authority := make(map[StorySensorKey]ObjectInitialState)
	for _, part := range roiRaidSiegeParts {
		key := StorySensorKey{roiRaidSiegeRegistry, 4, part.Index}
		if demand, ok := activity.publishedStrikeCaptureAuthority(session, core, key).(ObjectInitialState); ok {
			authority[key] = demand
		}
	}
	session.mu.Unlock()
	for recordIndex, record := range update.Records {
		received, fresh := committed[committedObjectSenseKey{record.Sensor, record.Sequence, recordIndex}]
		if !fresh || record.LoadEpoch != loadEpoch || record.Sequence == 0 {
			continue
		}
		for index, part := range roiRaidSiegeParts {
			key := StorySensorKey{roiRaidSiegeRegistry, 4, part.Index}
			if record.Sensor != key {
				continue
			}
			demand := authority[key]
			object, present := record.ObjectState()
			bound, response := object.BoundEntity()
			requests := 0
			for _, argument := range demand.Arguments {
				if argument.ReportBoundEntity {
					requests++
				}
			}
			if !present || !response || !demand.Enabled || demand.Generation <= 0 ||
				object.Generation != demand.Generation || requests != 1 {
				continue
			}
			current := activity.game.Snapshot().State
			identity := roiRaidSiegePartIdentity(part)
			data := map[string]any{"epoch": current["sceneEpoch"], "source": identity, "generation": demand.Generation,
				"sequence": record.Sequence, "atUnixMilli": received.UnixMilli(), "pickup": identity,
				"pickupGeneration": demand.Generation, "kind": "part", "part": index}
			id := fmt.Sprintf("roi/siege/part/%v/%s/%d/%d", current["sceneEpoch"], identity, demand.Generation, record.Sequence)
			pickups, _ := current["pickups"].(map[string]any)
			item, exists := pickups["id:"+identity].(map[string]any)
			if !exists {
				if !object.HasLiveEntity {
					continue
				}
				captain, generation, qualified := roiRaidSiegePartsCaptain(current)
				if !qualified {
					continue
				}
				data["actor"], data["actorGeneration"] = captain, generation
				if err := activity.game.Dispatch(ctx, game.Event{ID: id + "/created", Type: "roi.pickup.created", Data: data}); err != nil {
					return err
				}
				current = activity.game.Snapshot().State
				pickups, _ = current["pickups"].(map[string]any)
				item, exists = pickups["id:"+identity].(map[string]any)
			}
			if !exists || item["consumed"] == true || item["generation"] != float64(demand.Generation) {
				continue
			}
			if !object.HasLiveEntity {
				// Creation above requires an earlier live bound entity. A present
				// requested response now qualifies its bound death; a sparse miss
				// or an unallocated first zero never reaches this failure path.
				data["nativeBoundDeath"] = true
				if err := activity.game.Dispatch(ctx, game.Event{ID: id + "/lost", Type: "roi.siege.part-lost", Data: data}); err != nil {
					return err
				}
				continue
			}
			owner, _ := item["owner"].(string)
			if bound.HasParent && bound.ParentCharacterKey != 0 {
				player, life, ready := activity.roiRaidPlayerForCharacter(session, bound.ParentCharacterKey, current)
				if !ready || owner == player {
					continue
				}
				if owner != "" || item["awaitingRelease"] == true {
					// A direct current attachment to another admitted player also
					// proves the previous attachment ended. Parentless states may
					// fall between reports. Retain the physical allocation and
					// release its old hands before admitting this new carrier.
					if owner != "" {
						players, _ := current["players"].(map[string]any)
						previous, _ := players["id:"+owner].(map[string]any)
						previousLife, valid := previous["life"].(float64)
						if !valid || previousLife <= 0 || previous["held"] != identity {
							continue
						}
					}
					release := maps.Clone(data)
					release["player"] = owner
					release["exhaustedUntil"] = received.Add(roiRaidSiegeExhaustionDuration).UnixMilli()
					if err := activity.game.Dispatch(ctx, game.Event{ID: id + "/released", Type: "roi.pickup.released", Data: release}); err != nil {
						return err
					}
					updatedPickups, _ := activity.game.Snapshot().State["pickups"].(map[string]any)
					updated, exists := updatedPickups["id:"+identity].(map[string]any)
					if !exists || updated["owner"] != nil || updated["awaitingRelease"] == true {
						continue
					}
				}
				data["player"], data["playerLife"] = player, life
				data["carryDeadline"] = received.Add(roiRaidSiegeCarryDuration).UnixMilli()
				if err := activity.game.Dispatch(ctx, game.Event{ID: id + "/taken", Type: "roi.pickup.taken", Data: data}); err != nil {
					return err
				}
			} else if !bound.HasParent && (owner != "" || item["awaitingRelease"] == true) {
				data["player"] = owner
				data["exhaustedUntil"] = received.Add(roiRaidSiegeExhaustionDuration).UnixMilli()
				if err := activity.game.Dispatch(ctx, game.Event{ID: id + "/released", Type: "roi.pickup.released", Data: data}); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
