package game

import _ "embed"

//go:embed scripts/the_archive.js
var theArchiveSource string

// TheArchiveDefinition keeps access, both conduit repairs and final extraction
// as actual interaction gates. Finite cohort quantities are reconstruction.
func TheArchiveDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "the-archive", Source: AuthoredStrikeScript(theArchiveSource),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"hall", "clear-hall", "access", "vault", "core", "defend", "repair-1", "repair-2", "clear-final", "extract"}},
			{Type: "encounter.activate", Names: []string{"presentation/seq_vn05_010_s070", "presentation/seq_vn05_020_s040", "presentation/seq_vn05_020_s070", "presentation/seq_vn05_020_s090", "presentation/seq_vn05_020_s100", "presentation/seq_vn05_020_s110", "presentation/seq_vn05_020_s130", "hall", "access", "vault", "core", "defense-1", "defense-2", "defense-3", "defense-4", "repair-1", "repair-2", "extract", "finished"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"the-archive"}},
			{Type: "activity.results", Names: []string{"the-archive"}},
		},
	})
}
