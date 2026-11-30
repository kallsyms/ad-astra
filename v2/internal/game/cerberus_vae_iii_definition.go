package game

import _ "embed"

//go:embed scripts/cerberus_vae_iii.js
var cerberusVaeIIISource string

func CerberusVaeIIIDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{Activity: "cerberus-vae-iii", Source: AuthoredStrikeScript(MustLoadScript("cerberus_vae_iii.js", cerberusVaeIIISource)), Commands: []CommandCapability{
		{Type: "objective.activate", Names: []string{"garage", "outpost", "guards", "goliath", "land-tank", "valus"}},
		{Type: "encounter.activate", Names: []string{"presentation/arrival", "presentation/complete", "music/valus", "music/stop", "garage", "garage-finished", "iron-line", "first-guard", "remaining-guards", "restore-guards", "goliath", "land-tank", "valus", "valus-reinforcements-1", "valus-reinforcements-2", "valus-finished"}},
		{Type: "activity.stats", Names: []string{"current"}},
		{Type: "activity.complete", Names: []string{"cerberus-vae-iii"}},
		{Type: "activity.results", Names: []string{"cerberus-vae-iii"}},
	}})
}
