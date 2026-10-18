package game

import _ "embed"

//go:embed scripts/coming_war.js
var comingWarSource string

// Coming War keeps the earned arena clear separate from escape, ship boarding,
// and the final authored cinematic. Unknown retail XP and loot are not grants.
func ComingWarDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "coming-war", Source: AuthoredStrikeScript(comingWarSource),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"infiltrate", "investigate", "survive", "escape", "ship"}},
			{Type: "encounter.activate", Names: []string{"approach", "survive", "escape", "airfield", "arena-finished", "presentation/base-entered", "presentation/abort"}},
			{Type: "cinematic.activate", Names: []string{"outro"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"coming-war"}},
			{Type: "strike.quest.credit", Names: []string{"coming-war.complete"}},
			{Type: "activity.results", Names: []string{"coming-war"}},
		},
	})
}
