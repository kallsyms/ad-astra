package game

import _ "embed"

//go:embed scripts/nexus.js
var nexusSource string

// NexusDefinition describes the original PS3 strike. The later Aegis remake
// is a different encounter and is not an alias of this policy.
func NexusDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{Activity: "nexus", Source: AuthoredStrikeScript(MustLoadScript("nexus.js", nexusSource)), Commands: []CommandCapability{
		{Type: "objective.activate", Names: []string{"nexus_engineering", "nexus_servitors", "nexus_travel", "nexus_guards", "nexus_boss"}},
		{Type: "encounter.activate", Names: []string{"presentation/arrival", "presentation/servitors", "presentation/upper-open", "presentation/dig-site", "presentation/overlook", "presentation/boss-open", "presentation/complete", "nexus_engineering", "nexus_servitors_2", "nexus_engineering_clear", "nexus_dig_site", "nexus_guards", "nexus_boss", "nexus_recover_sekrion", "nexus_music_2", "nexus_music_4", "nexus_music_stop", "nexus_enforcer", "nexus_adds_1", "nexus_adds_2", "nexus_finished"}},
		{Type: "activity.stats", Names: []string{"current"}},
		{Type: "activity.complete", Names: []string{"nexus"}},
		{Type: "activity.results", Names: []string{"nexus"}},
	}})
}
