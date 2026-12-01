package bap

import "github.com/kallsyms/ad-astra/internal/bapwire"

var roiPeaceSelection = DirectorSelection{ActivityHash: 2839046506, ActivityType: directorActivityTypeCinematic}

// Installed root 8180a005 joins scenario 8180a01a. Its unique movie is in
// map 0/state 1; this initial insertion is reconstructed from the source scene.
// The DB result gate requires an earned Tomb receipt before granting the sword.
var roiPeaceFilm = singleFilmCinematic{
	Catalog: "orbis56578_roi_cinematic_peace", Destination: "observatory_iron",
	Scene: "peace", Film: "peace", RetiredPrefix: "roi-peace",
	Movie: 0xbadb6047, SensorName: "cine_250_pce_phase.cine_250_pce._cinematic", Phase: 0x57f87be7,
	Entry: 1, FilmSlice: 1, MapBubble: 0,
	Result: missionCinematicResultAfterRetirement,
	Global: singleFilmGlobal{
		ActivityIndex: 382, ActivityIdentifier: "cinematic_peace", BubbleCount: 2,
		PrimaryChecksum: 0x62e70883, WorldChecksum: 0xf656dbb7,
	},
}

func roiPeaceActivityDefinition() activityDefinition {
	definition := roiPeaceFilm.definition()
	definition.Build = bapwire.ClientBuildOrbis56578
	definition.Scenario = "cinematic_peace"
	return definition
}
