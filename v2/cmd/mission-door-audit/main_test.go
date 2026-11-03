package main

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/bap"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestAdapterOwnedFilmRequiresExactCanonicalInertCityDefinition(t *testing.T) {
	definition, ok := game.BuiltinDefinition("city-arrival")
	if !ok {
		t.Fatal("registered City definition missing")
	}
	policy := bap.OfflineMission{Kind: "city-arrival", Scope: "cinematic", Definition: definition}
	if !adapterOwnedFilm(policy) {
		t.Fatal("canonical inert City adapter boundary not recognized")
	}
	for _, change := range []func(*bap.OfflineMission){
		func(p *bap.OfflineMission) { p.Scope = "main_story" },
		func(p *bap.OfflineMission) { p.Kind = "guardian-intro" },
		func(p *bap.OfflineMission) {
			p.Definition.Source = `(function(ctx) { ctx.on("finish", function() {}); })`
		},
		func(p *bap.OfflineMission) {
			p.Definition.Commands = []game.CommandCapability{{Type: "activity.complete", Names: []string{"city-arrival"}}}
		},
		func(p *bap.OfflineMission) { p.Adapter.AuthoredBindings = true },
	} {
		changed := policy
		change(&changed)
		if adapterOwnedFilm(changed) {
			t.Fatal("noncanonical or script-owned policy borrowed City exemption")
		}
	}
}
