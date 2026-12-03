package bap

// Installed ho_fallen_shield selects 8179ee93, whose shield section has
// vitality 15,600, default scale 0 and one category 4 scale 1 rule. Invincibility
// selects 80aafafd: priority 99 shield, default scale 0, no accepting rules.
// The normalized named metadata and profiles are retained independently in
// roi-raid-foundry-operands.json. Category4 is not named a charge producer.
func roiRaidFoundryBossGates(shielded, invulnerable bool) []storySensorCommand {
	var predicates []ObjectFilterPredicate
	if shielded || invulnerable {
		predicates = []ObjectFilterPredicate{ActorFilterPredicate{Actor: SensorReference{roiRaidFoundryRegistry, 2, 50}}}
	}
	commands := []storySensorCommand{primarySensorCommand(roiRaidFoundryRegistry, "of_boss", 33,
		ObjectFilterState{Predicates: predicates})}
	for _, gate := range []struct {
		Name    string
		Enabled bool
	}{
		{"ho_fallen_shield", shielded}, {"ho_invincibility", invulnerable},
	} {
		filter := nullSensorReference()
		if gate.Enabled {
			filter = SensorReference{roiRaidFoundryRegistry, 33, 86}
		}
		commands = append(commands, primarySensorCommand(roiRaidFoundryRegistry, gate.Name, 24,
			HolderSensorState{Filter: filter}))
	}
	return commands
}
