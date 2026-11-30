package game

import (
	_ "embed"
	"fmt"
)

//go:embed scripts/echo_chamber.js
var echoChamberSource string

// EchoChamberBossWindowDurationMillis is reconstruction policy. Both the
// script deadline and the actor's finite native command derive from it; the
// native duration is quantized and does not establish exact retail timing.
const EchoChamberBossWindowDurationMillis = 20_000

// EchoChamberDefinition uses the installed ordinary strike's authored charge
// gates. The transport adapter separately owns native carrier authorization.
func EchoChamberDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "echo-chamber", Source: AuthoredStrikeScript(fmt.Sprintf(
			"var EchoBossWindowDurationMillis = %d;\n", EchoChamberBossWindowDurationMillis) + MustLoadScript("echo_chamber.js", echoChamberSource)),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"campus", "find_charge", "bring_charge", "steps", "tracker_door", "tracker", "arena", "disrupt", "boss"}},
			{Type: "encounter.activate", Names: []string{"presentation/arrival", "presentation/arc-source", "presentation/organic-vex", "presentation/ascent", "presentation/bridge", "presentation/capacitor", "presentation/first-deposit", "presentation/complete", "music", "campus", "charge_guards", "southern_charge", "southern_open", "steps", "north_charge", "north_open", "arena_initial", "initial_charge", "boss_summon", "boss", "boss_window", "boss_charge_delivered", "boss_charge_reset", "boss_initial_adds", "boss_pickup_adds_0", "boss_pickup_adds_1", "boss_pickup_adds_2", "boss_delivery_adds_0", "boss_delivery_adds_1", "boss_delivery_adds_2", "boss_adds_resume", "boss_wall_0", "boss_wall_1", "boss_walls_retire", "finished"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"echo-chamber"}},
			{Type: "activity.results", Names: []string{"echo-chamber"}},
		},
	})
}
