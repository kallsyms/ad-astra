package game

import _ "embed"

//go:embed scripts/dust_palace.js
var dustPalaceSource string

func DustPalaceDefinition() Definition {
	definition := dustPalaceDefinition("dust-palace", MustLoadScript("dust_palace.js", dustPalaceSource))
	definition.Commands = append(definition.Commands, CommandCapability{Type: "encounter.activate", Names: []string{
		"presentation/arrival", "presentation/complete",
		"flayer-recover/arc-flayer", "flayer-recover/solar-flayer", "flayer-recover/void-flayer",
	}})
	return definition
}

// DustPalaceDirectorMusicDefinition adds the reconstructed music policy only
// for ordinary Director node301. Native playlists retain their authored timing.
func DustPalaceDirectorMusicDefinition() Definition {
	definition := DustPalaceDefinition()
	definition.Source = "var DustPalaceDirectorMusic = true;\n" + definition.Source
	definition.Commands = append(definition.Commands, CommandCapability{Type: "encounter.activate", Names: []string{
		"music/intro", "music/palace", "music/cortex", "music/flayers", "music/silent",
		"music/restore-intro", "music/restore-palace", "music/restore-cortex", "music/restore-flayers", "music/restore-silent",
		"music/restart-intro", "music/restart-palace", "music/restart-cortex", "music/restart-flayers",
	}})
	return definition
}

func dustPalaceDefinition(activity, source string) Definition {
	return AuthoredStrikeDefinition(Definition{Activity: activity, Source: AuthoredStrikeScript(source), Commands: []CommandCapability{
		{Type: "objective.activate", Names: []string{"reach-palace", "reach-overwatch", "reach-cortex", "console-1", "console-2", "console-3", "console-4", "clear-atrium", "clear-overwatch", "clear-cortex", "defense-1", "defense-2", "defense-3", "flayers"}},
		{Type: "encounter.activate", Names: []string{"palace-entrance", "console-1", "console-2", "console-3", "console-4", "clear-atrium", "clear-overwatch", "clear-cortex", "defense-1", "defense-2", "defense-3", "door-open-1", "door-open-2", "door-open-3", "flayers", "flayer-reinforcements-1", "flayer-reinforcements-2", "flayers-finished"}},
		{Type: "activity.stats", Names: []string{"current"}},
		{Type: "activity.complete", Names: []string{activity}},
		{Type: "activity.results", Names: []string{activity}},
	}})
}
