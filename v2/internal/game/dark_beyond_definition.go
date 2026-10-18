package game

import _ "embed"

//go:embed scripts/dark_beyond.js
var darkBeyondSource string

// Dark Beyond keeps authored interactions and cinematic retirement separate
// from the reconstructed finite combat waves. Installed zero-valued reward
// declarations do not authorize automatic item grants.
func DarkBeyondDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "dark-beyond", Source: AuthoredStrikeScript(darkBeyondSource),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"accelerator", "scan-accelerator", "defend", "moonbase", "temple", "guardian", "hive", "wizard", "ghost"}},
			{Type: "encounter.activate", Names: []string{"accelerator-residents", "defense-1", "defense-2", "accelerator-finished", "anchor-terminal", "dead-guardian", "temple-hive", "temple-court", "final-ghost", "cleanup"}},
			{Type: "cinematic.activate", Names: []string{"dark-beyond-dead-guardian"}},
			{Type: "strike.quest.credit", Names: []string{"dark-beyond.complete"}},
			{Type: "encounter.activate", Names: []string{"presentation/accelerator-scan", "presentation/anchor-scan", "presentation/ghost-detected", "presentation/finished", "presentation/startup-landing"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"dark-beyond"}},
			{Type: "activity.results", Names: []string{"dark-beyond"}},
		},
	})
}
