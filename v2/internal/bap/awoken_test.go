package bap

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

func TestAwokenInstalledTwoFilmSource(t *testing.T) {
	raw, err := os.ReadFile("testdata/awoken-source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	if hash := sha256.Sum256(raw); hex.EncodeToString(hash[:]) != "87ef96d1f0f318b917e60fb0a700e777f872a0eae65876e05c1c85f90174687c" {
		t.Fatal("independent Awoken source fixture changed")
	}
	var fixture struct {
		Node         int
		ActivityHash string            `json:"activity_hash"`
		ActivityType string            `json:"activity_type"`
		CatalogHash  string            `json:"catalog_sha256"`
		Files        []json.RawMessage `json:"source_files"`
		Spans        []struct {
			Tag    string
			Hash   string `json:"source_sha256"`
			Size   int    `json:"source_bytes"`
			Offset int
			Length int
			Raw    string `json:"raw_hex"`
		} `json:"raw_spans"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil || fixture.Node != 183 || fixture.ActivityHash != "9a7acc78" || fixture.ActivityType != "4d78882e" || len(fixture.Files) != 62 || len(fixture.Spans) != 4 {
		t.Fatal("complete installed first Queen source unavailable", err)
	}
	sources := map[string][]byte{}
	for _, span := range fixture.Spans {
		data, err := hex.DecodeString(span.Raw)
		if err != nil || len(data) != span.Length || span.Offset < 0 || span.Offset+span.Length > span.Size {
			t.Fatal("declared Awoken source extent changed", span.Tag, err)
		}
		if span.Offset == 0 && span.Length == span.Size {
			hash := sha256.Sum256(data)
			if hex.EncodeToString(hash[:]) != span.Hash || int(binary.BigEndian.Uint32(data[:4])) != span.Size {
				t.Fatal("complete declared Awoken source bytes changed", span.Tag)
			}
		}
		sources[span.Tag] = data
	}
	catalog, err := readDiskContentJSON("content/awoken_sensor_catalog.json.gz")
	if hash := sha256.Sum256(catalog); err != nil || hex.EncodeToString(hash[:]) != fixture.CatalogHash {
		t.Fatal("serving Awoken catalog differs from installed source", err)
	}
	definition := awokenDefinition()
	root := sources["80c02004"]
	if definition.Global.ActivityIndex != 183 || definition.Global.ActivityIdentifier != "act_cinematic_queen_101" ||
		definition.Global.PrimaryChecksum != binary.BigEndian.Uint32(root[8:12]) || definition.Global.WorldChecksum != binary.BigEndian.Uint32(root[12:16]) ||
		definition.Completes || definition.Adapter.CombatInput || definition.Adapter.PrepareResults {
		t.Fatal("first Queen audience borrowed another activity or rewards")
	}
	for i, expected := range []struct {
		slice int32
		phase uint32
		name  string
	}{
		{17, 0x4b52a9be, "phase_cine_1.pf_115_rfr._cinematic"},
		{1, 0x4b52a9bd, "phase_cine_2.pf_116_cro._cinematic"},
	} {
		movie := definition.Adapter.Cinematics[i]
		scene, err := destinationPackageScene(awokenCatalog, expected.slice)
		if err != nil {
			t.Fatal(err)
		}
		controller, err := scene.sensorNamed("4af77757", expected.name, 6)
		if err != nil || controller.Index != i || movie.PhaseIndex != int32(i) || movie.PhaseHash != expected.phase || movie.Scene.Index != expected.slice {
			t.Fatal("first Queen films changed declared order or bindings", movie, err)
		}
		if i == 0 && movie.Result != missionCinematicNoResult || i == 1 && movie.Result != missionCinematicResultAfterRetirement {
			t.Fatal("Awoken result can precede its second movie retirement")
		}
	}
}

func TestAwokenNormalTwoFilmRetirementCreditsOnlyFinalResult(t *testing.T) {
	s, join := standaloneCinematicTrial(t, awokenSelection, awokenCatalog)
	main := s.associatedMain()
	account, character, err := main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	const key = "60000019f99998dd"
	grantKnownBAPQuest(t, main.server.Store, account, character, 39133, key)
	entry := WorldLoadReference{Unknown00: 1, Index: awokenFirstSlice, Hash: EmptyDefinitionHash}
	advanceLaterMovieRequest(t, s, NewSelectedAccountRequest(join.ServiceToken, SASendClientHeartbeat, []byte{0}, 0))
	advanceLaterMovieRequest(t, s, movieCurrentRequest(join, entry.Index, entry.Hash))
	advanceLaterMovieRequest(t, s, startupPlayerRequest(t, join, 2, 1, true, false))
	advanceLaterMovieRequest(t, s, startupLoadRequest(join, 3, entry))
	advanceLaterMovieRequest(t, s, startupLoadRequest(join, 0, entry))
	if s.activity.cinematic != nil {
		t.Fatal("Ready-only admission started first Queen film")
	}
	advanceLaterMovieRequest(t, s, startupPlayerRequest(t, join, 2, 2, true, true))
	first := s.activity.cinematic
	if first == nil {
		t.Fatal("ordinary Started did not request first Queen film")
	}
	if !first.playing {
		admitLaterMovie(t, s, join, entry)
	}
	if !first.playing || first.key != (StorySensorKey{awokenMovie, 6, 0}) {
		t.Fatal("first Queen film did not bind its exact native sensor")
	}
	advanceLaterMovieRequest(t, s, cinematicRequest(t, join, IncidentCinematicRetired, 30, first.owner, first.key))
	second := s.activity.cinematic
	claims, err := main.server.Store.ListQuestRewardClaims(t.Context(), character.ID)
	if err != nil || len(claims) != 0 || !first.completed || second == first || second == nil || second.playing || second.key != (StorySensorKey{awokenMovie, 6, 1}) {
		t.Fatal("first film skipped or completed the two-film audience", claims, err)
	}
	admitLaterMovie(t, s, join, second.definition.Scene)
	if !second.playing {
		t.Fatal("second film skipped its independent native admission")
	}
	claims, err = main.server.Store.ListQuestRewardClaims(t.Context(), character.ID)
	if err != nil || len(claims) != 0 {
		t.Fatal("second film start completed its quest before retirement", claims, err)
	}
	advanceLaterMovieRequest(t, s, cinematicRequest(t, join, IncidentCinematicRetired, 31, second.owner, first.key))
	if second.completed {
		t.Fatal("first film sensor retired the second film")
	}
	advanceLaterMovieRequest(t, s, cinematicRequest(t, join, IncidentCinematicRetired, 32, second.owner, second.key))
	claims, err = main.server.Store.ListQuestRewardClaims(t.Context(), character.ID)
	if err != nil || len(claims) != 1 || claims[0].RuntimeKeyHex != key || !second.completed ||
		s.activity.game.Snapshot().State["phase"] != "postgame" || !s.selectedCore.ActivityEvents.written["native-activity-result/second"] {
		t.Fatal("both real retirements did not produce one owned final result", claims, err)
	}
	advanceLaterMovieRequest(t, s, cinematicRequest(t, join, IncidentCinematicRetired, 32, second.owner, second.key))
	final, err := main.server.Store.ListQuestRewardClaims(t.Context(), character.ID)
	if err != nil || len(final) != 1 {
		t.Fatal("Awoken duplicate retirement changed once credit", final, err)
	}
}
