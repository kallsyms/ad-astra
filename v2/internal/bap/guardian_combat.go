package bap

// May28's 52 kills reconcile to 1155 character XP before the500 completion
// bonus:37*20 +9*35 +5*10 +1*50. These are native incident tags, not weapon IDs.
func guardianCombatXP(in StoryIncident) int32 {
	kind, _, _ := classifyMissionCombat(in)
	if kind != "kill" {
		return 0
	}
	var amount int32
	matches := 0
	for _, tag := range in.Events {
		var value int32
		switch tag {
		case 2547:
			value = 20
		case 2633:
			value = 35
		case 658:
			value = 10
		case 2226:
			value = 50
		}
		if value != 0 {
			matches++
			amount = value
		}
	}
	if matches != 1 {
		return 0
	}
	return amount
}

// The May28 hardware mission supplies encounter activations after real
// player-volume incidents. These rows are opaque encounter commands, not
// prerecorded kills: their activation is tied to the live player's incident.
var guardianCombatEffects = map[StorySensorKey]string{
	{0xfc0e45a3, 29, 108}: "corridor-entry",
	{0xfc0e45a3, 29, 109}: "corridor-approach",
	{0xfc0e45a3, 29, 110}: "corridor-first-enemies",
	{0xfc0e45a3, 29, 118}: "corridor-second-enemies",
	{0xfc0e45a3, 29, 111}: "corridor-third-enemies",
	{0xfc0e45a3, 29, 112}: "corridor-fourth-enemies",
	{0xfc0e45a3, 29, 104}: "tripmine-approach",
	{0xfc0e45a3, 29, 115}: "tripmine-encounter",
	{0xfc0e45a3, 29, 116}: "tripmine-reinforcements",
	{0xfc0e45a3, 29, 106}: "breach-exit-enemies",
	{0xfc0e45a3, 29, 119}: "breach-exit",
	{0x992bb471, 29, 38}:  "divide-objective",
	{0x9243dffb, 29, 24}:  "divide-introduction",
	{0x9243dffb, 29, 29}:  "divide-entry",
	{0x9243dffb, 29, 30}:  "divide-enemies",
	{0x9243dffb, 29, 31}:  "divide-reinforcements",
	{0x992bb471, 29, 39}:  "dock-objective",
	{0x062dd95d, 29, 17}:  "dock-entry",
	{0x992bb471, 29, 41}:  "ship-objective",
	{0x062dd95d, 29, 16}:  "dock-boss",
}
