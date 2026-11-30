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
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestHangarStakesInstalledCinematicSource(t *testing.T) {
	data, err := os.ReadFile("testdata/hangar-stakes-source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	if hash := sha256.Sum256(data); hex.EncodeToString(hash[:]) != "60fe0aaf56cd2f910635250a4484c852f3e497537c150596f7d21d6f1f33083a" {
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
	if fixture.Node != 226 || fixture.ActivityHash != "0f0a84cb" || fixture.ActivityType != "833234ad" || len(fixture.Spans) != 9 {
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
	catalog, err := readDiskContentJSON("content/hangar-stakes_sensor_catalog.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	if hash := sha256.Sum256(catalog); hex.EncodeToString(hash[:]) != fixture.CatalogHash {
		t.Fatal("runtime catalog differs from complete source export")
	}
	definition := hangarStakesDefinition()
	global := definition.Global
	if definition.Completes || definition.Checkpoints != nil || len(definition.RewardItems) != 0 ||
		definition.Adapter.CombatInput || definition.Adapter.PrepareResults || definition.Adapter.Startup != nil ||
		global.ActivityIndex != 226 || global.ActivityIdentifier != "cine_hangar" || global.BubbleCount != 4 ||
		global.InitialInsertion != 17 || global.InitialSpawnHash != EmptyDefinitionHash || global.InitialLoad != InitialActivityLoadCinematic ||
		global.PrimaryChecksum != binary.BigEndian.Uint32(sources["80c3e15f"][8:12]) ||
		global.WorldChecksum != binary.BigEndian.Uint32(sources["80c3e15f"][12:16]) {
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
	object := sources["80c3e169"]
	if binary.BigEndian.Uint32(object[8:12]) != hangarStakesMovie ||
		!bytes.Contains(object, []byte("cine_175_hng_phase.cine_175_hng._cinematic\x00")) ||
		binary.BigEndian.Uint32(sources["80c3e16a"][8:12]) != 0x80c3e16b {
		t.Fatal("movie placement/config/name join changed")
	}
	movie := definition.Adapter.Cinematics
	if len(movie) != 1 || movie[0].Registry != hangarStakesMovie || movie[0].Return != nil ||
		movie[0].PhaseHash != hangarStakesPhase || movie[0].PhaseIndex != 0 || movie[0].Scene.Index != 17 {
		t.Fatal("single installed film or explicit reconstructed ordinal changed")
	}
	scene, err := destinationPackageScene(hangarStakesCatalog, 17)
	if err != nil {
		t.Fatal(err)
	}
	controller, err := scene.sensorNamed("0329a724", movie[0].SensorName, 6)
	if err != nil {
		t.Fatal(err)
	}
	if key, err := controller.sensorKey(); err != nil || key != (StorySensorKey{hangarStakesMovie, 6, 0}) {
		t.Fatal("runtime movie differs from exact authored F6", key, err)
	}
}

func TestHangarStakesColdStatesAndTerminalShape(t *testing.T) {
	for _, index := range []int32{0, 8, 16, 17, 24} {
		scene, err := destinationPackageScene(hangarStakesCatalog, index)
		if err != nil {
			t.Fatal(err)
		}
		_, commands, err := hangarStakesFilm.initial(scene)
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
		{"scene": "hangar", "phase": "movie", "filmRetired": true},
		{"scene": "hangar", "phase": "postgame", "filmRetired": false},
		{"scene": "other", "phase": "postgame", "filmRetired": true},
	} {
		if _, err := hangarStakesFilm.effects(command, state); err == nil {
			t.Fatal("unretired or foreign film published terminal lifetime")
		}
	}
	commands, err := hangarStakesFilm.effects(command, map[string]any{"scene": "hangar", "phase": "postgame", "filmRetired": true})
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
func hangarStakesTrial(t *testing.T) (*Session, SelectedAccountRequest) {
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
	if _, err := main.resourceActivity.selectActivity(hangarStakesSelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(ctx, true, 4321, hangarStakesSelection); err != nil {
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
	s := &Session{id: "fresh-hangar-primary", role: "activity", server: main.server,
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
		t.Fatal("normal hangar leased C03", err)
	}
	if s.activity != main.missionInstance() || s.activity.kind != hangarStakesCatalog || s.selectedCore.Catalog != hangarStakesCatalog {
		t.Fatalf("automatic cinematic attachment mismatch: activity=%p main=%p catalog=%s role=%v story=%+v", s.activity, main.missionInstance(), s.selectedCore.Catalog, s.selectedCore.Role, s.selectedCore.Story)
	}
	return s, request
}

func admitHangarStakes(t *testing.T, s *Session, join SelectedAccountRequest) {
	t.Helper()
	core := s.selectedCore
	if core.Story.Started || core.Story.Ready || s.activity.cinematic != nil || s.activity.game.Snapshot().State["phase"] != "loading" {
		t.Fatal("cold admission started its film")
	}
	advanceLaterMovieRequest(t, s, NewSelectedAccountRequest(join.ServiceToken, SASendClientHeartbeat, []byte{0}, 0))
	target := WorldLoadReference{Unknown00: 1, Index: 17, Hash: EmptyDefinitionHash}
	advanceLaterMovieRequest(t, s, movieCurrentRequest(join, 17, EmptyDefinitionHash))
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
	if !state.playing || state.movie.Revision != cinematicStartRevision || state.key != (StorySensorKey{hangarStakesMovie, 6, 0}) ||
		state.definition.Return != nil || core.City != nil || core.Startup != nil {
		t.Fatal("normal initial movie was substituted or failed to start")
	}
}

func TestHangarStakesNormalAdmissionAndOwnedRetirement(t *testing.T) {
	s, join := hangarStakesTrial(t)
	admitHangarStakes(t, s, join)
	state := s.activity.cinematic
	load := s.selectedCore.Load
	for _, request := range []SelectedAccountRequest{
		cinematicRequest(t, join, IncidentCinematicRetired, 10, state.owner+1, state.key),
		cinematicRequest(t, join, IncidentCinematicRetired, 10, state.owner, StorySensorKey{hangarStakesMovie, 6, 1}),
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

func TestHangarStakesFailedRetirementWriteRetainsWholeReceipt(t *testing.T) {
	s, join := hangarStakesTrial(t)
	admitHangarStakes(t, s, join)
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
