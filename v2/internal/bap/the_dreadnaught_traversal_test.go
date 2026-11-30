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

func dreadnaughtMonitorSenseBody(key StorySensorKey, sequence uint32, revision, count int32) []byte {
	var writer SchemaBitWriter
	writer.WriteUint(0, 10)
	writer.WriteBit(true)
	writer.WriteUint(uint64(key.Key), 32)
	writer.WriteUint(uint64(key.Variant+1), 7)
	writer.WriteUint(uint64(key.Index+32768), 16)
	writer.WriteBit(true)
	writer.WriteBit(count > 0)
	writer.WriteBit(true) // AllMatched does not itself establish occupancy.
	writer.WriteUint(uint64(uint32(count)^0x80000000), 32)
	writer.WriteUint(uint64(uint32(revision)^0x80000000), 32)
	writer.WriteUint(uint64(sequence), 32)
	writer.WriteBit(false)
	return writer.Bytes()
}

func TestTheDreadnaughtTraversalMatchesIndependentControllerAndVolumeSources(t *testing.T) {
	raw, err := os.ReadFile("testdata/the-dreadnaught-traversal-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Sources map[string]struct {
			SHA256 string `json:"sha256"`
			RawHex string `json:"raw_hex"`
		} `json:"raw_sources"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	sources := map[string][]byte{}
	for tag, source := range fixture.Sources {
		body, err := hex.DecodeString(source.RawHex)
		if err != nil {
			t.Fatal(err)
		}
		hash := sha256.Sum256(body)
		if hex.EncodeToString(hash[:]) != source.SHA256 {
			t.Fatal("independent raw source hash mismatch", tag)
		}
		sources[tag] = body
	}
	scenes, err := theDreadnaughtSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range []struct {
		scene, highlight, activate, deactivate, table, template string
		placement                                               int
		volumes                                                 [2]int
	}{
		{"landing", "8128405d", "81284060", "81284061", "81284062", "8128408e", 144, [2]int{8, 9}},
		{"cores", "8127036f", "8127037a", "8127037b", "8127111f", "8128408e", 272, [2]int{88, 92}},
	} {
		definition, _ := theDreadnaughtTraversalForScene(row.scene)
		highlight := sources[row.highlight]
		if !bytes.Equal(highlight[496:504], sources[row.table][row.placement:row.placement+8]) ||
			binary.BigEndian.Uint32(highlight[460:464]) != definition.registry ||
			highlight[464] != 63 || int(binary.BigEndian.Uint16(highlight[466:468])) != definition.highlight {
			t.Fatal("highlight lost its exact physical target or controller", row.scene)
		}
		for i, tag := range []string{row.activate, row.deactivate} {
			config := sources[tag]
			index := []int{definition.activate, definition.deactivate}[i]
			if binary.BigEndian.Uint32(config[388:392]) != definition.registry || config[392] != 28 ||
				int(binary.BigEndian.Uint16(config[394:396])) != index ||
				binary.BigEndian.Uint32(config[420:424]) != definition.registry || config[424] != 58 ||
				int(binary.BigEndian.Uint16(config[426:428])) != row.volumes[i] {
				t.Fatal("monitor lost its authored occupancy volume", row.scene, index)
			}
			binding := scenes[definition.index].bindings[StorySensorKey{definition.registry, 28, index}]
			if binding.ID != "traversal:"+[]string{"activate", "deactivate"}[i] {
				t.Fatal("normal adapter binds another monitor", binding)
			}
		}
		if scenes[definition.index].bindings[StorySensorKey{definition.registry, 63, definition.highlight}].ID != "traversal:highlight" {
			t.Fatal("normal adapter omitted its highlight")
		}
	}
}

func TestTheDreadnaughtTraversalColdAndServingScopeDoesNotMoveBridges(t *testing.T) {
	definition := theDreadnaughtDefinition()
	for _, index := range []int32{128, 129, 72, 8} {
		scene, err := destinationPackageScene(definition.Catalog, index)
		if err != nil {
			t.Fatal(err)
		}
		commands := theDreadnaughtTraversalInitial(scene)
		if index == 129 || index == 8 {
			if len(commands) != 0 {
				t.Fatal("foreign/cinematic cold scene allocated traversal", index)
			}
			continue
		}
		if len(commands) != 3 || commands[0].State != (GhostLinkState{}) {
			t.Fatal("cold scanner was omitted or enabled before real admission", index)
		}
	}
	for _, scene := range []string{"landing", "cores"} {
		row, _ := theDreadnaughtTraversalForScene(scene)
		for _, phase := range []string{"loading", "infiltrate", "cores", "beacon", "tank"} {
			commands, err := theDreadnaughtTraversalCommands(map[string]any{"scene": scene, "phase": phase, "traversalRevision": float64(7)})
			if err != nil {
				t.Fatal(err)
			}
			for _, command := range commands {
				key, err := command.sensorKey(definition.Catalog)
				if err != nil || key.Key != row.registry || command.Family == 22 || len(command.DeviceTargets) != 0 {
					t.Fatal("traversal addressed a foreign controller or changed bridge motion", command, err)
				}
			}
			if commands[0].State.(GhostLinkState).Enabled != (phase == row.phase) {
				t.Fatal("phase outside resident traversal armed the highlight", scene, phase)
			}
		}
	}
	if _, err := theDreadnaughtTraversalCommands(map[string]any{"scene": "", "phase": "infiltrate"}); err == nil {
		t.Fatal("phase alone published a foreign traversal controller")
	}
}

func dreadnaughtManagedColdForTest(t *testing.T, core *selectedAccountCore) {
	t.Helper()
	records := make(map[StorySensorKey]initialSensorRecord)
	for key, state := range core.MissionAuthority {
		if key.Variant != 34 {
			continue
		}
		record, err := state.record(true)
		if err != nil {
			t.Fatal(err)
		}
		records[key] = record
	}
	if err := core.initializeRespawnRestriction(records, true); err != nil {
		t.Fatal(err)
	}
}

func dreadnaughtTraversalPublicationTrial(t *testing.T) (*earnedCheckpointTrial, *activityInstance, *Session) {
	t.Helper()
	definition := theDreadnaughtDefinition()
	trial := newEarnedCheckpointTrial(t, definition, theDreadnaughtSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "landing"})
	if err := trial.runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: definition.Catalog, Selection: theDreadnaughtSelection,
		Role: SelectedAccountPrimaryStream, Published: true, ClientSceneInitialized: true,
		Story: &storyMissionState{Ready: true, Started: true}}
	core.Join.Identity.CharacterKey = 22
	scene, err := destinationPackageScene(definition.Catalog, 128)
	if err != nil {
		t.Fatal(err)
	}
	if err := definition.Adapter.InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	// This fixture calls the scene adapter directly. Match the managed cold
	// initialization normally applied by the selected-account generator before
	// the first player getter, so traversal traffic does not inherit old B0-on.
	dreadnaughtManagedColdForTest(t, core)
	player := initialPlayerSensorState(0)
	player.Core = PlayerCore{ContentOrdinal: 16, Unknown08: true, Unknown09: true}
	key := core.primaryPlayerSensorKey()
	core.Senses = map[StorySensorKey]StorySenseRecord{key: {Sensor: key, Sequence: 2, PlayerState: &player}}
	activity := &activityInstance{id: t.Name(), kind: definition.Kind, selection: theDreadnaughtSelection, policy: &definition, game: trial.runtime}
	session := &Session{activity: activity, restorationSocket: 1, selectedCore: core, selectedCoreOwned: true,
		resourceJoinGeneration: 3, outbound: make(chan outboundBatch, 4), conn: &storyPartialWriteConn{},
		cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	session.towerBubble.active = true
	session.towerBubble.current = &bubbleReference{Index: 128, Ordinal: 1, Hash: EmptyDefinitionHash}
	activity.sockets[0] = session
	return trial, activity, session
}

func TestTheDreadnaughtTraversalWholeWriteAndFreshInputCannotCreditFutureCores(t *testing.T) {
	trial, activity, session := dreadnaughtTraversalPublicationTrial(t)
	command := game.Command{ID: "traversal-arm", Type: "encounter.activate", Objective: "traversal"}
	conn := session.conn.(*storyPartialWriteConn)
	conn.fail = true
	first, err := runSaberShorePublication(t, session, func(ctx context.Context) error {
		return activity.policy.Adapter.Project(ctx, activity, command, trial.runtime.Snapshot().State)
	})
	if !errors.Is(err, io.ErrClosedPipe) || len(first) != 3 || len(activity.storyPending) != 1 || !session.selectedCore.MissionPublishing {
		t.Fatal("failed whole write did not retain frozen traversal delivery", len(first), err)
	}
	highlight := StorySensorKey{theDreadnaughtChasm, 63, 0}
	monitor := StorySensorKey{theDreadnaughtChasm, 28, 4}
	input := func(key StorySensorKey, sequence uint32, revision int32) {
		t.Helper()
		body := saberShoreSenseBody(key, sequence, revision, 1.1)
		if key.Variant == 28 {
			body = dreadnaughtMonitorSenseBody(key, sequence, revision, 1)
		}
		if _, err := DecodeStorySense(body); err != nil {
			t.Fatal(err)
		}
		if _, err := runSaberShorePublication(t, session, func(ctx context.Context) error {
			return activity.policy.Adapter.Input(ctx, activity, session, NewSelectedAccountRequest([8]byte{}, SAKind06, body, 0))
		}); err != nil {
			t.Fatal(err)
		}
	}
	input(highlight, 3, 1)
	input(monitor, 3, 1)
	if len(trial.runtime.Snapshot().State["traversalReports"].(map[string]any)) != 0 {
		t.Fatal("prepared but uncommitted authority accepted traversal reports")
	}
	conn.fail = false
	retried, err := runSaberShorePublication(t, session, session.resumePendingMissionPublications)
	if err != nil || len(retried) != len(first) || len(activity.storyPending) != 0 || session.selectedCore.MissionPublishing {
		t.Fatal("whole-write retry did not settle traversal publication", err)
	}
	for i := range first {
		if first[i].Key != retried[i].Key || first[i].Bits != retried[i].Bits || !bytes.Equal(first[i].Data, retried[i].Data) {
			t.Fatal("retry changed traversal authority bytes or context", i)
		}
	}
	input(highlight, 4, 0)
	input(monitor, 4, 0)
	if len(trial.runtime.Snapshot().State["traversalReports"].(map[string]any)) != 0 {
		t.Fatal("old native revision was accepted")
	}
	session.selectedCore.Story.Started = false
	input(highlight, 5, 1)
	session.selectedCore.Story.Started = true
	if len(trial.runtime.Snapshot().State["traversalReports"].(map[string]any)) != 0 {
		t.Fatal("Ready-only accepted traversal")
	}
	input(highlight, 6, 1)
	input(monitor, 6, 1)
	state := trial.runtime.Snapshot().State
	if len(state["traversalReports"].(map[string]any)) != 2 || state["phase"] != "infiltrate" ||
		len(state["coreScanned"].(map[string]any)) != 0 || len(state["coreDead"].(map[string]any)) != 0 || state["completed"] != false {
		t.Fatal("published native traversal lost reports or credited future objectives", state)
	}
	before := trial.runtime.Snapshot().State
	input(highlight, 6, 1)
	input(monitor, 5, 1)
	if !reflect.DeepEqual(before, trial.runtime.Snapshot().State) {
		t.Fatal("duplicate/older sequence changed traversal observations")
	}
	// Replace the admitted core with a real cold scene constructor. Ordinary
	// Input must wait for fresh Started, reconcile the retained phase, then
	// publish its new interaction revision through the same whole writer.
	trial.send("strike.observation.restarted", nil)
	old := session.selectedCore
	fresh := &selectedAccountCore{Catalog: old.Catalog, Selection: old.Selection, Role: old.Role,
		Published: true, ClientSceneInitialized: true, Join: old.Join,
		Story: &storyMissionState{Ready: true}}
	scene, err := destinationPackageScene("the-dreadnaught", 128)
	if err != nil {
		t.Fatal(err)
	}
	if err := activity.policy.Adapter.InitializeScene(fresh, scene); err != nil {
		t.Fatal(err)
	}
	fresh.Senses = old.Senses
	dreadnaughtManagedColdForTest(t, fresh)
	session.selectedCore = fresh
	session.resourceJoinGeneration++
	input(highlight, 7, 1)
	if trial.runtime.Snapshot().State["scene"] != "" || fresh.MissionAuthority[highlight] != (GhostLinkState{}) {
		t.Fatal("Ready-only replacement restored playing traversal before admission")
	}
	fresh.Story.Started = true
	input(highlight, 8, 1)
	state = trial.runtime.Snapshot().State
	if state["scene"] != "landing" || state["traversalRevision"] != float64(2) ||
		fresh.MissionAuthority[highlight] != (GhostLinkState{Enabled: true, RestartRevision: 2}) ||
		len(state["traversalReports"].(map[string]any)) != 0 {
		t.Fatal("fresh admitted replacement lost projection or accepted old echo", state)
	}
	input(highlight, 9, 2)
	if len(trial.runtime.Snapshot().State["traversalReports"].(map[string]any)) != 1 {
		t.Fatal("fresh committed replacement did not accept its native revision")
	}
}

func TestTheDreadnaughtTraversalReentryInvalidatesOldReportsAndArmsOnlyCurrentScene(t *testing.T) {
	trial := newEarnedCheckpointTrial(t, theDreadnaughtDefinition(), theDreadnaughtSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "landing"})
	trial.send("the-dreadnaught.traversal", map[string]any{"name": "highlight", "revision": 1, "scanning": false, "normalizedProgress": 1.2})
	reports, _ := trial.runtime.Snapshot().State["traversalReports"].(map[string]any)
	if len(reports) != 1 {
		t.Fatal("current observation missing")
	}
	trial.send("strike.observation.restarted", nil)
	state := trial.runtime.Snapshot().State
	if state["scene"] != "" || len(state["traversalReports"].(map[string]any)) != 0 {
		t.Fatal("replacement retained old observations", state)
	}
	trial.send("the-dreadnaught.traversal", map[string]any{"scene": "landing", "name": "highlight", "revision": 1, "scanning": false, "normalizedProgress": 1.2})
	if len(trial.runtime.Snapshot().State["traversalReports"].(map[string]any)) != 0 {
		t.Fatal("unadmitted replacement consumed old traversal")
	}
	trial.send("strike.scene.ready", map[string]any{"id": "landing"})
	state = trial.runtime.Snapshot().State
	if state["traversalRevision"] != float64(2) {
		t.Fatal("fresh reentry did not create a new interaction revision", state)
	}
	trial.send("the-dreadnaught.traversal", map[string]any{"name": "highlight", "revision": 1, "scanning": false, "normalizedProgress": 1.2})
	if len(trial.runtime.Snapshot().State["traversalReports"].(map[string]any)) != 0 {
		t.Fatal("old revision survived reentry")
	}
	trial.send("strike.scene.ready", map[string]any{"id": "cores"})
	state = trial.runtime.Snapshot().State
	commands, err := theDreadnaughtTraversalCommands(state)
	if err != nil || commands[0].Registry != theDreadnaughtMission || state["traversalRevision"] != float64(3) || state["scanRevision"] != float64(1) {
		t.Fatal("actual cores admission did not use a separate fresh highlight", state, err)
	}
	trial.send("the-dreadnaught.traversal", map[string]any{"name": "highlight", "revision": 3, "scanning": false, "normalizedProgress": 1.2})
	state = trial.runtime.Snapshot().State
	if len(state["coreScanned"].(map[string]any)) != 0 || len(state["coreDead"].(map[string]any)) != 0 {
		t.Fatal("later highlight granted core credit")
	}
}
