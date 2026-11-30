package game

import (
	_ "embed"
	"time"
)

// DevilsLairSoloWipeCountdown is the supported solo recovery policy. Retail
// July 27 displays 40 sensor ticks before its reload; this does not recover the
// retail party/all-dead predicate. BAP owns clock conversion and reload readiness.
const DevilsLairSoloWipeCountdown = 4 * time.Second

//go:embed scripts/devils_lair.js
var devilsLairSource string

const devilsLairDeathGuard = `function(state) {
    return state.ready && state.phase !== "mission_complete";
}`

// The older Lair controller freezes totals at mission_complete and rejects
// combat before its ready handshake; retain that policy for ambient statistics.
var DevilsLairScript = missionCommonScriptWithDeathGuard(devilsLairSource, devilsLairDeathGuard)

// DevilsLairDefinition grants named operations only. BAP owns scope/identity
// admission, native projection and rewards; the script cannot inject wire data.
func DevilsLairDefinition() Definition {
	return Definition{Activity: "devils-lair", Source: missionCommonScriptWithDeathGuard(MustLoadScript("devils_lair.js", devilsLairSource), devilsLairDeathGuard), Commands: []CommandCapability{
		{Type: "objective.activate", Names: []string{"devils_lair_reach_refinery", "devils_lair_barrier", "devils_lair_defend_barrier", "devils_lair_reach_blast", "devils_lair_walker", "devils_lair_reach_lair", "devils_lair_sepiks_guards", "devils_lair_sepiks"}},
		{Type: "objective.complete", Names: []string{"devils_lair_refinery_wave_1", "devils_lair_refinery_wave_2", "devils_lair_refinery_wave_3", "devils_lair_walker", "devils_lair_sepiks"}},
		{Type: "encounter.activate", Names: []string{"presentation/lair", "presentation/complete", "devils_lair_refinery_trash", "devils_lair_refinery_playfight", "devils_lair_refinery_alarm_stop", "devils_lair_refinery_music_2", "devils_lair_refinery_music_4", "devils_lair_music_walker_start", "devils_lair_music_walker_stop", "devils_lair_music_sepiks_start", "devils_lair_music_sepiks_stop", "devils_lair_refinery_1a", "devils_lair_refinery_1b", "devils_lair_refinery_1c", "devils_lair_refinery_2a", "devils_lair_refinery_2b", "devils_lair_refinery_3a", "devils_lair_refinery_3b", "devils_lair_refinery_3c", "devils_lair_refinery_3d", "devils_lair_refinery_3e", "devils_lair_walker", "devils_lair_walker_route_0", "devils_lair_walker_route_1", "devils_lair_walker_release", "devils_lair_walker_depart", "devils_lair_walker_depart_0", "devils_lair_walker_depart_1", "devils_lair_walker_support", "devils_lair_sepiks_guards", "devils_lair_sepiks", "devils_lair_sepiks_reinforcements_1", "devils_lair_sepiks_reinforcements_2"}},
		{Type: "activity.stats", Names: []string{"current"}},
		{Type: "activity.complete", Names: []string{"devils-lair"}},
		{Type: "activity.results", Names: []string{"devils-lair"}},
	}}
}
