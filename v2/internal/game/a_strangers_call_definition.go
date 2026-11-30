package game

import _ "embed"

//go:embed scripts/a_strangers_call.js
var aStrangersCallSource string

// AStrangersCallDefinition requires the two real console interactions, the
// conflux scan and three defenses before the authored outro.
func AStrangersCallDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "a-strangers-call", Source: AuthoredStrikeScript(MustLoadScript("a_strangers_call.js", aStrangersCallSource)),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"sensor_1", "sensor_2", "academy", "entry_clear", "conflux", "defense"}},
			{Type: "encounter.activate", Names: []string{"presentation/md_vn01_010_15", "presentation/md_vn01_010_70", "presentation/md_vn01_020_30", "presentation/md_vn01_010_60", "presentation/md_vn01_010_80", "presentation/md_vn01_020_60", "presentation_triggers", "retire_legacy_entry", "retire_first_defense", "music/intro", "music/approach", "music/defense", "music/final", "music/stop", "sensor_1", "sensor_2", "academy", "entry_clear", "conflux", "wave_1", "wave_2", "wave_3", "finished"}},
			{Type: "cinematic.activate", Names: []string{"outro"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"a-strangers-call"}},
			{Type: "strike.quest.credit", Names: []string{"a-strangers-call.complete"}},
			{Type: "activity.results", Names: []string{"a-strangers-call"}},
		},
	})
}
