package game

// RestorationDefinition grants only this mission's named adapter operations.
func RestorationDefinition() Definition {
	return Definition{Activity: "restoration", Source: AuthoredStrikeScript(MustLoadScript("restoration.js", restorationSource)), Commands: []CommandCapability{
		{Type: "objective.complete", Names: []string{"crash_site", "restoration_ship_scan", "restoration_network", "restoration_fallen"}},
		{Type: "objective.activate", Names: []string{"access_cosmodrome_network", "restoration_ship_scan_return", "restoration_warp_drive", "restoration_archon"}},
		{Type: "encounter.activate", Names: []string{"restoration_checkpoint_entry", "restoration_network_target_acknowledged", "restoration_dock_entry", "restoration_archon", "restoration_archon_wave",
			"restoration_archon_music_stop", "restoration_archon_reinforcements_1", "restoration_archon_reinforcements_2", "restoration_archon_reinforcements_retire",
			"restoration_archon_support_retire_4", "restoration_archon_support_retire_6", "restoration_archon_support_retire_8", "presentation/startup-landing"}},
		{Type: "activity.stats", Names: []string{"current"}},
		{Type: "activity.xp", Names: []string{"combat"}, MinAmount: 1, MaxAmount: 250},
		{Type: "activity.complete", Names: []string{"restoration"}},
		{Type: "activity.results", Names: []string{"restoration"}},
	}}
}
