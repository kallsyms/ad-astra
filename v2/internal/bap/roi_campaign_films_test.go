package bap

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func roiFilmTrial(t *testing.T, selection DirectorSelection, observers ...func(outboundBatch)) (*Session, *Session, SelectedAccountRequest) {
	t.Helper()
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.server.clientBuild = bapwire.ClientBuildOrbis56578
	ctx, cancel := context.WithCancel(t.Context())
	main.lifetime, main.outbound = ctx, make(chan outboundBatch, 8)
	main.conn, main.cryptoReady, main.crypto = &storyPartialWriteConn{}, true, newSessionCryptoFromPlaintext(sessionPlaintext())
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-ctx.Done():
				return
			case batch := <-main.outbound:
				err := main.writeMessages(batch.messages)
				if err == nil {
					for _, observer := range observers {
						observer(batch)
					}
				}
				if batch.done != nil {
					batch.done <- err
				}
			}
		}
	}()
	t.Cleanup(func() { cancel(); <-done })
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
	// The disposable account has already completed the base introduction so
	// the normal automatic intro selector does not replace this chosen film.
	if _, err := main.server.Store.UpdateCharacterProgression(ctx, character.ID, map[string]any{"guardian_intro": false}); err != nil {
		t.Fatal(err)
	}
	accountKey, _ := parseHexUint64(account.ParentKeyHex)
	characterKey, _ := parseHexUint64(character.RuntimeKeyHex)
	primary := &Session{id: "native-film-primary", role: "activity", server: main.server,
		authenticatedAccountID: main.authenticatedAccountID, lifetime: ctx, outbound: make(chan outboundBatch, 8)}
	main.server.Registry.register(primary)
	if err := primary.issueActivityServiceLease(nil); err != nil {
		t.Fatal(err)
	}
	token := primary.currentServiceToken()
	join := SelectedAccountJoin{ServiceToken: binary.BigEndian.Uint64(token[:]), Identity: SelectedAccountJoinIdentity{
		AccountKey: accountKey, CharacterKey: characterKey, HardwareID: [8]byte{9, 8, 7, 6, 5, 4, 3, 2}, ConnectionIdentity: 981234,
	}}
	body, err := join.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	request := NewSelectedAccountRequest(token, SAJoinRequest, body, 0)
	if err := primary.observeResourceJoin(ctx, request.Marshal()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cancel()
		primary.mu.Lock()
		defer primary.mu.Unlock()
		primary.stopSensorIdle()
		if primary.selectedCore != nil {
			primary.selectedCore.Publication.stop()
		}
	})
	written, err := runCinematicStoryRequest(t, primary, request, false)
	if err != nil {
		t.Fatal("native selected leased C03", err)
	}
	for _, batch := range written {
		for _, observer := range observers {
			observer(batch)
		}
	}
	return main, primary, request
}

func roiFilmPlayerRequest(t *testing.T, join SelectedAccountRequest, key StorySensorKey, sequence uint32, started bool) SelectedAccountRequest {
	t.Helper()
	player := initialPlayerSensorState(0)
	player.Core = PlayerCore{ContentOrdinal: 0, DefinitionHash: EmptyDefinitionHash, Unknown08: true, Unknown09: started}
	player.OrbisUnknown28 = -1
	var writer SchemaBitWriter
	writer.WriteUint(0, 10)
	writer.WriteBit(true)
	writer.WriteUint(uint64(key.Key), 32)
	writer.WriteUint(uint64(key.Variant+1), 7)
	writer.WriteUint(uint64(key.Index+32768), 16)
	writer.WriteBit(true)
	if err := player.writeForBuild(&writer, bapwire.ClientBuildOrbis56578); err != nil {
		t.Fatal(err)
	}
	writer.WriteUint(uint64(sequence), 32)
	writer.WriteBit(false)
	return NewSelectedAccountRequest(join.ServiceToken, SAKind06, writer.Bytes(), 0)
}

func roiFilmIncidentRequest(t *testing.T, join SelectedAccountRequest, event uint16, serial uint32, owner uint64, key StorySensorKey) SelectedAccountRequest {
	t.Helper()
	request := cinematicRequest(t, join, event, serial, owner, key)
	var err error
	request.Body, err = toOrbisIncident.translate(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	return request
}

func admitROIFilm(t *testing.T, primary *Session, join SelectedAccountRequest, film singleFilmCinematic, observers ...func(outboundBatch)) *missionCinematicState {
	t.Helper()
	core := primary.selectedCore
	advance := func(request SelectedAccountRequest) {
		t.Helper()
		written, err := runCinematicStoryRequest(t, primary, request, false)
		if err != nil {
			t.Fatal(err)
		}
		flushed, err := runCinematicStoryOperation(t, primary, func(ctx context.Context) error {
			return primary.flushSelectedAccountPublication(ctx, core)
		}, false)
		if err != nil {
			t.Fatal(err)
		}
		for _, batch := range append(written, flushed...) {
			for _, observer := range observers {
				observer(batch)
			}
		}
	}
	advance(NewSelectedAccountRequest(join.ServiceToken, SASendClientHeartbeat, []byte{0}, 0))
	// Publish the ordinary C15 player/service binding. The entry occurrence
	// becomes eligible only after that exact owned membership write succeeds.
	var binding SchemaBitWriter
	binding.WriteBit(true)
	writeWorldDelta(&binding, worldAuthority{Identity: map[int]uint64{0: 3, 3: core.Join.ServiceToken}})
	advance(NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, binding.Bytes(), 0))
	advance(movieCurrentRequest(join, film.FilmSlice, EmptyDefinitionHash))
	advance(roiFilmPlayerRequest(t, join, core.primaryPlayerSensorKey(), 1, false))
	if !core.Story.Ready || core.Story.Started || primary.activity.cinematic != nil {
		t.Fatal("native Ready alone started movie")
	}
	target := WorldLoadReference{Unknown00: 1, Index: film.FilmSlice, Hash: EmptyDefinitionHash}
	advance(startupLoadRequest(join, 3, target))
	advance(startupLoadRequest(join, 0, target))
	advance(roiFilmPlayerRequest(t, join, core.primaryPlayerSensorKey(), 2, true))
	if primary.activity.cinematic != nil && !primary.activity.cinematic.playing {
		advance(startupLoadRequest(join, 3, target))
		advance(startupLoadRequest(join, 0, target))
	}
	advance(NewSelectedAccountRequest(join.ServiceToken, SAActivityClientKeepaliveRequest, nil, 0))
	movie := primary.activity.cinematic
	if movie == nil || !movie.playing || movie.key != (StorySensorKey{film.Movie, 6, 0}) {
		t.Fatal("native Started did not publish installed movie", movie)
	}
	return movie
}

func roiFilmWrittenEntryObserver(t *testing.T, entries chan<- ActivityPlayerIncident) func(outboundBatch) {
	t.Helper()
	return func(batch outboundBatch) {
		for _, message := range batch.messages {
			if message.msgID != MsgSelectedAccountResp {
				continue
			}
			row, err := ParseSelectedAccountResponse(message.payload)
			if err != nil || row.RowKind != SAIncident {
				continue
			}
			// These are the actual rows after writeMessages translated indices.
			shared, err := fromOrbisIncident.translate(row.Body)
			if err != nil {
				t.Fatal("written native incident has no source mapping", err)
			}
			incident, err := DecodeStoryIncident(shared)
			if err != nil || len(incident.Events) != 1 || incident.Events[0] != incidentActivityPlayer {
				continue
			}
			entry, err := DecodeActivityPlayerIncident(incident.Payload)
			if err != nil {
				t.Fatal("written native player entry", err)
			}
			entries <- entry
		}
	}
}

func TestROIFilmsNativeSelectionReadinessAndOwnedRetirement(t *testing.T) {
	for _, film := range []struct {
		selection DirectorSelection
		film      singleFilmCinematic
	}{{roiFallSelection, roiFallFilm}, {roiPeaceSelection, roiPeaceFilm}} {
		t.Run(film.film.Film, func(t *testing.T) {
			entries := make(chan ActivityPlayerIncident, 8)
			observe := roiFilmWrittenEntryObserver(t, entries)
			main, primary, join := roiFilmTrial(t, film.selection, observe)
			core := primary.selectedCore
			if primary.activity != main.missionInstance() || core.Catalog != film.film.Catalog || core.Story.Started || primary.activity.cinematic != nil {
				t.Fatalf("selected film was not admitted cold: kind=%s catalog=%s ready=%v started=%v movie=%+v", primary.activity.kind, core.Catalog, core.Story.Ready, core.Story.Started, primary.activity.cinematic)
			}
			movie := admitROIFilm(t, primary, join, film.film, observe)
			if len(entries) != 1 || core.PlayerEntry == nil || !core.PlayerEntry.published {
				t.Fatal("native selected-account writer omitted or repeated film entry", len(entries))
			}
			entry := <-entries
			if entry.ActivityHash != film.selection.ActivityHash || entry.Player.CharacterKey != core.Join.Identity.CharacterKey ||
				entry.ScenarioHash != authoredNameHash(film.film.Global.ActivityIdentifier) || entry.ScenarioHash == authoredNameHash("observatory_iron") {
				t.Fatal("written native entry lost its selected identity or installed symbol", entry)
			}
			advanceLaterMovieRequest(t, primary, roiFilmIncidentRequest(t, join, IncidentCinematicRetired, 10, movie.owner+1, movie.key))
			if movie.completed {
				t.Fatal("foreign participant retired movie")
			}
			advanceLaterMovieRequest(t, primary, roiFilmIncidentRequest(t, join, IncidentCinematicStarted, 20, movie.owner, movie.key))
			advanceLaterMovieRequest(t, primary, roiFilmIncidentRequest(t, join, IncidentCinematicRetired, 19, movie.owner, movie.key))
			if movie.completed {
				t.Fatal("stale movie retirement accepted")
			}
			retired := roiFilmIncidentRequest(t, join, IncidentCinematicRetired, 21, movie.owner, movie.key)
			advanceLaterMovieRequest(t, primary, retired)
			advanceLaterMovieRequest(t, primary, retired)
			snapshot := primary.activity.game.Snapshot()
			if !movie.completed || snapshot.State["filmRetired"] != true || snapshot.State["phase"] != "postgame" ||
				snapshot.State["completed"] == true || len(snapshot.Pending) != 0 {
				t.Fatal("native retirement did not settle once without gameplay credit", snapshot)
			}
			cid, err := main.selectedCharacterID(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if _, found, err := main.server.Store.ActivityAwardReceipt(t.Context(), primary.activity.id, "mission-complete", cid); err != nil || found {
				t.Fatal("direct film launch awarded gameplay completion", found, err)
			}
		})
	}
}

func TestROIPeaceEarnedSwordRequiresWholeNativeResultWrite(t *testing.T) {
	resources := make(chan []byte, 16)
	main, primary, join := roiFilmTrial(t, roiPeaceSelection, func(batch outboundBatch) {
		for _, message := range batch.messages {
			if message.msgID == MsgResourceList {
				resources <- bytes.Clone(message.payload)
			}
		}
	})
	movie := admitROIFilm(t, primary, join, roiPeaceFilm)
	earnROITombClaimForFilmTest(t, main)
	cid, err := main.selectedCharacterID(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	swords := func() []string {
		t.Helper()
		items, err := main.server.Store.ItemsForCharacter(t.Context(), cid)
		if err != nil {
			t.Fatal(err)
		}
		var keys []string
		for _, item := range items {
			if item.PublicHash == 1623420384 {
				keys = append(keys, item.RuntimeKeyHex)
			}
		}
		return keys
	}
	if len(swords()) != 0 {
		t.Fatal("Tomb quest prerequisite already granted the ceremony sword")
	}
	request := roiFilmIncidentRequest(t, join, IncidentCinematicRetired, 31, movie.owner, movie.key)
	ctx, cancel := context.WithTimeout(primary.lifetime, 10*time.Second)
	defer cancel()
	primary.conn, primary.cryptoReady, primary.crypto = &storyPartialWriteConn{}, true, newSessionCryptoFromPlaintext(sessionPlaintext())
	done := make(chan error, 1)
	go func() { done <- primary.handleSelectedAccount(ctx, Plaintext{Payload: request.Marshal()}) }()
	var failed outboundBatch
	for failed.messages == nil {
		select {
		case batch := <-primary.outbound:
			for _, row := range feedbackBatchRows(t, batch) {
				if row.RowKind != SAIncident {
					continue
				}
				incident, err := DecodeStoryIncident(row.Body)
				if err != nil || len(incident.Events) != 4 || incident.Events[0] != incidentActivityResult {
					continue
				}
				result, err := DecodeActivityResultIncident(incident.Payload)
				if err != nil || result.ActivityHash != roiPeaceSelection.ActivityHash || result.Player.CharacterKey != movie.owner ||
					result.ScenarioHash != authoredNameHash("cinematic_peace") {
					t.Fatal("prepared native result lost the installed Peace identity", result, err)
				}
				failed = batch
			}
			if failed.messages == nil {
				if err := primary.writeMessages(batch.messages); err != nil {
					t.Fatal(err)
				}
				if batch.done != nil {
					batch.done <- nil
				}
			}
		case err := <-done:
			t.Fatal("Peace retirement returned before native result", err)
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
	if len(swords()) != 0 || movie.completed {
		t.Fatal("prepared native result granted before its complete write")
	}
	primary.conn = &storyPartialWriteConn{fail: true}
	writeErr := primary.writeMessages(failed.messages)
	if !errors.Is(writeErr, io.ErrClosedPipe) {
		t.Fatal("native result did not exercise a partial transport write", writeErr)
	}
	failed.done <- writeErr
	if err := <-done; !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("failed native result was not retained", err)
	}
	ordinary := NewSelectedAccountRequest(join.ServiceToken, SAActivityClientKeepaliveRequest, nil, 0)
	retried, err := runCinematicStoryRequest(t, primary, ordinary, false)
	if err != nil || len(retried) == 0 {
		t.Fatal("ordinary native input did not retry earned result", err)
	}
	for index, message := range failed.messages {
		if !bytes.Equal(message.payload, retried[0].messages[index].payload) || message.context != retried[0].messages[index].context {
			t.Fatal("retry regenerated the prepared result")
		}
	}
	advanceLaterMovieRequest(t, primary, ordinary)
	granted := swords()
	if len(granted) != 1 || !movie.completed {
		t.Fatal("whole native result did not grant the earned sword once", granted)
	}
	key, _ := parseHexUint64(granted[0])
	index, installed := investment.OrbisItemIndex(1623420384)
	if !installed {
		t.Fatal("sword has no installed native index")
	}
	published := false
	for len(resources) != 0 {
		list, err := ParseResourceListPayload(<-resources)
		if err != nil {
			t.Fatal(err)
		}
		for _, parent := range list.Parents {
			for _, child := range parent.Children {
				if child.Key == key && child.Token == orbisItemChecksum {
					fields := orbisInvestmentSpans(t, child.Body, 0x80801732)
					published = fields[3].Value == uint64(uint16(index)^0x8000)
				}
			}
		}
	}
	if !published {
		t.Fatal("earned sword was not published as an owned native item")
	}
	advanceLaterMovieRequest(t, primary, request)
	if later := swords(); len(later) != 1 || later[0] != granted[0] {
		t.Fatal("duplicate retirement granted another sword", later)
	}
}
