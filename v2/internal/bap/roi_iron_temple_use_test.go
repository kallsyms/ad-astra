package bap

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func templeUseRequest(t *testing.T, session *Session, native uint16, serial uint32) SelectedAccountRequest {
	t.Helper()
	character := session.selectedCore.Join.Identity.CharacterKey
	// Independent native854 widths; opaque fields are disclosed test values.
	// They are not borrowed from the reporting session as player evidence.
	var payload SchemaBitWriter
	for _, field := range []struct {
		value uint64
		bits  int
	}{
		{uint64(serial), 32}, {2, 3}, {character, 64}, {character, 64},
		{3, 6}, {0x11223344, 64}, {0x55667788, 64}, {0, 1}, {3, 3}, {1, 2},
	} {
		payload.WriteUint(field.value, field.bits)
	}
	body, err := (StoryIncident{Events: []uint16{native}, Payload: payload.Bytes()}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	body, err = fromOrbisIncident.translate(body)
	if err != nil {
		t.Fatal(err)
	}
	return NewSelectedAccountRequest(session.serviceToken, SAIncident, body, 0)
}

func TestROITempleUseMatchesInstalledMessagesAndExcludedFeedback(t *testing.T) {
	data, err := os.ReadFile("../../../progress_logs/ps4-port/roi-iron-temple-use-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Build   int `json:"build"`
		Torches []struct {
			Slot        int    `json:"slot"`
			Identifier  string `json:"identifier"`
			NativeEvent uint16 `json:"native_event"`
			Selector    int    `json:"selector"`
			Excluded    struct {
				Gate int `json:"gate"`
			} `json:"excluded_f4"`
		} `json:"torches"`
	}
	if err := json.Unmarshal(data, &source); err != nil || source.Build != 56578 || len(source.Torches) != 3 {
		t.Fatal("installed use contract", err)
	}
	for index, torch := range source.Torches {
		hash, err := strconv.ParseUint(torch.Identifier, 16, 32)
		want := roiTempleUses[index]
		if err != nil || torch.Slot != want.Slot || torch.NativeEvent != want.NativeEvent || uint32(hash) != want.PublicHash || torch.Selector != 3 || torch.Excluded.Gate != 0 {
			t.Fatal("torch route diverges from source or expects disabled feedback", torch, err)
		}
	}
}

func TestROITempleUseDecodesActualSanitizedNativePayload(t *testing.T) {
	data, err := os.ReadFile("testdata/roi-temple-native-brazier-use.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		PayloadHex   string `json:"payload_hex"`
		SHA256       string `json:"payload_sha256"`
		SourceSHA256 string `json:"source_payload_sha256"`
		Native       uint16 `json:"native_event"`
		Serial       uint32 `json:"serial"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	payload, err := hex.DecodeString(fixture.PayloadHex)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(payload)) != fixture.SHA256 || fixture.SourceSHA256 != "dd102a520b6ba49f17b097c7a00c11d9ce7b7f178dc912868406dca271cb4d4a" {
		t.Fatal("sanitized actual native fixture changed", err)
	}
	use, err := decodeROITempleUse(StoryIncident{Events: []uint16{fromOrbisIncident[fixture.Native]}, Payload: payload})
	if err != nil || use.Header.Serial != fixture.Serial || fixture.Serial != 2087662875 || !use.ownedBy(0x1020304050607080) ||
		use.Player.Team != 0 || use.Player.Unknown10 != 0 || use.Player.Unknown18 != 0 || use.Player.Unknown20 || use.Player.Unknown21 != 2 || use.Player.Unknown22 != 0 {
		t.Fatal("actual native use lost player layout or endian semantics", err)
	}
}

func TestROITempleUseRejectsUnqualifiedIncidentShapes(t *testing.T) {
	_, primary, _ := roiFilmTrial(t, roiIronTempleSelection)
	request := templeUseRequest(t, primary, 2884, 0)
	base, _ := DecodeStoryIncident(request.Body)
	for _, test := range []struct {
		name   string
		change func(*StoryIncident)
	}{
		{"missing-event", func(in *StoryIncident) { in.Events = nil }},
		{"duplicate-event", func(in *StoryIncident) { in.Events = append(in.Events, in.Events[0]) }},
		{"other-event", func(in *StoryIncident) { in.Events[0] = fromOrbisIncident[107] }},
		{"raw-native-index", func(in *StoryIncident) { in.Events[0] = 2884 }},
		{"arguments", func(in *StoryIncident) { in.Arguments = []uint32{9} }},
		{"short", func(in *StoryIncident) { in.Payload = in.Payload[:37] }},
		{"long", func(in *StoryIncident) { in.Payload = append(in.Payload, 0) }},
		{"padding", func(in *StoryIncident) { in.Payload[37] |= 1 }},
	} {
		t.Run(test.name, func(t *testing.T) {
			input := base
			input.Events = append([]uint16(nil), base.Events...)
			input.Payload = append([]byte(nil), base.Payload...)
			test.change(&input)
			if _, err := decodeROITempleUse(input); err == nil {
				t.Fatal("unqualified use accepted")
			}
		})
	}
	for _, native := range []uint16{2884, 2882, 2883} {
		request := templeUseRequest(t, primary, native, 0)
		in, _ := DecodeStoryIncident(request.Body)
		use, err := decodeROITempleUse(in)
		if err != nil || use.Header.Serial != 0 || !use.ownedBy(primary.selectedCore.Join.Identity.CharacterKey) || use.ownedBy(9) {
			t.Fatal("valid native zero serial lost", err)
		}
		writeMSBUintBits(in.Payload, 35, 64, 9)
		use, err = decodeROITempleUse(in)
		if err != nil || use.ownedBy(primary.selectedCore.Join.Identity.CharacterKey) {
			t.Fatal("foreign subject borrowed reporter identity", err)
		}
	}
}

func templePlayerRequest(t *testing.T, join SelectedAccountRequest, key StorySensorKey, sequence uint32, started bool) SelectedAccountRequest {
	t.Helper()
	player := initialPlayerSensorState(0)
	player.Core = PlayerCore{ContentOrdinal: 1, DefinitionHash: EmptyDefinitionHash, Unknown08: true, Unknown09: started}
	player.OrbisUnknown28 = 0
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

func templeUseFixture(t *testing.T) (*Session, *Session) {
	t.Helper()
	main, primary, join := roiFilmTrial(t, roiIronTempleSelection)
	account, character, err := main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	earnROICampaignPrerequisitesForTest(t, main, 2)
	binding := investment.ROICampaignQuestSteps()[2].Vendor
	if _, _, err := main.server.Store.ApplyQuestVendorActionRequest(t.Context(), db.QuestVendorActionRequest{AccountID: account.ID, CharacterID: character.ID,
		RequestID: "temple-use-saladin", Vendor: binding.VendorIndex, Event: binding.EventIndex, Action: binding.ActionIndex, Sale: binding.SaleIndex}); err != nil {
		t.Fatal(err)
	}
	core := primary.selectedCore
	if err := prepareROIIronTempleQuestAdmission(t.Context(), primary, core); err != nil {
		t.Fatal(err)
	}
	if _, err := core.buildDestinationSensorSnapshot(8, true, true); err != nil {
		t.Fatal(err)
	}
	advance := func(request SelectedAccountRequest) {
		t.Helper()
		if _, err := runCinematicStoryRequest(t, primary, request, false); err != nil {
			t.Fatal(err)
		}
		if _, err := runCinematicStoryOperation(t, primary, func(ctx context.Context) error {
			return primary.flushSelectedAccountPublication(ctx, core)
		}, false); err != nil {
			t.Fatal(err)
		}
	}
	advance(NewSelectedAccountRequest(join.ServiceToken, SASendClientHeartbeat, []byte{0}, 0))
	var serviceBinding SchemaBitWriter
	serviceBinding.WriteBit(true)
	writeWorldDelta(&serviceBinding, worldAuthority{Identity: map[int]uint64{0: 3, 3: core.Join.ServiceToken}})
	advance(NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, serviceBinding.Bytes(), 0))
	advance(movieCurrentRequest(join, 8, EmptyDefinitionHash))
	advance(templePlayerRequest(t, join, core.primaryPlayerSensorKey(), 1, false))
	target := WorldLoadReference{Unknown00: 1, Index: 8, Hash: EmptyDefinitionHash}
	advance(startupLoadRequest(join, 3, target))
	advance(startupLoadRequest(join, 0, target))
	advance(templePlayerRequest(t, join, core.primaryPlayerSensorKey(), 2, true))
	advance(NewSelectedAccountRequest(join.ServiceToken, SAActivityClientKeepaliveRequest, nil, 0))

	if !missionInteractionPlayerReady(core, primary.restorationWire()) {
		t.Fatalf("current living Temple fixture not admitted: init=%t published=%t goal=%d pending=%t active=%t story=%+v current=%+v", core.ClientSceneInitialized, core.Published, core.Load.GoalPhase, core.PendingMissionSceneLoad != nil, primary.towerBubble.active, core.Story, primary.towerBubble.current)
	}
	return main, primary
}

func TestROITempleNativeUseCommitsDistinctTorchesAndRetriesPublication(t *testing.T) {
	main, primary := templeUseFixture(t)
	account, character, _ := main.accountProjectionState(t.Context())
	for index, native := range []uint16{2884, 2882, 2883} {
		request := templeUseRequest(t, primary, native, uint32(index))
		// The first inventory delivery fails after the durable use is committed.
		// Its ordinary retry must publish the same receipt without another fact.
		if index == 0 {
			main.conn.(*storyPartialWriteConn).fail = true
		}
		_, err := runCinematicStoryOperation(t, primary, func(ctx context.Context) error {
			return primary.activity.roiIronTempleQuestInput(ctx, primary, request)
		}, false)
		if index == 0 {
			if err == nil {
				t.Fatal("failed inventory write reported success")
			}
			main.conn.(*storyPartialWriteConn).fail = false
			_, err = runCinematicStoryOperation(t, primary, func(ctx context.Context) error {
				return primary.activity.roiIronTempleQuestInput(ctx, primary, request)
			}, false)
		}
		if err != nil {
			t.Fatal("ordinary native-use publication", err)
		}
		state, err := main.server.Store.ROITempleQuestState(t.Context(), account.ID, character.ID)
		want := [3]bool{true, index >= 1, index >= 2}
		if err != nil || state.Lit != want || state.Active != (index < 2) {
			t.Fatal("distinct use lost ordered progression", state, err)
		}
		if _, err := runCinematicStoryOperation(t, primary, func(ctx context.Context) error {
			return primary.activity.roiIronTempleQuestInput(ctx, primary, request)
		}, false); err != nil {
			t.Fatal(err)
		}
		after, _ := main.server.Store.ROITempleQuestState(t.Context(), account.ID, character.ID)
		if !reflect.DeepEqual(state, after) {
			t.Fatal("duplicate advanced a second brazier")
		}
		wantFlags := [3]uint8{1, 3, 3}
		if index >= 1 {
			wantFlags[1] = 1
		}
		if index >= 2 {
			wantFlags[2] = 1
		}
		requireTempleAvailability(t, templeHistoryFromRows(t, main.server.Store, character), wantFlags)
	}
	claims, err := main.server.Store.ListQuestRewardClaims(t.Context(), character.ID)
	if err != nil || len(claims) != 4 {
		t.Fatal("third use did not claim Lighting exactly once", len(claims), err)
	}
}

func TestROITempleNativeUseRejectsWrongCurrentAdmissionAndAuthority(t *testing.T) {
	for _, test := range []struct {
		name   string
		change func(*Session, *SelectedAccountRequest)
	}{
		{"wrong-token", func(s *Session, r *SelectedAccountRequest) { r.ServiceToken[0] ^= 1 }},
		{"wrong-build", func(s *Session, _ *SelectedAccountRequest) { s.selectedCore.Globals.Descriptor.Build = "" }},
		{"retired-core", func(s *Session, _ *SelectedAccountRequest) { s.selectedCoreOwned = false }},
		{"wrong-scene", func(s *Session, _ *SelectedAccountRequest) { s.towerBubble.current.Index = 0 }},
		{"wrong-epoch", func(s *Session, _ *SelectedAccountRequest) { s.towerBubble.sensorEpoch++ }},
		{"ready-only", func(s *Session, _ *SelectedAccountRequest) { s.selectedCore.Story.Started = false }},
		{"dead-player", func(s *Session, _ *SelectedAccountRequest) {
			s.selectedCore.Senses[s.selectedCore.primaryPlayerSensorKey()].PlayerState.Core.Unknown0A = true
		}},
		{"no-admission", func(s *Session, _ *SelectedAccountRequest) { s.selectedCore.combatAdmissionIdentity = [32]byte{} }},
		{"no-join", func(s *Session, _ *SelectedAccountRequest) { s.resourceJoinGeneration = 0 }},
		{"unowned-step", func(s *Session, _ *SelectedAccountRequest) {
			getActivityExtension[roiTempleQuestAdmission](&s.selectedCore.extensions).State.Active = false
		}},
		{"disabled-authority", func(s *Session, _ *SelectedAccountRequest) {
			s.selectedCore.MissionAuthority[StorySensorKey{roiTempleTorchRegistry, 4, 9}] = ObjectInitialState{}
		}},
		{"already-lit", func(s *Session, _ *SelectedAccountRequest) {
			d := roiTempleTorchState(true, true, 1)
			d.Generation = 1
			s.selectedCore.MissionAuthority[StorySensorKey{roiTempleTorchRegistry, 4, 9}] = d
		}},
		{"foreign-player", func(s *Session, r *SelectedAccountRequest) {
			in, _ := DecodeStoryIncident(r.Body)
			writeMSBUintBits(in.Payload, 99, 64, 9)
			r.Body, _ = in.Marshal()
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			main, primary := templeUseFixture(t)
			account, character, _ := main.accountProjectionState(t.Context())
			request := templeUseRequest(t, primary, 2884, 1)
			test.change(primary, &request)
			if err := primary.activity.roiIronTempleQuestInput(t.Context(), primary, request); err != nil {
				t.Fatal(err)
			}
			state, err := main.server.Store.ROITempleQuestState(t.Context(), account.ID, character.ID)
			if err != nil || state.Lit != [3]bool{} {
				t.Fatal(fmt.Sprintf("unqualified %s credited a torch", test.name), err)
			}
		})
	}
}
