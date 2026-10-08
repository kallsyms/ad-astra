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

// ObjectState returns the family-4 interpretation without changing the legacy
// diagnostic JSON fields. Generation acknowledges authority, SelectedPlacement
// indexes the authored 80800406 array, and UsedPlacements records prior choices.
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
