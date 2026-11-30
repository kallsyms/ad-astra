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

func TestAKeyAwaitsDeclaredSourceCoverage(t *testing.T) {
	data, err := os.ReadFile("testdata/key-awaits-source-contract.json")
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
	if err := json.Unmarshal(data, &fixture); err != nil || len(fixture.Scenes) != 4 {
		t.Fatal("complete source scene requirements absent", err)
	}
	for _, expected := range fixture.Scenes {
		scene, err := destinationPackageScene(keyAwaitsCatalog, expected.Index)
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

func TestAKeyAwaitsInstalledCinematicSource(t *testing.T) {
	data, err := os.ReadFile("testdata/key-awaits-source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	if hash := sha256.Sum256(data); hex.EncodeToString(hash[:]) != "1f40b1d2a3f94f9383485fa80f204c799015ba35f8beb6f1aec328bd51d9b323" {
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
	if fixture.Node != 192 || fixture.ActivityHash != "fcaa4806" || fixture.ActivityType != "4d78882e" || len(fixture.Spans) != 9 {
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
	catalog, err := readDiskContentJSON("content/key-awaits_sensor_catalog.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	if hash := sha256.Sum256(catalog); hex.EncodeToString(hash[:]) != fixture.CatalogHash {
		t.Fatal("runtime catalog differs from complete source export")
	}
	definition := keyAwaitsDefinition()
	global := definition.Global
	if definition.Completes || definition.Checkpoints != nil || len(definition.RewardItems) != 0 ||
		definition.Adapter.CombatInput || definition.Adapter.PrepareResults || definition.Adapter.Startup != nil ||
		global.ActivityIndex != 192 || global.ActivityIdentifier != "act_cinematic_queen_102" || global.BubbleCount != 3 ||
		global.InitialInsertion != 1 || global.InitialSpawnHash != EmptyDefinitionHash || global.InitialLoad != InitialActivityLoadCinematic ||
		global.PrimaryChecksum != binary.BigEndian.Uint32(sources["80c0200a"][8:12]) ||
		global.WorldChecksum != binary.BigEndian.Uint32(sources["80c0200a"][12:16]) {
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
	object := sources["80c02f1b"]
	if binary.BigEndian.Uint32(object[8:12]) != keyAwaitsMovie ||
		!bytes.Contains(object, []byte("phase_cine.pf_117_que._cinematic\x00")) ||
		binary.BigEndian.Uint32(sources["80c02f1c"][8:12]) != 0x80c02f1e {
		t.Fatal("movie placement/config/name join changed")
	}
	movie := definition.Adapter.Cinematics
	if len(movie) != 1 || movie[0].Registry != keyAwaitsMovie || movie[0].Return != nil ||
		movie[0].PhaseHash != keyAwaitsPhase || movie[0].PhaseIndex != 0 || movie[0].Scene.Index != 1 {
		t.Fatal("single installed film or explicit reconstructed ordinal changed")
	}
	scene, err := destinationPackageScene(keyAwaitsCatalog, 1)
	if err != nil {
		t.Fatal(err)
	}
	controller, err := scene.sensorNamed("4af77754", movie[0].SensorName, 6)
	if err != nil {
		t.Fatal(err)
	}
	if key, err := controller.sensorKey(); err != nil || key != (StorySensorKey{keyAwaitsMovie, 6, 0}) {
		t.Fatal("runtime movie differs from exact authored F6", key, err)
	}
}

func TestAKeyAwaitsColdStatesAndTerminalShape(t *testing.T) {
	for _, index := range []int32{0, 1, 8, 16} {
		scene, err := destinationPackageScene(keyAwaitsCatalog, index)
		if err != nil {
			t.Fatal(err)
		}
		_, commands, err := keyAwaitsFilm.initial(scene)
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
		if movies != 0 && index != 1 || movies != 1 && index == 1 {
			t.Fatal("movie authority allocated to another authored state", index, movies)
		}
	}
	command := game.Command{Type: "objective.activate", Objective: "postgame"}
	for _, state := range []map[string]any{
		{"scene": "queen", "phase": "movie", "filmRetired": true},
		{"scene": "queen", "phase": "postgame", "filmRetired": false},
		{"scene": "other", "phase": "postgame", "filmRetired": true},
	} {
		if _, err := keyAwaitsFilm.effects(command, state); err == nil {
			t.Fatal("unretired or foreign film published terminal lifetime")
		}
	}
	commands, err := keyAwaitsFilm.effects(command, map[string]any{"scene": "queen", "phase": "postgame", "filmRetired": true})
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
func keyAwaitsTrial(t *testing.T) (*Session, SelectedAccountRequest) {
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
	if _, err := main.resourceActivity.selectActivity(keyAwaitsSelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(ctx, true, 4321, keyAwaitsSelection); err != nil {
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
	s := &Session{id: "fresh-key-awaits-primary", role: "activity", server: main.server,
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
		t.Fatal("normal queen leased C03", err)
	}
	if s.activity != main.missionInstance() || s.activity.kind != keyAwaitsCatalog || s.selectedCore.Catalog != keyAwaitsCatalog {
		t.Fatalf("automatic cinematic attachment mismatch: activity=%p main=%p catalog=%s role=%v story=%+v", s.activity, main.missionInstance(), s.selectedCore.Catalog, s.selectedCore.Role, s.selectedCore.Story)
	}
	return s, request
}

func admitAKeyAwaits(t *testing.T, s *Session, join SelectedAccountRequest) {
	t.Helper()
	core := s.selectedCore
	if core.Story.Started || core.Story.Ready || s.activity.cinematic != nil || s.activity.game.Snapshot().State["phase"] != "loading" {
		t.Fatal("cold admission started its film")
	}
	advanceLaterMovieRequest(t, s, NewSelectedAccountRequest(join.ServiceToken, SASendClientHeartbeat, []byte{0}, 0))
	target := WorldLoadReference{Unknown00: 1, Index: 1, Hash: EmptyDefinitionHash}
	current := keyAwaitsCurrentRequest(join)
	authority, ok := decodeWorldAuthority(current.Body)
	if !ok || authority.Current == nil || authority.Current.Ordinal != 1 || authority.Current.Index != 1 {
		t.Fatal("reconstructed world Current confused the player content ordinal", authority)
	}
	advanceLaterMovieRequest(t, s, current)
	advanceLaterMovieRequest(t, s, startupPlayerRequest(t, join, 0, 1, true, false))
	if !core.Story.Ready || core.Story.Started || s.activity.cinematic != nil || s.activity.game.Snapshot().State["phase"] != "loading" {
		t.Fatal("Ready-only player started the film")
	}
	advanceLaterMovieRequest(t, s, startupLoadRequest(join, 3, target))
	advanceLaterMovieRequest(t, s, startupLoadRequest(join, 0, target))
	advanceLaterMovieRequest(t, s, startupPlayerRequest(t, join, 0, 2, true, true))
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
	if !state.playing || state.movie.Revision != cinematicStartRevision || state.key != (StorySensorKey{keyAwaitsMovie, 6, 0}) ||
		state.definition.Return != nil || core.City != nil || core.Startup != nil {
		t.Fatal("normal initial movie was substituted or failed to start")
	}
}

func keyAwaitsCurrentRequest(join SelectedAccountRequest) SelectedAccountRequest {
	// World Current uses the full reconstructed scene slice1/1. The separate
	// F12 content ordinal is map0. Native192 admission remains to qualify.
	var writer SchemaBitWriter
	writer.WriteBit(true)
	writeWorldDelta(&writer, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{
		Ordinal: keyAwaitsSlice, Index: keyAwaitsSlice, Hash: EmptyDefinitionHash, Kind: 1, Mode: 0,
	}}})
	return NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, writer.Bytes(), 0)
}

func TestAKeyAwaitsNormalAdmissionAndOwnedRetirement(t *testing.T) {
	s, join := keyAwaitsTrial(t)
	admitAKeyAwaits(t, s, join)
	state := s.activity.cinematic
	load := s.selectedCore.Load
	for _, request := range []SelectedAccountRequest{
		cinematicRequest(t, join, IncidentCinematicRetired, 10, state.owner+1, state.key),
		cinematicRequest(t, join, IncidentCinematicRetired, 10, state.owner, StorySensorKey{keyAwaitsMovie, 6, 1}),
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

func TestAKeyAwaitsFailedRetirementWriteRetainsWholeReceipt(t *testing.T) {
	s, join := keyAwaitsTrial(t)
	admitAKeyAwaits(t, s, join)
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
