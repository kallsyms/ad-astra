package bap

const strikeFixtureSource = "captures/ps3/analysis/20260914-strike-matchmaking/devils-lair-startup.jsonl"
const devilsRefineryFixtureSource = "captures/ps3/analysis/20260918-devils-lair/refinery-transition.jsonl"

func init() {

	for suffix, p := range map[string][3]int{
		"setup": {1738, 3, 0}, "heartbeat-1": {1752, 5, 0}, "heartbeat-2": {1755, 8, 0},
		"authority-2": {1804, 15, 0}, "authority-3": {1814, 17, 0}, "authority-4": {1850, 23, 0},
		"admission-peer": {1864, 25, 0}, "authority-5": {1869, 26, 0}, "member-7": {1877, 27, 0},
		"peer-confirm":     {1903, 30, 1904},
		"rocketyard-ready": {2086, 46, 2089}, "rocketyard-clear": {2163, 53, 2165},
		"handoff": {1907, 32, 0}, "member-9": {1925, 33, 0}, "sense-start": {1954, 35, 1963}, "player-ready": {2069, 45, 0},
	} {
		name := "strike-" + suffix
		selectedAccountFixtureDefs[name] = selectedAccountBurstDef{name: name, source: strikeFixtureSource, conn: 2, frameOrder: p[0], context: uint32(p[1]), responseFrameOrder: p[2]}
	}
	for suffix, p := range map[string][3]int{
		"secondary-setup": {1885, 3, 0}, "secondary-admission-peer": {1900, 6, 0},
		"secondary-init": {1909, 10, 0}, "secondary-member-3": {1951, 11, 0},
		"secondary-rocketyard-ready": {2083, 70, 2093}, "secondary-rocketyard-clear": {2168, 128, 2176},
		"secondary-sense-ready": {1964, 15, 1966}, "secondary-authority-18": {1976, 29, 1980}, "secondary-player-ready": {2070, 68, 0},
	} {
		name := "strike-" + suffix
		selectedAccountFixtureDefs[name] = selectedAccountBurstDef{name: name, source: strikeFixtureSource, conn: 3, frameOrder: p[0], context: uint32(p[1]), responseFrameOrder: p[2]}
	}
}

func init() {
	for name, def := range map[string]selectedAccountBurstDef{
		"devils-refinery-primary-preload": {conn: 2, frameOrder: 2240, context: 59, responseFrameOrder: 2242},
		"devils-refinery-primary-loaded":  {conn: 2, frameOrder: 2266, context: 62, responseFrameOrder: 2273},
		"devils-refinery-primary-ready":   {conn: 2, frameOrder: 2300, context: 65, responseFrameOrder: 2307},
		"devils-refinery-primary-scene":   {conn: 2, frameOrder: 2384, context: 73, responseFrameOrder: 2396},
		"devils-refinery-source-preload":  {conn: 3, frameOrder: 2238, context: 193, responseFrameOrder: 2248},
		"devils-refinery-source-loaded":   {conn: 3, frameOrder: 2267, context: 212, responseFrameOrder: 2271},
		"devils-refinery-source-ready":    {conn: 3, frameOrder: 2301, context: 237, responseFrameOrder: 2305},
		"devils-refinery-source-scene":    {conn: 3, frameOrder: 2375, context: 282, responseFrameOrder: 2386},
	} {
		def.name, def.source = name, devilsRefineryFixtureSource
		selectedAccountFixtureDefs[name] = def
	}
}

func init() {
	for name, def := range map[string]selectedAccountBurstDef{
		"mothyards-primary-source-setup":   {conn: 9, frameOrder: 44750, context: 3},
		"mothyards-secondary-source-setup": {conn: 10, frameOrder: 44880, context: 3},
		"mothyards-primary-prepare":        {conn: 9, frameOrder: 45250, context: 66, responseFrameOrder: 45252},
		"mothyards-secondary-prepare":      {conn: 10, frameOrder: 45251, context: 89, responseFrameOrder: 45266},
	} {
		def.name, def.source = name, restorationFixtureSource
		selectedAccountFixtureDefs[name] = def
	}
}

func init() {
	for name, def := range map[string]selectedAccountBurstDef{
		"mothyards-primary-peer":     {conn: 9, frameOrder: 45263, context: 68, responseFrameOrder: 45274},
		"mothyards-primary-ready":    {conn: 9, frameOrder: 45325, context: 71, responseFrameOrder: 45328},
		"mothyards-primary-member":   {conn: 9, frameOrder: 45334, context: 72, responseFrameOrder: 45337},
		"mothyards-secondary-peer":   {conn: 10, frameOrder: 45271, context: 94, responseFrameOrder: 45272},
		"mothyards-secondary-ready":  {conn: 10, frameOrder: 45326, context: 102, responseFrameOrder: 45330},
		"mothyards-secondary-member": {conn: 10, frameOrder: 45340, context: 103, responseFrameOrder: 45342},
		"mothyards-host-setup":       {conn: 11, frameOrder: 45292, context: 3},
		"mothyards-host-state":       {conn: 11, frameOrder: 45309, context: 6, responseFrameOrder: 45310},
		"mothyards-host-authorize":   {conn: 11, frameOrder: 45322, context: 8, responseFrameOrder: 45324},
		"mothyards-host-member-3":    {conn: 11, frameOrder: 45335, context: 9, responseFrameOrder: 45336},
		"mothyards-host-member-4":    {conn: 11, frameOrder: 45343, context: 10, responseFrameOrder: 45347},
	} {
		def.name, def.source = name, restorationFixtureSource
		selectedAccountFixtureDefs[name] = def
	}
}

func init() {
	for name, def := range map[string]selectedAccountBurstDef{
		"mothyards-primary-scene":   {conn: 9, frameOrder: 45453, context: 85, responseFrameOrder: 45455},
		"mothyards-secondary-scene": {conn: 10, frameOrder: 45456, context: 133, responseFrameOrder: 45458},
		"mothyards-host-scene":      {conn: 11, frameOrder: 45454, context: 22, responseFrameOrder: 45461},
	} {
		def.name, def.source = name, restorationFixtureSource
		selectedAccountFixtureDefs[name] = def
	}
}

func init() {
	for name, def := range map[string]selectedAccountBurstDef{
		"shore-primary-setup-source": {conn: 13, frameOrder: 54872, context: 3},
		"shore-source-setup-source":  {conn: 15, frameOrder: 55443, context: 3},
		"shore-primary-preload":      {conn: 13, frameOrder: 56317, context: 138, responseFrameOrder: 56319},
		"shore-source-preload":       {conn: 15, frameOrder: 56322, context: 235, responseFrameOrder: 56327},
		"shore-primary-empty-peer":   {conn: 13, frameOrder: 56347, context: 141, responseFrameOrder: 56352},
		"shore-source-empty-peer":    {conn: 15, frameOrder: 56348, context: 249, responseFrameOrder: 56353},
		"shore-primary-ready":        {conn: 13, frameOrder: 56390, context: 145, responseFrameOrder: 56392},
		"shore-source-ready":         {conn: 15, frameOrder: 56388, context: 280, responseFrameOrder: 56396},
		"shore-primary-peer":         {conn: 13, frameOrder: 56407, context: 147, responseFrameOrder: 56417},
		"shore-source-peer":          {conn: 15, frameOrder: 56409, context: 285, responseFrameOrder: 56414},
		"shore-primary-authorize":    {conn: 13, frameOrder: 56456, context: 150, responseFrameOrder: 56468},
		"shore-source-authorize":     {conn: 15, frameOrder: 56471, context: 300, responseFrameOrder: 56472},
		"shore-source-member":        {conn: 15, frameOrder: 56480, context: 301, responseFrameOrder: 56481},
		"shore-host-setup":           {conn: 16, frameOrder: 56436, context: 3},
		"shore-host-state":           {conn: 16, frameOrder: 56453, context: 6, responseFrameOrder: 56457},
		"shore-host-authorize":       {conn: 16, frameOrder: 56464, context: 8, responseFrameOrder: 56467},
		"shore-host-member-3":        {conn: 16, frameOrder: 56475, context: 9, responseFrameOrder: 56479},
		"shore-host-member-4":        {conn: 16, frameOrder: 56483, context: 10, responseFrameOrder: 56487},
		"shore-source-scene":         {conn: 15, frameOrder: 56539, context: 323, responseFrameOrder: 56541},
		"shore-host-scene":           {conn: 16, frameOrder: 56538, context: 16, responseFrameOrder: 56543},
	} {
		def.name, def.source = name, restorationFixtureSource
		selectedAccountFixtureDefs[name] = def
	}
}

const restorationFixtureSource = "captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl"
