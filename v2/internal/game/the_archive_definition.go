package game

import _ "embed"

//go:embed scripts/the_archive.js
var theArchiveSource string

// TheArchiveDefinition keeps access, both conduit repairs and final extraction
// as actual interaction gates. Finite cohort quantities are reconstruction.
func TheArchiveDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "the-archive", Source: AuthoredStrikeScript(MustLoadScript("the_archive.js", theArchiveSource)),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"hall", "clear-hall", "access", "vault", "core", "defend", "repair-1", "repair-2", "clear-final", "extract"}},
			{Type: "encounter.activate", Names: []string{
				"presentation/seq_vn05_010_s010", "presentation/seq_vn05_010_s030", "presentation/seq_vn05_010_s060",
				"presentation/seq_vn05_020_s010", "presentation/seq_vn05_020_s020", "presentation/seq_vn05_020_s127",
				"presentation/seq_vn05_010_s070", "presentation/seq_vn05_020_s040", "presentation/seq_vn05_020_s070",
				"presentation/seq_vn05_020_s090", "presentation/seq_vn05_020_s100", "presentation/seq_vn05_020_s110", "presentation/seq_vn05_020_s130",
				"music/intro", "music/hall", "music/defense", "music/final", "music/stop", "presentation_triggers",
				"resume/hall", "resume/defense-1", "resume/defense-2", "resume/defense-3", "resume/defense-4", "resume/repair-1", "resume/repair-2",
				"restart/hall", "restart/defense-1", "restart/defense-2", "restart/defense-3", "restart/defense-4", "restart/repair-1", "restart/repair-2",
				"recover-actor/hall-captain", "recover-actor/vault-servitor", "recover-actor/vault-vandal-1", "recover-actor/vault-vandal-2",
				"hall", "access", "vault", "core", "defense-1", "defense-2", "defense-3", "defense-4", "repair-1", "repair-2", "extract", "finished",
			}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"the-archive"}},
			{Type: "activity.results", Names: []string{"the-archive"}},
		},
	})
}
