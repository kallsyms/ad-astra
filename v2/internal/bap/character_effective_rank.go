package bap

// characterEffectiveRank projects 80801855.2 independently of the ordinary
// fractional character level at .1. Hardware samples and reconstruction limits
// are recorded in testdata/research/ps3/analysis/20261015-sleeper/
// character-effective-rank.json. The persisted Light is already an integer;
// captured fractional Light values use their integer part for this calculation.
func characterEffectiveRank(fractionalLevel float32, light int) float32 {
	lightRank := float32(light) / 5
	if light > 200 {
		lightRank = 20 + float32(light)/10
	}
	return max(fractionalLevel, lightRank)
}
