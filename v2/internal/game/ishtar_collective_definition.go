package game

import _ "embed"

//go:embed scripts/ishtar_collective.js
var ishtarCollectiveSource string

// IshtarCollectiveDefinition preserves the authored core recovery gate. The
// source-qualified owned pickup releases Campus; kills alone cannot do so.
func IshtarCollectiveDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "ishtar-collective", Source: AuthoredStrikeScript(MustLoadScript("ishtar_collective.js", ishtarCollectiveSource)),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"cyclops", "collect_core", "campus", "clear_site", "analyze", "defense", "return_ghost"}},
			{Type: "encounter.activate", Names: []string{"presentation/seq_vn02_010_s010", "presentation/seq_vn02_010_s015", "presentation/seq_vn02_010_s024", "presentation/seq_vn02_020_s010", "presentation/seq_vn02_020_s020", "presentation/seq_vn02_020_s030", "presentation/seq_vn02_020_s040", "presentation/seq_vn02_020_s060", "presentation/seq_vn02_020_s065", "presentation/seq_vn02_020_s080", "music/defense", "music/stop", "cyclops", "collect_core", "campus", "clear_site", "analyze", "wave_1", "wave_2", "wave_3", "return_ghost", "finished"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"ishtar-collective"}},
			{Type: "activity.results", Names: []string{"ishtar-collective"}},
		},
	})
}
