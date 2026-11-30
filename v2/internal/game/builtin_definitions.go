package game

// BuiltinDefinition returns a fresh copy of the compatibility definition for
// existing missions. New missions pass their own Definition to OpenDefinition;
// they do not need another activity branch in the JavaScript host.
func BuiltinDefinition(activity string) (Definition, bool) {
	d := Definition{Activity: activity}
	switch activity {
	case "crotas-end", "crotas-end-hard":
		d = CrotasEndDefinition(activity == "crotas-end-hard")
	case "devils-lair":
		d = DevilsLairDefinition()
	case "warmind":
		d = WarmindDefinition()
	case "restoration":
		d = RestorationDefinition()
	case "dark-within":
		d.Source = missionCommonScript(MustLoadScript("dark_within.js", darkWithinSource))
		d.Commands = []CommandCapability{
			{Type: "objective.activate", Names: []string{"dark_reach_skywatch", "dark_deploy_ghost", "dark_enter_hive", "dark_clear_hive"}},
			{Type: "objective.complete", Names: []string{"dark_hive"}},
			{Type: "encounter.activate", Names: []string{"dark_checkpoint_entry", "dark_lunar_47", "dark_lunar_48", "dark_lunar_49", "dark_lunar_50", "dark_lunar_51", "dark_lunar_52", "dark_lunar_53", "dark_lunar_54", "dark_lunar_55", "presentation/wizard-warning", "presentation/startup-landing"}},
			{Type: "activity.complete", Names: []string{"dark_within"}},
			{Type: "activity.results", Names: []string{"dark_within"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.xp", Names: []string{"combat"}, MinAmount: 1, MaxAmount: 200},
		}
	case "guardian-intro":
		d.Source = missionCommonScript(MustLoadScript("guardian.js", guardianSource))
		d.Commands = []CommandCapability{
			{Type: "guardian.effect", Names: []string{"ship-ready", "ship-results", "corridor-quota-finished", "dock-initial-quota-finished"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.xp", Names: []string{"combat"}, MinAmount: 1, MaxAmount: 200},
		}
	case "city-arrival":
		d.Source = `(function(ctx) {})`
	default:
		return Definition{}, false
	}
	return d, true
}
