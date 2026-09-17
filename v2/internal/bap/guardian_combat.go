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

func init() {
	for name, rows := range map[string][]guardianRow{
		"divide-objective":        {{2250, 391}, {2250, 392}},
		"divide-introduction":     {{2263, 396}, {2266, 397}},
		"divide-entry":            {{2274, 398}, {2276, 399}, {2281, 400}},
		"divide-enemies":          {{2296, 404}, {2322, 406}, {2335, 407}, {2343, 410}, {2348, 411}, {2348, 412}, {2353, 413}},
		"divide-first-drop":       {{2337, 408}, {2339, 409}},
		"divide-first-unloaded":   {{2366, 414}},
		"divide-first-departure":  {{2378, 418}, {2380, 419}},
		"divide-second-drop":      {{2418, 424}},
		"divide-second-unloaded":  {{2451, 428}, {2458, 429}},
		"divide-second-departure": {{2463, 430}, {2465, 431}},
		"divide-reinforcements":   {{2695, 475}, {2700, 476}},
		"dock-objective":          {{2870, 508}, {2874, 509}, {2874, 510}, {2878, 511}, {2885, 512}},
		"dock-entry":              {{3060, 555}},
		"ship-objective":          {{3068, 559}, {3072, 560}},
		"dock-boss":               {{3085, 564}, {3088, 565}},
		"ship-cinematic":          {{3365, 633}, {3365, 634}, {3373, 636}},
		"ship-cinematic-ended":    {{3391, 639}},
		"ship-cinematic-retired":  {{3394, 640}},
		"ship-results":            {{3399, 641}, {3399, 642}},
		"ship-snapshot":           {{3344, 624}},
		"dock-reinforcements":     {{3129, 577}},
		"ship-ready":              {{3273, 602}, {3275, 603}, {3284, 604}, {3288, 605}, {3291, 606}, {3295, 608}},
		"weapon-acquired":         {{1208, 195}, {1219, 199}, {1219, 200}, {1219, 201}, {1234, 204}, {1238, 205}},
		"corridor-entry":          {{1305, 220}},
		"corridor-approach":       {{1323, 222}},
		"corridor-first-enemies":  {{1351, 229}},
		"corridor-second-enemies": {{1355, 230}},
		"corridor-third-enemies":  {{1467, 250}, {1469, 251}},
		"corridor-fourth-enemies": {{1515, 256}, {1517, 257}, {1520, 258}},
		"tripmine-approach":       {{1731, 296}},
		"tripmine-encounter":      {{1736, 297}, {1736, 298}, {1738, 299}, {1741, 300}, {1745, 301}, {1745, 302}, {1749, 303}, {1749, 304}},
		"tripmine-reinforcements": {{1820, 317}, {1823, 318}, {1829, 319}},
		"breach-exit-enemies":     {{1963, 337}, {1965, 338}, {1965, 339}, {1969, 340}},
		"breach-exit":             {{2180, 372}},
	} {
		guardianEffects[name] = rows
	}
}
