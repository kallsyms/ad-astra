package bap

import (
	"fmt"
	"math"
	"strconv"
)

// A carry binding identifies one authored pickup and, when present, its
// holder-restricted interaction. Attachment reports authorize only these
// known carry resources.
type authoredStrikeCarryBinding struct {
	ID           string
	Scene        string
	Registry     uint32
	Object       string
	HolderFilter string
	Interaction  string
	RecoveryOnly bool // No deposit authority; current bound-death recovery still applies.
	Active       func(map[string]any) bool
	Consumed     func(map[string]any) bool // Earned deposit retires the attached pickup once.
}

func (activity *activityInstance) authoredStrikeCarryCommands(snapshot map[string]any, carries []authoredStrikeCarryBinding, scenes map[int32]resolvedStrikeScene, projected []storySensorCommand) ([]storySensorCommand, error) {
	projectsInteraction := false
	for _, carry := range carries {
		projectsInteraction = projectsInteraction || !carry.RecoveryOnly
	}
	if !projectsInteraction {
		return nil, nil
	}
	session := activity.sockets[0]
	if session == nil || session.closed.Load() {
		return nil, errStoryStreamPending
	}
	session.mu.Lock()
	defer session.mu.Unlock()
	core := session.selectedCore
	if core == nil {
		return nil, errStoryStreamPending
	}
	objects, _ := snapshot["objects"].(map[string]any)
	revisions, _ := snapshot["carryRevisions"].(map[string]any)
	var commands []storySensorCommand
	for _, scene := range scenes {
		if scene.ID != snapshot["scene"] {
			continue
		}
		definition, err := destinationPackageScene(core.Catalog, scene.Index)
		if err != nil {
			return nil, err
		}
		for _, carry := range carries {
			if carry.RecoveryOnly || carry.Scene != scene.ID {
				continue
			}
			var pickupKey StorySensorKey
			found := false
			for key, binding := range scene.bindings {
				if binding.ID == carry.ID && binding.sourceRole() == 1 && binding.Family == 4 &&
					binding.Registry == carry.Registry && binding.Name == carry.Object {
					pickupKey, found = key, true
				}
			}
			if !found {
				return nil, fmt.Errorf("carry %s has no matching pickup binding", carry.ID)
			}
			filterDefinition, err := definition.sensorNamed(fmt.Sprintf("%08x", carry.Registry), carry.HolderFilter, 33)
			if err != nil {
				return nil, err
			}
			filterKey, err := filterDefinition.sensorKey()
			if err != nil {
				return nil, err
			}
			interactionDefinition, err := definition.sensorNamed(fmt.Sprintf("%08x", carry.Registry), carry.Interaction, 4)
			if err != nil {
				return nil, err
			}
			interactionKey, err := interactionDefinition.sensorKey()
			if err != nil {
				return nil, err
			}
			witness, _ := objects[carry.ID].(map[string]any)
			active := snapshot["completed"] != true && snapshot["interrupted"] != true &&
				(carry.Active == nil || carry.Active(snapshot))
			player, held := authoredStrikeCarryPlayer(core, pickupKey, witness)
			held = held && active
			if carry.Consumed != nil && carry.Consumed(snapshot) {
				held = false
				if pickup, exists := core.MissionAuthority[pickupKey].(ObjectInitialState); exists && pickup.Enabled {
					// Disabling a managed pickup preserves its attached native entity.
					// Restart only an enabled consumed lifetime; the committed disabled
					// authority makes repeated projection idempotent.
					pickup.Enabled = false
					commands = append(commands, storySensorCommand{Role: 1, Registry: carry.Registry,
						Name: carry.Object, Family: 4, State: pickup, Restart: true})
				}
			}
			// Phase effects can retire the pickup in this same publication. They
			// cannot preserve authorization from its previously enabled lifetime.
			restore := false
			for _, command := range projected {
				if command.Role != 1 || command.Registry != carry.Registry {
					continue
				}
				if command.Name == carry.Object && command.Family == 4 {
					if object, ok := command.State.(ObjectInitialState); ok && (!object.Enabled || command.Restart) {
						held = false
					}
				}
				if command.Name == carry.HolderFilter && command.Family == 33 || command.Name == carry.Interaction && command.Family == 4 {
					restore = true
				}
			}
			priorFilter, _ := core.MissionAuthority[filterKey].(ObjectFilterState)
			priorInteraction, exists := core.MissionAuthority[interactionKey].(ObjectInitialState)
			if !exists {
				return nil, fmt.Errorf("carry %s has no interaction authority", carry.ID)
			}
			revision, _ := revisions[carry.ID].(float64)
			if revision < 0 || revision > math.MaxInt32 || math.Trunc(revision) != revision {
				return nil, fmt.Errorf("carry %s has invalid interaction revision", carry.ID)
			}
			nextInteraction, changed, err := carryInteractionAuthority(priorInteraction, priorFilter, filterKey, player, held, int32(revision))
			if err != nil {
				return nil, fmt.Errorf("carry %s: %w", carry.ID, err)
			}
			if !changed && !restore {
				continue
			}
			nextFilter := ObjectFilterState{}
			if held {
				nextFilter.Predicates = []ObjectFilterPredicate{PlayerSensorReferenceFilterPredicate{Player: player}}
			}
			commands = append(commands,
				storySensorCommand{Role: 1, Registry: carry.Registry, Name: carry.HolderFilter, Family: 33, State: nextFilter},
				storySensorCommand{Role: 1, Registry: carry.Registry, Name: carry.Interaction, Family: 4, State: nextInteraction})
		}
	}
	return commands, nil
}

func authoredStrikeCarryPlayer(core *selectedAccountCore, pickup StorySensorKey, witness map[string]any) (SensorReference, bool) {
	demand, ok := core.MissionAuthority[pickup].(ObjectInitialState)
	if !ok || !demand.Enabled || demand.Generation <= 0 || !core.ClientSceneInitialized ||
		witness["hasLiveEntity"] != true || witness["hasParent"] != true ||
		witness["generation"] != float64(demand.Generation) || witness["authorityGeneration"] != float64(demand.Generation) {
		return SensorReference{}, false
	}
	requests := 0
	for _, argument := range demand.Arguments {
		if argument.ReportBoundEntity {
			requests++
		}
	}
	key, _ := witness["parentCharacterKey"].(string)
	parent, err := strconv.ParseUint(key, 16, 64)
	if requests != 1 || len(key) != 16 || err != nil || parent == 0 {
		return SensorReference{}, false
	}
	player, found := authoredStrikePlayerReferences(core)[parent]
	reported, _ := witness["parentPlayerSensor"].(map[string]any)
	if !found || reported["registry"] != float64(player.Registry) ||
		reported["family"] != float64(player.Family) || reported["index"] != float64(player.Index) {
		return SensorReference{}, false
	}
	return player, true
}

func carryInteractionAuthority(prior ObjectInitialState, filter ObjectFilterState, key StorySensorKey, player SensorReference, held bool, revision int32) (ObjectInitialState, bool, error) {
	var argument *ObjectFilterArgument
	index := -1
	for i, item := range prior.Arguments {
		if item.Filter != nil {
			if argument != nil {
				return ObjectInitialState{}, false, fmt.Errorf("ambiguous interaction filter arguments")
			}
			argument, index = item.Filter, i
		}
	}
	matchingFilter := len(filter.Predicates) == 0 && !held
	if held && len(filter.Predicates) == 1 {
		predicate, ok := filter.Predicates[0].(PlayerSensorReferenceFilterPredicate)
		matchingFilter = ok && predicate.Operation == ObjectFilterInclude && predicate.Player == player
	}
	if argument != nil && (argument.Reference == nil || *argument.Reference != key) {
		return ObjectInitialState{}, false, fmt.Errorf("interaction references another holder filter")
	}
	if argument != nil && matchingFilter && prior.Enabled == held && !argument.Field3 && revision <= argument.Field2 {
		return prior, false, nil
	}
	next := prior
	if argument == nil {
		next = initialFilteredInteraction(key)
		index, argument = 0, next.Arguments[0].Filter
	} else {
		next.Arguments = append([]ObjectInitialArgument(nil), prior.Arguments...)
	}
	if revision <= argument.Field2 {
		// Generation or roster changes can revoke a witness without another
		// script event. The server still withdraws the issued acknowledgement.
		if argument.Field2 == math.MaxInt32 {
			return ObjectInitialState{}, false, fmt.Errorf("interaction revision exhausted")
		}
		revision = argument.Field2 + 1
	}
	updated := *argument
	updated.Field2, updated.Field3 = revision, false
	next.Arguments[index].Filter = &updated
	next.Enabled = held
	return next, true, nil
}
