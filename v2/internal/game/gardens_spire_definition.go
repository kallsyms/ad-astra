package game

import _ "embed"

//go:embed scripts/gardens_spire.js
var gardensSpireSource string

// GardensSpireDefinition retains four actual Ghost interactions, the Iron Line
// ambushes, legitimate passages and a current-life Primus retirement. Heroic198
// is unsupported. Roadside and bridge populations do not invent story gates.
func GardensSpireDefinition() Definition {
	encounters := []string{
		"travel", "refresh", "music", "music-stop", "presentation/startup-landing", "rubicon", "mesa", "tower", "gatehouse", "wall",
		"ambush-1", "ambush-2", "ambush-3", "post-gate", "gate", "exit", "warbase",
		"bridge", "bridge-top", "bridge-second", "preboss", "ascend", "wake", "primus", "boss-wave-a", "boss-wave-b", "boss-reinforce", "claim", "finished",
	}
	for _, name := range []string{
		"seq_d_o1_s01", "seq_d_o1_s03", "seq_d_o1_s06", "seq_d_o1_s07", "seq_d_o1_s08",
		"seq_d_o2_s01", "seq_d_o2_s02", "seq_d_o2_s065", "seq_d_o3_s01", "seq_d_o3_s03",
		"seq_d_o3_s04", "seq_d_o3_s06", "seq_d_o3_s07", "seq_d_o3_s08", "seq_d_o3_s12",
		"seq_music_ascent", "seq_wave_announce1", "seq_wave_announce2", "seq_wave_announce3",
	} {
		encounters = append(encounters, "presentation/"+name)
	}
	for _, name := range []string{"seq_wave_announce1", "seq_ogreroar_close", "seq_wave_announce_drop1", "seq_wave_announce_drop2"} {
		encounters = append(encounters, "presentation/warbase/"+name)
	}
	return AuthoredStrikeDefinition(Definition{
		Activity: "gardens-spire", Source: AuthoredStrikeScript(MustLoadScript("gardens_spire.js", gardensSpireSource)),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"rubicon", "mesa", "tower", "gatehouse", "wall", "ambush", "gate", "warbase", "preboss", "ascend", "wake", "primus", "claim"}},
			{Type: "encounter.activate", Names: encounters},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"gardens-spire"}},
			{Type: "activity.results", Names: []string{"gardens-spire"}},
		},
	})
}
