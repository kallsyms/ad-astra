package bap

// The Normal inner shield (817a46ff) is a kind-1 type-4-only section. The
// outer layer (817a48c4) is kind 3 and has the higher processing priority.
// Both remain attached while the Guardian is meant to use charges. The
// separate invulnerability holder accepts no damage at all.
func roiRaidVosikShieldCommands(shielded, invulnerable bool) []storySensorCommand {
	filter := SensorReference{roiRaidVosikRegistry, 33, 146}
	boss := SensorReference{roiRaidVosikRegistry, 2, 10}
	var predicates []ObjectFilterPredicate
	if shielded || invulnerable {
		predicates = []ObjectFilterPredicate{ActorFilterPredicate{Actor: boss}}
	}
	commands := []storySensorCommand{primarySensorCommand(roiRaidVosikRegistry, "of_boss", 33,
		ObjectFilterState{Predicates: predicates})}
	for _, gate := range []struct {
		name    string
		enabled bool
	}{
		{"ho_inner_shield", shielded},
		{"ho_outer_shield", shielded},
		{"ho_invincibility", invulnerable},
	} {
		target := nullSensorReference()
		if gate.enabled {
			target = filter
		}
		commands = append(commands, primarySensorCommand(roiRaidVosikRegistry, gate.name, 24, HolderSensorState{Filter: target}))
	}
	return commands
}

// Called with the source session locked. The C06 record proves ownership of
// the map feedback path. The observed shield outcome also needs the exact
// installed filter/holders and their written authorities on that same source.
func (activity *activityInstance) roiRaidVosikSelectiveShieldPublished(session *Session, core *selectedAccountCore) bool {
	filter := SensorReference{roiRaidVosikRegistry, 33, 146}
	demand, published := activity.publishedStrikeCaptureAuthority(session, core, StorySensorKey{roiRaidVosikRegistry, 33, 146}).(ObjectFilterState)
	if !published || len(demand.Predicates) != 1 {
		return false
	}
	actor, exact := demand.Predicates[0].(ActorFilterPredicate)
	if !exact || actor != (ActorFilterPredicate{Actor: SensorReference{roiRaidVosikRegistry, 2, 10}}) {
		return false
	}
	for _, index := range [...]int{51, 53, 55} {
		wanted := filter
		if index == 55 {
			wanted = nullSensorReference()
		}
		holder, known := activity.publishedStrikeCaptureAuthority(session, core, StorySensorKey{roiRaidVosikRegistry, 24, index}).(HolderSensorState)
		if !known || holder != (HolderSensorState{Filter: wanted}) {
			return false
		}
	}
	return true
}
