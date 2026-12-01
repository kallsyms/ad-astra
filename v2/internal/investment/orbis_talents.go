package investment

// These six base-class grids were joined to installed 56578 by public hash,
// then checked against the independent legacy node order, property/ability
// bindings and progression thresholds. No gear grid is qualified by this map.
// Regenerate the evidence with tools/ps4/talent_index.py.
func OrbisTalentIndices(publicGridHash uint32) (grid, progression int16, ok bool) {
	var indices struct{ grid, progression int16 }
	switch publicGridHash {
	case 1354605290:
		indices.grid, indices.progression = 130, 106
	case 4105408709:
		indices.grid, indices.progression = 131, 107
	case 4027063972:
		indices.grid, indices.progression = 132, 109
	case 1457455054:
		indices.grid, indices.progression = 133, 111
	case 329013260:
		indices.grid, indices.progression = 134, 113
	case 2164667995:
		indices.grid, indices.progression = 135, 114
	default:
		return 0, 0, false
	}
	return indices.grid, indices.progression, true
}
