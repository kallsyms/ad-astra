package game

import _ "embed"

//go:embed scripts/a_kell_rising.js
var aKellRisingSource string

// AKellRisingDefinition reconstructs the Walker, nonlethal Skolas pursuit and
// finite defense. Vehicle/relic use does not stand in for encounter evidence.
func AKellRisingDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "a-kell-rising", Source: AuthoredStrikeScript(MustLoadScript("a_kell_rising.js", aKellRisingSource)),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"pikes", "pool", "walker", "skolas", "damage", "summit", "summit-clear", "ledge", "pit", "mesa"}},
			{Type: "encounter.activate", Names: []string{
				"presentation/landing_dialog",
				"presentation/tank_dialog",
				"presentation/tank_done_dialog",
				"presentation/skolas_intro_dialog",
				"presentation/mission_complete_dialog",
				"presentation/baby_exit_dialog",
				"presentation/dock_exit_dialog",
				"presentation/skolas_ambush_dialog",
				"presentation/skolas_flee_dialog",
				"presentation/cannon_dialog",
				"music/coves",
				"music/coves-stop",
				"music/deck",
				"music/deck-stop",
				"music/den",
				"music/den-defense",
				"music/den-stop",
				"coves-tunnel-restore",
				"pool-support-restore",
				"pool-after-walker-restore",
				"deck-restore",
				"pursuit-restore",
				"summit-clear-restore",
				"den-captains-restore",
				"defense-1-restore",
				"defense-2-restore",
				"defense-3-restore",
				"coves-approach",
				"walker",
				"walker-retired",
				"deck",
				"dock-approach",
				"skolas",
				"dock-flee",
				"pursuit",
				"summit-clear",
				"den-approach",
				"den-intro",
				"den-flee",
				"den-captains",
				"defense-1",
				"defense-2",
				"defense-3",
			}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"a-kell-rising"}},
			{Type: "strike.quest.credit", Names: []string{"a-kell-rising.complete"}},
			{Type: "activity.results", Names: []string{"a-kell-rising"}},
		},
	})
}
