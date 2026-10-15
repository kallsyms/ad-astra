package game

import (
	_ "embed"
	"fmt"
	"time"
)

const ShadowCallDuration = 4 * time.Minute

//go:embed scripts/shadow_call.js
var shadowCallSource string

// The single retail deadline includes both the ascent and the three Wizards.
// Chest interaction alone is not completion and reconnect never renews time.
func ShadowCallDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "shadow-call", Source: AuthoredStrikeScript(fmt.Sprintf("var ShadowCallDurationMillis = %d;\n", ShadowCallDuration.Milliseconds()) + shadowCallSource),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"race", "failed", "complete"}},
			{Type: "encounter.activate", Names: []string{"current", "finished"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"shadow-call"}},
			{Type: "activity.results", Names: []string{"shadow-call"}},
		},
	})
}
