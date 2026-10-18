package game

import _ "embed"

//go:embed scripts/the_wakening.js
var theWakeningSource string

// TheWakeningDefinition uses installed source controllers and a finite ordinary
// guide reconstruction. Four repeated Waker identities produce one cohort proof;
// the separately unique Soul's native terminal ends the mission without Square.
func TheWakeningDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "the-wakening", Source: AuthoredStrikeScript(theWakeningSource),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"temple", "selection", "hall", "soul"}},
			{Type: "encounter.activate", Names: []string{"temple", "temple-open", "grave", "grave-open", "twist", "cave", "hall", "ogre", "wakers", "soul", "finished"}},
			{Type: "encounter.activate", Names: []string{"presentation/wakers", "presentation/crystal", "presentation/finished"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"the-wakening"}},
			{Type: "activity.results", Names: []string{"the-wakening"}},
		},
	})
}
