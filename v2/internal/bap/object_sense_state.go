package bap

// ObjectSenseState names the family-4 sensed header (80800387). Native
// 0021546c publishes this state from the object controller at +0x1f0.
type ObjectSenseState struct {
	Generation        int32
	HasLiveEntity     bool
	SelectedPlacement int32
	UsedPlacements    [2]uint32
	Values            []StoryValue
}

// ObjectBoundEntitySenseState is80800478 (native root011a79b8). Native0021546c
// reports whether the bound entity has an attachment parent at entity+2c,
// then resolves that direct parent through00136e58 to a player character key.
// A non-player parent has HasParent=true and ParentCharacterKey=0.
// Presence is useful independently: the getter emits this requested value only
// for a valid, nonremoved bound entity, including a bound dead entity. A parent
// is not generally a carrier; charge policy must also identify the carry object.
type ObjectBoundEntitySenseState struct {
	HasParent          bool   `json:"has_parent"`
	ParentCharacterKey uint64 `json:"parent_character_key"`
}

func (s ObjectSenseState) BoundEntity() (ObjectBoundEntitySenseState, bool) {
	var out ObjectBoundEntitySenseState
	found := false
	for _, value := range s.Values {
		if value.Schema != 0x80800478 {
			continue
		}
		if found || value.BoundEntity == nil || len(value.Integers) != 0 || len(value.Reals) != 0 || value.Unknown0CQuantized != nil {
			return ObjectBoundEntitySenseState{}, false
		}
		out, found = *value.BoundEntity, true
	}
	return out, found
}

// ObjectInteractionSenseState is dynamic value 80802021. Native component
// 808028db emits Active from runtime+0x1c6 and its accepted interaction-state
// revision from +0x1c8 (00c8273c). The updater 00c8261c accepts a strictly newer
// supplied sensed entry before applying a strictly newer authority 80802140.
// Real interaction changes Active through 00c82594/00c82424 and increments a
// separate +0x1d0 word. Matching Revision alone does not prove player input.
type ObjectInteractionSenseState struct {
	Active   bool
	Revision int32
}

// Interaction distinguishes an explicitly inactive value from an omitted
// dynamic component. An absent value must not erase an earlier observation.
func (s ObjectSenseState) Interaction() (ObjectInteractionSenseState, bool) {
	var out ObjectInteractionSenseState
	found := false
	for _, value := range s.Values {
		if value.Schema != 0x80802021 {
			continue
		}
		if found || len(value.Integers) != 1 || len(value.Reals) != 0 || value.Unknown0CQuantized != nil || value.BoundEntity != nil {
			return ObjectInteractionSenseState{}, false
		}
		out = ObjectInteractionSenseState{Active: value.Bool, Revision: value.Integers[0]}
		found = true
	}
	return out, found
}

// ObjectState returns the family-4 interpretation without changing the legacy
// diagnostic JSON fields. Generation acknowledges authority, SelectedPlacement
// indexes the authored 80800406 array. UsedPlacements marks successful selections,
// including the current placement.
// HasLiveEntity requires a valid, non-removed entity and a clear native damage
// death bit (004319b8). The damage lifecycle sets that bit through 0043b620;
// 0021546c also reports false for a missing entity. A transition to false alone
// therefore does not establish combat destruction: server removal and native
// lifecycle changes can also remove an entity. This is not a kill counter or
// a standalone death notification.
func (r StorySenseRecord) ObjectState() (ObjectSenseState, bool) {
	if r.Sensor.Variant != 4 {
		return ObjectSenseState{}, false
	}
	return ObjectSenseState{
		Generation:        r.State,
		HasLiveEntity:     r.Enabled,
		SelectedPlacement: r.Counter,
		UsedPlacements:    r.Words,
		Values:            r.Values,
	}, true
}
