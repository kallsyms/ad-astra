package bap

// July29 hardware connections2/3: Rocketyard -> private Refinery. The
// existing private transition state machine owns live masks and generations;
// only the native membership and first-entry scene serializers are retained.
const devilsRefineryFixtureSource = "captures/ps3/analysis/20260918-devils-lair/refinery-transition.jsonl"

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
