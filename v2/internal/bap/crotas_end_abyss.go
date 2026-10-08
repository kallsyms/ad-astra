package bap

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const crotasEndAbyssRegistry uint32 = 0xf72adf7f

// The four authored roaming groups each have two member categories: Thrall
// and Cursed Thrall. Their candidates are package data, not population counts.
// Five plus one is the current bounded population policy; the retail server's
// exact quota and replenishment delay are not present in the recovered catalog.
var crotasEndAbyssThrallGroups = [...]string{
	"abyss-thrall-0", "abyss-thrall-1", "abyss-thrall-2", "abyss-thrall-3",
}

func crotasEndAbyssEncounter(name string) ([]storySensorCommand, bool) {
	if name == "abyss-maze-knights" {
		// Config8108e08e names knights_0/knights_1 and binds policy rows0/1
		// to firing-area sets131/132 near the ninth/thirteenth lamps. Each
		// authored squad has one member category. One Knight per area is a
		// bounded reconstructed quota, not a count inferred from alternatives.
		commands := make([]storySensorCommand, 0, 2)
		for index := range 2 {
			commands = append(commands, storySensorCommand{Role: 1, Registry: crotasEndAbyssRegistry,
				Name: fmt.Sprintf("sq_knights[%d]", index), Family: 1, Restart: true,
				State: SquadSensorState{
					AIObjective:         resourcePointer(SensorReference{crotasEndAbyssRegistry, 3, 25}),
					DesiredMemberCounts: resourcePointer([]int16{1}),
					Unknown68:           resourcePointer(int32(index + 1)), ObjectiveAttachment: resourcePointer(int32(index)),
				}})
		}
		return commands, true
	}
	if commands, ok := crotasEndAbyssFinaleEncounter(name); ok {
		return commands, true
	}
	for index, group := range crotasEndAbyssThrallGroups {
		if name != group {
			continue
		}
		return []storySensorCommand{{Role: 1, Registry: crotasEndAbyssRegistry,
			Name: fmt.Sprintf("sq_thrall[%d]", index), Family: 1, Restart: true,
			State: SquadSensorState{
				AIObjective:         resourcePointer(SensorReference{crotasEndAbyssRegistry, 3, 23}),
				DesiredMemberCounts: resourcePointer([]int16{5, 1}),
			},
		}}, true
	}
	var selector, attachment int32
	switch name {
	case "abyss-grid-middle":
		selector, attachment = 2, 1
	case "abyss-grid-upper":
		selector, attachment = 1, 0
	default:
		return nil, false
	}
	// The authored grid names its routes lower/mid/upper. Route changes are
	// sparse authority updates: retain population, spawn seed and generation.
	// Replenishment likewise omits routing so a cleared group stays in its
	// current region rather than returning to the landing.
	commands := make([]storySensorCommand, 0, len(crotasEndAbyssThrallGroups))
	for index := range crotasEndAbyssThrallGroups {
		commands = append(commands, storySensorCommand{Role: 1, Registry: crotasEndAbyssRegistry,
			Name: fmt.Sprintf("sq_thrall[%d]", index), Family: 1,
			State: SquadSensorState{Unknown68: resourcePointer(selector), ObjectiveAttachment: resourcePointer(attachment)},
		})
	}
	return commands, true
}

type crotasEndAbyssRoute struct {
	selector, attachment int32
}

// Authored-name FNV1 hashes in obj_finale config8108e08d:
// finale=97690be0, ogres_nearside=e325ea9d, ogre_farside=f051e4e7.
// Selector is the hash-table slot; attachment is the policy-array row.
var (
	crotasEndAbyssFinaleRoute   = crotasEndAbyssRoute{4, 3}
	crotasEndAbyssNearOgreRoute = crotasEndAbyssRoute{2, 0}
	crotasEndAbyssFarOgreRoute  = crotasEndAbyssRoute{3, 1}
)

// The finale objective's policy rows come from config8108e08d. Population
// quotas remain reconstructed; member categories and route bindings are
// package data. Do not infer a quota from an alternatives-array length.
func crotasEndAbyssFinaleSquad(name string, counts []int16, route crotasEndAbyssRoute) storySensorCommand {
	return storySensorCommand{Role: 1, Registry: crotasEndAbyssRegistry, Name: name, Family: 1, Restart: true,
		State: SquadSensorState{
			AIObjective:         resourcePointer(SensorReference{crotasEndAbyssRegistry, 3, 24}),
			DesiredMemberCounts: resourcePointer(counts), Unknown68: resourcePointer(route.selector),
			ObjectiveAttachment: resourcePointer(route.attachment),
		}}
}

func crotasEndAbyssDevice(name string) storySensorCommand {
	return storySensorCommand{Role: 1, Registry: crotasEndAbyssRegistry, Name: name, Family: 4,
		State: ObjectInitialState{Enabled: true, Arguments: []ObjectInitialArgument{
			{Fields: &ObjectArgumentFields{Channel0Revision: 1, Channel0Target: 1, Channel2Revision: 1, Channel2Target: 1}},
		}}}
}

func crotasEndAbyssFinaleEncounter(name string) ([]storySensorCommand, bool) {
	const segmentPrefix = "abyss-bridge-segment-"
	if strings.HasPrefix(name, segmentPrefix) {
		index, err := strconv.Atoi(strings.TrimPrefix(name, segmentPrefix))
		if err != nil || index < 0 || index >= 7 {
			return nil, false
		}
		return []storySensorCommand{crotasEndAbyssDevice(fmt.Sprintf("finale_sigil.specops_abyss_bridge.o_bridge_segment[%d]", index))}, true
	}
	switch name {
	case "abyss-defense-thrall":
		return []storySensorCommand{crotasEndAbyssFinaleSquad("sq_thrall_bridge", []int16{5, 1}, crotasEndAbyssFinaleRoute)}, true
	case "abyss-defense-knights":
		return []storySensorCommand{crotasEndAbyssFinaleSquad("sq_knights_finale", []int16{2}, crotasEndAbyssFinaleRoute)}, true
	case "abyss-defense":
		commands := []storySensorCommand{
			crotasEndAbyssDevice("finale_sigil.o_sigil_controller"),
		}
		for _, group := range []string{"abyss-defense-thrall", "abyss-defense-knights"} {
			squad, _ := crotasEndAbyssFinaleEncounter(group)
			commands = append(commands, squad...)
		}
		// Existing roaming attackers follow the defense rather than respawning
		// back at the entrance. This publication does not reset their generation.
		for index := range crotasEndAbyssThrallGroups {
			commands = append(commands, storySensorCommand{Role: 1, Registry: crotasEndAbyssRegistry,
				Name: fmt.Sprintf("sq_thrall[%d]", index), Family: 1,
				State: SquadSensorState{AIObjective: resourcePointer(SensorReference{crotasEndAbyssRegistry, 3, 24}),
					Unknown68: resourcePointer(crotasEndAbyssFinaleRoute.selector), ObjectiveAttachment: resourcePointer(crotasEndAbyssFinaleRoute.attachment)}})
		}
		return commands, true
	case "abyss-ogres":
		return []storySensorCommand{crotasEndAbyssFinaleSquad("sq_ogres", []int16{2}, crotasEndAbyssNearOgreRoute)}, true
	case "abyss-path-clear":
		commands := []storySensorCommand{
			// Config8108e0d2 attaches the device controller8108eb53 and
			// binds it to the destination's abyss_door. Bridge geometry and
			// protection lights alone leave the far landing sealed.
			crotasEndAbyssDevice("o_door_device_controller"),
			crotasEndAbyssFinaleSquad("sq_ogre_farside", []int16{1}, crotasEndAbyssFarOgreRoute),
			crotasEndAbyssFinaleSquad("sq_thrall_bridge_farside", []int16{5, 1}, crotasEndAbyssFarOgreRoute),
		}
		// These are the same authored light entities as the landing protection,
		// not bridge devices. Keep the Darkness holder attached: pattern8108e111
		// must keep running to decrement stacks in their light and release its
		// movement restrictions. Detaching the holder does not unwind penalties
		// already applied by those subpatterns; see notes/crotas-end.md.
		for index := range 6 {
			commands = append(commands, storySensorCommand{Role: 1, Registry: crotasEndAbyssRegistry,
				Name: fmt.Sprintf("o_darkness_snare_protection_bridge[%d]", index), Family: 4,
				State: ObjectInitialState{Enabled: true}})
		}
		return commands, true
	default:
		return nil, false
	}
}

// The authored grid-level triggers describe deeper maze elevations. They must
// not gate the initial roaming population at the landing. Start it only after
// the primary's committed Abyss scene and its controller publication are ready.
// The common input path has already decoded the world update and checked the
// exact activity lease; a valid sense batch can retry after a delayed scene write.
func (a *activityInstance) crotasEndAbyssReady(ctx context.Context, s *Session) error {
	if s.restorationSocket != 1 || a.game == nil || a.game.Snapshot().State["phase"] != "abyss" {
		return nil
	}
	s.mu.Lock()
	core, wire := s.selectedCore, s.restorationWire()
	ready := core != nil && core.Role == SelectedAccountPrimaryStream &&
		wire.current != nil && wire.current.Index == 0 && wire.pendingScene == nil &&
		core.ClientSceneInitialized && core.VisitedScenes[0] &&
		core.PhaseScenes.observed && core.PhaseScenes.current.Index == 0 &&
		core.PhaseScenes.published == core.PhaseScenes.occurrence
	s.mu.Unlock()
	if !ready {
		return nil
	}
	if err := a.prepareCrotasEndChests(ctx); err != nil {
		return err
	}
	if err := a.game.Dispatch(ctx, game.Event{ID: a.crotasEndAttemptID("abyss-ready"), Type: "raid.abyss.entered"}); err != nil {
		return err
	}
	return a.drain(ctx)
}

func (a *activityInstance) crotasEndAbyssSense(ctx context.Context, s *Session, update StorySenseUpdate) error {
	s.mu.Lock()
	core, wire := s.selectedCore, s.restorationWire()
	valid := core != nil && core.Role == SelectedAccountPrimaryStream && wire.current != nil &&
		wire.current.Index == 0 && wire.pendingScene == nil
	s.mu.Unlock()
	if !valid {
		return nil
	}
	if err := a.crotasEndAbyssReady(ctx, s); err != nil {
		return err
	}
	for _, record := range update.Records {
		key := record.Sensor
		if key.Key != crotasEndAbyssRegistry || key.Variant != 1 || record.Sequence == 0 {
			continue
		}
		kind := "raid.abyss.squad"
		var group any
		switch {
		case key.Index >= 27 && key.Index <= 30:
			group = key.Index - 27
		case key.Index == 26:
			kind, group = "raid.abyss.defense-squad", "knights"
		case key.Index == 32:
			kind, group = "raid.abyss.defense-squad", "thrall"
		default:
			continue
		}
		data, ok := a.crotasEndSquadStateData(record)
		if !ok {
			continue
		}
		data["group"] = group
		if err := a.game.Dispatch(ctx, game.Event{ID: a.crotasEndObservationID(fmt.Sprintf("abyss/squad/%d/%d", key.Index, record.Sequence)),
			Type: kind, Data: data}); err != nil {
			return err
		}
	}
	return a.drain(ctx)
}
