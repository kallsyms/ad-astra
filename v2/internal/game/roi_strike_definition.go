package game

import _ "embed"

//go:embed scripts/roi_wretched_eye.js
var roiWretchedEyeSource string

// WretchedEyeDefinition reconstructs the ordinary 1.33 strike. Its population
// schedule and choice of node locations are preservation policy; the adapter
// supplies the installed controllers and verifies their native observations.
func WretchedEyeDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "wretched-eye",
		Source:   AuthoredStrikeScript(MustLoadScript("roi_wretched_eye.js", roiWretchedEyeSource)),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"approach", "bunker-nodes", "midboss", "silos", "silo-nodes", "boss-room", "scan", "kovik"}},
			{Type: "encounter.activate", Names: []string{"bridge", "bunker-outside", "silo-main", "silo-side", "boss-guards", "restore-bunker", "restore-silos", "rearm-bunker-nodes", "rearm-silo-nodes", "bunker-inside", "midboss", "arm-scan", "boss", "boss-wave-1", "boss-wave-2", "boss-wave-3", "boss-route-2", "boss-route-3", "boss-route-4", "ogre-enrage", "finished", "hoard", "hoard-publish"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"wretched-eye"}},
			{Type: "activity.results", Names: []string{"wretched-eye"}},
		},
	})
}
