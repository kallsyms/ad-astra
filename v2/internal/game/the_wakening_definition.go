package game

import _ "embed"

//go:embed scripts/the_wakening.js
var theWakeningSource string

// TheWakeningDefinition uses installed source controllers and a finite ordinary
// guide reconstruction. Four repeated Waker identities produce one cohort proof;
// the separately unique Soul's native terminal ends the mission without Square.
func TheWakeningDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "the-wakening", Source: AuthoredStrikeScript(MustLoadScript("the_wakening.js", theWakeningSource)),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"temple", "selection", "hall", "soul"}},
			{Type: "encounter.activate", Names: []string{"temple", "temple-open", "grave", "grave-open", "twist", "cave", "hall", "ogre", "wakers", "soul", "finished"}},
			{Type: "encounter.activate", Names: []string{"presentation/wakers", "presentation/crystal", "presentation/finished",
				"presentation/landing", "presentation/temple-near", "presentation/selection-near", "presentation/deck-near", "presentation/temple-roar"}},
			{Type: "encounter.activate", Names: []string{"temple-bowl", "temple-tube", "temple-floor", "routes-temple", "routes-chamber",
				"routes-route-6", "routes-grave", "routes-route-1", "routes-route-2", "routes-route-5", "routes-route-7", "routes-route-8", "routes-route-9", "routes-route-12", "routes-route-13", "routes-route-14"}},
			{Type: "encounter.activate", Names: []string{"restart/temple", "restart/temple-open", "restart/grave", "restart/grave-open",
				"restart/twist", "restart/cave", "restart/hall", "restart/ogre", "restart/wakers", "restart/soul", "recover/ogre", "recover/wakers", "recover/soul"}},
			{Type: "encounter.activate", Names: []string{"music/intro", "music/intro-stop", "music/launch-1", "music/launch-2",
				"music/selection-1", "music/selection-2", "music/selection-4", "music/stop"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"the-wakening"}},
			{Type: "activity.results", Names: []string{"the-wakening"}},
		},
	})
}
