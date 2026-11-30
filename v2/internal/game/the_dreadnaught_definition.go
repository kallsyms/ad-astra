package game

import _ "embed"

//go:embed scripts/the_dreadnaught.js
var theDreadnaughtSource string

// The Dreadnaught requires three physical scans and current bound-core deaths,
// an owned beacon interaction, and the current Goliath terminal before outro.
func TheDreadnaughtDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "the-dreadnaught", Source: AuthoredStrikeScript(MustLoadScript("the_dreadnaught.js", theDreadnaughtSource)),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"infiltrate", "cores", "beacon", "tank"}},
			{Type: "encounter.activate", Names: []string{"infiltrate", "cores", "core-state", "beacon", "tank", "traversal", "tank-restore", "goliath-recover", "population-restore", "population-retry", "wave/caves", "wave/hall-intro", "wave/taken-cores", "wave/hull-brawl",
				"sound/core-destroyed", "sound/beacon-alarm", "music/stopped", "music/arrival", "music/infiltrate", "music/core-1", "music/core-2", "music/core-exit", "music/hull-travel", "music/beacon", "music/tank", "music/ending",
				"presentation/landing-briefing", "presentation/orb", "presentation/vanished-bridge", "presentation/hall-arrival", "presentation/weapon-shield", "presentation/hull-directions", "presentation/cabal-ship", "presentation/beacon-tank", "presentation/tank-defeated", "presentation/foothold", "presentation/core-1", "presentation/core-2", "presentation/core-3"}},
			{Type: "cinematic.activate", Names: []string{"dustoff"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"the-dreadnaught"}},
			{Type: "strike.quest.credit", Names: []string{"the-dreadnaught.complete"}},
			{Type: "activity.results", Names: []string{"the-dreadnaught"}},
		},
	})
}
