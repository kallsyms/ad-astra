package game

import _ "embed"

//go:embed scripts/shield_brothers.js
var shieldBrothersSource string

// ShieldBrothersDefinition describes the ordinary Taken King strike.
func ShieldBrothersDefinition() Definition {
	return shieldBrothersDefinition(false)
}

// ShieldBrothersDirectorMusicDefinition enables the authored music selector
// for ordinary Director291 without changing the Chaperone policy.
func ShieldBrothersDirectorMusicDefinition() Definition {
	definition := ShieldBrothersDefinition()
	definition.Source = "var ShieldBrothersDirectorMusic = true;\n" + definition.Source
	definition.Commands = append(definition.Commands, CommandCapability{Type: "encounter.activate", Names: []string{
		"music/intro", "music/hold", "music/tank", "music/tank-defeated", "music/arena", "music/melee", "music/mortar", "music/joint", "music/complete", "music/silent",
		"music/restore-intro", "music/restore-hold", "music/restore-tank", "music/restore-tank-defeated", "music/restore-arena", "music/restore-melee", "music/restore-mortar", "music/restore-joint", "music/restore-complete", "music/restore-silent",
	}})
	return definition
}

// ShieldBrothersShotgunQuestDefinition credits each brother independently when
// the native applied-hit tags prove a shotgun final blow.
func ShieldBrothersShotgunQuestDefinition() Definition {
	return shieldBrothersDefinition(true)
}

func shieldBrothersDefinition(shotgunQuest bool) Definition {
	source := MustLoadScript("shield_brothers.js", shieldBrothersSource)
	if shotgunQuest {
		source = "(function(ctx) { (" + source + ")(ctx, {shotgunQuest:true}); })"
	}
	definition := Definition{Activity: "shield-brothers", Source: AuthoredStrikeScript(source), Commands: []CommandCapability{
		{Type: "objective.activate", Names: []string{"approach", "hold", "tank", "deck", "arena", "scan", "brothers"}},
		{Type: "encounter.activate", Names: []string{"presentation/arrival", "presentation/tracking", "presentation/tank", "presentation/tank-clear", "presentation/bridge", "presentation/core-approach", "presentation/munitions", "presentation/scan", "presentation/complete", "hold_approach", "tank", "tank_adds", "hold_open", "deck", "arena_initial",
			"scan_arm", "arena_reset", "melee", "melee_resume", "melee_retreat", "intermission_1",
			"mortar", "mortar_resume", "mortar_retreat", "intermission_2",
			"joint", "melee_empowered", "mortar_empowered", "finished"}},
		{Type: "activity.stats", Names: []string{"current"}},
		{Type: "strike.quest.credit", Names: []string{"shield.complete"}},
		{Type: "activity.complete", Names: []string{"shield-brothers"}},
		{Type: "activity.results", Names: []string{"shield-brothers"}},
	}}
	if shotgunQuest {
		definition.Commands = append(definition.Commands, CommandCapability{Type: "strike.quest.credit", Names: []string{"shield.valus-mauual", "shield.valus-tluurn"}})
	}
	return AuthoredStrikeDefinition(definition)
}
