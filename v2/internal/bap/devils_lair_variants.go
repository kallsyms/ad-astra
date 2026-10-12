package bap

// All installed Devils' Lair nodes select scenario80cb80a8. Preserve the
// accepted ordinary adapter and checkpoint behavior while giving each launch
// its own installed activity identity and level. Initializer overlays and
// category admission are applied by the shared installed-strike policy.
func devilsLairDefinitionFor(node int16, level uint8) activityDefinition {
	definition := builtinActivityDefinitions()[devilsLairActivity]
	installed := installedStrikeActivities[node]
	definition.Global.ActivityIndex = node
	definition.Global.ActivityIdentifier = installed.Identifier
	definition.EntryUnknown48 = installed.EntryCategory
	definition.MissionLevel = level
	if !installedStrikeMatchmakingAllowed(node) {
		// Private launches have no search roster. Use the same admitted
		// membership guard as the other strikes, without changing the accepted
		// ordinary launch or sharing a mutable checkpoint policy with it.
		checkpoints := *definition.Checkpoints
		checkpoints.Roster = checkpointAdmittedRoster
		definition.Checkpoints = &checkpoints
	}
	return definition
}
