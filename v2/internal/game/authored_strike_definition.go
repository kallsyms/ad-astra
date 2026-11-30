package game

import (
	_ "embed"
	"strings"
)

//go:embed scripts/authored_strike.js
var authoredStrikeCommonSource string

// AuthoredStrikeScript shares observation bookkeeping without choosing which
// scene, interaction, population or boss state advances an encounter.
func AuthoredStrikeScript(source string) string {
	// Sources may declare variant policy before their final binder expression.
	// Keep those declarations in the wrapper, then invoke that binder once.
	source = strings.TrimSuffix(strings.TrimSpace(source), ";")
	return missionCommonScript(MustLoadScript("authored_strike.js", authoredStrikeCommonSource) + `
(function(ctx) {
    ctx.on("strike.actor.availability", function(event) {
        AuthoredStrikeCommon.recordActorAvailability(ctx.state,event);
    });
    ctx.on("strike.actor.cohort.recovery-required", function(event) {
        AuthoredStrikeCommon.recordCohortRecovery(ctx.state,event);
    });
    ctx.on("player.respawned", function(event) {
        AuthoredStrikeCommon.recoverCancelledCohorts(ctx,event || {});
    });
    ctx.on("strike.actor.destroyed", function(event) {
        AuthoredStrikeCommon.observeDestruction(ctx.state, event);
    });
` + source + `
(ctx);
})`)
}

// AuthoredStrikeDefinition grants common cohort cleanup and carry refreshes.
// The adapter requires current native witnesses for its declared controllers;
// scripts cannot name arbitrary wire resources.
func AuthoredStrikeDefinition(definition Definition) Definition {
	definition.Commands = append([]CommandCapability{{Type: "encounter.activate", Names: []string{"strike.retire-cleared", "strike.carry.changed", "strike.carry.recover", "strike.cohort.recover"}}}, definition.Commands...)
	return definition
}
