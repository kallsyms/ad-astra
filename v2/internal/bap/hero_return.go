package bap

const (
	heroReturnMovie   uint32 = 0x5c6751f4
	heroReturnPhase   uint32 = 0x721afe96
	heroReturnSlice   int32  = 17
	heroReturnCatalog        = "heroes-return"
)

var heroReturnSelection = DirectorSelection{ActivityHash: 0x55173a82, ActivityType: directorActivityTypeCinematic}

// A Hero's Return is the installed cinematic requested after The Black Garden.
// Its category and departure admission belong to the shared activity registry.
// This adapter owns only its declared film and subsequent lifetime publication.
// Map2/state1 owns the only declared F6 movie. The default spawn and initial
// load protocol are reconstructed until native admission. The single-film
// phase ordinal0 is literal in its source phase array.
var heroReturnFilm = singleFilmCinematic{
	Catalog: heroReturnCatalog, Destination: "cinematic_trv",
	Scene: "end", Film: "end", RetiredPrefix: "heroes-return",
	Movie: heroReturnMovie, SensorName: "cine_123a_end_phase.cine_123a_end._cinematic", Phase: heroReturnPhase,
	Entry: heroReturnSlice, FilmSlice: heroReturnSlice, MapBubble: 2,
	Result: missionCinematicResultAfterRetirement,
	Global: singleFilmGlobal{ActivityIndex: 203, ActivityIdentifier: "cine_end", BubbleCount: 4,
		PrimaryChecksum: 0xa3198561, WorldChecksum: 0xd56dca6e},
}

func heroReturnDefinition() activityDefinition { return heroReturnFilm.definition() }
