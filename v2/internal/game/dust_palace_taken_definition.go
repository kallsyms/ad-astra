package game

import _ "embed"

//go:embed scripts/dust_palace_taken.js
var dustPalaceTakenSource string

func DustPalaceTakenDefinition() Definition {
	definition := dustPalaceDefinition("dust-palace-taken", MustLoadScript("dust_palace_taken.js", dustPalaceTakenSource)+"\n"+MustLoadScript("dust_palace.js", dustPalaceSource))
	definition.Commands = append(definition.Commands, CommandCapability{Type: "encounter.activate", Names: []string{
		"vex-palace-entrance", "vex-defense-1", "vex-clear-atrium", "vex-defense-2", "vex-clear-overwatch", "vex-defense-3",
		"blight-cleared-office-0", "blight-cleared-office-1", "blight-cleared-office-miniboss",
		"blight-cleared-atrium-downstairs", "blight-cleared-atrium-0", "blight-cleared-atrium-1",
		"blight-cleared-atrium-support-0", "blight-cleared-atrium-support-1",
		"blight-cleared-penthouse-0", "blight-cleared-penthouse-1", "blight-cleared-penthouse-2",
		"blight-cleared-gate-0", "blight-cleared-gate-1", "blight-cleared-gate-2", "blight-cleared-gate-3",
	}})
	return definition
}
