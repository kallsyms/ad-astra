package game

import _ "embed"

//go:embed scripts/lost_to_light.js
var lostToLightSource string

// LostToLightDefinition reconstructs the ordinary escape. Baxx is weakened,
// the crystal is retrieved, and six held relic deposits open three doors.
// Optional room populations and the returned Taken Ogre are not kill gates.
func LostToLightDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "lost-to-light", Source: AuthoredStrikeScript(MustLoadScript("lost_to_light.js", lostToLightSource)),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"travel", "weaken", "crystal", "escape", "relic", "exit"}},
			{Type: "encounter.activate", Names: []string{"restore", "finished", "presentation/crystal", "presentation/door-1", "presentation/door-2", "presentation/door-3", "presentation/exit",
				"presentation/journal-arrival", "presentation/crystal-mission", "presentation/feeding-thrall", "presentation/baxx-weakened",
				"presentation/toland-journal", "presentation/surface-warning", "first-door-scan",
				"music/stopped", "music/grave", "music/arena", "music/third-door", "music/surface", "wave-restore",
				"wave/circle", "wave/grave-front", "wave/grave-middle", "wave/grave-rear", "wave/chamber-front", "wave/chamber-bridge", "wave/chamber-rear"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"lost-to-light"}},
			{Type: "strike.quest.credit", Names: []string{"lost-to-light.complete"}},
			{Type: "activity.results", Names: []string{"lost-to-light"}},
		},
	})
}
