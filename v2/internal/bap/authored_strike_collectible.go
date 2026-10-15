package bap

import "math"

// A collectible's target is not a normal device interaction token. Its
// installed object origin distinguishes placements which share that target.
// This path produces encounter input only; inventory awards remain transactional.
func validAuthoredStrikeCollectible(binding authoredStrikeBinding) bool {
	if binding.Collectible == nil || binding.Family != 4 || binding.sourceRole() != 1 ||
		binding.ReportRole != 0 || binding.InteractionToken != 0 || binding.Collectible.Target == 0 ||
		binding.Collectible.Target == EmptyDefinitionHash {
		return false
	}
	for _, coordinate := range binding.Collectible.Position {
		if math.IsNaN(float64(coordinate)) || math.IsInf(float64(coordinate), 0) {
			return false
		}
	}
	return true
}

func authoredStrikeCollectedObject(scene resolvedStrikeScene, authority map[StorySensorKey]missionSensorState, report CollectibleIncident, character uint64) (resolvedStrikeBinding, int32, bool) {
	if !report.ownedBy(character) || report.MapBubble*8 != scene.Index {
		return resolvedStrikeBinding{}, 0, false
	}
	var match resolvedStrikeBinding
	var generation int32
	count := 0
	for key, binding := range scene.bindings {
		placement := binding.Collectible
		if placement == nil || placement.Target != report.Target || !collectiblePositionMatches(placement.Position, report.Position) {
			continue
		}
		// Count matching placements even when disabled: overlapping sources
		// cannot become unambiguous merely because one has been retired.
		count++
		if object, owned := authority[key].(ObjectInitialState); owned && object.Enabled && object.Generation > 0 {
			match, generation = binding, object.Generation
		}
	}
	return match, generation, count == 1 && match.Collectible != nil
}
