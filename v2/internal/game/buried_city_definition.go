package game

import _ "embed"

//go:embed scripts/buried_city.js
var buriedCitySource string

// BuriedCityDefinition keeps the two real Ghost accesses, actual source
// passages, finite Cabal waves and current-life Major Centurion retirement.
// Ordinary195 is separate from its unsupported heroic196 alias.
func BuriedCityDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "buried-city", Source: AuthoredStrikeScript(MustLoadScript("buried_city.js", buriedCitySource)),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"city", "signal", "feed", "skyscraper", "ascend", "overwatch", "recon", "cabal", "machine"}},
			{Type: "encounter.activate", Names: []string{"recover-major", "presentation/seq_m_intro_s01", "presentation/seq_d_plains_lz_s01", "presentation/seq_d_downtown_travel_s01", "presentation/seq_d_downtown_travel_s02", "presentation/seq_d_downtown_obj_s01", "presentation/seq_d_downtown_to_atrium_s01", "presentation/seq_d_atrium_to_penthouse_s01", "presentation/seq_d_atrium_to_penthouse_sfx01", "presentation/seq_d_penthouse_travel_s01", "music", "music-stop", "retry/office", "retry/atrium", "retry/room-1", "retry/room-2", "retry/wave-1", "retry/wave-2", "retry/wave-3", "presentation/seq_d_downtown_obj_s02", "presentation/seq_d_penthouse_obj_s03", "travel", "refresh", "city", "signal", "feed", "office", "atrium", "overwatch", "recon", "room-1", "room-2", "wave-1", "wave-2", "wave-3", "await-major", "machine", "finished"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"buried-city"}},
			{Type: "activity.results", Names: []string{"buried-city"}},
		},
	})
}
