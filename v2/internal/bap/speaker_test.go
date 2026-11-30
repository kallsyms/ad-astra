package bap

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

func TestSpeakerCompleteInstalledSource(t *testing.T) {
	raw, err := os.ReadFile("testdata/speaker-source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	if hash := sha256.Sum256(raw); hex.EncodeToString(hash[:]) != "9a75398b0a916a62afd01f5d725ce81d32f371687cdc8864ea6ed55357014474" {
		t.Fatal("independent installed Speaker source fixture changed")
	}
	var fixture struct {
		Node         int
		ActivityHash string            `json:"activity_hash"`
		ActivityType string            `json:"activity_type"`
		CatalogHash  string            `json:"catalog_sha256"`
		Files        []json.RawMessage `json:"source_files"`
		Scenes       []struct {
			Index      int32
			Count      int
			Identities [][3]json.RawMessage
		} `json:"source_scene_requirements"`
		Spans []struct {
			Tag    string
			Hash   string `json:"source_sha256"`
			Size   int    `json:"source_bytes"`
			Offset int
			Length int
			Raw    string `json:"raw_hex"`
		} `json:"raw_spans"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil || fixture.Node != 164 || fixture.ActivityHash != "d8b2ad53" || fixture.ActivityType != "4d78882e" || len(fixture.Files) != 57 || len(fixture.Spans) != 3 || len(fixture.Scenes) != 5 {
		t.Fatal("complete installed Speaker identity/source coverage unavailable", err)
	}
	sources := map[string][]byte{}
	for _, span := range fixture.Spans {
		data, err := hex.DecodeString(span.Raw)
		if err != nil || len(data) != span.Length || span.Offset < 0 || span.Offset+span.Length > span.Size {
			t.Fatal("source fixture omitted a declared row", span.Tag, err)
		}
		if span.Offset == 0 && span.Length == span.Size {
			hash := sha256.Sum256(data)
			if hex.EncodeToString(hash[:]) != span.Hash || int(binary.BigEndian.Uint32(data[:4])) != span.Size {
				t.Fatal("complete source fixture bytes changed", span.Tag)
			}
		}
		sources[span.Tag] = data
	}
	catalog, err := readDiskContentJSON("content/speaker_sensor_catalog.json.gz")
	if hash := sha256.Sum256(catalog); err != nil || hex.EncodeToString(hash[:]) != fixture.CatalogHash {
		t.Fatal("serving Speaker catalog differs from independently qualified source", err)
	}
	for _, expected := range fixture.Scenes {
		scene, err := destinationPackageScene(speakerCatalog, expected.Index)
		if err != nil || len(scene.Sensors) != expected.Count {
			t.Fatal("Speaker scene source coverage changed", expected.Index, err)
		}
		want := map[StorySensorKey]bool{}
		for _, identity := range expected.Identities {
			var registry string
			var family, index int
			if err := json.Unmarshal(identity[0], &registry); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(identity[1], &family); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(identity[2], &index); err != nil {
				t.Fatal(err)
			}
			key, err := strconv.ParseUint(registry, 16, 32)
			if err != nil {
				t.Fatal(err)
			}
			want[StorySensorKey{uint32(key), family, index}] = true
		}
		for _, sensor := range scene.Sensors {
			key, err := sensor.sensorKey()
			if err != nil || !want[key] {
				t.Fatal("Speaker scene changed a declared sensor", key, err)
			}
			delete(want, key)
		}
		if len(want) != 0 {
			t.Fatal("Speaker catalog omitted declared sensors", want)
		}
	}
	root := sources["80c3e011"]
	definition := speakerDefinition()
	if definition.Global.InitialInsertion != 8 || definition.Global.ActivityIndex != 164 || definition.Global.ActivityIdentifier != "cine_speaker" ||
		definition.Global.PrimaryChecksum != binary.BigEndian.Uint32(root[8:12]) || definition.Global.WorldChecksum != binary.BigEndian.Uint32(root[12:16]) ||
		binary.BigEndian.Uint32(root[4:8]) != speakerMovie || definition.Completes || definition.Adapter.CombatInput || definition.Adapter.PrepareResults {
		t.Fatal("Speaker borrowed another activity, result policy or movie")
	}
	life := speakerFilm.lifetime(ActivityLifetimeInitial)
	if life.PhaseIndex != 0 || life.PhaseHash != speakerPhase || life.MapBubble != 0 || life.Unknown02 || life.Unknown01 != -1 {
		t.Fatal("Speaker initial lifetime differs from independently decoded hardware", life)
	}
	scene, err := destinationPackageScene(speakerCatalog, 1)
	if err != nil {
		t.Fatal(err)
	}
	movie := definition.Adapter.Cinematics[0]
	controller, err := scene.sensorNamed("796b3b8c", movie.SensorName, 6)
	if err != nil || controller.Index != 0 || movie.Scene.Index != 1 || movie.Result != missionCinematicResultBeforePlayback {
		t.Fatal("Speaker movie/result boundary differs from source", movie, err)
	}
}

func TestSpeakerNormalReadyStartedResultAndRetirement(t *testing.T) {
	s, join := standaloneCinematicTrial(t, speakerSelection, speakerCatalog)
	main := s.associatedMain()
	account, character, err := main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	const key = "60000019f99998c0"
	grantKnownBAPQuest(t, main.server.Store, account, character, 0x98c0, key)
	entry := WorldLoadReference{Unknown00: 1, Index: speakerEntry, Hash: EmptyDefinitionHash}
	advanceLaterMovieRequest(t, s, NewSelectedAccountRequest(join.ServiceToken, SASendClientHeartbeat, []byte{0}, 0))
	advanceLaterMovieRequest(t, s, movieCurrentRequest(join, entry.Index, entry.Hash))
	advanceLaterMovieRequest(t, s, startupPlayerRequest(t, join, 1, 1, true, false))
	advanceLaterMovieRequest(t, s, startupLoadRequest(join, 3, entry))
	advanceLaterMovieRequest(t, s, startupLoadRequest(join, 0, entry))
	if claims, err := main.server.Store.ListQuestRewardClaims(t.Context(), character.ID); err != nil || len(claims) != 0 || s.activity.cinematic != nil {
		t.Fatal("initial Ready-only admission credited or started Speaker", claims, err)
	}
	advanceLaterMovieRequest(t, s, startupPlayerRequest(t, join, 1, 2, true, true))
	state := s.activity.cinematic
	if state == nil || state.playing || state.definition.Scene.Index != 1 {
		t.Fatal("Speaker skipped its separate movie scene")
	}
	target := state.definition.Scene
	advanceLaterMovieRequest(t, s, movieCurrentRequest(join, target.Index, target.Hash))
	advanceLaterMovieRequest(t, s, startupPlayerRequest(t, join, 0, 1, true, false))
	advanceLaterMovieRequest(t, s, startupLoadRequest(join, 3, target))
	advanceLaterMovieRequest(t, s, startupLoadRequest(join, 0, target))
	if claims, err := main.server.Store.ListQuestRewardClaims(t.Context(), character.ID); err != nil || len(claims) != 0 || state.playing {
		t.Fatal("movie Ready-only admission credited or started Speaker", claims, err)
	}
	advanceLaterMovieRequest(t, s, startupPlayerRequest(t, join, 0, 2, true, true))
	advanceLaterMovieRequest(t, s, NewSelectedAccountRequest(join.ServiceToken, SAActivityClientKeepaliveRequest, nil, 0))
	claims, err := main.server.Store.ListQuestRewardClaims(t.Context(), character.ID)
	if err != nil || len(claims) != 1 || claims[0].RuntimeKeyHex != key || claims[0].CompletedProgress.Definition.RawKind != 0x98c0 ||
		!state.playing || state.movie.Revision != cinematicStartRevision || !s.selectedCore.ActivityEvents.written["native-activity-result/speaker"] {
		t.Fatal("actual admitted result did not advance Speaker before playback", claims, state, err)
	}
	advanceLaterMovieRequest(t, s, cinematicRequest(t, join, IncidentCinematicRetired, 10, state.owner+1, state.key))
	if state.completed {
		t.Fatal("foreign owner retired Speaker")
	}
	advanceLaterMovieRequest(t, s, cinematicRequest(t, join, IncidentCinematicRetired, 11, state.owner, state.key))
	if !state.completed || s.activity.game.Snapshot().State["phase"] != "postgame" {
		t.Fatal("actual Speaker retirement did not reach postgame")
	}
	final, err := main.server.Store.ListQuestRewardClaims(t.Context(), character.ID)
	if err != nil || len(final) != 1 {
		t.Fatal("Speaker retirement repeated its earlier result credit", final, err)
	}
}
