package bap

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type saberNativeCaptureFrame struct {
	Label      string  `json:"label"`
	Timestamp  float64 `json:"frame_ts"`
	BodyHex    string  `json:"body_hex"`
	BodySHA256 string  `json:"body_sha256"`
}

// This is an explicitly adapted offline fixture, not a SABER gameplay pass.
// The accepted patrol uses the same native receiver/template. Change only its
// sensor address; retain the original mandatory header, native values/sequence,
// sparse fraction shape, and baseline-to-terminal interval byte-for-byte.
func saberRetargetNativeCapture(t *testing.T, frame saberNativeCaptureFrame) []byte {
	t.Helper()
	body, err := hex.DecodeString(frame.BodyHex)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(body)) != frame.BodySHA256 {
		t.Fatal("native fixture hash", err)
	}
	original, err := DecodeStorySense(body)
	if err != nil || len(original.Records) != 1 || original.Records[0].Sensor != (StorySensorKey{0x25211add, 4, 41}) {
		t.Fatal("native owner fixture framing changed", original, err)
	}
	replace := func(start, width int, value uint64) {
		for offset := 0; offset < width; offset++ {
			bit := start + offset
			mask := byte(1 << (7 - bit%8))
			body[bit/8] &^= mask
			if value&(uint64(1)<<uint(width-1-offset)) != 0 {
				body[bit/8] |= mask
			}
		}
	}
	replace(11, 32, uint64(saberWarsat))
	replace(50, 16, 121+32768)
	adapted, err := DecodeStorySense(body)
	if err != nil || len(adapted.Records) != 1 {
		t.Fatal("adapted receiver framing", adapted, err)
	}
	expected := original.Records[0]
	expected.Sensor = StorySensorKey{saberWarsat, 4, 121}
	if !reflect.DeepEqual(adapted.Records[0], expected) {
		t.Fatal("retarget altered native receiver state or values")
	}
	return body
}

func TestFallenSaberNativeOwnerFixtureServesPersistsAndPublishesShoreScan(t *testing.T) {
	var fixture struct {
		Frames []saberNativeCaptureFrame `json:"frames"`
	}
	raw, err := os.ReadFile("testdata/saber-capture-native-owner-transition.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil || len(fixture.Frames) != 2 {
		t.Fatal("native owner fixture", err)
	}
	baselineBody := saberRetargetNativeCapture(t, fixture.Frames[0])
	terminalBody := saberRetargetNativeCapture(t, fixture.Frames[1])
	baselineUpdate, _ := DecodeStorySense(baselineBody)
	terminalUpdate, _ := DecodeStorySense(terminalBody)
	baseline, _ := baselineUpdate.Records[0].ObjectState()
	terminal, _ := terminalUpdate.Records[0].ObjectState()
	baselineCapture, baselinePresent := baseline.Capture()
	terminalCapture, terminalPresent := terminal.Capture()
	if !baselinePresent || !terminalPresent || baselineCapture.OwnerTeam != -2 || terminalCapture.OwnerTeam != 0 ||
		terminalCapture.FractionCode == nil || *terminalCapture.FractionCode != 0 || terminalCapture.ResetRevision != 3 {
		t.Fatal("fixture does not preserve native nonlocal to local owner with reset fraction", baselineCapture, terminalCapture)
	}
	store, err := db.Open(t.Context(), filepath.Join(t.TempDir(), "saber-capture.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	account, character, err := store.SelectedAccount(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	definition, spec := game.FallenSaberDefinition(), fallenSaberSpec()
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), account.ID+"/"+character.ID, definition, store)
	if err != nil {
		t.Fatal(err)
	}
	serial := 0
	send := func(kind string, data map[string]any) {
		t.Helper()
		serial++
		if data == nil {
			data = map[string]any{}
		}
		state := runtime.Snapshot().State
		data["scene"], data["epoch"], data["observationEpoch"] = state["scene"], state["sceneEpoch"], state["observationEpoch"]
		if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	// Construct only prior admission/real-Ghost policy context. Capture success
	// below is never dispatched as a synthetic strike.object or completion event.
	terminalAt := time.Now().UnixMilli()
	interval := int64((fixture.Frames[1].Timestamp - fixture.Frames[0].Timestamp) * 1000)
	ghostAt := terminalAt - 180000
	send("activity.created", nil)
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "warsat"})
	send("strike.object", map[string]any{"name": "warsat_ghost", "sequence": 1, "generation": 1, "authorityGeneration": 1,
		"authorityInteractionRevision": 1, "authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true, "atUnixMilli": ghostAt})
	send("strike.monitor", map[string]any{"name": "warsat_ring", "sequence": 1, "count": 1, "atUnixMilli": ghostAt})
	if err := runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	policy := fallenSaberDefinition()
	// The fixture places Ghost deployment 180 s before the native terminal, so
	// the live download deadline is already due and would accrue wall-clock
	// time while the test runs. This test checks the input-driven terminal
	// only; disable the adapter's deadline scheduling on its private copy.
	adapter := *policy.Mission
	adapter.Schedule = nil
	policy.Mission = &adapter
	scene, err := destinationPackageScene(spec.Catalog, 120)
	if err != nil {
		t.Fatal(err)
	}
	layout, err := destinationAdmissionLayout(scene)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: spec.Catalog, Role: SelectedAccountPrimaryStream, Definition: policy.Global,
		Published: true, ClientSceneInitialized: true, Story: &storyMissionState{Started: true}, Admission: &layout,
		Senses: map[StorySensorKey]StorySenseRecord{}}
	core.Join.Identity.CharacterKey = 22
	if err := policy.Mission.InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	player := initialPlayerSensorState(22)
	player.Core.ContentOrdinal, player.Core.Unknown08, player.Core.Unknown09 = 15, true, true
	core.MissionAuthority[core.primaryPlayerSensorKey()] = missionPlayerState{player}
	core.Senses[core.primaryPlayerSensorKey()] = StorySenseRecord{Sequence: 1, PlayerState: &player}
	activity := &activityInstance{id: t.Name(), owner: account.ID + "/" + character.ID, kind: policy.Kind, policy: &policy, game: runtime}
	session := &Session{selectedCore: core, selectedCoreOwned: true, restorationSocket: 1, resourceJoinGeneration: 3,
		outbound: make(chan outboundBatch, 8), conn: &storyPartialWriteConn{}, cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext()), activity: activity}
	session.towerBubble.current = &bubbleReference{Index: 120, Ordinal: 15}
	session.towerBubble.active = true
	activity.sockets[0] = session
	scenes, err := spec.resolve()
	if err != nil {
		t.Fatal(err)
	}
	_, err = runSaberShorePublication(t, session, func(ctx context.Context) error {
		return policy.Mission.Project(ctx, activity, game.Command{ID: "release-capture", Type: "objective.activate", Objective: "warsat"}, runtime.Snapshot().State)
	})
	if err != nil {
		t.Fatal(err)
	}
	key := StorySensorKey{saberWarsat, 4, 121}
	if demand := core.MissionAuthority[key].(ObjectInitialState); demand.Generation != 1 || demand.Arguments[1].Capture.ResetRevision != 3 {
		t.Fatal("receiver release not actually published", demand)
	}
	input := func(body []byte, at int64) []orderedInitialSensorRecord {
		t.Helper()
		update, err := DecodeStorySense(body)
		if err != nil {
			t.Fatal(err)
		}
		// Same whole-packet sequence admission/commit as destination feedback; this
		// fixture's session admission is supplied above rather than replaying SignOn.
		core.freshObjectSenses = nil
		for index, record := range update.Records {
			if core.admitSenseSequence(record) {
				core.Senses[record.Sensor] = record
				if core.freshObjectSenses == nil {
					core.freshObjectSenses = map[committedObjectSenseKey]time.Time{}
				}
				core.freshObjectSenses[committedObjectSenseKey{record.Sensor, record.Sequence, index}] = time.UnixMilli(at)
			}
		}
		records, err := runSaberShorePublication(t, session, func(ctx context.Context) error {
			return activity.authoredStrikeInput(ctx, session, SelectedAccountRequest{Kind: SAKind06, Body: body}, scenes)
		})
		if err != nil {
			t.Fatal(err)
		}
		return records
	}
	input(baselineBody, terminalAt-interval)
	if state := runtime.Snapshot().State; state["warsatComplete"] != false || state["phase"] != "warsat" {
		t.Fatal("nonlocal native baseline granted success", state)
	}
	records := input(terminalBody, terminalAt)
	persisted, err := store.LoadGameState(t.Context(), t.Name())
	if err != nil {
		t.Fatal(err)
	}
	var saved game.Snapshot
	if err := json.Unmarshal(persisted, &saved); err != nil {
		t.Fatal(err)
	}
	if saved.State["phase"] != "shore_scan" || saved.State["warsatComplete"] != true || saved.State["completed"] != false ||
		saved.State["downloadMilliseconds"] != float64(180000) || len(saved.Pending) != 0 {
		t.Fatal("serving native terminal was not persisted/drained with positive maximum", saved)
	}
	completedAt := saved.State["warsatCaptureTerminal"].(map[string]any)["atUnixMilli"]
	if completedAt != float64(terminalAt) {
		t.Fatal("serving terminal lost original receipt timestamp", completedAt)
	}
	privateRetired, shoreActive := false, false
	for _, record := range records {
		if record.Key.Variant != 32 {
			continue
		}
		reader := newBubbleReader(record.Data)
		reader.bit()
		authorityPresent := reader.bit()
		phasePresent := reader.bit()
		if !authorityPresent || !phasePresent {
			continue
		}
		phase := int8(reader.u(3)) - 1
		if record.Key == (StorySensorKey{saberWarsat, 32, 87}) && phase == 0 {
			privateRetired = true
		}
		if record.Key == (StorySensorKey{saberScenario, 32, 14}) && phase == 3 {
			shoreActive = true
		}
	}
	if !privateRetired || !shoreActive {
		t.Fatal("next objective did not retire Warsat and activate installed shore objective", privateRetired, shoreActive)
	}
	before := runtime.Snapshot().Revision
	if repeated := input(terminalBody, terminalAt+10000); len(repeated) != 0 || runtime.Snapshot().Revision != before {
		t.Fatal("duplicate native terminal replayed success")
	}
	for _, table := range []string{"activity_awards", "native_activity_results", "quest_fact_receipts"} {
		var count int
		if err := store.DB().QueryRowContext(t.Context(), "SELECT COUNT(*) FROM "+table).Scan(&count); err != nil || count != 0 {
			t.Fatal("capture granted completion or quest rewards", table, count, err)
		}
	}
}
