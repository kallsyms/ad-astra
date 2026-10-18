package game

import _ "embed"

//go:embed scripts/gardens_spire.js
var gardensSpireSource string

// GardensSpireDefinition retains four actual Ghost interactions, the Iron Line
// ambushes, legitimate passages and a current-life Primus retirement. Heroic198
// is unsupported. Roadside and bridge populations do not invent story gates.
func GardensSpireDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "gardens-spire", Source: AuthoredStrikeScript(gardensSpireSource),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"rubicon", "mesa", "tower", "gatehouse", "wall", "ambush", "gate", "warbase", "preboss", "ascend", "wake", "primus", "claim"}},
			{Type: "encounter.activate", Names: []string{"presentation/seq_d_o1_s08", "presentation/seq_d_o3_s08", "travel", "refresh", "rubicon", "mesa", "tower", "gatehouse", "wall", "ambush-1", "ambush-2", "ambush-3", "gate", "exit", "warbase", "bridge", "preboss", "ascend", "wake", "primus", "boss-wave-a", "boss-wave-b", "claim", "finished"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"gardens-spire"}},
			{Type: "activity.results", Names: []string{"gardens-spire"}},
		},
	})
}
