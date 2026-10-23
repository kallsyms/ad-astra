package bap

const (
	hangarStakesMovie   uint32 = 0x0329a724
	hangarStakesPhase   uint32 = 0x6859bd82
	hangarStakesSlice   int32  = 17
	hangarStakesCatalog        = "hangar-stakes"
)

var hangarStakesSelection = DirectorSelection{ActivityHash: 0x0f0a84cb, ActivityType: directorActivityTypeHangarCinematic}

// Hangar Stakes is the installed cinematic requested after Cayde's Stash.
// Its category and departure admission belong to the shared activity registry.
// This adapter owns only its declared film and subsequent lifetime publication.
// Map2/state1 owns the only declared F6 movie. Initial slice17, the default
// spawn and single-film ordinals were reconstructed, then qualified by the
// recorded automatic post-Cayde film/retirement/Orbit lifecycle. See captures/ps3/
// analysis/20261011-cayde-stash-completed-status-exit-continuation/
// native-automatic-hangar-and-orbit/independent-review.json. No City spawn is used.
var hangarStakesFilm = singleFilmCinematic{
	Catalog: hangarStakesCatalog, Destination: "tower",
	Scene: "hangar", Film: "hangar", RetiredPrefix: "hangar",
	Movie: hangarStakesMovie, SensorName: "cine_175_hng_phase.cine_175_hng._cinematic", Phase: hangarStakesPhase,
	Entry: hangarStakesSlice, FilmSlice: hangarStakesSlice, MapBubble: 2,
	Global: singleFilmGlobal{ActivityIndex: 226, ActivityIdentifier: "cine_hangar", BubbleCount: 4,
		PrimaryChecksum: 0xa3198561, WorldChecksum: 0xd56dca6e},
}

func hangarStakesDefinition() activityDefinition { return hangarStakesFilm.definition() }
