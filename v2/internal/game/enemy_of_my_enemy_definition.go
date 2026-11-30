package game

import _ "embed"

//go:embed scripts/enemy_of_my_enemy.js
var enemyOfMyEnemySource string

// EnemyOfMyEnemyDefinition keeps physical scans, finite encounter clears and
// the owned Echo terminal separate from installed quest eligibility.
func EnemyOfMyEnemyDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "enemy-of-my-enemy", Source: AuthoredStrikeScript(MustLoadScript("enemy_of_my_enemy.js", enemyOfMyEnemySource)),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"weaken", "enter-hold", "hold", "terminal", "wall", "rupture", "first-statue", "other-statues", "approach", "contain", "enter-rupture", "echo"}},
			{Type: "encounter.activate", Names: []string{"hull", "hold", "scans", "doors", "contain", "echo", "echo-adds", "echo-finished",
				"presentation/terminal-scanned", "presentation/statue-1", "presentation/statue-2", "presentation/statue-3",
				"presentation/echo-arrived", "presentation/echo-defeated",
				"hull-restore", "hold-restore", "contain-restore", "echo-restore", "echo-adds-restore", "terminal-core", "terminal-core-restore",
				"population-restore", "population-retry", "echo-arrival-reset", "rupture-entry-arm",
				"wave/hull-hive", "wave/hull-reinforcements", "wave/hold-front", "wave/hold-floor", "wave/hold-catwalk", "wave/terminal-psions", "wave/mausoleum-battle", "wave/mausoleum-taken",
				"music/stopped", "music/arrival", "music/ship-battle", "music/hold", "music/wall-transition", "music/mausoleum", "music/statues", "music/rupture-battle", "music/ending",
				"presentation/boots-on-ground", "presentation/ship-approach", "presentation/cabal-falling-back", "presentation/enter-ship", "presentation/terminal-discovered",
				"presentation/cabal-team", "presentation/first-rupture", "presentation/statue-near", "presentation/rupture-opening", "presentation/thrall-spilling", "presentation/get-through", "presentation/rupture-repels"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"enemy-of-my-enemy"}},
			{Type: "strike.quest.credit", Names: []string{"enemy-of-my-enemy.complete"}},
			{Type: "activity.results", Names: []string{"enemy-of-my-enemy"}},
		},
	})
}
