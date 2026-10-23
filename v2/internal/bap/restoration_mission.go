package bap

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var restorationBindings = sync.OnceValues(func() (map[string]StorySensorKey, error) {
	result := map[string]StorySensorKey{}
	for _, binding := range []struct {
		id, scene, registry, name string
		family                    int
	}{
		{"ship", "ae426d94", "d7f68da0", "obj_placement_m0_5_o1._object", 4},
		{"network", "ae426d94", "d7f68da0", "obj_placement_m0_5_o2._object", 4},
		{"dock_entry", "d3ee6535", "7556a7bb", "pt_final_fallback", 29},
		{"dock_5", "d3ee6535", "7556a7bb", "sq_amb_fallen_north_2", 1},
		{"dock_6", "d3ee6535", "7556a7bb", "sq_amb_fallen_south_1", 1},
		{"archon_2", "d3ee6535", "b41e2f1d", "sq_amb_fallen_ultra", 1},
		{"riksis", "d3ee6535", "b41e2f1d", "sq_amb_fallen_ultra__ultra", 2},
		{"archon_4", "d3ee6535", "b41e2f1d", "sq_amb_fallen_vandal_1", 1},
		{"archon_6", "d3ee6535", "b41e2f1d", "sq_amb_fallen_vandal_2", 1},
		{"archon_8", "d3ee6535", "b41e2f1d", "sq_amb_fallen_vandal_3", 1},
	} {
		scene, err := packageScene("restoration", binding.scene)
		if err != nil {
			return nil, err
		}
		def, err := scene.sensorNamed(binding.registry, binding.name, binding.family)
		if err != nil {
			return nil, err
		}
		result[binding.id], err = def.sensorKey()
		if err != nil {
			return nil, err
		}
	}
	return result, nil
})

// Inputs are scoped to the admitted stream. Trigger and sense inputs are
// structurally decoded; interaction incidents below still use tag/size/subject
// checks and do not yet validate2805's authored target token (see StoryIncident).
// Resource names are local to Restoration's package.
func (a *activityInstance) restorationMissionInput(ctx context.Context, s *Session, req SelectedAccountRequest) error {
	if err := a.reconcileLegacyEarthCheckpoint(ctx, s); err != nil {
		return err
	}
	bindings, err := restorationBindings()
	if err != nil {
		return err
	}
	if err := a.missionCombatInput(ctx, s, req); err != nil {
		return err
	}
	phase, _ := a.game.Snapshot().State["phase"].(string)
	// Resolved only for incidents; a lookup failure owns nothing.
	ownerKey := func() uint64 {
		key, err := a.ownerCharacterKey(ctx, s)
		if err != nil {
			return 0
		}
		return key
	}

	schema := req.Body
	var events []game.Event
	switch req.Kind {
	case SAIncident:
		x, err := DecodeStoryIncident(schema)
		if err != nil {
			return nil
		}
		if s.restorationSocket == 2 && (phase == "crash_site" || phase == "access_cosmodrome_network") && len(x.Events) == 1 && len(x.Arguments) == 0 {
			if report, err := DecodeGhostInteractionReport(x); err == nil && report.ownedBy(ownerKey()) {
				events = append(events, game.Event{ID: fmt.Sprintf("%s/incident/%d", phase, report.Event), Type: "interaction.evidence", Data: map[string]any{"incident": report.Event}})
			}
		}
		if s.restorationSocket == 1 && phase == "find_warp_drive" {
			owner, key, err := DecodeSensorIncident2665(x)
			if err == nil && key == bindings["dock_entry"] && owner != 0 && owner == ownerKey() {
				events = append(events, game.Event{ID: "dock/entry", Type: "sensor.signal", Data: map[string]any{"sensor": "dock_entry"}})
			}
		}
	case SAKind06:
		x, err := DecodeStorySense(schema)
		if err != nil {
			return nil
		}
		if phase == "find_warp_drive" && a.restorationCommittedNetworkAcknowledgment(s, x) {
			events = append(events, game.Event{ID: legacyEarthEventScope(a.game.Snapshot().State) + "network/target-acknowledged",
				Type: "restoration.network.target-acknowledged"})
		}
		if phase == "archon_combat" {
			archonEvents, err := a.restorationArchonSenseEvents(ctx, s, x, bindings)
			if err != nil {
				return err
			}
			events = append(events, archonEvents...)
		}
		var dockSenses map[committedSquadSenseKey]StorySenseRecord
		if phase == "dock_combat" {
			dockSenses = a.legacyEarthCommittedSquads(s, x, 104)
		}
		for recordIndex, r := range x.Records {
			if s.restorationSocket == 2 {
				ghost := r
				if phase == "access_cosmodrome_network" && r.Sensor == bindings["network"] {
					ghost.Sensor = bindings["ship"] // same complete interaction schema, distinct authored endpoint
				}
				if (phase == "crash_site" && r.Sensor == bindings["ship"] || phase == "access_cosmodrome_network" && r.Sensor == bindings["network"]) && restorationGhostSense(ghost) {
					events = append(events, game.Event{ID: fmt.Sprintf("%s/sense/%d", phase, r.Sequence), Type: "interaction.evidence", Data: map[string]any{"sensor": true}})
				}
			}
			if s.restorationSocket != 1 || r.Sensor.Variant != 1 || r.Sequence == 0 {
				continue
			}
			name := ""
			for id, key := range bindings {
				if r.Sensor == key {
					name = id
					break
				}
			}
			// Archon observations use the shared committed-generation fence.
			// A delayed clear from a previous support refill cannot clear its
			// replacement. The older Dock encounter contract stays unchanged.
			if phase == "archon_combat" && strings.HasPrefix(name, "archon_") {
				continue
			}
			if strings.HasPrefix(name, "dock_") {
				accepted, fresh := dockSenses[committedSquadSenseKey{r.Sensor, r.Sequence, recordIndex}]
				if !fresh {
					continue
				}
				r = accepted
			}
			state, ok := r.NativeFields[7]
			if name != "" && ok {
				events = append(events, game.Event{ID: fmt.Sprintf("group/%s/%d", name, r.Sequence), Type: "encounter.state", Data: map[string]any{"group": name, "state": state, "sequence": r.Sequence}})
			}
		}
	}
	for _, event := range events {
		event.ID = legacyEarthEventScope(a.game.Snapshot().State) + event.ID
		if event.Type == "interaction.evidence" {
			event.Data["atUnixMilli"] = time.Now().UnixMilli()
		}
		if event.Type == "encounter.state" {
			current, _ := a.game.Snapshot().State["phase"].(string)
			group, _ := event.Data["group"].(string)
			if !(current == "dock_combat" && strings.HasPrefix(group, "dock_") || current == "archon_combat" && strings.HasPrefix(group, "archon_")) {
				continue
			}
		}
		if err := a.game.Dispatch(ctx, event); err != nil {
			return err
		}
	}
	return a.drain(ctx)
}
