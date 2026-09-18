package bap

// June16 Restoration private Dock13 admission. Unlike the Lunar Complex,
// this recording goes directly from preload to state3 readiness.
func init() {
	for name, def := range map[string]selectedAccountBurstDef{
		"primary-preload": {conn: 2, frameOrder: 3509, context: 170, responseFrameOrder: 3510},
		"primary-ready":   {conn: 2, frameOrder: 3565, context: 177, responseFrameOrder: 3567},
		"primary-scene":   {conn: 2, frameOrder: 3615, context: 184, responseFrameOrder: 3640},
		"source-preload":  {conn: 3, frameOrder: 3507, context: 336, responseFrameOrder: 3515},
		"source-ready":    {conn: 3, frameOrder: 3563, context: 356, responseFrameOrder: 3571},
		"source-scene":    {conn: 3, frameOrder: 3614, context: 370, responseFrameOrder: 3631},
	} {
		def.name = "restoration-dock-" + name
		def.source = restorationFixtureSource
		selectedAccountFixtureDefs[def.name] = def
	}
}
