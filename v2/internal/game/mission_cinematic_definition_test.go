package game

import "testing"

func TestDefinitionCinematicUsesExactNamedCapability(t *testing.T) {
	definition := Definition{Activity: "movie-policy", Source: `(function(ctx) {})`, Commands: []CommandCapability{
		{Type: "cinematic.activate", Names: []string{"installed-outro"}},
	}}
	authority, _, err := compileDefinition(definition)
	if err != nil {
		t.Fatal(err)
	}
	if err := authority.validate(Command{Type: "cinematic.activate", Objective: "installed-outro"}); err != nil {
		t.Fatal(err)
	}
	for _, command := range []Command{
		{Type: "cinematic.activate", Objective: "not-declared"},
		{Type: "cinematic.activate", Objective: "installed-outro", Amount: 1},
		{Type: "cinematic.activate", Objective: "installed-outro", DeadlineUnixMilli: 10},
	} {
		if err := authority.validate(command); err == nil {
			t.Fatal("movie command expanded trusted policy authority", command)
		}
	}
}
