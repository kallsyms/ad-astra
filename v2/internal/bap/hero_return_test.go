package bap

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"reflect"
	"strconv"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestHeroReturnDeclaredSourceCoverage(t *testing.T) {
	data, err := os.ReadFile("testdata/heroes-return-source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Scenes []struct {
			Index      int32
			Count      int
			Identities [][3]json.RawMessage
		} `json:"source_scene_requirements"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil || len(fixture.Scenes) != 5 {
		t.Fatal("complete source scene requirements absent", err)
	}
	for _, expected := range fixture.Scenes {
		scene, err := destinationPackageScene(heroReturnCatalog, expected.Index)
		if err != nil || len(scene.Sensors) != expected.Count {
			t.Fatal("source registration coverage changed", expected.Index, err)
		}
		want := make(map[StorySensorKey]bool)
		for _, identity := range expected.Identities {
			var registry string
			var family int
			var index int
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
				t.Fatal("normalized catalog changed a required source identity", key, err)
			}
			delete(want, key)
		}
		if len(want) != 0 {
			t.Fatal("normalized catalog omitted required source identities", want)
		}
	}
}

func TestHeroReturnInstalledCinematicSource(t *testing.T) {
	data, err := os.ReadFile("testdata/heroes-return-source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	if hash := sha256.Sum256(data); hex.EncodeToString(hash[:]) != "6110e16b92791dc92efe6833bd7a98afab3a3fe126f827583fedba0d180475ec" {
		t.Fatal("independent installed cinematic fixture changed")
	}
	var fixture struct {
		Node         int
		ActivityHash string `json:"activity_hash"`
		ActivityType string `json:"activity_type"`
		CatalogHash  string `json:"catalog_sha256"`
		Spans        []struct {
			Tag    string
			Hash   string `json:"source_sha256"`
			Size   int    `json:"source_bytes"`
			Offset int
			Length int
			Raw    string `json:"raw_hex"`
		} `json:"raw_spans"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Node != 203 || fixture.ActivityHash != "55173a82" || fixture.ActivityType != "4d78882e" || len(fixture.Spans) != 57 {
		t.Fatal("cinematic selected another installed node or category")
	}
	sources := map[string][]byte{}
	for _, span := range fixture.Spans {
		raw, err := hex.DecodeString(span.Raw)
		if err != nil || len(raw) != span.Size || span.Offset != 0 || span.Length != span.Size {
			t.Fatal("fixture is not a complete source", span.Tag, err)
		}
		hash := sha256.Sum256(raw)
		if hex.EncodeToString(hash[:]) != span.Hash || int(binary.BigEndian.Uint32(raw[:4])) != span.Size {
			t.Fatal("source bytes/hash/extent disagree", span.Tag)
		}
		sources[span.Tag] = raw
	}
	catalog, err := readDiskContentJSON("content/heroes-return_sensor_catalog.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	if hash := sha256.Sum256(catalog); hex.EncodeToString(hash[:]) != fixture.CatalogHash {
		t.Fatal("runtime catalog differs from complete source export")
	}
	// The complete authored phase array qualifies its ordinal independently of
	// the selected scene slice and movie Family6 ordinal.
	scenario := sources["80c3e004"]
	if binary.BigEndian.Uint32(scenario[544:548]) != 1 || binary.BigEndian.Uint32(scenario[548:552]) != 0x8080073f || binary.BigEndian.Uint32(scenario[560:564]) != heroReturnPhase {
		t.Fatal("single source phase array changed")
	}
	initializer := sources["80a585cc"]
	if len(initializer) != 120 || binary.BigEndian.Uint32(initializer[52:56]) != activityVariableObjectiveType || binary.BigEndian.Uint32(initializer[76:80]) != activityVariableObjectiveParameter ||
		!bytes.Equal(initializer[56:72], make([]byte, 16)) || !bytes.Equal(initializer[80:96], make([]byte, 16)) ||
		binary.BigEndian.Uint32(initializer[100:104]) != activityVariableCompleteTimer || binary.BigEndian.Uint32(initializer[104:108]) != 0 ||
		binary.BigEndian.Uint32(initializer[112:116]) != activityVariablePostgameTimer || binary.BigEndian.Uint32(initializer[116:120]) != 0 {
		t.Fatal("source cinematic initializer zeros changed")
	}
	definition := heroReturnDefinition()
	global := definition.Global
	if definition.Completes || definition.Checkpoints != nil || len(definition.RewardItems) != 0 ||
		definition.Adapter.CombatInput || definition.Adapter.PrepareResults || definition.Adapter.Startup != nil ||
		global.ActivityIndex != 203 || global.ActivityIdentifier != "cine_end" || global.BubbleCount != 4 ||
		global.InitialInsertion != 17 || global.InitialSpawnHash != EmptyDefinitionHash || global.InitialLoad != InitialActivityLoadCinematic ||
		global.PrimaryChecksum != binary.BigEndian.Uint32(sources["80c3e004"][8:12]) ||
		global.WorldChecksum != binary.BigEndian.Uint32(sources["80c3e004"][12:16]) {
		t.Fatal("cinematic borrowed gameplay, City, or a guessed reward policy")
	}
	wantVariables := []ActivityVariable{
		activityByteArray(activityVariableObjectiveType, [16]int8{}),
		activityByteArray(activityVariableObjectiveParameter, [16]int8{}),
		activityReal(activityVariableCompleteTimer, 0), activityReal(activityVariablePostgameTimer, 0),
	}
	if !reflect.DeepEqual(global.InitialVariables, wantVariables) {
		t.Fatal("installed initializer does not expose its complete zero values")
	}
	object := sources["80c3e018"]
	if binary.BigEndian.Uint32(object[8:12]) != heroReturnMovie ||
		!bytes.Contains(object, []byte("cine_123a_end_phase.cine_123a_end._cinematic\x00")) ||
		binary.BigEndian.Uint32(sources["80c3e019"][8:12]) != 0x80c3e01b {
		t.Fatal("movie placement/config/name join changed")
	}
	movie := definition.Adapter.Cinematics
	if len(movie) != 1 || movie[0].Registry != heroReturnMovie || movie[0].Return != nil ||
		movie[0].PhaseHash != heroReturnPhase || movie[0].PhaseIndex != 0 || movie[0].Scene.Index != 17 {
		t.Fatal("single installed film or literal source phase ordinal changed")
	}
	scene, err := destinationPackageScene(heroReturnCatalog, 17)
	if err != nil {
		t.Fatal(err)
	}
	controller, err := scene.sensorNamed("5c6751f4", movie[0].SensorName, 6)
	if err != nil {
		t.Fatal(err)
	}
	if key, err := controller.sensorKey(); err != nil || key != (StorySensorKey{heroReturnMovie, 6, 0}) {
		t.Fatal("runtime movie differs from exact authored F6", key, err)
	}
}

func TestHeroReturnClientRequestedResource(t *testing.T) {
	raw, err := hex.DecodeString("0882f5dca80510ae90e2eb04")
	if err != nil {
		t.Fatal(err)
	}
	selection, err := ParseDirectorSelection(raw)
	if err != nil || selection != heroReturnSelection {
		t.Fatal("actual follow-on selector changed", selection, err)
	}
	resource, err := activityResourceDefinition(selection)
	if err != nil || resource.ActivityIndex != 203 {
		t.Fatal("actual follow-on resource unavailable", resource, err)
	}
	definition, ok := activityDefinitions[selection]
	if !ok || definition.Kind != heroReturnCatalog || definition.Destination != "cinematic_trv" || definition.Completes || len(definition.RewardItems) != 0 {
		t.Fatal("follow-on substituted another destination or completion policy")
	}
}

func TestHeroReturnColdStatesAndTerminalShape(t *testing.T) {
	for _, index := range []int32{0, 8, 16, 17, 24} {
		scene, err := destinationPackageScene(heroReturnCatalog, index)
		if err != nil {
			t.Fatal(err)
		}
		_, commands, err := heroReturnFilm.initial(scene)
		if err != nil {
			t.Fatal(err)
		}
		movies := 0
		for _, command := range commands {
			if command.State == nil {
				t.Fatal("cold initializer contains a serving-only command")
			}
			if command.Family == 6 {
				movies++
				movie, ok := command.State.(CinematicSensorState)
				if !ok || movie.Revision != cinematicInitialRevision || movie.Source != nullSensorReference() || movie.Team != -1 {
					t.Fatal("constructor started an unadmitted movie")
				}
			}
		}
		if movies != 0 && index != 17 || movies != 1 && index == 17 {
			t.Fatal("movie authority allocated to another authored state", index, movies)
		}
	}
	command := game.Command{Type: "objective.activate", Objective: "postgame"}
	for _, state := range []map[string]any{
		{"scene": "end", "phase": "movie", "filmRetired": true},
		{"scene": "end", "phase": "postgame", "filmRetired": false},
		{"scene": "other", "phase": "postgame", "filmRetired": true},
	} {
		if _, err := heroReturnFilm.effects(command, state); err == nil {
			t.Fatal("unretired or foreign film published terminal lifetime")
		}
	}
	commands, err := heroReturnFilm.effects(command, map[string]any{"scene": "end", "phase": "postgame", "filmRetired": true})
	if err != nil || len(commands) != 1 {
		t.Fatal(err)
	}
	life, ok := commands[0].State.(ActivityLifetimeState)
	if !ok || life.Phase != ActivityLifetimePhase(8) || life.Unknown01 != 0 || life.PhaseIndex != 1 ||
		life.PhaseHash != EmptyDefinitionHash || life.MapBubble != -1 {
		t.Fatal("retired single film retained an active authored map or phase", life)
	}
}

// Normal selected activity and leased C03 constructor, rather than a hand-seeded
// core or a Moon trial whose Kind/Catalog would identify another movie.
func heroReturnTrial(t *testing.T) (*Session, SelectedAccountRequest) {
	t.Helper()
	return standaloneCinematicTrial(t, heroReturnSelection, heroReturnCatalog)
}

func standaloneCinematicTrial(t *testing.T, selection DirectorSelection, catalog string) (*Session, SelectedAccountRequest) {
	t.Helper()
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	ctx, cancel := context.WithCancel(t.Context())
	main.lifetime, main.outbound = ctx, make(chan outboundBatch, 8)
	main.conn, main.cryptoReady, main.crypto = &storyPartialWriteConn{}, true, newSessionCryptoFromPlaintext(sessionPlaintext())
	writerDone := make(chan struct{})
	go func() {
		defer close(writerDone)
		for {
			select {
			case <-ctx.Done():
				return
			case batch := <-main.outbound:
				err := main.writeMessages(batch.messages)
				if batch.done != nil {
					batch.done <- err
				}
			}
		}
	}()
	t.Cleanup(func() { cancel(); <-writerDone })
	if _, err := main.resourceActivity.selectActivity(selection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(ctx, true, 4321, selection); err != nil {
		t.Fatal(err)
	}
	account, character, err := main.accountProjectionState(ctx)
	if err != nil {
		t.Fatal(err)
	}
	// This automatic successor follows an existing character's completed story,
	// rather than a newly created character's automatic Guardian intro.
	if _, err := main.server.Store.UpdateCharacterProgression(ctx, character.ID, map[string]any{"guardian_intro": false}); err != nil {
		t.Fatal(err)
	}
	accountKey, _ := parseHexUint64(account.ParentKeyHex)
	characterKey, _ := parseHexUint64(character.RuntimeKeyHex)
	s := &Session{id: "fresh-heroes-return-primary", role: "activity", server: main.server,
		authenticatedAccountID: main.authenticatedAccountID, lifetime: ctx, outbound: make(chan outboundBatch, 8)}
	main.server.Registry.register(s)
	if err := s.issueActivityServiceLease(nil); err != nil {
		t.Fatal(err)
	}
	token := s.currentServiceToken()
	join := SelectedAccountJoin{ServiceToken: binary.BigEndian.Uint64(token[:]), Identity: SelectedAccountJoinIdentity{
		AccountKey: accountKey, CharacterKey: characterKey, HardwareID: [8]byte{9, 8, 7, 6, 5, 4, 3, 2}, ConnectionIdentity: 981234,
	}}
	body, err := join.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	request := NewSelectedAccountRequest(token, SAJoinRequest, body, 0)
	if err := s.observeResourceJoin(ctx, request.Marshal()); err != nil {
		t.Fatal(err)
	}
	if s.selectedCore != nil {
		t.Fatal("cold C03 was pre-admitted")
	}
	t.Cleanup(func() {
		cancel()
		s.mu.Lock()
		defer s.mu.Unlock()
		s.stopSensorIdle()
		if s.selectedCore != nil {
			s.selectedCore.Publication.stop()
		}
	})
	if _, err := runCinematicStoryRequest(t, s, request, false); err != nil {
		t.Fatal("normal end leased C03", err)
	}
	if s.activity != main.missionInstance() || s.activity.kind != catalog || s.selectedCore.Catalog != catalog {
		t.Fatalf("automatic cinematic attachment mismatch: activity=%p main=%p catalog=%s role=%v story=%+v", s.activity, main.missionInstance(), s.selectedCore.Catalog, s.selectedCore.Role, s.selectedCore.Story)
	}
	return s, request
}

func admitHeroReturn(t *testing.T, s *Session, join SelectedAccountRequest) {
	t.Helper()
	core := s.selectedCore
	if core.Story.Started || core.Story.Ready || s.activity.cinematic != nil || s.activity.game.Snapshot().State["phase"] != "loading" {
		t.Fatal("cold admission started its film")
	}
	advanceLaterMovieRequest(t, s, NewSelectedAccountRequest(join.ServiceToken, SASendClientHeartbeat, []byte{0}, 0))
	target := WorldLoadReference{Unknown00: 1, Index: heroReturnSlice, Hash: EmptyDefinitionHash}
	current := heroReturnCurrentRequest(join)
	authority, ok := decodeWorldAuthority(current.Body)
	if !ok || authority.Current == nil || authority.Current.Ordinal != heroReturnSlice || authority.Current.Index != heroReturnSlice {
		t.Fatal("reconstructed world Current confused the player content ordinal", authority)
	}
	advanceLaterMovieRequest(t, s, current)
	advanceLaterMovieRequest(t, s, startupPlayerRequest(t, join, 2, 1, true, false))
	if !core.Story.Ready || core.Story.Started || s.activity.cinematic != nil || s.activity.game.Snapshot().State["phase"] != "loading" {
		t.Fatal("Ready-only player started the film")
	}
	advanceLaterMovieRequest(t, s, startupLoadRequest(join, 3, target))
	advanceLaterMovieRequest(t, s, startupLoadRequest(join, 0, target))
	advanceLaterMovieRequest(t, s, startupPlayerRequest(t, join, 2, 2, true, true))
	// The bridge targets the same resident scene. Its retained native load
	// completion may qualify that target; another scene's readiness never does.
	if state := s.activity.cinematic; state == nil || !core.Story.Started {
		t.Fatal("native Started did not request the declared film")
	}
	if !s.activity.cinematic.playing {
		advanceLaterMovieRequest(t, s, startupLoadRequest(join, 3, target))
		advanceLaterMovieRequest(t, s, startupLoadRequest(join, 0, target))
	}
	advanceLaterMovieRequest(t, s, NewSelectedAccountRequest(join.ServiceToken, SAActivityClientKeepaliveRequest, nil, 0))
	state := s.activity.cinematic
	if !state.playing || state.movie.Revision != cinematicStartRevision || state.key != (StorySensorKey{heroReturnMovie, 6, 0}) ||
		state.definition.Return != nil || core.City != nil || core.Startup != nil {
		t.Fatal("normal initial movie was substituted or failed to start")
	}
}

func heroReturnCurrentRequest(join SelectedAccountRequest) SelectedAccountRequest {
	// World Current uses the full reconstructed scene slice17/17. The separate
	// F12 content ordinal is map2. Native203 admission remains to qualify.
	var writer SchemaBitWriter
	writer.WriteBit(true)
	writeWorldDelta(&writer, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{
		Ordinal: heroReturnSlice, Index: heroReturnSlice, Hash: EmptyDefinitionHash, Kind: 1, Mode: 0,
	}}})
	return NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, writer.Bytes(), 0)
}

func TestHeroReturnNormalAdmissionAndOwnedRetirement(t *testing.T) {
	s, join := heroReturnTrial(t)
	admitHeroReturn(t, s, join)
	state := s.activity.cinematic
	load := s.selectedCore.Load
	for _, request := range []SelectedAccountRequest{
		cinematicRequest(t, join, IncidentCinematicRetired, 10, state.owner+1, state.key),
		cinematicRequest(t, join, IncidentCinematicRetired, 10, state.owner, StorySensorKey{heroReturnMovie, 6, 1}),
	} {
		advanceLaterMovieRequest(t, s, request)
		if state.completed || state.feedback.LastSerial != nil || s.activity.game.Snapshot().State["filmRetired"] != false {
			t.Fatal("foreign owner/sensor retired the automatic film")
		}
	}
	advanceLaterMovieRequest(t, s, cinematicRequest(t, join, IncidentCinematicStarted, 20, state.owner, state.key))
	advanceLaterMovieRequest(t, s, cinematicRequest(t, join, IncidentCinematicRetired, 19, state.owner, state.key))
	if state.completed || state.movie.Revision != cinematicStartRevision {
		t.Fatal("stale serial retired the movie")
	}
	retirement := cinematicRequest(t, join, IncidentCinematicRetired, 21, state.owner, state.key)
	advanceLaterMovieRequest(t, s, retirement)
	advanceLaterMovieRequest(t, s, retirement)
	snapshot := s.activity.game.Snapshot()
	life := s.selectedCore.MissionAuthority[s.selectedCore.lifetimeSensorKey()].(ActivityLifetimeState)
	if !state.completed || snapshot.State["filmRetired"] != true || snapshot.State["phase"] != "postgame" ||
		life.Phase != singleFilmPostgame || life.MapBubble != -1 || life.PhaseHash != EmptyDefinitionHash ||
		s.selectedCore.Load != load || len(snapshot.Pending) != 0 || snapshot.State["completed"] == true {
		t.Fatal("retirement invented a destination, completion, or duplicate command", snapshot, life)
	}
}

func TestHeroReturnFailedRetirementWriteRetainsWholeReceipt(t *testing.T) {
	s, join := heroReturnTrial(t)
	admitHeroReturn(t, s, join)
	state := s.activity.cinematic
	request := cinematicRequest(t, join, IncidentCinematicRetired, 30, state.owner, state.key)
	failed, err := runCinematicStoryRequest(t, s, request, true)
	if !errors.Is(err, io.ErrClosedPipe) || len(failed) == 0 || state.completed ||
		s.activity.game.Snapshot().State["filmRetired"] != false {
		t.Fatal("partial feedback write dispatched terminal policy", err)
	}
	ordinary := NewSelectedAccountRequest(join.ServiceToken, SAActivityClientKeepaliveRequest, nil, 0)
	retried, err := runCinematicStoryRequest(t, s, ordinary, false)
	if err != nil || len(retried) == 0 {
		t.Fatal("ordinary traffic did not retry retained retirement", err)
	}
	for index, message := range failed[0].messages {
		if !bytes.Equal(message.payload, retried[0].messages[index].payload) || message.context != retried[0].messages[index].context {
			t.Fatal("partial feedback retry changed frozen bytes/context")
		}
	}
	advanceLaterMovieRequest(t, s, ordinary)
	if !state.completed || s.activity.game.Snapshot().State["phase"] != "postgame" {
		t.Fatal("committed native retirement lost its terminal demand")
	}
}
