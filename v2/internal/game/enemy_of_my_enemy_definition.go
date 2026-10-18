package game

import _ "embed"

//go:embed scripts/enemy_of_my_enemy.js
var enemyOfMyEnemySource string

// EnemyOfMyEnemyDefinition keeps physical scans, finite encounter clears and
// the owned Echo terminal separate from installed quest eligibility.
func EnemyOfMyEnemyDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "enemy-of-my-enemy", Source: AuthoredStrikeScript(enemyOfMyEnemySource),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"weaken", "enter-hold", "hold", "terminal", "wall", "rupture", "first-statue", "other-statues", "approach", "contain", "echo"}},
			{Type: "encounter.activate", Names: []string{"hull", "hold", "scans", "doors", "contain", "echo", "echo-adds", "echo-finished",
				"presentation/terminal-scanned", "presentation/statue-1", "presentation/statue-2", "presentation/statue-3",
				"presentation/echo-arrived", "presentation/echo-defeated"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"enemy-of-my-enemy"}},
			{Type: "strike.quest.credit", Names: []string{"enemy-of-my-enemy.complete"}},
			{Type: "activity.results", Names: []string{"enemy-of-my-enemy"}},
		},
	})
}
