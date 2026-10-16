package bap

const (
	speakerMovie   uint32 = 0x796b3b8c
	speakerPhase   uint32 = 0xb2b6296f
	speakerEntry   int32  = 8
	speakerSlice   int32  = 1
	speakerCatalog        = "speaker"
)

var speakerSelection = DirectorSelection{ActivityHash: 0xd8b2ad53, ActivityType: directorActivityTypeCinematic}

// The Speaker has its own installed cinematic_trv scenario and movie. Retail
// publishes the activity result before playback; the quest decision belongs
// to that whole result write rather than a fabricated Tower NPC action.
var speakerFilm = singleFilmCinematic{
	Catalog: speakerCatalog, Destination: "cinematic_trv",
	Scene: "entry", Film: "speaker", RetiredPrefix: "speaker",
	Movie: speakerMovie, SensorName: "cine_108_spk_phase.cine_108_spk._cinematic", Phase: speakerPhase,
	Entry: speakerEntry, FilmSlice: speakerSlice, MapBubble: 0,
	Result: missionCinematicResultBeforePlayback, LifetimeUnknown02: resourcePointer(false),
	Global: singleFilmGlobal{ActivityIndex: 164, ActivityIdentifier: "cine_speaker", BubbleCount: 4,
		PrimaryChecksum: 0xa3198561, WorldChecksum: 0xd56dca6e},
}

func speakerDefinition() activityDefinition { return speakerFilm.definition() }
