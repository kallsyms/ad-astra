package bap

const (
	keyAwaitsMovie   uint32 = 0x4af77754
	keyAwaitsPhase   uint32 = 0xdaa4094e
	keyAwaitsSlice   int32  = 1
	keyAwaitsCatalog        = "key-awaits"
)

var keyAwaitsSelection = DirectorSelection{ActivityHash: 0xfcaa4806, ActivityType: directorActivityTypeCinematic}

// A Key Awaits is the installed cinematic requested after Eye of a Gate Lord.
// Its category and departure admission belong to the shared activity registry.
// This adapter owns only its declared film and subsequent lifetime publication.
// Map0/state1 owns the only declared F6 movie. The default spawn, initial load
// protocol and single-film phase ordinal are reconstructed until normal native
// admission qualifies them.
var keyAwaitsFilm = singleFilmCinematic{
	Catalog: keyAwaitsCatalog, Destination: "cinematic_queen",
	Scene: "queen", Film: "queen", RetiredPrefix: "key-awaits",
	Movie: keyAwaitsMovie, SensorName: "phase_cine.pf_117_que._cinematic", Phase: keyAwaitsPhase,
	Entry: keyAwaitsSlice, FilmSlice: keyAwaitsSlice, MapBubble: 0,
	Result: missionCinematicResultAfterRetirement,
	Global: singleFilmGlobal{ActivityIndex: 192, ActivityIdentifier: "act_cinematic_queen_102", BubbleCount: 3,
		PrimaryChecksum: 0xa3198561, WorldChecksum: 0x8a286828},
}

func keyAwaitsDefinition() activityDefinition { return keyAwaitsFilm.definition() }
