package game

import _ "embed"

//go:embed scripts/sunless_cell.js
var sunlessCellSource string

// SunlessCellDefinition is the ordinary Taken King strike.
func SunlessCellDefinition() Definition {
	return sunlessCellDefinition(false)
}

// SunlessCellSwordQuestDefinition admits the three authored Wardens and credits
// their matching quest only after a real Warden-then-Darkblade kill within 30 seconds.
func SunlessCellSwordQuestDefinition() Definition {
	return sunlessCellDefinition(true)
}

func sunlessCellDefinition(swordQuest bool) Definition {
	source := MustLoadScript("sunless_cell.js", sunlessCellSource)
	if swordQuest {
		source = "(function(ctx) { (" + source + ")(ctx, {swordQuest:true}); })"
	}
	definition := Definition{Activity: "sunless-cell", Source: AuthoredStrikeScript(source), Commands: []CommandCapability{
		{Type: "objective.activate", Names: []string{"approach", "asylum", "runes", "defense", "crypts", "cell_intro", "darkblade"}},
		{Type: "encounter.activate", Names: []string{"presentation/arrival", "presentation/runes", "presentation/first-battery", "presentation/crypts-entry", "presentation/crypts-banter", "presentation/cell", "presentation/complete", "founts", "founts_reset", "founts_open", "asylum_initial", "asylum_guards", "runes_arm", "rune_left", "rune_right", "runes_complete",
			"wave_1", "wave_2", "wave_3", "wave_4", "asylum_open", "after_door", "shriekers", "bridge", "cell_reset",
			"darkblade", "boss_adds_1", "boss_adds_2", "boss_adds_3", "enrage", "finished"}},
		{Type: "activity.stats", Names: []string{"current"}},
		{Type: "strike.quest.credit", Names: []string{"sunless.complete"}},
		{Type: "activity.complete", Names: []string{"sunless-cell"}},
		{Type: "activity.results", Names: []string{"sunless-cell"}},
	}}
	if swordQuest {
		definition.Commands = append(definition.Commands,
			CommandCapability{Type: "encounter.activate", Names: []string{"warden_0", "warden_1", "warden_2", "warden_retire_0", "warden_retire_1", "warden_retire_2", "wardens_reset"}},
			CommandCapability{Type: "strike.quest.credit", Names: []string{"sunless.arc", "sunless.void", "sunless.solar"}})
	} else {
		definition.Commands = append(definition.Commands,
			CommandCapability{Type: "encounter.activate", Names: []string{"music/arrival", "music/combat", "music/defense-final", "music/boss", "music/victory", "music/stop", "recover_darkblade"}})
	}
	return AuthoredStrikeDefinition(definition)
}
