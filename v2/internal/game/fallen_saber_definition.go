package game

import (
	_ "embed"
	"fmt"
)

//go:embed scripts/fallen_saber.js
var fallenSaberSource string

// FallenSaberDownloadDurationMillis retains the existing guide-reconstructed
// occupied maximum defense budget. Retail shows 3:25, but neither the exact start
// duration nor all-player exit pauses are qualified. The native Warsat capture
// fraction has its own independent producer.
const FallenSaberDownloadDurationMillis = 205_000

func FallenSaberDefinition() Definition {
	return fallenSaberDefinition(false)
}

// FallenSaberSleeperQuestDefinition credits the owned quest objective joined
// to Director286. Weapon Frame rewards and the successor transition are unproved.
func FallenSaberSleeperQuestDefinition() Definition {
	return fallenSaberDefinition(true)
}

func fallenSaberDefinition(sleeperQuest bool) Definition {
	source := MustLoadScript("fallen_saber.js", fallenSaberSource)
	if sleeperQuest {
		source = "(function(ctx) { (" + source + ")(ctx, {sleeperQuest:true}); })"
	}
	source = fmt.Sprintf("var FallenSaberDownloadDurationMillis = %d;\n", FallenSaberDownloadDurationMillis) + source
	encounters := []string{"presentation/arrival", "presentation/warsat-access", "presentation/boss-intro", "presentation/complete", "warsat_retry", "warsat_wave_1", "warsat_wave_2", "warsat_wave_3", "bunker_defense", "arc_hall", "arena_guards", "saber", "boss_phase_1", "boss_phase_2"}
	if !sleeperQuest {
		encounters = append(encounters, "music-state")
	}
	definition := Definition{Activity: "fallen-saber", Source: AuthoredStrikeScript(source), Commands: []CommandCapability{
		{Type: "objective.activate", Names: []string{"approach", "warsat_deploy", "warsat", "shore_scan", "reach_bunker", "bunker", "coolant", "carry", "arena", "saber"}},
		{Type: "objective.complete", Names: []string{"warsat", "shore_scan", "bunker", "coolant", "carry", "saber"}},
		{Type: "encounter.activate", Names: encounters},
		{Type: "activity.stats", Names: []string{"current"}},
		{Type: "strike.quest.credit", Names: []string{"saber.complete"}},
		{Type: "activity.complete", Names: []string{"fallen-saber"}},
		{Type: "activity.results", Names: []string{"fallen-saber"}},
	}}
	if sleeperQuest {
		definition.Commands = append(definition.Commands, CommandCapability{Type: "strike.quest.credit", Names: []string{"saber.sleeper"}})
	}
	return AuthoredStrikeDefinition(definition)
}
