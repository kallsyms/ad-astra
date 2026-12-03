package bap

import (
	"compress/gzip"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestROIRaidPhaseProjectionUsesIndependentInstalledBindings(t *testing.T) {
	file, err := os.Open("../../../progress_logs/ps4-port/roi-raid-source.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	var source struct {
		Scenario struct {
			Tag    string                   `json:"tag"`
			Scenes []packageSceneDefinition `json:"scenes"`
		} `json:"scenario"`
		Missing []string `json:"missing_tags"`
	}
	if err := json.NewDecoder(reader).Decode(&source); err != nil {
		t.Fatal(err)
	}
	if source.Scenario.Tag != "8179e00b" || len(source.Scenario.Scenes) != 25 || len(source.Missing) != 0 {
		t.Fatal("raid source closure changed or has unresolved registrations")
	}
	for _, phase := range roiRaidPhases {
		var scene packageSceneDefinition
		for _, candidate := range source.Scenario.Scenes {
			if candidate.MapBubble == phase.MapBubble {
				scene = candidate
				break
			}
		}
		for _, kind := range []string{"objective.activate", "objective.complete"} {
			commands, handled, err := roiRaidPhaseCommands(game.Command{Type: kind, Objective: phase.Name}, map[string]any{"sceneEpoch": float64(3)})
			if err != nil || !handled || len(commands) == 0 && !(phase.Objective < 0 && kind == "objective.complete") {
				t.Fatalf("%s/%s: handled=%v error=%v", kind, phase.Name, handled, err)
			}
			foundryDoor := false
			for _, command := range commands {
				definition, err := scene.sensorNamed(fmt.Sprintf("%08x", command.Registry), command.Name, command.Family)
				if err != nil {
					t.Fatalf("%s/%s: %v", phase.Name, command.Name, err)
				}
				if !sensorResourceScopeAllows(definition, SelectedAccountPrimaryStream) {
					t.Fatalf("phase projection imports a foreign resource group: %s", command.Name)
				}
				if command.Name == "d_door" {
					target := DeviceChannelTarget{Channel: deviceControllerMotionChannel, Target: 1}
					if foundryDoor || definition.Index != 72 || command.Registry != roiRaidFoundryRegistry ||
						command.Role != 1 || len(command.DeviceTargets) != 1 || command.DeviceTargets[0] != target {
						t.Fatalf("invalid Foundry retreat door authority: %+v", command)
					}
					foundryDoor = true
					continue
				}
				if _, err := command.State.record(false); err != nil {
					t.Fatalf("%s cannot serialize: %v", command.Name, err)
				}
			}
			if foundryDoor != (phase.Name == "foundry" && kind == "objective.complete") {
				t.Fatalf("%s/%s: Foundry retreat door authority present=%v", kind, phase.Name, foundryDoor)
			}
		}
	}
}

func roiRaidInputFixture(t *testing.T, phase string) (*activityInstance, *Session) {
	t.Helper()
	return roiRaidInputFixtureWithID(t, phase, t.Name())
}

func roiRaidInputFixtureWithID(t *testing.T, phase, instanceID string) (*activityInstance, *Session) {
	t.Helper()
	definition := roiRaidCandidateDefinition()
	runtime, err := game.OpenDefinition(t.Context(), instanceID, "raid-owner", game.ROIRaidDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, event := range []game.Event{
		{ID: "created", Type: "activity.created"},
		{ID: "checkpoint", Type: "activity.checkpoint.admitted", Data: map[string]any{"phase": phase}},
		{ID: "ready", Type: "activity.ready"},
	} {
		if err := runtime.Dispatch(t.Context(), event); err != nil {
			t.Fatal(err)
		}
	}
	_, contract, found := roiRaidPhase(phase)
	if !found {
		t.Fatal("unknown fixture phase")
	}
	core := &selectedAccountCore{
		Role: SelectedAccountPrimaryStream, Selection: roiRaidNormalSelection, Catalog: roiRaidCatalog,
		Published: true, ClientSceneInitialized: true, Story: &storyMissionState{Started: true},
		Join:             SelectedAccountJoin{ServiceToken: 7, Identity: SelectedAccountJoinIdentity{CharacterKey: 0x12345678}},
		Admission:        &ActivityAdmissionLayout{Registry: roiRaidCommonRegistry, FirstPlayer: 4, PlayerSlots: 16},
		MissionAuthority: map[StorySensorKey]missionSensorState{}, Senses: map[StorySensorKey]StorySenseRecord{},
		Definition: definition.Global,
	}
	core.Load.Epoch = 3
	player := PlayerSensorState{Core: PlayerCore{ContentOrdinal: contract.MapBubble, Unknown08: true, Unknown09: true}}
	core.Senses[core.primaryPlayerSensorKey()] = StorySenseRecord{Sensor: core.primaryPlayerSensorKey(), Sequence: 2, LoadEpoch: 3, PlayerState: &player}
	core.MissionAuthority[StorySensorKey{roiRaidCommonRegistry, 12, 4}] = missionPlayerState{initialPlayerSensorState(core.Join.Identity.CharacterKey)}
	if trigger, found := roiRaidPhaseExitTrigger(phase); found {
		core.MissionAuthority[trigger] = TriggerInitialState{Enabled: true}
	}
	if phase == "nest" {
		core.MissionAuthority[StorySensorKey{roiRaidScenarioRegistry, 28, 223}] = PlayerMonitorState{Filter: nullSensorReference(), Unknown08: 1}
	}
	session := &Session{restorationSocket: 1, selectedCoreOwned: true, selectedCore: core,
		outbound: make(chan outboundBatch, 1), conn: &storyPartialWriteConn{fail: true},
		cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	binary.BigEndian.PutUint64(session.serviceToken[:], 7)
	session.towerBubble = towerBubbleState{active: true, sensorEpoch: 3, current: &bubbleReference{Index: contract.MapBubble << 3}}
	activity := &activityInstance{kind: definition.Kind, selection: roiRaidNormalSelection, policy: &definition, game: runtime}
	activity.sockets[0], session.activity = session, activity
	// Publication fails through the actual writer after input dispatch commits.
	// A wall-clock deadline could interrupt the mechanic itself under -race.
	ctx, cancel := context.WithCancel(t.Context())
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		for {
			select {
			case <-ctx.Done():
				return
			case batch := <-session.outbound:
				err := session.writeMessages(batch.messages)
				if batch.done != nil {
					batch.done <- err
				}
			}
		}
	}()
	t.Cleanup(func() {
		activity.mu.Lock()
		activity.cancelMissionDeadline()
		activity.mu.Unlock()
		cancel()
		<-finished
	})
	return activity, session
}

func roiRaidDispatchInput(t *testing.T, activity *activityInstance, session *Session, request SelectedAccountRequest) {
	t.Helper()
	if err := activity.input(t.Context(), session, request); err != nil && !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("raid input failed before its intentional publication error: %v", err)
	}
}

func TestROIRaidActualTriggerDispatchRequiresPublishedOwnedStartedScene(t *testing.T) {
	for _, test := range []struct {
		name   string
		mutate func(*activityInstance, *Session)
		allow  bool
	}{
		{"admitted", func(*activityInstance, *Session) {}, true},
		{"unpublished", func(_ *activityInstance, session *Session) { session.selectedCore.Published = false }, false},
		{"foreign-current", func(_ *activityInstance, session *Session) { session.towerBubble.current.Index = 9 << 3 }, false},
		{"disabled", func(_ *activityInstance, session *Session) {
			session.selectedCore.MissionAuthority[StorySensorKey{roiRaidScenarioRegistry, 29, 229}] = TriggerInitialState{}
		}, false},
		{"cold-player", func(_ *activityInstance, session *Session) {
			value := session.selectedCore.Senses[session.selectedCore.primaryPlayerSensorKey()]
			value.PlayerState.Core.Unknown09 = false
		}, false},
		{"stale-native-epoch", func(_ *activityInstance, session *Session) { session.towerBubble.sensorEpoch++ }, false},
		{"retired-socket", func(activity *activityInstance, _ *Session) { activity.sockets[0] = nil }, false},
		{"transition", func(_ *activityInstance, session *Session) { session.towerBubble.pendingScene = []byte{0} }, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			activity, session := roiRaidInputFixture(t, "nest-exit")
			test.mutate(activity, session)
			body := triggerIncidentBody(t, session.selectedCore.Join.Identity.CharacterKey, StorySensorKey{roiRaidScenarioRegistry, 29, 229})
			request := NewSelectedAccountRequest(session.serviceToken, SAIncident, body, 0)
			// The intentional failed write retains the earned publication.
			roiRaidDispatchInput(t, activity, session, request)
			advanced := activity.game.Snapshot().State["phase"] == "horizon-cinematic"
			if advanced != test.allow {
				t.Fatalf("actual trigger progression=%v, want %v", advanced, test.allow)
			}
			if test.allow && len(activity.game.Snapshot().Pending) == 0 {
				t.Fatal("failed publication consumed all earned commands")
			}
		})
	}
}

func roiRaidMonitorBody(record StorySenseRecord) []byte {
	var writer SchemaBitWriter
	writer.WriteUint(uint64(record.LoadEpoch)<<1, 10)
	writer.WriteBit(true)
	writer.WriteUint(uint64(record.Sensor.Key), 32)
	writer.WriteUint(uint64(record.Sensor.Variant+1), 7)
	writer.WriteUint(uint64(record.Sensor.Index+32768), 16)
	writer.WriteBit(true)
	writer.WriteBit(record.NativeFields[0] != 0)
	writer.WriteBit(record.NativeFields[1] != 0)
	writer.WriteUint(record.NativeFields[2], 32)
	writer.WriteUint(record.NativeFields[3], 32)
	writer.WriteUint(uint64(record.Sequence), 32)
	writer.WriteBit(false)
	return writer.Bytes()
}

func TestROIRaidActualMonitorDispatchRejectsEmptyAndUncommittedOccupancy(t *testing.T) {
	for _, trial := range []struct {
		name                        string
		count                       int32
		committed, challenge, allow bool
	}{
		{"positive", 2, true, true, true},
		{"vacuous-all-matched", 0, true, true, false},
		{"uncommitted-record", 2, false, true, false},
		{"old-challenge", 2, true, false, false},
	} {
		t.Run(trial.name, func(t *testing.T) {
			activity, session := roiRaidInputFixture(t, "nest")
			key := StorySensorKey{roiRaidScenarioRegistry, 28, 223}
			revision := int32(1)
			if !trial.challenge {
				revision++
			}
			record := StorySenseRecord{Sensor: key, Sequence: 10, LoadEpoch: 3,
				NativeFields: map[int]uint64{0: 1, 1: 1, 2: uint64(uint32(trial.count) ^ 0x80000000), 3: uint64(uint32(revision) ^ 0x80000000)}}
			if trial.committed {
				session.selectedCore.Senses[key] = record
			}
			request := NewSelectedAccountRequest(session.serviceToken, SAKind06, roiRaidMonitorBody(record), 0)
			roiRaidDispatchInput(t, activity, session, request)
			advanced := activity.game.Snapshot().State["phase"] == "nest-boss"
			if advanced != trial.allow {
				t.Fatalf("actual F28 progression=%v, want %v", advanced, trial.allow)
			}
		})
	}
}

func TestROIRaidActualBossGetterDrivesServerRetreatWithoutInventedCallback(t *testing.T) {
	for _, trial := range []struct {
		name       string
		body       uint64
		retired    uint64
		generation uint64
		allow      bool
	}{
		{"current-positive-damage", 2, 0, 1, true},
		{"unbound-zero", 0, 0, 1, false},
		{"retired-getter", 2, 1, 1, false},
		{"full-default", 15, 0, 1, false},
		{"unadmitted-generation", 2, 0, 2, false},
	} {
		t.Run(trial.name, func(t *testing.T) {
			activity, session := roiRaidInputFixture(t, "foundry")
			roiRaidAdmitPlayerFixture(activity, session)
			session.resourceJoinGeneration = 1
			key := StorySensorKey{roiRaidFoundryRegistry, 2, 50}
			session.selectedCore.MissionAuthority[key] = ActorSensorState{Generation: resourcePointer(uint32(1)), Enabled: true}
			input := func(sequence uint32, body *uint64, shield, retired, generation uint64) {
				t.Helper()
				record := StorySenseRecord{Sensor: key, Sequence: sequence, NativeFields: map[int]uint64{
					0: generation, 6: 0, 9: shield, 10: retired, 11: 0,
				}}
				if body != nil {
					record.NativeFields[8] = *body
				}
				batch := aKellRisingNativeActorBatch(t, record)
				writeMSBUintBits(batch, 0, 10, 6) // This fixture's native load epoch3.
				request := NewSelectedAccountRequest(session.serviceToken, SAKind06, batch, 0)
				commitActorInputForTest(t, session.selectedCore, request)
				roiRaidDispatchInput(t, activity, session, request)
			}
			// Trusted adapter-policy prerequisites are a disclosed offline
			// fixture. The discriminator below is the real encoded native F2
			// path, including its normal committed generation/sparse fences.
			sequence := uint32(100)
			at := time.Now().UnixMilli()
			send := func(kind string, data map[string]any) {
				t.Helper()
				sequence++
				data["epoch"], data["source"], data["generation"] = 1, kind, 1
				data["sequence"], data["atUnixMilli"] = sequence, at
				if err := activity.game.Dispatch(t.Context(), game.Event{ID: fmt.Sprintf("prerequisite/%d", sequence), Type: "roi." + kind, Data: data}); err != nil {
					t.Fatal(err)
				}
			}
			const player = "12345678"
			send("player.present", map[string]any{"player": player, "playerLife": 1})
			for station := range 3 {
				for range 4 {
					for range 4 {
						send("foundry.voltage", map[string]any{"player": player, "playerLife": 1})
					}
					send("foundry.deposit", map[string]any{"player": player, "playerLife": 1, "station": station})
				}
			}
			// The independent holder test exercises its real failing and
			// successful writes. Seed only the already-published gate here.
			if err := activity.game.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
				t.Fatal(err)
			}
			setFoundryShieldPublication(session.selectedCore)
			input(10, nil, 15, 0, 1)
			input(11, nil, 0, 0, 1)
			if stage := activity.game.Snapshot().State["foundry"].(map[string]any)["stage"]; stage != "charges" {
				t.Fatal("full fallback and unpaired zero opened the damage gate", stage)
			}
			input(12, nil, 7, 0, 1)
			input(13, nil, 0, 0, 1)
			foundry := activity.game.Snapshot().State["foundry"].(map[string]any)
			if foundry["stage"] != "damage" || foundry["impacts"] != float64(0) {
				t.Fatal("owned sparse shield transition did not open the gate independently of per-charge credit", foundry)
			}
			input(14, resourcePointer(trial.body), 0, trial.retired, trial.generation)
			if cleared := activity.game.Snapshot().State["phaseCleared"] == true; cleared != trial.allow {
				t.Fatalf("actual positive native vitality drove retreat=%v, want%v", cleared, trial.allow)
			}
			if activity.game.Snapshot().State["completed"] == true {
				t.Fatal("a first-encounter health threshold completed the whole raid")
			}
		})
	}
}
