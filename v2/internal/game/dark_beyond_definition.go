package game

import _ "embed"

//go:embed scripts/dark_beyond.js
var darkBeyondSource string

// Dark Beyond keeps authored interactions and cinematic retirement separate
// from the reconstructed finite combat waves. Installed zero-valued reward
// declarations do not authorize automatic item grants.
func DarkBeyondDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "dark-beyond", Source: AuthoredStrikeScript(MustLoadScript("dark_beyond.js", darkBeyondSource)),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"accelerator", "scan-accelerator", "defend", "moonbase", "temple", "guardian", "hive", "find-ghost", "wizard", "ghost"}},
			{Type: "encounter.activate", Names: []string{"accelerator-terminal", "accelerator-residents", "restore-accelerator-residents", "restore-defense-1", "restore-defense-2", "restore-temple-hive", "restore-temple-court", "music/accelerator/2", "music/accelerator/stop", "music/temple/2", "music/temple/8", "music/temple/64", "music/temple/stop", "defense-1", "defense-2", "accelerator-finished", "anchor-terminal", "dead-guardian", "temple-hive", "temple-court", "final-ghost", "cleanup"}},
			{Type: "cinematic.activate", Names: []string{"dark-beyond-dead-guardian"}},
			{Type: "strike.quest.credit", Names: []string{"dark-beyond.complete"}},
			{Type: "encounter.activate", Names: []string{"presentation/anchor-approach", "presentation/accelerator-near", "presentation/equipment-recent", "presentation/sparrow-linked", "presentation/colony-route", "presentation/hollow-ground", "presentation/temple-found", "presentation/guardian-found", "presentation/accelerator-scan", "presentation/anchor-scan", "presentation/ghost-detected", "presentation/finished", "presentation/startup-landing"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"dark-beyond"}},
			{Type: "activity.results", Names: []string{"dark-beyond"}},
		},
	})
}
