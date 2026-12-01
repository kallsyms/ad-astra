package bap

import "github.com/kallsyms/ad-astra/internal/bapwire"

var roiFallSelection = DirectorSelection{ActivityHash: 696672649, ActivityType: directorActivityTypeCinematic}

// Active 8180a004 names cinematic_fall and joins scenario 8180a016. Its sole
// declared movie is map 0/state 1; initial slice 1/default spawn are reconstructed
// from that unique scene. Playback and the client's next destination still need
// native observation. This film never emits a gameplay completion/quest fact.
var roiFallFilm = singleFilmCinematic{
	Catalog: "orbis56578_roi_cinematic_fall", Destination: "observatory_iron",
	Scene: "fall", Film: "fall", RetiredPrefix: "roi-fall",
	Movie: 0xda1dd0e8, SensorName: "cine_240_fal_phase.cine_240_fal._cinematic", Phase: 0x6376edf9,
	Entry: 1, FilmSlice: 1, MapBubble: 0,
	Global: singleFilmGlobal{
		ActivityIndex: 384, ActivityIdentifier: "cinematic_fall", BubbleCount: 2,
		PrimaryChecksum: 0x62e70883, WorldChecksum: 0xf656dbb7,
	},
}

func roiFallActivityDefinition() activityDefinition {
	definition := roiFallFilm.definition()
	definition.Build = bapwire.ClientBuildOrbis56578
	definition.Scenario = "cinematic_fall"
	return definition
}
