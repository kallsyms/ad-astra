package game

import _ "embed"

//go:embed scripts/cerberus_vae_iii_taken.js
var cerberusVaeIIITakenSource string

func CerberusVaeIIITakenDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{Activity: "cerberus-vae-iii-taken",
		Source: AuthoredStrikeScript(MustLoadScript("cerberus_vae_iii_taken.js", cerberusVaeIIITakenSource)), Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"garage", "outpost", "outpost-majors", "outpost-console", "arena-scan", "gate-lord", "land-tank", "valus"}},
			{Type: "encounter.activate", Names: []string{"garage", "garage-finished", "iron-line", "outpost-wave-1", "outpost-wave-2", "outpost-console", "outpost-console-finished", "arena-lure-1", "arena-lure-2", "arena-lure-3", "arena-wave-1", "arena-wave-2", "arena-wave-3", "gate-lord", "gate-lord-finished", "land-tank", "clear-arena", "valus", "valus-reinforcements-1", "valus-reinforcements-2", "valus-finished"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"cerberus-vae-iii-taken"}},
			{Type: "activity.results", Names: []string{"cerberus-vae-iii-taken"}},
		}})
}
